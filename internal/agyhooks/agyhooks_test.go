package agyhooks

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

const bin = "/opt/homebrew/bin/hug"

func cmd(b string) string { return b + " mem hook antigravity" }

// hugEvents is hug's "hug" hook as sqrsna installs it.
func hugEvents(t *testing.T, doc map[string]any) map[string]any {
	t.Helper()
	h, _ := doc["hug"].(map[string]any)
	if h == nil {
		t.Fatalf("no hug hook: %v", doc)
	}
	return h
}

func read(t *testing.T, path string) map[string]any {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var doc map[string]any
	if err := json.Unmarshal(b, &doc); err != nil {
		t.Fatalf("%s: %v\n%s", path, err, b)
	}
	return doc
}

// flatHas reports whether a flat event list holds command.
func flatHas(list any, command string) int {
	n := 0
	for _, h := range asList(list) {
		if m, _ := h.(map[string]any); m != nil && m["command"] == command && m["type"] == "command" && m["timeout"] != nil {
			n++
		}
	}
	return n
}

func asList(x any) []any { l, _ := x.([]any); return l }

// sqrsna check 1 / mutant (e): hug apps install writes hug's hook on
// SessionStart, PreInvocation, Stop and PostToolUse (matcher
// run_command|call_mcp_tool), with a backup of the file before, keeping
// every other top-level key, every other hook, and every other handler in
// "hug" (a hand handler, and another group on PostToolUse); a second
// install changes nothing; uninstall takes off only hug's handlers.
func TestEditKeepsEveryOtherHookAndKey(t *testing.T) {
	dir := filepath.Join(t.TempDir(), ".gemini", "config")
	os.MkdirAll(dir, 0o755)
	path := filepath.Join(dir, "hooks.json")
	start := `{
  "lint-checker": {"PostToolUse": [{"matcher": "run_command", "hooks": [{"type": "command", "command": "./lint.sh", "timeout": 10}]}]},
  "reminder": {"enabled": false, "PreInvocation": [{"type": "command", "command": "./reminder.sh"}]},
  "hug": {
    "PreInvocation": [{"type": "command", "command": "./mine-pre.sh"}, {"type": "command", "command": "/old/hug mem hook antigravity", "timeout": 15}],
    "PostToolUse": [{"matcher": "view_file", "hooks": [{"type": "command", "command": "./mine-view.sh"}]}],
    "note": "kept"
  }
}`
	os.WriteFile(path, []byte(start), 0o600)
	var before map[string]any
	json.Unmarshal([]byte(start), &before)

	if st, d := Inspect(path, bin); st != "stale" {
		t.Fatalf("before: %s (%s), want stale (an older hug, PreInvocation only)", st, d)
	}
	changed, backup, err := Edit(path, cmd(bin), true, true)
	if err != nil || !changed {
		t.Fatalf("dry run: %v %v", changed, err)
	}
	if b, _ := os.ReadFile(path); string(b) != start {
		t.Fatalf("--dry-run wrote hooks.json:\n%s", b)
	}
	changed, backup, err = Edit(path, cmd(bin), true, false)
	if err != nil || !changed || backup == "" {
		t.Fatalf("install: changed=%v backup=%q err=%v", changed, backup, err)
	}
	if b, _ := os.ReadFile(backup); string(b) != start {
		t.Fatalf("backup %s is not the file before:\n%s", backup, b)
	}
	doc := read(t, path)
	for _, k := range []string{"lint-checker", "reminder"} {
		if !reflect.DeepEqual(doc[k], before[k]) {
			t.Fatalf("install changed hook %q:\n%v", k, doc[k])
		}
	}
	if len(doc) != 3 {
		t.Fatalf("top-level keys after install: %v, want lint-checker, reminder, hug", doc)
	}
	h := hugEvents(t, doc)
	if h["note"] != "kept" {
		t.Fatalf("install dropped a key of hug's hook: %v", h)
	}
	for _, ev := range []string{"SessionStart", "PreInvocation", "Stop"} {
		if flatHas(h[ev], cmd(bin)) != 1 {
			t.Fatalf("%s: %v, want one {type: command, command: %q, timeout}", ev, h[ev], cmd(bin))
		}
		if strings.Contains(mustJSON(h[ev]), "/old/hug") {
			t.Fatalf("%s kept the older hug's handler: %v", ev, h[ev])
		}
	}
	if pre := asList(h["PreInvocation"]); len(pre) != 2 || pre[0].(map[string]any)["command"] != "./mine-pre.sh" {
		t.Fatalf("PreInvocation: %v, want the hand handler first, then hug's", pre)
	}
	post := asList(h["PostToolUse"])
	var ours, view int
	for _, g := range post {
		m := g.(map[string]any)
		switch m["matcher"] {
		case "run_command|call_mcp_tool":
			if flatHas(m["hooks"], cmd(bin)) == 1 {
				ours++
			}
		case "view_file":
			if reflect.DeepEqual(g, asList(before["hug"].(map[string]any)["PostToolUse"])[0]) {
				view++
			}
		}
	}
	if ours != 1 || view != 1 || len(post) != 2 {
		t.Fatalf("PostToolUse: %v, want the hand view_file group and one run_command|call_mcp_tool group with hug's handler", post)
	}
	if st, d := Inspect(path, bin); st != "ok" {
		t.Fatalf("after install: %s (%s), want ok", st, d)
	}
	after, _ := os.ReadFile(path)
	if changed, b2, err := Edit(path, cmd(bin), true, false); err != nil || changed || b2 != "" {
		t.Fatalf("second install: changed=%v backup=%q err=%v", changed, b2, err)
	}
	if again, _ := os.ReadFile(path); string(again) != string(after) {
		t.Fatalf("second install rewrote hooks.json")
	}

	// Uninstall: hug's handlers go; everything else stays.
	if changed, _, err := Edit(path, cmd(bin), false, false); err != nil || !changed {
		t.Fatalf("uninstall: %v %v", changed, err)
	}
	doc = read(t, path)
	for _, k := range []string{"lint-checker", "reminder"} {
		if !reflect.DeepEqual(doc[k], before[k]) {
			t.Fatalf("uninstall changed hook %q", k)
		}
	}
	h = hugEvents(t, doc)
	if s := mustJSON(h); strings.Contains(s, "hook antigravity") || !strings.Contains(s, "mine-pre.sh") || !strings.Contains(s, "mine-view.sh") || h["note"] != "kept" {
		t.Fatalf("after uninstall hug's hook is %s, want only the hand handlers and note", s)
	}
	if st, _ := Inspect(path, bin); st != "missing" {
		t.Fatalf("after uninstall: %s, want missing", st)
	}
}

