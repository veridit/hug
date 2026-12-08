package harness

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/veridit/hug/internal/agyhooks"
	"github.com/veridit/hug/internal/hugconf"
)

// Antigravity (agy CLI, IDE and app, 1.5.25): hooks live in
// ~/.gemini/config/hooks.json, an object keyed by hook name. PreInvocation
// runs a flat list of {type, command, timeout} before every model call,
// with a camelCase payload on stdin, and reads {"injectSteps":[...]} back
// (agy's hooks.md). Failures fail open.

// AntigravityHookInput is the part of agy's PreInvocation payload hug reads.
type AntigravityHookInput struct {
	ConversationID string   `json:"conversationId"`
	LastUserInput  string   `json:"lastUserInput"`
	Cwd            string   `json:"cwd"`
	WorkspacePaths []string `json:"workspacePaths"`
	HookEventName  string   `json:"hookEventName"`
	InvocationNum  int      `json:"invocationNum"`
	// TranscriptPath is the conversation's transcript_full.jsonl: hug's
	// hook looks there for what it delivered (sqrsna).
	TranscriptPath string `json:"transcriptPath"`
	// ToolCall is PostToolUse's call: name, and args (call_mcp_tool:
	// ServerName, ToolName, Arguments).
	ToolCall *AntigravityToolCall `json:"toolCall,omitempty"`
}

// AntigravityToolCall is a PostToolUse payload's toolCall.
type AntigravityToolCall struct {
	Name string `json:"name"`
	Args struct {
		ServerName string         `json:"ServerName"`
		ToolName   string         `json:"ToolName"`
		Arguments  map[string]any `json:"Arguments"`
	} `json:"args"`
}

// ReadAntigravityHook parses agy's hook payload from r. Cwd falls back to
// the first workspace path.
func ReadAntigravityHook(r io.Reader) (AntigravityHookInput, error) {
	var in AntigravityHookInput
	b, err := io.ReadAll(io.LimitReader(r, 4<<20))
	if err != nil {
		return in, err
	}
	if err := json.Unmarshal(b, &in); err != nil {
		return in, err
	}
	if in.Cwd == "" && len(in.WorkspacePaths) > 0 {
		in.Cwd = in.WorkspacePaths[0]
	}
	return in, nil
}

// AntigravityHookOutput is what the hook prints: the block as one injected
// system message, or {} when there is none. agy reads a JSON object either
// way.
func AntigravityHookOutput(block string) []byte {
	return AntigravityHookSteps([]string{block})
}

// AntigravityHookSteps is the hook's output for several blocks: one
// injected system message each, in order, the empty ones left out; {}
// when none is left.
func AntigravityHookSteps(blocks []string) []byte {
	var steps []any
	for _, b := range blocks {
		if b != "" {
			steps = append(steps, map[string]any{"systemMessage": map[string]string{"systemMessage": b}})
		}
	}
	if len(steps) == 0 {
		return []byte("{}\n")
	}
	b, _ := json.Marshal(map[string]any{"injectSteps": steps})
	return append(b, '\n')
}

// ClaimAntigravityTurn reports whether this call is the first for user
// message input in conversation conv: PreInvocation runs before every
// model call of a turn, and only the first may recall. The message's hash
// is kept in dir/conv; a different message replaces it. A conversation id
// that is not a plain name is never claimed. Markers older than a week go.
func ClaimAntigravityTurn(dir, conv, input string) bool {
	if conv == "" || conv == "." || conv == ".." || strings.ContainsAny(conv, `/\`) {
		return false
	}
	h := sha256.Sum256([]byte(strings.TrimSpace(input)))
	want := hex.EncodeToString(h[:])
	p := filepath.Join(dir, conv)
	if b, err := os.ReadFile(p); err == nil && string(b) == want {
		return false
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return false
	}
	// Two calls racing on one message: the rename is atomic, and the one
	// whose bytes are there afterwards wins.
	tmp := fmt.Sprintf("%s.%d.tmp", p, os.Getpid())
	if err := os.WriteFile(tmp, []byte(want), 0o600); err != nil {
		return false
	}
	if err := os.Rename(tmp, p); err != nil {
		os.Remove(tmp)
		return false
	}
	if ents, err := os.ReadDir(dir); err == nil {
		for _, e := range ents {
			if info, err := e.Info(); err == nil && time.Since(info.ModTime()) > 7*24*time.Hour {
				os.Remove(filepath.Join(dir, e.Name()))
			}
		}
	}
	return true
}

// InstallAntigravity wires `hug mem hook antigravity` into the global
// ~/.gemini/config/hooks.json as the hook named "hug" (internal/agyhooks:
// SessionStart, PreInvocation, Stop and PostToolUse, sqrsna), or takes
// hug's handlers off it, keeping every other hook and handler.
func InstallAntigravity(bin string, install, dry bool) (InstallResult, error) {
	home, _ := os.UserHomeDir()
	path := agyhooks.Path(home)
	r := InstallResult{Harness: "antigravity", File: path}
	changed, backup, err := agyhooks.Edit(path, hugconf.HookCommand(bin, "antigravity"), install, dry)
	r.Changed, r.Backup = changed, backup
	if install && r.Changed && err == nil {
		r.Note = "agy reads hooks.json at a session's start: start a new one."
	}
	return r, err
}
