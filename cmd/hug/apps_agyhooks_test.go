package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// sqrsna check 1: hug apps lists Antigravity's hooks (~/.gemini/config/
// hooks.json) beside its MCP entry, ok/missing/stale/absent; hug apps
// install [--dry-run] writes hug's hook there with a timestamped backup,
// keeping every other hook, idempotent on a second run.
func TestAppsAntigravityHooks(t *testing.T) {
	noBrew(t)
	home, mcp := agyHome(t)
	hooks := filepath.Join(home, ".gemini", "config", "hooks.json")
	if got := appsLine(t, "Antigravity hooks", "install"); got["status"] != "absent" || got["action"] != nil {
		t.Fatalf("no Antigravity: %v, want absent and nothing done", got)
	}
	if _, err := os.Stat(filepath.Join(home, ".gemini")); err == nil {
		t.Fatal("hug apps install created ~/.gemini on a machine without Antigravity")
	}
	os.MkdirAll(filepath.Dir(mcp), 0o755)
	start := `{"lint-checker": {"PostToolUse": [{"matcher": "run_command", "hooks": [{"type": "command", "command": "./lint.sh", "timeout": 10}]}]}, "reminder": {"enabled": false, "PreInvocation": [{"type": "command", "command": "./r.sh"}]}}`
	os.WriteFile(hooks, []byte(start), 0o600)
	var before map[string]any
	json.Unmarshal([]byte(start), &before)
	got := appsLine(t, "Antigravity hooks")
	if got["status"] != "missing" || got["path"] != hooks {
		t.Fatalf("before install: %v, want missing at %s", got, hooks)
	}
	if got := appsLine(t, "Antigravity hooks", "install", "--dry-run"); !strings.HasPrefix(toString(got["action"]), "would") {
		t.Fatalf("dry run: %v", got)
	}
	if b, _ := os.ReadFile(hooks); string(b) != start {
		t.Fatalf("--dry-run wrote hooks.json:\n%s", b)
	}
	got = appsLine(t, "Antigravity hooks", "install")
	if a := toString(got["action"]); !strings.Contains(a, "backup hooks.json.") {
		t.Fatalf("install: %v, want an action naming the backup", got)
	}
	doc := readJSON(t, hooks)
	for k, v := range before {
		if !reflect.DeepEqual(doc[k], v) {
			t.Fatalf("install changed hook %q:\n%v", k, doc)
		}
	}
	hug, _ := doc["hug"].(map[string]any)
	for _, ev := range []string{"SessionStart", "PreInvocation", "Stop", "PostToolUse"} {
		if !strings.Contains(mustJSONApps(hug[ev]), "mem hook antigravity") {
			t.Fatalf("hug's hook has no %s handler: %v", ev, hug)
		}
	}
	baks, _ := filepath.Glob(hooks + ".bak-*")
	if len(baks) != 1 {
		t.Fatalf("backups: %v, want one", baks)
	}
	if b, _ := os.ReadFile(baks[0]); string(b) != start {
		t.Fatalf("backup is not the file before:\n%s", b)
	}
	if got := appsLine(t, "Antigravity hooks"); got["status"] != "ok" {
		t.Fatalf("after install: %v, want ok", got)
	}
	after, _ := os.ReadFile(hooks)
	if got := appsLine(t, "Antigravity hooks", "install"); got["status"] != "ok" || got["action"] != nil {
		t.Fatalf("second install: %v, want ok and nothing done", got)
	}
	if again, _ := os.ReadFile(hooks); string(again) != string(after) {
		t.Fatal("second install rewrote hooks.json")
	}
	if baks, _ := filepath.Glob(hooks + ".bak-*"); len(baks) != 1 {
		t.Fatalf("second install made another backup: %v", baks)
	}
}

// With only the hooks open, hug apps guides to the install (open 1), as
// for the PiG extension (6stht9).
func TestAppsAntigravityHooksOpenLeadsToInstall(t *testing.T) {
	noBrew(t)
	home, mcp := agyHome(t)
	os.MkdirAll(filepath.Dir(mcp), 0o755)
	entry, _ := json.Marshal(map[string]any{"mcpServers": map[string]any{"hug": map[string]any{"command": hugBin(), "args": []string{"mcp"}}}})
	os.WriteFile(mcp, entry, 0o600)
	_ = home
	var code int
	out := capture(t, &os.Stdout, func() { code = runApps([]string{"--json"}) })
	var doc struct {
		Open int    `json:"open"`
		Next string `json:"next"`
	}
	if err := json.Unmarshal([]byte(out), &doc); err != nil || code != 0 {
		t.Fatalf("hug apps --json: %v %d\n%s", err, code, out)
	}
	if doc.Open < 1 || doc.Next != "hug apps install" {
		t.Fatalf("open %d, next %q; want the missing hooks counted and next hug apps install\n%s", doc.Open, doc.Next, out)
	}
}

func mustJSONApps(x any) string { b, _ := json.Marshal(x); return string(b) }

// noBrew runs a test as a machine without Homebrew's hug (CI's): hugBin is
// then the test binary, which a hook must not name (agyHookBin).
func noBrew(t *testing.T) {
	t.Helper()
	prev := brewHugs
	brewHugs = nil
	t.Cleanup(func() { brewHugs = prev })
}
