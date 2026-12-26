package config

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/veridit/hug/huginn/piginbox"
	"github.com/veridit/hug/huginn/pigusage"
)

// The extension finds hug's settings file by the rule piginbox.SettingsPath repeats
// (it may import nothing from hug): the two are the same path, with and without HUG_HOME.
func TestTeamSettingsPathIsConfigDir(t *testing.T) {
	for _, home := range []string{t.TempDir(), ""} {
		t.Setenv("HUG_HOME", home)
		t.Setenv("XDG_CONFIG_HOME", t.TempDir())
		want := filepath.Join(ConfigDir(), "config.json")
		if got := piginbox.SettingsPath(os.Getenv, os.UserConfigDir, os.UserHomeDir); got != want {
			t.Errorf("HUG_HOME=%q: piginbox.SettingsPath %s, config.ConfigDir %s", home, got, want)
		}
	}
}

// hug's own Save keeps team.compact: a hug mem command that rewrites config.json
// must not drop the compaction thresholds.
func TestSaveKeepsTeamCompact(t *testing.T) {
	t.Setenv("HUG_HOME", t.TempDir())
	if err := os.MkdirAll(ConfigDir(), 0o700); err != nil {
		t.Fatal(err)
	}
	body := `{"embedder": "none", "team": {"compact": {"default": 120000, "members": {"wren": 0}}}}`
	if err := os.WriteFile(filepath.Join(ConfigDir(), "config.json"), []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	c, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	c.Embedder = "auto" // an unrelated change
	if err := Save(c); err != nil {
		t.Fatal(err)
	}
	s, err := piginbox.LoadCompactSettings(filepath.Join(ConfigDir(), "config.json"))
	if err != nil || s.Default == nil || *s.Default != 120000 || s.Members["wren"] != 0 {
		t.Fatalf("after Save: %+v %v", s, err)
	}
	if n, _ := s.Threshold(func(string) string { return "" }, "wren", "", ""); n != 0 {
		t.Fatalf("wren's 0 (never) was lost: %d", n)
	}
}

// q5t0yh: the switch team.compact.clear = false survives hug's own Save (the
// same fault as pig.usage's key would have been) and reads back as off.
func TestSaveKeepsCompactClearOff(t *testing.T) {
	t.Setenv("HUG_HOME", t.TempDir())
	if err := os.MkdirAll(ConfigDir(), 0o700); err != nil {
		t.Fatal(err)
	}
	body := `{"embedder": "none", "team": {"compact": {"clear": false}}}`
	if err := os.WriteFile(filepath.Join(ConfigDir(), "config.json"), []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	c, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	c.Embedder = "auto"
	if err := Save(c); err != nil {
		t.Fatal(err)
	}
	s, err := piginbox.LoadCompactSettings(filepath.Join(ConfigDir(), "config.json"))
	if err != nil || s.Clear == nil || s.ClearOn() {
		t.Fatalf("after Save: %+v %v, want clear:false kept", s, err)
	}
}

// hug's own Save keeps pig.usage (yc7kgz): turning the usage display off must
// survive a hug mem command that rewrites config.json, or it turns itself on.
func TestSaveKeepsPigUsageOff(t *testing.T) {
	t.Setenv("HUG_HOME", t.TempDir())
	if err := os.MkdirAll(ConfigDir(), 0o700); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(ConfigDir(), "config.json")
	if err := os.WriteFile(path, []byte(`{"embedder": "none", "pig": {"usage": false}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	c, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	c.Embedder = "auto"
	if err := Save(c); err != nil {
		t.Fatal(err)
	}
	if (&pigusage.Reader{SettingsFile: path}).Enabled() {
		b, _ := os.ReadFile(path)
		t.Fatalf("pig.usage false was lost by Save: %s", b)
	}
}
