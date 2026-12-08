package agents

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

// grw097: a name is one file, 0600 in a 0700 folder, found by its
// holder; Told says yes once per session.
func TestSaveLoadOfTold(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "agents")
	for _, bad := range []string{"", "o", "Owl", "owl!", "a-b", "abcdefghijklmnopqrstuvwxy"} {
		if ValidName(bad) {
			t.Errorf("ValidName(%q) true", bad)
		}
	}
	if err := Save(dir, Agent{Name: "Owl"}); err == nil {
		t.Errorf("Save of an invalid name succeeded")
	}
	release, err := Lock(dir)
	if err != nil {
		t.Fatal(err)
	}
	if err := Save(dir, Agent{Name: "owl", Harness: Antigravity, ID: "c-1", Folder: "/x"}); err != nil {
		t.Fatal(err)
	}
	release()
	if a, ok := Load(dir, "owl"); !ok || a.ID != "c-1" {
		t.Fatalf("Load owl: %+v %v", a, ok)
	}
	if a, ok := Of(dir, Antigravity, "c-1"); !ok || a.Name != "owl" {
		t.Fatalf("Of c-1: %+v %v", a, ok)
	}
	if _, ok := Of(dir, Pig, "c-1"); ok {
		t.Fatalf("Of found an Antigravity name for a PiG session")
	}
	if runtime.GOOS != "windows" {
		for p, want := range map[string]os.FileMode{dir: 0o700, filepath.Join(dir, "owl.json"): 0o600} {
			if fi, err := os.Stat(p); err != nil || fi.Mode().Perm() != want {
				t.Errorf("%s: mode %v, want %v", p, fi.Mode().Perm(), want)
			}
		}
	}
	Remove(dir, "owl")
	if _, ok := Load(dir, "owl"); ok {
		t.Fatal("owl still held after Remove")
	}
	if !Told(dir, Pig, "s/1") || Told(dir, Pig, "s/1") {
		t.Fatal("Told: want true once, then false")
	}
}
