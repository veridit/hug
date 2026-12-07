// Package msg is hug msg (4j18k7, design btk63z): messages between agent
// sessions on one machine, filed in local git post offices that are never
// pushed. Phase 1: send, inbox, read, reply and who, within one client.
package msg

import (
	"io"
	"time"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

// Env is where hug msg runs: the folders and processes it may look at.
type Env struct {
	Home       string              // the user's home: the global post office is Home/.hug/messages
	JcodeHomes []string            // the jcode homes whose sessions send and receive
	Getenv     func(string) string // the process environment (JCODE_SESSION_ID, USER)
	Cwd        string              // the process's folder (CLI)
	PID        int                 // this process: hug msg's, or hug mcp's
	ParentPID  func(int) int       // a process's parent, 0 when unknown
	Now        func() time.Time
}

// Main runs hug msg ARGS.
func Main(e Env, args []string, out, errw io.Writer) int {
	io.WriteString(errw, "hug msg: not built yet\nfix: hug msg help\n")
	return 2
}

// Register adds the msg_* tools to s.
func Register(s *sdk.Server, e Env) {}
