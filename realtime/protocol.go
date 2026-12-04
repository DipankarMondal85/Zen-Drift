package main

// The wire protocol between the game client and this gateway. JSON both ways,
// small messages, one connection per player.

// ClientMessage is anything the game sends up.
type ClientMessage struct {
	Type       string `json:"type"` // "hello" | "ping" | "score"
	HeroName   string `json:"heroName"`
	Level      int    `json:"level"`
	RunSeconds int    `json:"runSeconds"`
	Kills      int    `json:"kills"`
	T          int64  `json:"t,omitempty"` // client clock, echoed in pong
}

// ServerMessage is anything the gateway sends down.
type ServerMessage struct {
	Type  string  `json:"type"` // "leaderboard" | "saved" | "pong" | "error"
	Rows  []Entry `json:"rows,omitempty"`
	ID    int64   `json:"id,omitempty"`
	Error string  `json:"error,omitempty"`
	T     int64   `json:"t,omitempty"`
}
