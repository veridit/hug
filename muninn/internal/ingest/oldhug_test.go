package ingest

import (
	"crypto/sha256"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/veridit/hug/muninn/internal/store"
)

func fileSum(t *testing.T, p string) [32]byte {
	t.Helper()
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	return sha256.Sum256(b)
}

// crab hole 1, with the real older binary: HUG_OLD_HUG=/path/to/hug (v2612.0.36
// or any hug from before fr2205). It writes a new memories.json after the
// switch and indexes it, which empties the index it uses (reproduced: 2 units
// became 1). The migrated store's own index is not touched, and its memory is
// folded in.
func TestOldHugAfterTheSwitchLeavesTheNewIndexAndItsWriteIsFolded(t *testing.T) {
	old := os.Getenv("HUG_OLD_HUG")
	if old == "" {
		t.Skip("HUG_OLD_HUG is not set: the real older binary is not available")
	}
	home := t.TempDir()
	run := func(text string) {
		t.Helper()
		cmd := exec.Command(old, "mem", "remember", text)
		for _, kv := range os.Environ() {
			if !strings.HasPrefix(kv, "HUG_OLD_HUG=") { // the older hug refuses a variable it does not know
				cmd.Env = append(cmd.Env, kv)
			}
		}
		cmd.Env = append(cmd.Env, "HUG_HOME="+home)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("%s mem remember: %v\n%s", old, err, out)
		}
	}
	data := filepath.Join(home, "data")
	run("alpha fixture memory about turnips")
	run("beta fixture memory about carrots")
	native := filepath.Join(data, "memories.json")
	if _, err := MigrateToFiles(native); err != nil {
		t.Fatal(err)
	}
	d, err := store.Open(filepath.Join(data, "muninn.db"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := d.Exec(`INSERT INTO sources(id,path,kind) VALUES(1,'memories','files')`); err != nil {
		t.Fatal(err)
	}
	if _, err := d.Exec(`INSERT INTO units(source_id,key,content_hash,kind,body) VALUES(1,'mem_x','h','memory','text')`); err != nil {
		t.Fatal(err)
	}
	gen := d.Generation()
	d.Close()
	if !strings.HasPrefix(gen, "files.index-") {
		t.Fatalf("the migrated store opened generation %q, want files.index-NNNNNN.db", gen)
	}
	before := fileSum(t, filepath.Join(data, gen))

	run("gamma fixture memory about leeks") // the older hug: no memories.json, so a new one, then its index pass

	if got := fileSum(t, filepath.Join(data, gen)); got != before {
		t.Error("the older hug changed the migrated store's index generation")
	}
	if _, err := os.Stat(native); err != nil {
		t.Fatalf("the older hug did not write memories.json: %v", err)
	}
	rep, err := FoldIn(native)
	if err != nil {
		t.Fatal(err)
	}
	if rep.Folded != 1 {
		t.Fatalf("folded %d, want the older hug's 1 memory", rep.Folded)
	}
	all, _ := FileStore{Root: filesRoot(native)}.List()
	if len(all) != 3 {
		t.Errorf("%d memory files, want 3 (alpha, beta, gamma)", len(all))
	}
}
