package store

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func unitCount(t *testing.T, d *DB) int {
	t.Helper()
	var n int
	if err := d.QueryRow(`SELECT count(*) FROM units`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

// fr2205 B, crab hole 1: once the memories are files, the index is another
// one (files.index.current), which an older hug never opens. An older hug
// that finds no memories.json writes a small one and indexes it, and its pass
// removes every unit the file does not hold (reproduced with the real
// v2612.0.36: 2 units became 1). Its index must not be the one this version
// reads.
func TestMigratedStoreOwnsItsIndex(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "muninn.db")
	d, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := d.Exec(`INSERT INTO sources(id,path,kind) VALUES(1,'memories.json','native')`); err != nil {
		t.Fatal(err)
	}
	for _, k := range []string{"mem_a", "mem_b"} {
		if _, err := d.Exec(`INSERT INTO units(source_id,key,content_hash,kind,body) VALUES(1,?,'h','memory','text')`, k); err != nil {
			t.Fatal(err)
		}
	}
	d.Close()
	oldPointer, err := os.ReadFile(filepath.Join(dir, "index.current"))
	if err != nil {
		t.Fatal(err)
	}

	// The switch: the migration writes this marker last.
	if err := os.MkdirAll(filepath.Join(dir, "memories"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(MigratedMarker(dir), []byte("{}\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	nd, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	if got := unitCount(t, nd); got != 0 {
		t.Errorf("the migrated store opened the old index: %d units, want an empty index of its own", got)
	}
	if _, err := nd.Exec(`INSERT INTO sources(id,path,kind) VALUES(1,'memories','files')`); err != nil {
		t.Fatal(err)
	}
	if _, err := nd.Exec(`INSERT INTO units(source_id,key,content_hash,kind,body) VALUES(1,'mem_a','h','memory','text')`); err != nil {
		t.Fatal(err)
	}
	nd.Close()
	if cur, _ := Current(path); cur != "files.index-000001.db" {
		t.Errorf("Current names %q, want files.index-000001.db", cur)
	}
	if b, _ := os.ReadFile(filepath.Join(dir, "files.index.current")); string(b) != "files.index-000001.db\n" {
		t.Errorf("files.index.current holds %q", b)
	}
	if b, _ := os.ReadFile(filepath.Join(dir, "index.current")); !bytes.Equal(b, oldPointer) {
		t.Errorf("index.current, the older hug's pointer, changed from %q to %q", oldPointer, b)
	}

	// An older hug empties the index it knows.
	os.Remove(MigratedMarker(dir))
	od, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	if got := unitCount(t, od); got != 2 {
		t.Fatalf("the older hug's index holds %d units, want its 2", got)
	}
	if _, err := od.Exec(`DELETE FROM units`); err != nil {
		t.Fatal(err)
	}
	od.Close()
	if err := os.WriteFile(MigratedMarker(dir), []byte("{}\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	nd, err = Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer nd.Close()
	if got := unitCount(t, nd); got != 1 {
		t.Errorf("after the older hug emptied its index the migrated store holds %d units, want its 1", got)
	}
}
