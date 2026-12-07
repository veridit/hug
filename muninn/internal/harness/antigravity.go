package harness

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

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
	if block == "" {
		return []byte("{}\n")
	}
	b, _ := json.Marshal(map[string]any{
		"injectSteps": []any{map[string]any{"systemMessage": map[string]string{"systemMessage": block}}},
	})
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

// antigravityHookName is the named hook hug owns in hooks.json.
const antigravityHookName = "hug"

// isAntigravityHandler reports whether a PreInvocation handler is hug's
// recall hook.
func isAntigravityHandler(x any) bool {
	m, ok := x.(map[string]any)
	if !ok {
		return false
	}
	c, _ := m["command"].(string)
	return hugconf.IsRecallHook(c, "antigravity")
}

// InstallAntigravity wires `hug mem hook antigravity` into the global
// ~/.gemini/config/hooks.json as the hook named "hug", PreInvocation.
func InstallAntigravity(bin string, install, dry bool) (InstallResult, error) {
	home, _ := os.UserHomeDir()
	r, err := editAntigravityHook(filepath.Join(home, ".gemini", "config", "hooks.json"), hugconf.HookCommand(bin, "antigravity"), 15, install, dry)
	r.Harness = "antigravity"
	if install && r.Changed && err == nil {
		r.Note = "agy reads hooks.json at a session's start: start a new one."
	}
	return r, err
}

// editAntigravityHook adds (install) or removes (uninstall) hug's recall
// handler in the "hug" hook of an agy hooks.json, keeping every other hook
// and every other handler and key of "hug".
func editAntigravityHook(path, command string, timeout int, install, dry bool) (InstallResult, error) {
	res := InstallResult{File: path}
	root := map[string]any{}
	if b, err := os.ReadFile(path); err == nil && len(bytes.TrimSpace(b)) > 0 {
		if err := json.Unmarshal(b, &root); err != nil {
			return res, fmt.Errorf("%s is not valid JSON: %w", path, err)
		}
	} else if err != nil && !errors.Is(err, os.ErrNotExist) {
		return res, err
	}
	hook, _ := root[antigravityHookName].(map[string]any)
	if hook == nil {
		if _, taken := root[antigravityHookName]; taken {
			return res, fmt.Errorf("%s: %q is not a hook object; rename it", path, antigravityHookName)
		}
		hook = map[string]any{}
	}
	handlers, _ := hook["PreInvocation"].([]any)
	want := map[string]any{"type": "command", "command": command, "timeout": timeout}
	var kept []any
	found, same := false, false
	for _, h := range handlers {
		if isAntigravityHandler(h) {
			if !found {
				old, _ := json.Marshal(h)
				nw, _ := json.Marshal(want)
				same = bytes.Equal(old, nw)
			} else {
				same = false // a second copy goes
			}
			found = true
			continue
		}
		kept = append(kept, h)
	}
	switch {
	case install && found && same:
		return res, nil
	case !install && !found:
		return res, nil
	}
	if install {
		kept = append(kept, want)
	}
	if len(kept) == 0 {
		delete(hook, "PreInvocation")
	} else {
		hook["PreInvocation"] = kept
	}
	if len(hook) == 0 {
		delete(root, antigravityHookName)
	} else {
		root[antigravityHookName] = hook
	}
	out, _ := json.MarshalIndent(root, "", "  ")
	out = append(out, '\n')
	res.Changed = true
	var err error
	if res.Backup, err = backup(path, dry); err != nil {
		return res, err
	}
	if dry {
		return res, nil
	}
	return res, writeAtomic(path, out)
}