// A fresh machine: ~/.gemini/config without hooks.json is missing and
// install creates it; without ~/.gemini/config it is absent and install
// writes nothing.
func TestEditFreshAndAbsent(t *testing.T) {
	home := t.TempDir()
	path := Path(home)
	if path != filepath.Join(home, ".gemini", "config", "hooks.json") {
		t.Fatalf("Path = %s", path)
	}
	if st, _ := Inspect(path, bin); st != "absent" {
		t.Fatalf("no ~/.gemini/config: %s, want absent", st)
	}
	os.MkdirAll(filepath.Dir(path), 0o755)
	if st, _ := Inspect(path, bin); st != "missing" {
		t.Fatalf("no hooks.json: %s, want missing", st)
	}
	changed, backup, err := Edit(path, cmd(bin), true, false)
	if err != nil || !changed || backup != "" {
		t.Fatalf("fresh install: %v %q %v", changed, backup, err)
	}
	if st, _ := Inspect(path, bin); st != "ok" {
		t.Fatalf("after fresh install: %s", st)
	}
	if st, d := Inspect(path, "/other/hug"); st != "stale" || !strings.Contains(d, bin) {
		t.Fatalf("another hug's hook: %s (%s), want stale naming %s", st, d, bin)
	}
	os.WriteFile(path, []byte("{not json"), 0o600)
	if st, _ := Inspect(path, bin); st != "error" {
		t.Fatalf("broken hooks.json: %s, want error", st)
	}
	if _, _, err := Edit(path, cmd(bin), true, false); err == nil || !strings.Contains(err.Error(), "fix:") {
		t.Fatalf("install over broken JSON: %v, want an error with a fix: line", err)
	}
	if b, _ := os.ReadFile(path); string(b) != "{not json" {
		t.Fatal("install over broken JSON wrote it")
	}
}

func mustJSON(x any) string { b, _ := json.Marshal(x); return string(b) }
