package cli

import (
	"context"
	"strings"
)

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

// agentTaker is who takes ref when an Antigravity or PiG agent runs the
// take (crab ruling a, grw097): --as NAME names the agent NAME (refused
// when another live agent holds it) and takes as NAME; without --as it
// takes as the name it chose, and with none it is refused, since the
// model is a name every conversation of it shares. Anyone else: who.
func (a *App) agentTaker(ctx context.Context, f flags, who taker, ref string) (taker, error) {
	if a.Agents == nil {
		return who, nil
	}
	ag, ok, err := a.Agents.Caller(ctx)
	if err != nil || !ok {
		return who, nil
	}
	what := map[string]string{"antigravity": "Antigravity conversation", "pig": "PiG session"}[ag.Harness]
	if what == "" {
		what = ag.Harness + " agent"
	}
	if as := strings.ToLower(strings.TrimSpace(f.get("as"))); as != "" {
		if as != ag.Name {
			if err := a.Agents.Name(ctx, ag, as); err != nil {
				return who, err
			}
		}
		who.Name = as
		return who, nil
	}
	if ag.Name == "" {
		model := who.Model
		if model == "" {
			model = "MODEL"
		}
		return who, &OperationError{
			Problem: "this " + what + " (" + ag.ID + ") has no name, so hug cannot say who takes " + ref + " (the model, " + model + ", is every such conversation's name); nothing was taken",
			Fix:     "hug msg name NICK (a short name you choose, e.g. owl), then hug task take " + ref + " --model " + model + "; or hug task take " + ref + " --as NICK --model " + model,
		}
	}
	who.Name = ag.Name
	return who, nil
}
