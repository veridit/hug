package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// 1szqpb: an extension written by a newer hug is never replaced by an older
// one. Folders are content hashes, so the version of the hug that wrote one is
// in <folder>/.hug-version.

// otherExt makes a version folder of another hug in r's data dir, with the
// marker text when marker is not "", and returns its package path.
func otherExt(t *testing.T, r *fakePigRig, hash, marker string) string {
	t.Helper()
	dir := filepath.Join(r.data, "pig-extension", hash)
	pkg := filepath.Join(dir, "pig", "hug")
	os.MkdirAll(pkg, 0o755)
	os.WriteFile(filepath.Join(pkg, "extension.go"), []byte("package hug\n"), 0o644)
	if marker != "" {
		if err := os.WriteFile(filepath.Join(dir, ".hug-version"), []byte(marker+"\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return pkg
}

// asVersion makes this hug the version v for the test.
func asVersion(t *testing.T, v string) {
	t.Helper()
	old := Version
	Version = v
	t.Cleanup(func() { Version = old })
}

// openCount is the "open" of hug apps --json.
func openCount(t *testing.T) int {
	t.Helper()
	var code int
	out := capture(t, &os.Stdout, func() { code = runApps([]string{"--json"}) })
	var doc struct {
		Open int `json:"open"`
	}
	if code != 0 || json.Unmarshal([]byte(out), &doc) != nil {
		t.Fatalf("hug apps --json: exit %d\n%s", code, out)
	}
	return doc.Open
}

// Check 1: a newer hug's extension is left by hug apps install and by hug
// team run's ensure; hug apps says "newer" as an ok state, nothing open.
func TestAppsPigExtensionKeepsNewerVersion(t *testing.T) {
	asVersion(t, "v2612.0.37")
	for _, c := range []struct{ name, marker string }{
		{"newer", "v2701.0.1"},
		{"same version, other build", "v2612.0.37"},
	} {
		r := pigExtHome(t)
		pkg := otherExt(t, r, "111111111111", c.marker)
		r = withFakePigAt(t, r, "npm:pi-web-access", pkg)
		got := appsLine(t, pigExtRow)
		if got["status"] != "newer" || !strings.Contains(toString(got["detail"]), c.marker) {
			t.Fatalf("%s: row %v, want status newer naming %s", c.name, got, c.marker)
		}
		for _, k := range []string{"fix", "error"} {
			if _, ok := got[k]; ok {
				t.Errorf("%s: newer row carries %s: %v", c.name, k, got)
			}
		}
		if n := openCount(t); n != 0 {
			t.Errorf("%s: hug apps says %d open: nobody is told to downgrade", c.name, n)
		}
		r.calls(t)
		if got := appsLine(t, pigExtRow, "install"); got["action"] != nil || got["error"] != nil {
			t.Fatalf("%s: install acted on a newer extension: %v", c.name, got)
		}
		if acted, err := pigExtEnsure(); acted || err != nil {
			t.Fatalf("%s: team ensure acted %v err %v", c.name, acted, err)
		}
		if calls := r.calls(t); len(calls) != 0 {
			t.Fatalf("%s: pig calls %q, want none", c.name, calls)
		}
		if p := r.packages(t); len(p) != 2 || p[1] != pkg {
			t.Fatalf("%s: pig packages %q, want the newer one kept", c.name, p)
		}
		if _, err := os.Stat(filepath.Dir(filepath.Dir(pkg))); err != nil {
			t.Fatalf("%s: the newer folder is gone: %v", c.name, err)
		}
	}
}

// Check 2: a hug team run started before an upgrade: the upgrade installed a
// newer extension after it started; its ensure before each fresh session
// leaves it, every time.
func TestPigExtEnsureOfARunStartedBeforeAnUpgrade(t *testing.T) {
	asVersion(t, "v2612.0.37")
	r := pigExtHome(t)
	r = withFakePigAt(t, r, "npm:pi-web-access")
	if acted, err := pigExtEnsure(); acted || err != nil {
		t.Fatalf("before the upgrade: acted %v err %v", acted, err)
	}
	pkg := otherExt(t, r, "222222222222", "v2612.0.38") // the upgrade
	withFakePigAt(t, r, "npm:pi-web-access", pkg)
	for i := 0; i < 2; i++ {
		if acted, err := pigExtEnsure(); acted || err != nil {
			t.Fatalf("fresh session %d: acted %v err %v, want the installed extension left", i+1, acted, err)
		}
	}
	if c := r.calls(t); len(c) != 0 {
		t.Fatalf("pig calls %q", c)
	}
}

// Check 3: a really older extension (older marker, or no marker: every hug
// before this one) is still replaced.
func TestAppsPigExtensionOlderIsReplaced(t *testing.T) {
	asVersion(t, "v2612.0.37")
	for _, marker := range []string{"v2611.0.5", "v2612.0.36", ""} {
		r := pigExtHome(t)
		pkg := otherExt(t, r, "000000000000", marker)
		r = withFakePigAt(t, r, "npm:pi-web-access", pkg)
		if got := appsLine(t, pigExtRow); got["status"] != "stale" {
			t.Fatalf("marker %q: row %v, want stale", marker, got)
		}
		appsLine(t, pigExtRow, "install")
		if c := r.calls(t); len(c) != 2 || c[1] != "remove -na "+pkg {
			t.Fatalf("marker %q: pig calls %q, want install then remove of the old one", marker, c)
		}
		if _, err := os.Stat(filepath.Dir(filepath.Dir(pkg))); err == nil {
			t.Fatalf("marker %q: the old folder is still there", marker)
		}
	}
}

// Version ordering is by number, not by text: v2612.0.9 is older than v2612.0.37.
func TestAppsPigExtensionVersionsOrderByNumber(t *testing.T) {
	asVersion(t, "v2612.0.37")
	r := pigExtHome(t)
	pkg := otherExt(t, r, "333333333333", "v2612.0.9")
	withFakePigAt(t, r, pkg)
	if got := appsLine(t, pigExtRow); got["status"] != "stale" {
		t.Fatalf("v2612.0.9 under v2612.0.37: %v, want stale", got)
	}
}

// A dev build is no version: it leaves a versioned extension, and replaces
// one with no marker.
func TestAppsPigExtensionDevBuildLeavesVersioned(t *testing.T) {
	asVersion(t, "dev")
	r := pigExtHome(t)
	pkg := otherExt(t, r, "444444444444", "v2611.0.1")
	withFakePigAt(t, r, pkg)
	if got := appsLine(t, pigExtRow); got["status"] != "newer" {
		t.Fatalf("dev over v2611.0.1: %v, want newer", got)
	}
}

// --force replaces a newer extension: install, remove, marker of this hug.
func TestAppsPigExtensionForceReplacesNewer(t *testing.T) {
	asVersion(t, "v2612.0.37")
	r := pigExtHome(t)
	pkg := otherExt(t, r, "555555555555", "v2701.0.1")
	r = withFakePigAt(t, r, "npm:pi-web-access", pkg)
	got := appsLine(t, pigExtRow, "install", "--force")
	if !strings.HasPrefix(toString(got["action"]), "installed") {
		t.Fatalf("install --force: %v", got)
	}
	path := toString(got["path"])
	if c := r.calls(t); len(c) != 2 || c[0] != "install -na "+path || c[1] != "remove -na "+pkg {
		t.Fatalf("pig calls %q", c)
	}
	if b, _ := os.ReadFile(filepath.Join(filepath.Dir(filepath.Dir(path)), ".hug-version")); strings.TrimSpace(string(b)) != "v2612.0.37" {
		t.Fatalf("marker %q, want this hug's version", b)
	}
	if got := appsLine(t, pigExtRow); got["status"] != "ok" {
		t.Fatalf("after --force: %v", got)
	}
}

// The marker is written before pig is told about the folder: a failed pig
// install leaves it.
func TestAppsPigExtensionMarkerBeforePigInstall(t *testing.T) {
	asVersion(t, "v2612.0.37")
	r := withFakePig(t, "npm:pi-web-access")
	path := toString(appsLine(t, pigExtRow)["path"])
	marker := filepath.Join(filepath.Dir(filepath.Dir(path)), ".hug-version")
	t.Setenv("FAKEPIG_FAIL", "1")
	capture(t, &os.Stdout, func() { runApps([]string{"install", "--json"}) })
	if b, err := os.ReadFile(marker); err != nil || strings.TrimSpace(string(b)) != "v2612.0.37" {
		t.Fatalf("pig install failed: marker %q err %v, want v2612.0.37 written before pig ran", b, err)
	}
	t.Setenv("FAKEPIG_FAIL", "")
	appsLine(t, pigExtRow, "install")
	if b, _ := os.ReadFile(marker); strings.TrimSpace(string(b)) != "v2612.0.37" {
		t.Fatalf("after the install: marker %q", b)
	}
	_ = r
}

// hug setup counts a newer extension as done, as hug apps does.
func TestSetupPigExtensionRowNewerIsDone(t *testing.T) {
	asVersion(t, "v2612.0.37")
	r := pigExtHome(t)
	pkg := otherExt(t, r, "666666666666", "v2701.0.1")
	withFakePigAt(t, r, "npm:pi-web-access", pkg)
	if s := setupPigExt(t); s == nil || !s.Done || s.Do != "" {
		t.Fatalf("hug setup with a newer hug's extension: %+v, want a done row", s)
	}
}
