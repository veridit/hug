package run

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/veridit/hug/internal/hugconf"
)

// 6g9cec check 4: hug mem install antigravity adds a "hug" hook to agy's
// global ~/.gemini/config/hooks.json under PreInvocation (a flat list of
// {type, command, timeout}), with a backup, idempotent, keeping every other
// hook; hug mem uninstall antigravity takes off hug's hook only.
func TestAntigravityInstallHook(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	inst := installers["antigravity"]
	if inst == nil {
		t.Fatal("hug mem install has no antigravity harness")
	}
	hooks := filepath.Join(home, ".gemini", "config", "hooks.json")
	os.MkdirAll(filepath.Dir(hooks), 0o755)
	// Other named hooks: a grouped event, and a disabled PreInvocation.
	start := `{
  "lint-checker": {"PostToolUse": [{"matcher": "run_command", "hooks": [{"type": "command", "command": "./lint.sh", "timeout": 10}]}]},
  "reminder": {"enabled": false, "PreInvocation": [{"type": "command", "command": "./reminder.sh"}]}
}`
	os.WriteFile(hooks, []byte(start), 0o600)
	var before map[string]any
	json.Unmarshal([]byte(start), &before)

	bin := "/opt/homebrew/bin/hug"
	r, err := inst(bin, true, false)
	if err != nil || !r.Changed {
		t.Fatalf("install: %v %v", r, err)
	}
	if r.Backup == "" {
		t.Fatalf("install made no backup: %v", r)
	}
	if b, _ := os.ReadFile(r.Backup); string(b) != start {
		t.Fatalf("backup %s is not the file before install:\n%s", r.Backup, b)
	}
	var doc map[string]any
	b, _ := os.ReadFile(hooks)
	if err := json.Unmarshal(b, &doc); err != nil {
		t.Fatalf("hooks.json after install: %v\n%s", err, b)
	}
	for k, v := range before {
		if !reflect.DeepEqual(doc[k], v) {
			t.Fatalf("install changed hook %q:\n%s", k, b)
		}
	}
	hug, _ := doc["hug"].(map[string]any)
	pre, _ := hug["PreInvocation"].([]any)
	if len(doc) != 3 || len(pre) != 1 {
		t.Fatalf("want lint-checker, reminder and hug with one PreInvocation handler:\n%s", b)
	}
	h, _ := pre[0].(map[string]any)
	if cmd, _ := h["command"].(string); !hugconf.IsRecallHook(cmd, "antigravity") || h["type"] != "command" || h["timeout"] == nil {
		t.Fatalf("hug's handler is %v, want {type: command, command: HUG mem hook antigravity, timeout}", h)
	}
	if hugconf.Program(hugconf.HookPrefix(h["command"].(string), "antigravity")) != bin {
		t.Fatalf("hug's handler runs %v, want %s", h["command"], bin)
	}

	// Idempotent: nothing changes, no second backup.
	if r, err := inst(bin, true, false); err != nil || r.Changed {
		t.Fatalf("second install: %v %v", r, err)
	}
	if again, _ := os.ReadFile(hooks); string(again) != string(b) {
		t.Fatalf("second install rewrote hooks.json:\n%s", again)
	}
	// One handler per event hug hooks (sqrsna): SessionStart,
	// PreInvocation, Stop and PostToolUse.
	if strings.Count(string(b), "hook antigravity") != 4 {
		t.Fatalf("want hug's hook once on each of 4 events:\n%s", b)
	}

	// A hand handler added to hug's own hook stays through uninstall.
	doc["hug"].(map[string]any)["Stop"] = []any{map[string]any{"type": "command", "command": "./mine.sh"}}
	mine, _ := json.MarshalIndent(doc, "", "  ")
	os.WriteFile(hooks, mine, 0o600)

	if r, err := inst(bin, false, false); err != nil || !r.Changed {
		t.Fatalf("uninstall: %v %v", r, err)
	}
	b, _ = os.ReadFile(hooks)
	var after map[string]any
	if err := json.Unmarshal(b, &after); err != nil {
		t.Fatalf("hooks.json after uninstall: %v\n%s", err, b)
	}
	for k, v := range before {
		if !reflect.DeepEqual(after[k], v) {
			t.Fatalf("uninstall changed hook %q:\n%s", k, b)
		}
	}
	if strings.Contains(string(b), "hook antigravity") {
		t.Fatalf("uninstall left hug's handler:\n%s", b)
	}
	if hugLeft, _ := after["hug"].(map[string]any); hugLeft == nil || hugLeft["Stop"] == nil || hugLeft["PreInvocation"] != nil {
		t.Fatalf("uninstall should leave the hand Stop handler and drop PreInvocation:\n%s", b)
	}
	if r, err := inst(bin, false, false); err != nil || r.Changed {
		t.Fatalf("second uninstall: %v %v", r, err)
	}
}

// With nothing else in it, uninstall removes hug's named hook entirely, and
// install on a machine with ~/.gemini/config but no hooks.json creates it.
func TestAntigravityInstallFreshAndClean(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	inst := installers["antigravity"]
	if inst == nil {
		t.Fatal("hug mem install has no antigravity harness")
	}
	hooks := filepath.Join(home, ".gemini", "config", "hooks.json")
	if _, err := inst("/x/hug", true, true); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(hooks); err == nil {
		t.Fatal("--dry-run wrote hooks.json")
	}
	if r, err := inst("/x/hug", true, false); err != nil || !r.Changed || r.Backup != "" {
		t.Fatalf("fresh install: %v %v", r, err)
	}
	if _, err := inst("/x/hug", false, false); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(hooks)
	var doc map[string]any
	json.Unmarshal(b, &doc)
	if len(doc) != 0 {
		t.Fatalf("after uninstall of the only hook: %s, want {}", b)
	}
}
