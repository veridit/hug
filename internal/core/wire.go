package core

import "time"

// Hello is what a client says about itself; the serve adds what it can verify.
type Hello struct {
	Op         string `json:"op"` // "hello"
	PID        int    `json:"pid"`
	Harness    string `json:"harness"`
	Session    string `json:"session,omitempty"`
	Folder     string `json:"folder"`
	ClientRoot string `json:"client_root,omitempty"`
	Version    string `json:"version"`
}

// Reply answers a hello or a status.
type Reply struct {
	OK           bool      `json:"ok"`
	Error        string    `json:"error,omitempty"`
	ServeVersion string    `json:"serve_version,omitempty"`
	ServePID     int       `json:"serve_pid,omitempty"`
	Started      time.Time `json:"started,omitempty"`
	Clients      []Client  `json:"clients,omitempty"`
	Mismatch     bool      `json:"mismatch,omitempty"`
}

// Client is one hug mcp as the serve knows it.
type Client struct {
	PID        int        `json:"pid"`
	ClaimedPID int        `json:"claimed_pid,omitempty"` // when it differs from the verified one
	Verified   bool       `json:"verified"`              // the pid came from the socket
	Harness    string     `json:"harness"`
	Session    string     `json:"session,omitempty"`
	Folder     string     `json:"folder"`
	ClientRoot string     `json:"client_root,omitempty"`
	Version    string     `json:"version"`
	Connected  time.Time  `json:"connected"`
	Left       *time.Time `json:"left,omitempty"`
}
