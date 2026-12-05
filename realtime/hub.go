package main

import (
	"context"
	"encoding/json"
	"log/slog"
	"sync"
	"time"
)

const (
	writeWait      = 10 * time.Second
	pongWait       = 60 * time.Second
	pingPeriod     = 25 * time.Second
	maxMessageSize = 8 << 10 // 8 KiB
	topLimit       = 10
)

// client is one connected game. Messages go through a buffered channel so a
// slow socket can never block the broadcaster.
type client struct {
	ws     *wsConn
	hub    *hub
	send   chan []byte
	ip     string
	scores *limiter
	moves  *limiter
	once   sync.Once
	store  Store
	log    *slog.Logger
	origin string

	// co-op
	id   string
	name string
	room *room
	peer *peerState
}

func (c *client) close() {
	c.once.Do(func() {
		_ = c.ws.close()
	})
}

// hub tracks the connected clients and fans out leaderboard updates.
type hub struct {
	mu      sync.RWMutex
	clients map[*client]struct{}
	store   Store
	log     *slog.Logger
	rooms   *roomSet
}

func newHub(store Store, log *slog.Logger) *hub {
	return &hub{
		clients: make(map[*client]struct{}),
		store:   store,
		log:     log,
		rooms:   newRoomSet(),
	}
}

func (h *hub) add(c *client) {
	h.mu.Lock()
	h.clients[c] = struct{}{}
	count := len(h.clients)
	h.mu.Unlock()
	h.log.Info("client connected", "clients", count, "origin", c.origin)
}

func (h *hub) remove(c *client) {
	// leave the room first: the peers hear about it before the socket goes
	h.rooms.leave(c)
	h.mu.Lock()
	delete(h.clients, c)
	count := len(h.clients)
	h.mu.Unlock()
	c.close()
	h.log.Info("client disconnected", "clients", count)
}

func (h *hub) count() int {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return len(h.clients)
}

// broadcast drops a message on every client's queue. A full queue means the
// socket is not keeping up: the message is skipped rather than blocking.
func (h *hub) broadcast(payload []byte) {
	h.mu.RLock()
	targets := make([]*client, 0, len(h.clients))
	for c := range h.clients {
		targets = append(targets, c)
	}
	h.mu.RUnlock()

	for _, c := range targets {
		select {
		case c.send <- payload:
		default:
		}
	}
}

func (h *hub) sendJSON(c *client, msg ServerMessage) {
	payload, err := json.Marshal(msg)
	if err != nil {
		return
	}
	select {
	case c.send <- payload:
	default:
	}
}

// broadcastLeaderboard re-reads the top ten and pushes it to everyone, so any
// player watching the list sees a new record without refreshing.
func (h *hub) broadcastLeaderboard() {
	if h.store == nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	rows, err := h.store.Top(ctx, topLimit)
	if err != nil {
		h.log.Error("leaderboard read failed", "err", err)
		return
	}
	payload, err := json.Marshal(ServerMessage{Type: "leaderboard", Rows: rows})
	if err != nil {
		return
	}
	h.broadcast(payload)
}

/* ------------------------------------------------------------ per socket */

// writeLoop owns the socket for writing: queued messages plus keepalive pings.
func (c *client) writeLoop() {
	ticker := time.NewTicker(pingPeriod)
	defer ticker.Stop()

	for {
		select {
		case payload, ok := <-c.send:
			if !ok {
				return
			}
			_ = c.ws.conn.SetWriteDeadline(time.Now().Add(writeWait))
			if err := c.ws.writeText(payload); err != nil {
				c.close()
				return
			}
		case <-ticker.C:
			_ = c.ws.conn.SetWriteDeadline(time.Now().Add(writeWait))
			if err := c.ws.writePing(); err != nil {
				c.close()
				return
			}
		}
	}
}

// readLoop handles one message at a time; this is the hot path.
func (c *client) readLoop() {
	defer func() {
		c.hub.remove(c)
		close(c.send)
	}()

	_ = c.ws.setReadDeadline(time.Now().Add(pongWait))
	for {
		_, payload, err := c.ws.readMessage(maxMessageSize)
		if err != nil {
			return
		}
		_ = c.ws.setReadDeadline(time.Now().Add(pongWait))
		c.handle(payload)
	}
}

func (c *client) handle(payload []byte) {
	var msg ClientMessage
	if err := json.Unmarshal(payload, &msg); err != nil {
		c.hub.sendJSON(c, ServerMessage{Type: "error", Error: "Invalid JSON"})
		return
	}

	switch msg.Type {
	case "hello":
		if c.hub.store != nil {
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			rows, err := c.hub.store.Top(ctx, topLimit)
			cancel()
			if err == nil {
				c.hub.sendJSON(c, ServerMessage{Type: "leaderboard", Rows: rows})
				return
			}
		}
		c.hub.sendJSON(c, ServerMessage{Type: "leaderboard", Rows: []Entry{}})

	case "ping":
		c.hub.sendJSON(c, ServerMessage{Type: "pong", T: msg.T})

	// ---- co-op ---------------------------------------------------------
	case "room_create":
		if msg.Name != "" {
			c.name = cleanPeerName(msg.Name)
		}
		r := c.hub.rooms.create(c)
		c.hub.sendJSON(c, roomMessage(r, c))

	case "room_join":
		if msg.Name != "" {
			c.name = cleanPeerName(msg.Name)
		}
		r, problem := c.hub.rooms.join(c, msg.Room)
		if r == nil {
			c.hub.sendJSON(c, ServerMessage{Type: "error", Error: problem})
			return
		}
		c.hub.sendJSON(c, roomMessage(r, c))
		// everyone already inside meets the newcomer
		if c.peer != nil {
			joined := *c.peer
			for other := range r.members {
				if other != c {
					c.hub.sendJSON(other, ServerMessage{Type: "peer_join", Peer: &joined})
				}
			}
		}

	case "room_leave":
		c.hub.rooms.leave(c)
		c.hub.sendJSON(c, ServerMessage{Type: "room_closed"})

	case "move":
		if c.moves != nil && !c.moves.allow(c.ip) {
			return // a flood is dropped, not answered
		}
		c.hub.rooms.move(c, msg.X, msg.Y, msg.Facing, msg.Anim)

	case "score":
		if c.store == nil {
			c.hub.sendJSON(c, ServerMessage{Type: "error", Error: "Hall of Legends is not configured"})
			return
		}
		if !c.scores.allow(c.ip) {
			c.hub.sendJSON(c, ServerMessage{Type: "error", Error: "Too many scores, slow down"})
			return
		}
		entry, problem := validateEntry(msg.HeroName, msg.Level, msg.RunSeconds, msg.Kills)
		if problem != "" {
			c.hub.sendJSON(c, ServerMessage{Type: "error", Error: problem})
			return
		}
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		id, err := c.store.Save(ctx, entry)
		cancel()
		if err != nil {
			c.log.Error("score write failed", "err", err)
			c.hub.sendJSON(c, ServerMessage{Type: "error", Error: "Internal server error"})
			return
		}
		c.hub.sendJSON(c, ServerMessage{Type: "saved", ID: id})
		c.hub.broadcastLeaderboard()

	default:
		c.hub.sendJSON(c, ServerMessage{Type: "error", Error: "Unknown message type"})
	}
}
