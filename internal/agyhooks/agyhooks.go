// Package agyhooks is hug's entry in Antigravity's hooks.json (sqrsna):
// the named hook "hug", one handler `<hug> mem hook antigravity` on
// SessionStart, PreInvocation and Stop (flat lists) and PostToolUse
// (grouped, matcher run_command|call_mcp_tool). hug apps, hug setup, hug
// upgrade --machine and hug mem install antigravity all use it. Every other
// hook, and every other handler in "hug", stays.
package agyhooks

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/veridit/hug/internal/hugconf"
)

// Name is the named hook hug owns in hooks.json.
const Name = "hug"

// Matcher is the PostToolUse group hug's handler runs in: a shell command
// (hug task take in the agent's shell) and an MCP call (task_take).
const Matcher = "run_command|call_mcp_tool"

// Timeout is the handler's timeout in seconds.
const Timeout = 15

// flatEvents take a flat list of handlers; PostToolUse a grouped one.
var flatEvents = []string{"SessionStart", "PreInvocation", "Stop"}

// Path is the global hooks.json for the agy CLI, the IDE and the app.
func Path(home string) string { return filepath.Join(home, ".gemini", "config", "hooks.json") }

func isHug(x any) bool {
	m, ok := x.(map[string]any)
	if !ok {
		return false
	}
	c, _ := m["command"].(string)
	return hugconf.IsRecallHook(c, "antigravity")
}

func handler(command string) map[string]any {
	return map[string]any{"type": "command", "command": command, "timeout": Timeout}
}

func read(path string) (root map[string]any, exists bool, err error) {
	root = map[string]any{}
	b, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return root, false, nil
	}
	if err != nil {
		return nil, true, err
	}
	if len(bytes.TrimSpace(b)) == 0 {
		return root, true, nil
	}
	if err := json.Unmarshal(b, &root); err != nil {
		return nil, true, fmt.Errorf("%s is not valid JSON (%v)\nfix: repair or move %s, then hug apps install", path, err, path)
	}
	return root, true, nil
}

// hugCommands are the commands of hug's handlers per event in root's
// "hug" hook ("PostToolUse" only in the Matcher group).
func hugCommands(root map[string]any) map[string][]string {
	out := map[string][]string{}
	h, _ := root[Name].(map[string]any)
	for _, ev := range flatEvents {
		for _, x := range asList(h[ev]) {
			if isHug(x) {
				out[ev] = append(out[ev], x.(map[string]any)["command"].(string))
			}
		}
	}
	for _, g := range asList(h["PostToolUse"]) {
		m, _ := g.(map[string]any)
		if m == nil || m["matcher"] != Matcher {
			continue
		}
		for _, x := range asList(m["hooks"]) {
			if isHug(x) {
				out["PostToolUse"] = append(out["PostToolUse"], x.(map[string]any)["command"].(string))
			}
		}
	}
	return out
}

func asList(x any) []any { l, _ := x.([]any); return l }

// Inspect says whether hooks.json at path runs bin's hook on every event
// hug needs: ok, missing (no hug handler, or no file in an existing
// ~/.gemini/config), stale (some events, or another hug), absent (no
// ~/.gemini/config: Antigravity is not set up), error (not valid JSON).
func Inspect(path, bin string) (status, detail string) {
	if fi, err := os.Stat(filepath.Dir(path)); err != nil || !fi.IsDir() {
		return "absent", "Antigravity is not set up here (no " + filepath.Dir(path) + ")"
	}
	root, exists, err := read(path)
	if err != nil {
		return "error", strings.SplitN(err.Error(), "\n", 2)[0] + "; not touched"
	}
	if !exists {
		return "missing", "no hooks.json yet"
	}
	if h, ok := root[Name]; ok {
		if _, obj := h.(map[string]any); !obj {
			return "error", `its "hug" key is not a hook object; not touched`
		}
	}
	got := hugCommands(root)
	if len(got) == 0 {
		return "missing", "no hug hook"
	}
	var lacking, other []string
	runs := ""
	for _, ev := range append(append([]string{}, flatEvents...), "PostToolUse") {
		cs := got[ev]
		if len(cs) == 0 {
			lacking = append(lacking, ev)
			continue
		}
		if p := hugconf.Program(hugconf.HookPrefix(cs[0], "antigravity")); len(cs) > 1 || p != bin {
			other = append(other, ev)
			if runs == "" {
				runs = p
			}
		}
	}
	switch {
	case len(lacking) > 0:
		return "stale", "hug's hook lacks " + strings.Join(lacking, ", ") + " (delivery needs SessionStart, PreInvocation, PostToolUse and Stop)"
	case len(other) > 0:
		return "stale", "hug's hook runs " + runs + ", not " + bin + ", on " + strings.Join(other, ", ")
	}
	return "ok", ""
}

