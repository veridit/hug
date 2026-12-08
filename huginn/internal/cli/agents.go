package cli

import "context"

// Agent is an Antigravity conversation or PiG session running a hug
// command, as hug verified it (grw097): its harness, its id, and the name
// it chose (hug msg name), "" when it has none.
type Agent struct {
	Harness string // antigravity or pig
	ID      string
	Name    string
}

// Agents finds the agent running a command and names it. hug msg
// implements it (run wires it); nil: no agent is ever found.
type Agents interface {
	// Caller is the verified Antigravity or PiG agent running this
	// command (over MCP: whose open call MCPCallOf(ctx) is); ok false for
	// jcode, a terminal, or anything hug cannot verify.
	Caller(ctx context.Context) (a Agent, ok bool, err error)
	// Name gives a the name nick, refused (with a fix: line) when another
	// live agent holds it.
	Name(ctx context.Context, a Agent, nick string) error
}

type mcpCallKey struct{}

type mcpCall struct {
	tool string
	args map[string]any
}

// WithMCPCall says ctx runs MCP tool with args, so Agents can find whose
// open call it is.
func WithMCPCall(ctx context.Context, tool string, args map[string]any) context.Context {
	return context.WithValue(ctx, mcpCallKey{}, mcpCall{tool, args})
}

// MCPCallOf is the MCP call ctx runs, if any.
func MCPCallOf(ctx context.Context) (tool string, args map[string]any, ok bool) {
	c, ok := ctx.Value(mcpCallKey{}).(mcpCall)
	return c.tool, c.args, ok
}
