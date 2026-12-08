package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// 6stht9 review round 1, change 3: hug setup has a "PiG extension" row
// where pig is on PATH, done when hug apps says ok, with the install as
// its fix; without pig there is no row.

const setupPigExtFix = "hug apps install --dry-run && hug apps install, then restart pig"

// setupIn runs hug setup ARGS in a fresh git repository and returns stdout.
func setupIn(t *testing.T, args ...string) string {
	t.Helper()
	repo := t.TempDir()
	for _, a := range [][]string{{"init", "-q", "-b", "main"}, {"-c", "user.email=t@t", "-c", "user.name=t", "commit", "-q", "--allow-empty", "-m", "root"}} {
		if out, err := exec.Command("git", append([]string{"-C", repo}, a...)...).CombinedOutput(); err != nil {
			t.Skipf("git unavailable: %v %s", err, out)
		}
	}
	old, _ := os.Getwd()
	if err := os.Chdir(repo); err != nil {
		t.Fatal(err)
	}
	defer os.Chdir(old)
	return capture(t, &os.Stdout, func() { run("hug", append([]string{"setup"}, args...)) })
}

type setupRow struct {
	Step, Detail, Do string
	Done             bool
}

// setupPigExt is hug setup --json's PiG extension row, or nil.
func setupPigExt(t *testing.T) *setupRow {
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
		if s.Step == pigExtRow {
			if found != nil {
				t.Fatalf("hug setup --json has two %s rows:\n%s", pigExtRow, out)
			}
			found = &doc.Setup[i]
		}
	}
	return found
}

func TestSetupPigExtensionRow(t *testing.T) {
	r := withFakePig(t, "npm:pi-web-access")
	// pig present, the extension missing: an open row with the install.
	s := setupPigExt(t)
	if s == nil || s.Done || s.Do != setupPigExtFix || !strings.Contains(s.Detail, "missing") {
		t.Fatalf("hug setup, pig present, extension missing: %+v, want an open %s row (missing) with do %q", s, pigExtRow, setupPigExtFix)
	}
	text := setupIn(t)
	if !strings.Contains(text, "\n[ ] "+pigExtRow+": ") || !strings.Contains(text, "\n    do: "+setupPigExtFix+"\n") {
		t.Fatalf("hug setup, pig present, extension missing:\n%s\nwant [ ] %s and do: %s", text, pigExtRow, setupPigExtFix)
	}
	if c := r.calls(t); len(c) != 0 {
		t.Fatalf("hug setup ran pig %q, want only pig list", c)
	}

	// After hug apps install: done, as hug apps says ok.
	if got := appsLine(t, pigExtRow, "install"); !strings.HasPrefix(toString(got["action"]), "installed") {
		t.Fatalf("install: %v", got)
	}
	if got := appsLine(t, pigExtRow); got["status"] != "ok" {
		t.Fatalf("hug apps after install: %v", got)
	}
	if s := setupPigExt(t); s == nil || !s.Done || s.Do != "" {
		t.Fatalf("hug setup after hug apps install: %+v, want a done %s row", s, pigExtRow)
	}
	if text := setupIn(t); !strings.Contains(text, "\n[x] "+pigExtRow+": ") {
		t.Fatalf("hug setup after hug apps install:\n%s\nwant [x] %s", text, pigExtRow)
	}
}

// Stale (pig lists an older hug's version folder): the row is open and
// says stale, as hug apps does; never done (crab's mutant st != "missing").
func TestSetupPigExtensionRowStale(t *testing.T) {
	r := pigExtHome(t)
	oldPkg := filepath.Join(r.data, "pig-extension", "000000000000", "pig", "hug")
	os.MkdirAll(oldPkg, 0o755)
	os.WriteFile(filepath.Join(oldPkg, "extension.go"), []byte("package hug\n"), 0o644)
	withFakePigAt(t, r, "npm:pi-web-access", oldPkg)
	if got := appsLine(t, pigExtRow); got["status"] != "stale" {
		t.Fatalf("hug apps with an older hug's extension: %v, want stale", got)
	}
	s := setupPigExt(t)
	if s == nil || s.Done || s.Do != setupPigExtFix || !strings.Contains(s.Detail, "stale") {
		t.Fatalf("hug setup, an older hug's extension: %+v, want an open %s row saying stale with do %q", s, pigExtRow, setupPigExtFix)
	}
	if text := setupIn(t); !strings.Contains(text, "\n[ ] "+pigExtRow+": ") {
		t.Fatalf("hug setup, an older hug's extension:\n%s\nwant [ ] %s", text, pigExtRow)
	}
}

func TestSetupPigExtensionNoRowWithoutPig(t *testing.T) {
	pigExtHome(t)
	if s := setupPigExt(t); s != nil {
		t.Fatalf("hug setup without pig on PATH: %+v, want no %s row", s, pigExtRow)
	}
	if text := setupIn(t); strings.Contains(text, pigExtRow) {
		t.Fatalf("hug setup without pig on PATH:\n%s\nwant no %s row", text, pigExtRow)
	}
}
