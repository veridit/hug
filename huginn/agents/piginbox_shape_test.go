package agents

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/veridit/hug/huginn/piginbox"
	"github.com/veridit/hug/internal/datadir"
)

// The PiG extension reads hug's names without importing hug (piginbox repeats
// two rules); these hold the copies equal to the originals.

// piginbox.DataDir is datadir.Dir, on every branch of its rule.
func TestPiginboxDataDirIsDatadirDir(t *testing.T) {
	for _, c := range []map[string]string{
		{"HUG_HOME": t.TempDir()},
		{"HUG_HOME": "", "XDG_DATA_HOME": t.TempDir()},
		{"HUG_HOME": "", "XDG_DATA_HOME": "", "HOME": t.TempDir(), "LOCALAPPDATA": t.TempDir()},
	} {
		for k, v := range c {
			t.Setenv(k, v)
		}
		if got, want := piginbox.DataDir(os.Getenv, os.UserHomeDir), datadir.Dir(nil); got != want {
			t.Errorf("env %v: piginbox.DataDir %s, datadir.Dir %s", c, got, want)
		}
	}
}

// A record agents.Save writes is the one piginbox.AgentName finds, and a
// record of another harness is not.
func TestPiginboxFindsWhatAgentsSaves(t *testing.T) {
	data := t.TempDir()
	dir := filepath.Join(data, "agents")
	if err := Save(dir, Agent{Name: "kite", Harness: Pig, ID: "sess-1"}); err != nil {
		t.Fatal(err)
	}
	if err := Save(dir, Agent{Name: "badger", Harness: Antigravity, ID: "sess-2"}); err != nil {
		t.Fatal(err)
	}
	if got := piginbox.AgentName(data, "sess-1"); got != "kite" {
		t.Errorf("AgentName(sess-1) = %q, want kite", got)
	}
	if got := piginbox.AgentName(data, "sess-2"); got != "" {
		t.Errorf("AgentName of an antigravity id = %q, want none", got)
	}
	if want, _ := Of(dir, Pig, "sess-1"); want.Name != "kite" {
		t.Errorf("agents.Of disagrees: %q", want.Name)
	}
}
