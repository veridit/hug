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

// crab review 2, fix 2, with the real older binary: after the switch an older
// hug that forgets a memory prints "forgot X" and exits 0, but it finds no
// memories.json and the file stays active. It does write a forget row to
// memory_fixes in the shared muninn.db; FoldIn replays it, also when there is
// no memories.json.
func TestOldHugForgetAfterTheSwitchRetiresTheFile(t *testing.T) {
	old := os.Getenv("HUG_OLD_HUG")
	if old == "" {
		t.Skip("HUG_OLD_HUG is not set: the real older binary is not available")
	}
	home := t.TempDir()
	run := func(args ...string) string {
		t.Helper()
		cmd := exec.Command(old, append([]string{"mem"}, args...)...)
		for _, kv := range os.Environ() {
			if !strings.HasPrefix(kv, "HUG_OLD_HUG=") {
				cmd.Env = append(cmd.Env, kv)
			}
		}
		cmd.Env = append(cmd.Env, "HUG_HOME="+home)
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("%s mem %v: %v\n%s", old, args, err, out)
		}
		return string(out)
	}
	sidOf := func(out string) string {
		f := strings.Fields(out) // "remembered f5r00d (place: here)"
		if len(f) < 2 || f[0] != "remembered" {
			t.Fatalf("no id in %q", out)
		}
		return f[1]
	}
	data := filepath.Join(home, "data")
	keep := sidOf(run("remember", "alpha fixture memory about turnips"))
	gone := sidOf(run("remember", "beta fixture memory about carrots"))
	native := filepath.Join(data, "memories.json")
	if _, err := MigrateToFiles(native); err != nil {
		t.Fatal(err)
	}
	s := FileStore{Root: filesRoot(native)}
	active := func() (n int) {
		all, _ := s.List()
		for _, m := range all {
			if m.Active {
				n++
			}
		}
		return n
	}
	if active() != 2 {
		t.Fatalf("%d active files after the switch, want 2 (keep %s, gone %s)", active(), keep, gone)
	}
	t.Log(run("forget", gone)) // the older hug: "forgot ..." and exit 0
	if _, err := os.Stat(native); err == nil {
		t.Fatal("the older hug wrote a memories.json: the case of 'no memories.json' is not tested")
	}
	rep, err := FoldIn(native)
	if err != nil {
		t.Fatal(err)
	}
	if rep.Retired != 1 || active() != 1 {
		t.Fatalf("retired %d, %d active files; want 1 and 1", rep.Retired, active())
	}
	all, _ := s.List()
	for _, m := range all {
		if m.Content == "beta fixture memory about carrots" && m.Active {
			t.Error("the forgotten memory is still active")
		}
		if m.Content == "alpha fixture memory about turnips" && !m.Active {
			t.Error("the other memory was retired")
		}
	}
	if _, ids, _, _ := s.JournalFrom(0); len(ids) == 0 {
		t.Error("the retire is not in the journal")
	}
	again, err := FoldIn(native)
	if err != nil || again.Retired != 0 {
		t.Errorf("a repeated fold retired %d (%v), want 0", again.Retired, err)
	}
}

// crab review 2, fix 4: the tables of the shared muninn.db with data in them
// (suppressions, injections, inferred types) before and after an older hug's
// index pass that drops the units of the old index (memories.json is gone, a
// small one is indexed). Real binary, fixture HUG_HOME, rows added with sqlite3
// against the units the older hug's own index holds.
func TestOldHugIndexPassKeepsSuppressionsInjectionsAndInferredTypes(t *testing.T) {
	old := os.Getenv("HUG_OLD_HUG")
	if old == "" {
		t.Skip("HUG_OLD_HUG is not set: the real older binary is not available")
	}
	sqlite, err := exec.LookPath("sqlite3")
	if err != nil {
		t.Skip("no sqlite3 command to populate the fixture")
	}
	home := t.TempDir()
	run := func(args ...string) string {
		t.Helper()
		cmd := exec.Command(old, append([]string{"mem"}, args...)...)
		for _, kv := range os.Environ() {
			if !strings.HasPrefix(kv, "HUG_OLD_HUG=") {
				cmd.Env = append(cmd.Env, kv)
			}
		}
		cmd.Env = append(cmd.Env, "HUG_HOME="+home)
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("%s mem %v: %v\n%s", old, args, err, out)
		}
		return string(out)
	}
	sql := func(db, q string) string {
		t.Helper()
		out, err := exec.Command(sqlite, db, q).CombinedOutput()
		if err != nil {
			t.Fatalf("sqlite3 %s %q: %v\n%s", db, q, err, out)
		}
		return strings.TrimSpace(string(out))
	}
	data := filepath.Join(home, "data")
	run("remember", "alpha fixture memory about turnips")
	run("remember", "beta fixture memory about carrots")
	run("remember", "gamma fixture memory about leeks")
	native := filepath.Join(data, "memories.json")
	if _, err := MigrateToFiles(native); err != nil { // memories.json now only a backup
		t.Fatal(err)
	}
	idx := filepath.Join(data, "index-000001.db")
	mem := filepath.Join(data, "muninn.db")
	if n := sql(idx, `SELECT count(*) FROM units`); n != "3" {
		t.Fatalf("the older index holds %s units, want 3", n)
	}
	sql(mem, `INSERT INTO suppressed(sid) SELECT sid FROM memory_ids LIMIT 2`)
	for _, r := range strings.Split(sql(idx, `SELECT id||'|'||content_hash FROM units`), "\n") {
		id, h, _ := strings.Cut(r, "|")
		sql(mem, `INSERT INTO injections(session,unit_id,content_hash,harness,at_ns) VALUES('s1',`+id+`,'`+h+`','test',1)`)
		sql(mem, `INSERT INTO inferred_types(content_hash,mtype,model,at_ns) VALUES('`+h+`','fact','m',1)`)
	}
	dump := func() string {
		return sql(mem, `SELECT 'S',sid FROM suppressed UNION ALL SELECT 'I',session||unit_id||content_hash FROM injections UNION ALL SELECT 'T',content_hash||mtype FROM inferred_types ORDER BY 1,2`)
	}
	before := dump()
	if strings.Count(before, "\n") != 7 { // 2 suppressed + 3 + 3 = 8 lines
		t.Fatalf("fixture has %d rows, want 8:\n%s", strings.Count(before, "\n")+1, before)
	}
	run("remember", "delta fixture memory about beets") // old index pass: memories.json holds 1 memory, 3 units go
	n := sql(idx, `SELECT count(*) FROM units`)
	t.Logf("units in the older index: 3 before the pass, %s after; muninn.db rows %d before and after", n, strings.Count(before, "\n")+1)
	if n == "4" {
		t.Fatalf("the older hug's pass did not drop units (%s): the test does not exercise the case", n)
	}
	if after := dump(); after != before {
		t.Errorf("the older hug's pass changed muninn.db rows\nbefore:\n%s\nafter:\n%s", before, after)
	}
}
