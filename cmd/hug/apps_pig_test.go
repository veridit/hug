package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// ajfy9q check 1: hug apps lists PiG and writes the hug MCP entry into
// PiG's mcp.json (~/.pig/agent/mcp.json, or where PIG_CODING_AGENT_DIR,
// PIG_HOME or XDG_CONFIG_HOME move it, as pig diagnose says), in the shape
// `pig mcp add hug -- hug mcp` writes, keeping every other server and key.

// pigHome is a temp HOME with no PiG variables set.
func pigHome(t *testing.T) (home, mcp string) {
	t.Helper()
	home = t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	for _, k := range []string{"PIG_HOME", "PIG_CODING_AGENT_DIR", "XDG_CONFIG_HOME"} {
		t.Setenv(k, "")
	}
	// No real pig: hug apps install would run it (6stht9).
	var keep []string
	for _, d := range filepath.SplitList(os.Getenv("PATH")) {
		if _, err := os.Stat(filepath.Join(d, "pig")); err != nil {
			keep = append(keep, d)
		}
	}
	t.Setenv("PATH", strings.Join(keep, string(os.PathListSeparator)))
	return home, filepath.Join(home, ".pig", "agent", "mcp.json")
}

// appsPiG runs hug apps ARGS --json and returns its PiG line.
func appsPiG(t *testing.T, args ...string) map[string]any {
	t.Helper()
	var code int
	out := capture(t, &os.Stdout, func() { code = runApps(append(args, "--json")) })
	if code != 0 {
		t.Fatalf("hug apps %v: exit %d\n%s", args, code, out)
	}
	var doc struct {
		Apps []map[string]any `json:"apps"`
	}
	if err := json.Unmarshal([]byte(out), &doc); err != nil {
		t.Fatalf("hug apps %v --json: %v\n%s", args, err, out)
	}
	for _, a := range doc.Apps {
		if a["name"] == "PiG" {
			return a
		}
	}
	t.Fatalf("hug apps %v does not list PiG:\n%s", args, out)
	return nil
}

func readJSON(t *testing.T, p string) map[string]any {
	t.Helper()
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	var doc map[string]any
	if err := json.Unmarshal(b, &doc); err != nil {
		t.Fatalf("%s: %v\n%s", p, err, b)
	}
	return doc
}

func TestAppsPiGWritesHugAndKeepsOthers(t *testing.T) {
	_, mcp := pigHome(t)
	os.MkdirAll(filepath.Dir(mcp), 0o755)
	other := map[string]any{"command": "other-server", "args": []any{"--x"}, "env": map[string]any{"K": "V"}}
	start, _ := json.Marshal(map[string]any{"top": 1.0, "mcpServers": map[string]any{"other": other}})
	os.WriteFile(mcp, start, 0o600)

	if got := appsPiG(t); got["status"] != "missing" || got["path"] != mcp {
		t.Fatalf("before install: %v, want missing at %s", got, mcp)
	}
	if got := appsPiG(t, "install", "--dry-run"); got["action"] != "would update" {
		t.Fatalf("dry run: %v", got)
	}
	if b, _ := os.ReadFile(mcp); string(b) != string(start) {
		t.Fatalf("--dry-run changed mcp.json:\n%s", b)
	}
	if got := appsPiG(t, "install"); !strings.HasPrefix(toString(got["action"]), "updated") {
		t.Fatalf("install: %v", got)
	}
	doc := readJSON(t, mcp)
	servers, _ := doc["mcpServers"].(map[string]any)
	// (a) another server is kept, byte for byte in meaning.
	if !reflect.DeepEqual(servers["other"], other) || doc["top"] != 1.0 {
		t.Fatalf("install lost or changed another server or key:\n%v", doc)
	}
	hug, _ := servers["hug"].(map[string]any)
	if hug == nil || !reflect.DeepEqual(hug["args"], []any{"mcp"}) || !strings.Contains(filepath.Base(toString(hug["command"])), "hug") || len(hug) != 2 {
		t.Fatalf("no hug entry {command: HUG, args: [mcp]}:\n%v", doc)
	}
	if len(servers) != 2 {
		t.Fatalf("servers after install: %v, want other and hug", servers)
	}
	if got := appsPiG(t); got["status"] != "ok" {
		t.Fatalf("after install: %v, want ok", got)
	}

	// (b) idempotent: a second install writes nothing, no second entry,
	// no second backup.
	first, _ := os.ReadFile(mcp)
	if got := appsPiG(t, "install"); got["status"] != "ok" || got["action"] != nil {
		t.Fatalf("second install: %v, want ok and no action", got)
	}
	again, _ := os.ReadFile(mcp)
	if string(first) != string(again) {
		t.Fatalf("second install changed mcp.json:\n%s\nthen\n%s", first, again)
	}
	if n := strings.Count(string(again), `"hug"`); n != 1 {
		t.Fatalf(`"hug" %d times in mcp.json, want once:\n%s`, n, again)
	}
	if backups, _ := filepath.Glob(mcp + ".bak-*"); len(backups) != 1 {
		t.Fatalf("backups %v, want the one from the first install", backups)
	}
}