// Edit installs (or, with install false, removes) hug's handlers in
// hooks.json at path, running command. It writes nothing when nothing
// changes; otherwise it keeps a backup of the file before (backup, "" for
// a new file). dry: say, do not write.
func Edit(path, command string, install, dry bool) (changed bool, backup string, err error) {
	root, exists, err := read(path)
	if err != nil {
		return false, "", err
	}
	h, _ := root[Name].(map[string]any)
	if h == nil {
		if _, taken := root[Name]; taken {
			return false, "", fmt.Errorf("%s: %q is not a hook object\nfix: rename that key in %s, then hug apps install", path, Name, path)
		}
		h = map[string]any{}
	}
	before, _ := json.Marshal(root)
	want := handler(command)
	for _, ev := range flatEvents {
		var kept []any
		for _, x := range asList(h[ev]) {
			if !isHug(x) {
				kept = append(kept, x)
			}
		}
		if install {
			kept = append(kept, want)
		}
		if len(kept) == 0 {
			delete(h, ev)
		} else {
			h[ev] = kept
		}
	}
	var groups []any
	placed := false
	for _, g := range asList(h["PostToolUse"]) {
		m, _ := g.(map[string]any)
		if m == nil {
			groups = append(groups, g)
			continue
		}
		var kept []any
		hadHug := false
		for _, x := range asList(m["hooks"]) {
			if isHug(x) {
				hadHug = true
				continue
			}
			kept = append(kept, x)
		}
		if install && m["matcher"] == Matcher && !placed {
			kept = append(kept, want)
			placed = true
		}
		if len(kept) == 0 && hadHug {
			continue // only hug's handler was in it
		}
		if hadHug || (install && m["matcher"] == Matcher) {
			m["hooks"] = kept
		}
		groups = append(groups, m)
	}
	if install && !placed {
		groups = append(groups, map[string]any{"matcher": Matcher, "hooks": []any{want}})
	}
	if len(groups) == 0 {
		delete(h, "PostToolUse")
	} else {
		h["PostToolUse"] = groups
	}
	if len(h) == 0 {
		delete(root, Name)
	} else {
		root[Name] = h
	}
	after, _ := json.Marshal(root)
	if bytes.Equal(before, after) && (exists || !install) {
		return false, "", nil
	}
	if !exists && !install {
		return false, "", nil
	}
	out, _ := json.MarshalIndent(root, "", "  ")
	out = append(out, '\n')
	if exists {
		backup = path + ".bak-" + time.Now().Format("20060102T150405")
	}
	if dry {
		return true, backup, nil
	}
	mode := os.FileMode(0o600)
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return false, "", err
	}
	if exists {
		old, err := os.ReadFile(path)
		if err != nil {
			return false, "", err
		}
		if fi, err := os.Stat(path); err == nil {
			mode = fi.Mode().Perm()
		}
		if err := os.WriteFile(backup, old, 0o600); err != nil {
			return false, "", err
		}
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, out, mode); err != nil {
		return false, "", err
	}
	return true, backup, os.Rename(tmp, path)
}
