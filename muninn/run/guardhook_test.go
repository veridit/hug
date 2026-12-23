package run

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
	"time"
)

// y70rra check 2: `hug mem hook claude-guard` and `codex-guard` (Claude Code's
// and Codex's PreToolUse hooks) deny a broad kill with the fix: line, and say
// nothing for a command that only touches the agent's own processes.
func TestGuardHooksDenyBroadKills(t *testing.T) {
	memHome(t)
	for _, name := range []string{"claude-guard", "codex-guard"} {
		run := func(cmd string) string {
			t.Helper()
			b, _ := json.Marshal(map[string]any{"hook_event_name": "PreToolUse", "tool_name": "Bash", "session_id": "s1", "tool_input": map[string]any{"command": cmd}})
			r, w, _ := os.Pipe()
			w.Write(b)
			w.Close()
			prev := os.Stdin
			os.Stdin = r
			defer func() { os.Stdin = prev }()
			out, err := captureSurface(t, func() error { return runHook(name, 10*time.Second) })
			if err != nil {
				t.Fatalf("hook %s: %v\n%s", name, err, out)
			}
			return out
		}
		out := run(`pkill -f 'hug mcp'`)
		if !strings.Contains(out, `"permissionDecision":"deny"`) || !strings.Contains(out, "fix: ") {
			t.Errorf("hook %s for pkill:\n%s\nwant a PreToolUse deny with a fix: line", name, out)
		}
		if out := run(`kill 12345`); strings.TrimSpace(out) != "" {
			t.Errorf("hook %s for kill 12345 printed:\n%s\nwant nothing", name, out)
		}
	}
}
