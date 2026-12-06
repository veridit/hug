// Package pigrecall is hug's recall in a PiG run (ajfy9q): what hug's PiG
// extension (pig/hug) does at before_agent_start. Pi emits that event once
// per run a user message starts (agent-session.js _prepareRun), not on the
// turns its tool calls continue, so recall runs once per user message, as
// Claude Code's UserPromptSubmit hook does. The block comes from
// `hug mem hook pig` (local search, no model call) and goes back to Pi as
// the handler's {message}: a custom message after the user's, which Pi sends
// to the model as a user message and keeps in the session.
//
// It depends on nothing else in hug, so the extension's module can import it.
package pigrecall

import (
	"context"
	"time"
)

// CustomType names hug's recall message in a PiG session.
const CustomType = "hug.recall"

// Timeout bounds one recall: a slow store never holds the run back longer.
const Timeout = 10 * time.Second

// Input is what hug mem hook pig reads on stdin.
type Input struct {
	SessionID string `json:"session_id"`
	Prompt    string `json:"prompt"`
	Cwd       string `json:"cwd"`
}

// Recaller returns the recall block for one user message ("" for none).
type Recaller func(ctx context.Context, in Input) (string, error)

// BeforeAgentStart is the handler's result for one before_agent_start
// event (data as the PiG SDK hands it): Pi's {message: {...}} carrying the
// recall block, or nil when the run is not a user's message, nothing
// matched, or recall failed.
func BeforeAgentStart(ctx context.Context, data map[string]any, session, cwd string, recall Recaller) map[string]any {
	return nil
}

// Hug recalls by running bin (the hug binary) as `hug mem hook pig`.
func Hug(bin string) Recaller {
	return func(ctx context.Context, in Input) (string, error) { return "", nil }
}
