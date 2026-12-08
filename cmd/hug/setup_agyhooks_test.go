package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

// sqrsna check 1: hug setup has an "Antigravity hooks" row where
// ~/.gemini/config exists, done when hug apps says ok, with the install
// as its fix; without Antigravity there is no row.

const setupAgyHooksFix = "hug apps install --dry-run && hug apps install, then start a new agy session"

func setupRowNamed(t *testing.T, name string) *setupRow {
	t.Helper()
	out := setupIn(t, "--json")
	var doc struct {
		Setup []setupRow `json:"setup"`
	}
	if err := json.Unmarshal([]byte(out), &doc); err != nil || len(doc.Setup) == 0 {
		t.Fatalf("hug setup --json: %v\n%s", err, out)
	}
	var found *setupRow
	for i, s := range doc.Setup {
		if s.Step == name {
			if found != nil {
				t.Fatalf("two %s rows:\n%s", name, out)
			}
			found = &doc.Setup[i]
		}
	}
	return found
}

func TestSetupAntigravityHooksRow(t *testing.T) {
	noBrew(t)
	home, mcp := agyHome(t)
	if s := setupRowNamed(t, "Antigravity hooks"); s != nil {
		t.Fatalf("hug setup without Antigravity: %+v, want no row", s)
	}
	os.MkdirAll(filepath.Dir(mcp), 0o755)
	s := setupRowNamed(t, "Antigravity hooks")
	if s == nil || s.Done || s.Do != setupAgyHooksFix {
		t.Fatalf("hug setup, Antigravity without hug's hooks: %+v, want an open row with do %q", s, setupAgyHooksFix)
	}
	appsLine(t, "Antigravity hooks", "install")
	if s := setupRowNamed(t, "Antigravity hooks"); s == nil || !s.Done {
		t.Fatalf("hug setup after hug apps install: %+v, want done", s)
	}
	_ = home
}
