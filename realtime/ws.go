package main

// A minimal RFC 6455 WebSocket server: handshake, frame codec, ping/pong and
// close handling. Written against the RFC rather than pulled in as a
// dependency, so the realtime service keeps its zero-dependency build (only
// lib/pq, which is vendored).

import (
	"bufio"
	"crypto/sha1"
	"encoding/base64"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"
)

const wsGUID = "258EAFA5-E914-47DA-95CA-C5AB0DC85B11"

const (
	opContinuation = 0x0
	opText         = 0x1
	opBinary       = 0x2
	opClose        = 0x8
	opPing         = 0x9
	opPong         = 0xA
)

var (
	errNotWebSocket = errors.New("not a websocket handshake")
	errTooLarge     = errors.New("message too large")
)

type wsConn struct {
	conn net.Conn
	br   *bufio.Reader
	wmu  sync.Mutex
}

// acceptKey computes the Sec-WebSocket-Accept value for a client key.
func acceptKey(key string) string {
	h := sha1.New()
	_, _ = io.WriteString(h, key+wsGUID)
	return base64.StdEncoding.EncodeToString(h.Sum(nil))
}

func headerHasToken(h http.Header, name, token string) bool {
	for _, value := range h.Values(name) {
		for _, part := range strings.Split(value, ",") {
			if strings.EqualFold(strings.TrimSpace(part), token) {
				return true
			}
		}
	}
	return false
}

func originAllowed(origin string, allowed []string) bool {
	if len(allowed) == 0 {
		return true
	}
	for _, entry := range allowed {
		if entry == "*" || strings.EqualFold(entry, origin) {
			return true
		}
	}
	return false
}

// upgrade performs the handshake and hands back a framed connection.
func upgrade(w http.ResponseWriter, r *http.Request, allowedOrigins []string) (*wsConn, error) {
	if !strings.EqualFold(r.Header.Get("Upgrade"), "websocket") ||
		!headerHasToken(r.Header, "Connection", "upgrade") {
		return nil, errNotWebSocket
	}
	if r.Header.Get("Sec-WebSocket-Version") != "13" {
		w.Header().Set("Sec-WebSocket-Version", "13")
		return nil, fmt.Errorf("unsupported websocket version")
	}
	key := strings.TrimSpace(r.Header.Get("Sec-WebSocket-Key"))
	if key == "" {
		return nil, fmt.Errorf("missing Sec-WebSocket-Key")
	}
	if !originAllowed(r.Header.Get("Origin"), allowedOrigins) {
		return nil, fmt.Errorf("origin not allowed")
	}

	hijacker, ok := w.(http.Hijacker)
	if !ok {
		return nil, fmt.Errorf("response writer cannot be hijacked")
	}
	conn, rw, err := hijacker.Hijack()
	if err != nil {
		return nil, err
	}

	response := "HTTP/1.1 101 Switching Protocols\r\n" +
		"Upgrade: websocket\r\n" +
		"Connection: Upgrade\r\n" +
		"Sec-WebSocket-Accept: " + acceptKey(key) + "\r\n\r\n"
	if _, err := conn.Write([]byte(response)); err != nil {
		_ = conn.Close()
		return nil, err
	}
	return &wsConn{conn: conn, br: rw.Reader}, nil
}

func (c *wsConn) close() error { return c.conn.Close() }

// readFrame returns one frame. Client frames must be masked; the mask is
// applied here so callers only ever see plain payloads.
func (c *wsConn) readFrame(max int) (fin bool, opcode int, payload []byte, err error) {
	header := make([]byte, 2)
	if _, err = io.ReadFull(c.br, header); err != nil {
		return false, 0, nil, err
	}

	fin = header[0]&0x80 != 0
	opcode = int(header[0] & 0x0f)
	masked := header[1]&0x80 != 0
	length := int(header[1] & 0x7f)

	switch length {
	case 126:
		ext := make([]byte, 2)
		if _, err = io.ReadFull(c.br, ext); err != nil {
			return false, 0, nil, err
		}
		length = int(binary.BigEndian.Uint16(ext))
	case 127:
		ext := make([]byte, 8)
		if _, err = io.ReadFull(c.br, ext); err != nil {
			return false, 0, nil, err
		}
		length64 := binary.BigEndian.Uint64(ext)
		if length64 > uint64(max) {
			return false, 0, nil, errTooLarge
		}
		length = int(length64)
	}
	if length > max {
		return false, 0, nil, errTooLarge
	}
	if !masked {
		return false, 0, nil, errors.New("client frames must be masked")
	}

	mask := make([]byte, 4)
	if _, err = io.ReadFull(c.br, mask); err != nil {
		return false, 0, nil, err
	}
	payload = make([]byte, length)
	if _, err = io.ReadFull(c.br, payload); err != nil {
		return false, 0, nil, err
	}
	for i := range payload {
		payload[i] ^= mask[i%4]
	}
	return fin, opcode, payload, nil
}

// readMessage assembles a whole message, answering control frames as it goes.
func (c *wsConn) readMessage(max int) (int, []byte, error) {
	var message []byte
	for {
		fin, opcode, payload, err := c.readFrame(max)
		if err != nil {
			return 0, nil, err
		}
		switch opcode {
		case opPing:
			_ = c.writeFrame(opPong, payload)
			continue
		case opPong:
			continue
		case opClose:
			_ = c.writeFrame(opClose, nil)
			return opClose, nil, io.EOF
		case opText, opBinary:
			message = payload
		case opContinuation:
			message = append(message, payload...)
		default:
			return 0, nil, fmt.Errorf("unsupported opcode %d", opcode)
		}
		if len(message) > max {
			return 0, nil, errTooLarge
		}
		if fin {
			return opcode, message, nil
		}
	}
}

// writeFrame writes a single unmasked server frame.
func (c *wsConn) writeFrame(opcode int, payload []byte) error {
	c.wmu.Lock()
	defer c.wmu.Unlock()

	header := make([]byte, 0, 10)
	header = append(header, byte(0x80|opcode))
	length := len(payload)
	switch {
	case length < 126:
		header = append(header, byte(length))
	case length <= 0xffff:
		header = append(header, 126, byte(length>>8), byte(length))
	default:
		header = append(header, 127)
		ext := make([]byte, 8)
		binary.BigEndian.PutUint64(ext, uint64(length))
		header = append(header, ext...)
	}

	if _, err := c.conn.Write(header); err != nil {
		return err
	}
	if length == 0 {
		return nil
	}
	_, err := c.conn.Write(payload)
	return err
}

func (c *wsConn) writeText(payload []byte) error { return c.writeFrame(opText, payload) }
func (c *wsConn) writePing() error               { return c.writeFrame(opPing, nil) }

func (c *wsConn) setReadDeadline(t time.Time) error { return c.conn.SetReadDeadline(t) }
