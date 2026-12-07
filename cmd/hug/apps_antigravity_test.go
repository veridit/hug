package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// 6g9cec check 1: hug apps lists Antigravity with its global MCP config
// (~/.gemini/config/mcp_config.json, one file for agy, the IDE and the
// app) and hug apps install adds or fixes the hug entry there, with a
// timestamped backup, keeping every other server and key.

// agyHome is a temp HOME; mcp is where Antigravity reads its MCP servers.
func agyHome(t *testing.T) (home, mcp string) {
	t.Helper()
	home, _ = pigHome(t)
	return home, filepath.Join(home, ".gemini", "config", "mcp_config.json")
}

// appsLine runs hug apps ARGS --json and returns the line for app name.
func appsLine(t *testing.T, name string, args ...string) map[string]any {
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
		if a["name"] == name {
			return a
		}
	}
	t.Fatalf("hug apps %v does not list %s:\n%s", args, name, out)
	return nil
}

func TestAppsAntigravityWritesHugAndKeepsOthers(t *testing.T) {
	_, mcp := agyHome(t)
	os.MkdirAll(filepath.Dir(mcp), 0o755)
	other := map[string]any{"command": "sqlite-mcp-server", "args": []any{"/db"}, "env": map[string]any{"K": "V"}}
	remote := map[string]any{"url": "https://mcp.example.com/mcp"}
	start, _ := json.Marshal(map[string]any{"top": 1.0, "mcpServers": map[string]any{"other": other, "remote": remote}})
	os.WriteFile(mcp, start, 0o600)

	if got := appsLine(t, "Antigravity"); got["status"] != "missing" || got["path"] != mcp {
		t.Fatalf("before install: %v, want missing at %s", got, mcp)
	}
	if got := appsLine(t, "Antigravity", "install", "--dry-run"); got["action"] != "would update" {
		t.Fatalf("dry run: %v", got)
	}
	if b, _ := os.ReadFile(mcp); string(b) != string(start) {
		t.Fatalf("--dry-run changed mcp_config.json:\n%s", b)
	}
	if got := appsLine(t, "Antigravity", "install"); !strings.HasPrefix(toString(got["action"]), "updated") {
		t.Fatalf("install: %v", got)
	}
	doc := readJSON(t, mcp)
	servers, _ := doc["mcpServers"].(map[string]any)
	if !reflect.DeepEqual(servers["other"], other) || !reflect.DeepEqual(servers["remote"], remote) || doc["top"] != 1.0 {
		t.Fatalf("install lost or changed another server or key:\n%v", doc)
	}
	hug, _ := servers["hug"].(map[string]any)
	if hug == nil || !reflect.DeepEqual(hug["args"], []any{"mcp"}) || !strings.Contains(filepath.Base(toString(hug["command"])), "hug") {
		t.Fatalf("no hug entry {command: HUG, args: [mcp]}:\n%v", doc)
	}
	if len(servers) != 3 {
		t.Fatalf("servers after install: %v, want other, remote and hug", servers)
	}
	if got := appsLine(t, "Antigravity"); got["status"] != "ok" {
		t.Fatalf("after install: %v, want ok", got)
	}
	backups, _ := filepath.Glob(mcp + ".bak-*")
	if len(backups) != 1 {
		t.Fatalf("backups %v, want one", backups)
	}
	if b, _ := os.ReadFile(backups[0]); string(b) != string(start) {
		t.Fatalf("backup is not the file before install:\n%s", b)
	}

	// Idempotent: a second install writes nothing and makes no backup.
	first, _ := os.ReadFile(mcp)
	if got := appsLine(t, "Antigravity", "install"); got["status"] != "ok" || got["action"] != nil {
		t.Fatalf("second install: %v, want ok and no action", got)
	}
	if again, _ := os.ReadFile(mcp); string(first) != string(again) {
		t.Fatalf("second install changed mcp_config.json:\n%s\nthen\n%s", first, again)
	}
	if b, _ := filepath.Glob(mcp + ".bak-*"); len(b) != 1 {
		t.Fatalf("backups %v, want still one", b)
	}
}

// The entry agy mcp add (or a hand edit, as on Jørgen's machine
// 2026-12-06) writes, with "disabled": false, is ok and left alone.
func TestAppsAntigravityHandEntryIsOK(t *testing.T) {
	_, mcp := agyHome(t)
	os.MkdirAll(filepath.Dir(mcp), 0o755)
	hand := "{\n  \"mcpServers\": {\n    \"hug\": {\n      \"args\": [\n        \"mcp\"\n      ],\n      \"command\": \"hug\",\n      \"disabled\": false\n    }\n  }\n}\n"
	os.WriteFile(mcp, []byte(hand), 0o600)
	if got := appsLine(t, "Antigravity", "install"); got["status"] != "ok" || got["action"] != nil {
		t.Fatalf("hand entry: %v, want ok and no action", got)
	}
	if b, _ := os.ReadFile(mcp); string(b) != hand {
		t.Fatalf("install rewrote the hand entry:\n%s", b)
	}
}

// A hug entry that points elsewhere, or is switched off, is stale; install
// fixes it and keeps the rest.
func TestAppsAntigravityFixesStaleEntry(t *testing.T) {
	for name, entry := range map[string]map[string]any{
		"elsewhere": {"command": "/old/place/hug", "args": []any{"mcp"}},
		"disabled":  {"command": "hug", "args": []any{"mcp"}, "disabled": true},
	} {
		t.Run(name, func(t *testing.T) {
			_, mcp := agyHome(t)
			os.MkdirAll(filepath.Dir(mcp), 0o755)
			start, _ := json.Marshal(map[string]any{"mcpServers": map[string]any{"hug": entry, "other": map[string]any{"command": "x"}}})
			os.WriteFile(mcp, start, 0o600)
			if got := appsLine(t, "Antigravity"); got["status"] != "stale" {
				t.Fatalf("before: %v, want stale", got)
			}
			appsLine(t, "Antigravity", "install")
			servers, _ := readJSON(t, mcp)["mcpServers"].(map[string]any)
			hug, _ := servers["hug"].(map[string]any)
			if hug == nil || hug["disabled"] == true || toString(hug["command"]) == "/old/place/hug" || servers["other"] == nil {
				t.Fatalf("after install: %v", servers)
			}
			if got := appsLine(t, "Antigravity"); got["status"] != "ok" {
				t.Fatalf("after install: %v, want ok", got)
			}
		})
	}
}

// Antigravity set up (~/.gemini/config exists) without an MCP file yet:
// install creates it. No Antigravity at all: absent, nothing created.
func TestAppsAntigravityCreatesOrLeavesAlone(t *testing.T) {
	home, mcp := agyHome(t)
	if got := appsLine(t, "Antigravity", "install"); got["status"] != "absent" || got["action"] != nil {
		t.Fatalf("no Antigravity: %v, want absent", got)
	}
	if _, err := os.Stat(filepath.Join(home, ".gemini")); err == nil {
		t.Fatal("hug apps install created ~/.gemini on a machine without Antigravity")
	}
	os.MkdirAll(filepath.Dir(mcp), 0o755)
	if got := appsLine(t, "Antigravity"); got["status"] != "missing" {
		t.Fatalf("Antigravity without mcp_config.json: %v, want missing", got)
	}
	appsLine(t, "Antigravity", "install")
	servers, _ := readJSON(t, mcp)["mcpServers"].(map[string]any)
	if len(servers) != 1 || servers["hug"] == nil {
		t.Fatalf("created mcp_config.json: %v, want only hug", servers)
	}
}
