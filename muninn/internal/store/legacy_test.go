package store

import (
	"strings"
	"testing"
)

// legacySchema is a store from before short ids and before 1qe1xk: memory
// and index tables in one file, units without sid and origin.
func legacySchema() string {
	ix := strings.Replace(indexSchema, "  sid TEXT, origin TEXT,\n", "", 1)
	ix = strings.Replace(ix, "CREATE INDEX IF NOT EXISTS units_sid ON units(sid);\nCREATE INDEX IF NOT EXISTS units_origin ON units(origin);\n", "", 1)
	mem := strings.ReplaceAll(memSchema, " mem.", " ")
	for _, t := range []string{"memory_ids", "suppressed", "unit_aliases"} {
		i := strings.Index(mem, "CREATE TABLE IF NOT EXISTS "+t+" ")
		j := strings.Index(mem[i:], ";\n")
		mem = mem[:i] + mem[i+j+2:]
	}
	return mem + ix + "CREATE VIEW IF NOT EXISTS graph_state(id, state) AS SELECT 1, NULL WHERE 0;\n"
}

// rawStore opens the store at path as Open does, without migrating it.
func rawStore(t *testing.T, path string) *DB {
	t.Helper()
	name, release, err := holdGeneration(path)
	if err != nil || name == "" {
		t.Fatalf("no generation at %s: %q %v", path, name, err)
	}
	db, c := openPool(path, name, release, "")
	return &DB{DB: db, Path: path, gen: c}
}
