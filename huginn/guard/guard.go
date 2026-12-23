// Package guard refuses a shell command that can end processes the agent did
// not start (y70rra). Stub: nothing is refused yet.
package guard

import "io"

// Check returns "" when command may run, else the refusal text, ending in a
// fix: line.
func Check(command string) string { return "" }

// PiG answers a PiG tool_call event: nil to let it run, {block, reason} to
// refuse it.
func PiG(data map[string]any) any { return nil }

// Hook answers a Claude Code or Codex PreToolUse payload on r: nil to let it
// run, else the JSON that denies it.
func Hook(r io.Reader) []byte { return nil }