// The stopgap `pig mcp add hug -- hug mcp` wrote is already right: ok, untouched.
func TestAppsPiGStopgapIsOK(t *testing.T) {
	_, mcp := pigHome(t)
	os.MkdirAll(filepath.Dir(mcp), 0o755)
	stopgap := "{\n  \"mcpServers\": {\n    \"hug\": {\n      \"command\": \"hug\",\n      \"args\": [\n        \"mcp\"\n      ]\n    }\n  }\n}\n"
	os.WriteFile(mcp, []byte(stopgap), 0o600)
	if got := appsPiG(t, "install"); got["status"] != "ok" || got["action"] != nil {
		t.Fatalf("stopgap entry: %v, want ok and no action", got)
	}
	if b, _ := os.ReadFile(mcp); string(b) != stopgap {
		t.Fatalf("install rewrote the stopgap:\n%s", b)
	}
}

// PiG installed (its agent folder exists) but no mcp.json yet: install
// creates it. No PiG at all: absent, and nothing is created.
func TestAppsPiGCreatesOrLeavesAlone(t *testing.T) {
	home, mcp := pigHome(t)
	if got := appsPiG(t, "install"); got["status"] != "absent" || got["action"] != nil {
		t.Fatalf("no PiG: %v, want absent", got)
	}
	if _, err := os.Stat(filepath.Join(home, ".pig")); err == nil {
		t.Fatal("hug apps install created ~/.pig on a machine without PiG")
	}
	os.MkdirAll(filepath.Dir(mcp), 0o755)
	if got := appsPiG(t); got["status"] != "missing" {
		t.Fatalf("PiG without mcp.json: %v, want missing", got)
	}
	appsPiG(t, "install")
	servers, _ := readJSON(t, mcp)["mcpServers"].(map[string]any)
	if len(servers) != 1 || servers["hug"] == nil {
		t.Fatalf("created mcp.json: %v, want only hug", servers)
	}
}

// PiG's own variables move the file, as pig diagnose reports.
func TestAppsPiGFollowsPiGVariables(t *testing.T) {
	home, _ := pigHome(t)
	xdg := filepath.Join(home, "xdg")
	t.Setenv("XDG_CONFIG_HOME", xdg)
	if got := appsPiG(t); got["path"] != filepath.Join(xdg, "pig", "agent", "mcp.json") {
		t.Fatalf("XDG_CONFIG_HOME: %v", got["path"])
	}
	ph := filepath.Join(home, "ph")
	t.Setenv("PIG_HOME", ph)
	if got := appsPiG(t); got["path"] != filepath.Join(ph, "agent", "mcp.json") {
		t.Fatalf("PIG_HOME: %v", got["path"])
	}
	ad := filepath.Join(home, "ad")
	t.Setenv("PIG_CODING_AGENT_DIR", ad)
	if got := appsPiG(t); got["path"] != filepath.Join(ad, "mcp.json") {
		t.Fatalf("PIG_CODING_AGENT_DIR: %v", got["path"])
	}
}

// A Windows path is escaped in JSON (C:\\bin\\hug.exe): the entry install
// wrote is still ok, not stale (CI 47719714214, windows-latest:
// "hug entry points elsewhere" right after install). Runs on every OS.
func TestAppsInstalledBackslashPathIsOK(t *testing.T) {
	_, mcp := pigHome(t)
	os.MkdirAll(filepath.Dir(mcp), 0o755)
	os.WriteFile(mcp, []byte(`{"mcpServers":{"other":{"command":"x"}}}`), 0o600)
	bin := `C:\Users\RUNNER~1\AppData\Local\Temp\hug.test.exe`
	tg := appTarget{Name: "PiG", Path: mcp, kind: "json"}
	if _, err := installApp(tg, bin, false); err != nil {
		t.Fatal(err)
	}
	if got := inspectApp(tg, bin); got.Status != "ok" {
		t.Fatalf("after install with %s: %s (%s), want ok", bin, got.Status, got.Detail)
	}
	if got := inspectApp(tg, `D:\elsewhere\tool.exe`); got.Status != "stale" {
		t.Fatalf("an entry for another binary: %s, want stale", got.Status)
	}
}

func toString(v any) string {
	s, _ := v.(string)
	return s
}
