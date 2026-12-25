package run

import (
	"bufio"
	"bytes"
	"compress/gzip"
	"database/sql"
	"encoding/json"
	"fmt"
	"hash/fnv"
	"io"
	"math"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/veridit/hug/internal/flock"
	"github.com/veridit/hug/muninn/internal/config"
	"github.com/veridit/hug/muninn/internal/store"
)

// 1qe1xk: the derived index lives in its own database, index-NNNNNN.db, named
// by the one line in index.current; muninn.db keeps the memories. A full
// rebuild (hug mem index --rebuild) writes index-<g+1>.db.new beside the live
// generation, renames it to index-<g+1>.db when complete, and swaps it in by
// renaming index.current (the one rename). Every process that has a
// generation open holds a shared lock on its .use file; an old generation is
// deleted only when an exclusive try-lock on that file succeeds.
//
// These tests go through the files and the CLI only, so they say the same
// thing of v0.7.136 (where they fail) and of the change.

// v136Dir is testdata/v136, absolute: memHome changes the folder.
var v136Dir = func() string {
	d, _ := filepath.Abs(filepath.Join("testdata", "v136"))
	return d
}()

// currentIndex is the generation index.current names, read as Open reads it.
func currentIndex(t *testing.T) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(config.DataDir(), "index.current"))
	if err != nil {
		t.Fatalf("index.current: %v (the index has no database of its own)", err)
	}
	name := strings.TrimSpace(string(b))
	if !regexp.MustCompile(`^index-[0-9]{6}\.db$`).MatchString(name) {
		t.Fatalf("index.current holds %q, want index-NNNNNN.db", name)
	}
	return name
}

// indexFiles lists the data dir's index files: generations, builds, locks.
func indexFiles(t *testing.T) []string {
	t.Helper()
	names, err := filepath.Glob(filepath.Join(config.DataDir(), "index*"))
	if err != nil {
		t.Fatal(err)
	}
	for i := range names {
		names[i] = filepath.Base(names[i])
	}
	sort.Strings(names)
	return names
}

// readOnly opens a database file for reading, with no hug code: what the
// test asserts about a file comes from SQLite, not from the code under test.
func readOnly(t *testing.T, path string) *sql.DB {
	t.Helper()
	db, err := sql.Open("sqlite", store.FileURI(path)+"?mode=ro")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	return db
}

func tablesOf(t *testing.T, db *sql.DB) map[string]string {
	t.Helper()
	rows, err := db.Query(`SELECT name, type FROM sqlite_master WHERE type IN ('table','view')`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	m := map[string]string{}
	for rows.Next() {
		var n, typ string
		rows.Scan(&n, &typ)
		m[n] = typ
	}
	return m
}

// indexTables are the tables that move from muninn.db to the index.
var indexTables = []string{"sources", "units", "units_fts", "embeddings", "sketches", "qvecs", "neighbors",
	"index_pending", "index_deltas", "index_gen", "concepts", "unit_concepts", "communities", "unit_communities",
	"graph_vertex", "graph_community", "graph_save_units", "unit_anchors"}

// memoryTables stay in muninn.db.
var memoryTables = []string{"memory_ids", "unit_aliases", "suppressed", "inferred_types", "injections", "memory_fixes",
	"dream_items", "meta", "capture_seen", "capture_backlog", "capture_state"}

// bowEmbedder is a fake Ollama with a 64-dim bag-of-words embedder, the one
// testdata/v136 was built with. calls counts /api/embed requests.
func bowEmbedder(t *testing.T, calls *atomic.Int64, slow time.Duration) string {
	t.Helper()
	return bowEmbedderWith(t, calls, func() {
		if slow > 0 {
			time.Sleep(slow)
		}
	})
}

// bowEmbedderWith is bowEmbedder whose batch calls (more than one text, a
// pass's) run batch first.
func bowEmbedderWith(t *testing.T, calls *atomic.Int64, batch func()) string {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/version" { // the probe (bkeg94-split)
			w.Write([]byte(`{"version":"0.5.1"}`))
			return
		}
		if r.URL.Path == "/api/tags" {
			w.Write([]byte(`{"models":[]}`))
			return
		}
		if calls != nil {
			calls.Add(1)
		}
		var req struct {
			Input []string `json:"input"`
		}
		json.NewDecoder(r.Body).Decode(&req)
		if len(req.Input) > 1 {
			batch()
		}
		out := make([][]float32, len(req.Input))
		for i, text := range req.Input {
			v := make([]float32, 64)
			for _, w := range strings.Fields(strings.ToLower(text)) {
				h := fnv.New32a()
				h.Write([]byte(strings.Trim(w, ".,;:!?\"'()")))
				v[h.Sum32()%64]++
			}
			v[0] += 0.01
			out[i] = v
		}
		json.NewEncoder(w).Encode(map[string]any{"embeddings": out})
	}))
	t.Cleanup(srv.Close)
	cfg, _ := config.Load()
	cfg.Embedder, cfg.OllamaURL, cfg.EmbedModel = "ollama", srv.URL, "fake-bow"
	if err := config.Save(cfg); err != nil {
		t.Fatal(err)
	}
	t.Setenv("HUG_NO_EMBED", "")
	return srv.URL
}

// v136Store puts testdata/v136 in place: memories.json and the muninn.db
// v0.7.136 built from it with bowEmbedder (one memory forgotten by it).
func v136Store(t *testing.T) {
	t.Helper()
	dir := config.DataDir()
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(filepath.Join(v136Dir, "memories.json"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "memories.json"), b, 0o600); err != nil {
		t.Fatal(err)
	}
	f, err := os.Open(filepath.Join(v136Dir, "muninn.db.gz"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	z, err := gzip.NewReader(f)
	if err != nil {
		t.Fatal(err)
	}
	out, err := os.OpenFile(config.DBPath(), os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := io.Copy(out, z); err != nil {
		t.Fatal(err)
	}
	if err := out.Close(); err != nil {
		t.Fatal(err)
	}
	// The snapshot names the data dir it was built in; point its source
	// rows here, as a store moved with its files would be.
	db, err := sql.Open("sqlite", store.FileURI(config.DBPath()))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := db.Exec(`UPDATE sources SET path=? WHERE kind='native'`, filepath.Join(dir, "memories.json")); err != nil {
		t.Fatal(err)
	}
	st, err := os.Stat(filepath.Join(dir, "memories.json"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`UPDATE sources SET mtime_ns=?, size=? WHERE kind='native'`, st.ModTime().UnixNano(), st.Size()); err != nil {
		t.Fatal(err)
	}
}

func lines(t *testing.T, path string) []string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return strings.Fields(strings.TrimSpace(string(b)))
}

// probeV136 runs check 3's probes and compares them with what v0.7.136
// printed on the same store (testdata/v136/golden).
func probeV136(t *testing.T, label string) {
	t.Helper()
	golden := filepath.Join(v136Dir, "golden")
	q, err := os.ReadFile(filepath.Join(v136Dir, "queries.txt"))
	if err != nil {
		t.Fatal(err)
	}
	same, total := 0, 0
	// A Windows checkout may turn LF into CRLF in testdata.
	q = bytes.ReplaceAll(q, []byte("\r\n"), []byte("\n"))
	for i, query := range strings.Split(strings.TrimSpace(string(q)), "\n") {
		total++
		out, errOut, code := runCLI(t, "", "search", "--all", "--json", "-n", "10", query)
		want := goldenFile(t, filepath.Join(golden, fmt.Sprintf("search%d.json", i+1)))
		if code != 0 || !sameSearch(out, string(want)) {
			t.Errorf("%s: hug mem search %q differs from v0.7.136 (exit %d, %s):\n got: %s\nwant: %s", label, query, code, errOut, out, want)
			continue
		}
		same++
	}
	for _, id := range lines(t, filepath.Join(v136Dir, "related.txt")) {
		total++
		out, errOut, code := runCLI(t, "", "related", "--all", id)
		want := goldenFile(t, filepath.Join(golden, "related-"+id+".txt"))
		if code != 0 || out != string(want) {
			t.Errorf("%s: hug mem related %s differs from v0.7.136 (exit %d, %s):\n got: %s\nwant: %s", label, id, code, errOut, out, want)
			continue
		}
		same++
	}
	for _, c := range []struct{ name, golden string }{
		{"scan", "tidy-scan.json"}, {"dupes", "tidy-dupes.json"},
	} {
		total++
		plan := filepath.Join(t.TempDir(), c.name+".json")
		args := []string{"tidy", c.name, "--out", plan}
		if c.name == "scan" {
			args = append(args, "--majority", "4", "--min-sim", "0.5", "--own-max", "6")
		}
		if _, errOut, code := runCLI(t, "", args...); code != 0 {
			t.Errorf("%s: hug mem tidy %s: exit %d: %s", label, c.name, code, errOut)
			continue
		}
		got, want := planJSON(t, plan), planJSON(t, filepath.Join(golden, c.golden))
		if got != want {
			t.Errorf("%s: hug mem tidy %s plan differs from v0.7.136:\n got: %s\nwant: %s", label, c.name, got, want)
			continue
		}
		same++
	}
	t.Logf("CHECK3 %s: %d of %d probes (search top 10, related, tidy scan and dupes plans) equal v0.7.136's", label, same, total)
}

// sameSearch: two hug mem search --json answers name the same memories in
// the same order with the same fields, and scores equal to 1e-5 relative.
// The goldens were printed on arm64, whose fused multiply-add moves the last
// float bits of a score on amd64 (CI ubuntu: 41.378145472733536 against
// 41.378146068779984), as reindex_golden_test.go rounds similarities for.
func sameSearch(got, want string) bool {
	if got == want {
		return true
	}
	var g, w struct{ Memories []map[string]any }
	if json.Unmarshal([]byte(got), &g) != nil || json.Unmarshal([]byte(want), &w) != nil || len(g.Memories) != len(w.Memories) {
		return false
	}
	for i := range g.Memories {
		gs, _ := g.Memories[i]["score"].(float64)
		ws, _ := w.Memories[i]["score"].(float64)
		if math.Abs(gs-ws) > 1e-5*math.Max(1, math.Abs(ws)) {
			return false
		}
		delete(g.Memories[i], "score")
		delete(w.Memories[i], "score")
		gb, _ := json.Marshal(g.Memories[i])
		wb, _ := json.Marshal(w.Memories[i])
		if string(gb) != string(wb) {
			return false
		}
	}
	return true
}

// goldenFile reads a golden with LF line ends whatever the checkout did.
func goldenFile(t *testing.T, path string) []byte {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return bytes.ReplaceAll(b, []byte("\r\n"), []byte("\n"))
}

// planJSON is a tidy plan without the fields that name when and where it
// was made.
func planJSON(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var m map[string]any
	if err := json.Unmarshal(b, &m); err != nil {
		t.Fatal(err)
	}
	delete(m, "created")
	delete(m, "database")
	out, _ := json.Marshal(m)
	return string(out)
}

// Check 3: a store built by v0.7.136 moves to index.db, and search, related
// memories and tidy answer exactly as v0.7.136 did on it. The move copies
// the vectors: the embedder sees no call (mutant e).
func TestIndexDBMigrationKeepsAnswers(t *testing.T) {
	memHome(t)
	// The goldens print times in UTC. runCLI runs in this process, whose
	// time.Local was read at start: TZ alone would not reach it.
	t.Setenv("TZ", "UTC")
	local := time.Local
	time.Local = time.UTC
	t.Cleanup(func() { time.Local = local })
	var calls atomic.Int64
	bowEmbedder(t, &calls, 0)
	v136Store(t)
	// The move happens at the first open; count the embedder's calls across
	// it alone (the probes embed their queries).
	if _, errOut, code := runCLI(t, "", "stats"); code != 0 {
		t.Fatalf("hug mem stats: exit %d: %s", code, errOut)
	}
	moveCalls := calls.Load()
	probeV136(t, "after the move")
	if moveCalls != 0 {
		t.Errorf("the move called the embedder %d times: it must copy the vectors", moveCalls)
	}
	cur := currentIndex(t)
	ix := readOnly(t, filepath.Join(config.DataDir(), cur))
	have := tablesOf(t, ix)
	for _, name := range indexTables {
		if have[name] != "table" {
			t.Errorf("%s: no table %s", cur, name)
		}
	}
	var units, vecs int
	ix.QueryRow(`SELECT count(*) FROM units`).Scan(&units)
	ix.QueryRow(`SELECT count(*) FROM embeddings`).Scan(&vecs)
	mem := readOnly(t, config.DBPath())
	mt := tablesOf(t, mem)
	for _, name := range memoryTables {
		if mt[name] != "table" {
			t.Errorf("muninn.db: no table %s", name)
		}
	}
	// The moved names stay in muninn.db as guards only (ruling 6): each
	// read of one fails with the fix (assertMovedGuards).
	assertMovedGuards(t, mem, "after the move", false)
	t.Logf("CHECK3 %s holds %d units and %d vectors; embedder calls during the move: %d", cur, units, vecs, moveCalls)
	// The goldens judge the move only. A rebuild is judged in
	// internal/index/rebuild_test.go (crab 22:11Z): against the from-scratch
	// index under one injected visit order, and across production rebuilds.
}

// Ruling 6: after the move, the schema calls of a hug from before it (an
// MCP server started on v0.7.136 keeps running) cannot give muninn.db an
// empty index: each CREATE ... IF NOT EXISTS is a no-op, a read or a write
// of a moved table fails and names the fix.
func TestOldHugCannotIndexMuninnDBAfterMove(t *testing.T) {
	memHome(t)
	v136Store(t)
	if _, errOut, code := runCLI(t, "", "stats"); code != 0 {
		t.Fatalf("hug mem stats: exit %d: %s", code, errOut)
	}
	currentIndex(t)
	ddl, err := os.ReadFile(filepath.Join(v136Dir, "schema.sql"))
	if err != nil {
		t.Fatal(err)
	}
	// v0.7.136's Open: its pragmas, then its whole schema in one Exec.
	old, err := sql.Open("sqlite", "file:"+config.DBPath()+"?_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)&_pragma=foreign_keys(1)")
	if err != nil {
		t.Fatal(err)
	}
	defer old.Close()
	old.SetMaxOpenConns(1)
	before := tablesOf(t, old)
	if _, err := old.Exec(string(ddl)); err != nil {
		t.Fatalf("v0.7.136's schema on the moved muninn.db: %v (its Open would fail before it could warn)", err)
	}
	after := tablesOf(t, old)
	for _, name := range indexTables {
		if before[name] != after[name] {
			t.Errorf("v0.7.136's schema turned muninn.db's %s from %q into %q", name, before[name], after[name])
		}
	}
	// The five tables v0.7.136 creates indexes on stay tables (a view would
	// fail its CREATE INDEX, so its Open could not even warn): each holds one
	// guard row and reading it fails with the fix. The rest are views.
	assertMovedGuards(t, old, "after v0.7.136's schema", true)
	for _, q := range []string{
		`SELECT id FROM units LIMIT 1`,
		`INSERT INTO sources(kind, path) VALUES('native', '/x')`,
		`INSERT INTO units(source_id, key, content_hash, kind, body) VALUES(1, 'k', 'h', 'memory', 'b')`,
		`SELECT count(*) FROM embeddings`,
		`DELETE FROM neighbors`,
	} {
		_, err := old.Exec(q)
		if err == nil {
			t.Errorf("v0.7.136's %q on the moved muninn.db succeeded: want an error naming the fix", q)
			continue
		}
		if !strings.Contains(err.Error(), "fix:") {
			t.Errorf("v0.7.136's %q failed without a fix: %v", q, err)
		}
	}
}

// assertMovedGuards: in muninn.db every moved name is a guard: SELECT *
// fails naming the fix, an INSERT fails naming the fix, and nothing an old
// hug writes lands (the row count is unchanged: 1 for a stub table, the
// view's fixed answer otherwise).
func assertMovedGuards(t *testing.T, db *sql.DB, label string, writes bool) {
	t.Helper()
	for _, name := range indexTables {
		var n0 int
		errCount := db.QueryRow(`SELECT count(*) FROM ` + name).Scan(&n0)
		rows, err := db.Query(`SELECT * FROM ` + name)
		if err == nil {
			for rows.Next() {
			}
			err = rows.Err()
			rows.Close()
		}
		if err == nil || !strings.Contains(err.Error(), "fix:") {
			t.Errorf("%s: SELECT * FROM %s in muninn.db: %v, want an error naming the fix", label, name, err)
		}
		cols := guardColumns(t, db, name)
		if len(cols) == 0 {
			t.Errorf("%s: muninn.db has no %s: an old hug's CREATE ... IF NOT EXISTS would make an empty index", label, name)
			continue
		}
		if !writes {
			continue
		}
		_, err = db.Exec(`INSERT INTO ` + name + `(` + cols[0] + `) VALUES(NULL)`)
		if err == nil || !strings.Contains(err.Error(), "fix:") {
			t.Errorf("%s: INSERT INTO %s in muninn.db: %v, want an error naming the fix", label, name, err)
		}
		var n1 int
		if errCount == nil {
			db.QueryRow(`SELECT count(*) FROM ` + name).Scan(&n1)
			if n1 != n0 {
				t.Errorf("%s: muninn.db's %s went from %d to %d rows", label, name, n0, n1)
			}
		}
	}
}

// guardColumns are a muninn.db object's columns (pragma_table_info).
func guardColumns(t *testing.T, db *sql.DB, name string) []string {
	t.Helper()
	rows, err := db.Query(`SELECT name FROM pragma_table_info(?)`, name)
	if err != nil {
		return nil
	}
	defer rows.Close()
	var cols []string
	for rows.Next() {
		var c string
		rows.Scan(&c)
		cols = append(cols, c)
	}
	return cols
}

// Ruling 1c: the pointer holds a name only. Open refuses anything but
// index-NNNNNN.db (mutant h: a path with a slash) and says how to fix it.
func TestIndexPointerHoldsANameOnly(t *testing.T) {
	memHome(t)
	if _, errOut, code := runCLI(t, "", "stats"); code != 0 {
		t.Fatalf("hug mem stats: exit %d: %s", code, errOut)
	}
	cur := currentIndex(t)
	dir := config.DataDir()
	// Every path below names a real generation file (crab 22:32Z): a refusal
	// for "does not exist" would hide a pointer that follows paths (mutant h).
	b, err := os.ReadFile(filepath.Join(dir, cur))
	if err != nil {
		t.Fatal(err)
	}
	outside := filepath.Join(t.TempDir(), "index-000009.db")
	for _, p := range []string{outside, filepath.Join(dir, "..", "index-000001.db"), filepath.Join(dir, "sub", "index-000001.db")} {
		os.MkdirAll(filepath.Dir(p), 0o700)
		if err := os.WriteFile(p, b, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	const shapeRule = "not an index generation name"
	for _, c := range []struct {
		bad   string
		shape bool // the refusal must name the shape rule
	}{
		{outside, true},
		{"../index-000001.db", true},
		{"sub/index-000001.db", true},
		{`sub\index-000001.db`, true},
		{"muninn.db", true},
		{"index-1.db", true},
		{"index-000001.db.new", true},
		{"", false},
	} {
		bad := c.bad
		if err := os.WriteFile(filepath.Join(dir, "index.current"), []byte(bad+"\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		_, errOut, code := runCLI(t, "", "stats")
		if code == 0 {
			t.Errorf("index.current %q: hug mem stats succeeded, want a refusal", bad)
			continue
		}
		if !strings.Contains(errOut, "index.current") || !strings.Contains(errOut, "fix: ") {
			t.Errorf("index.current %q: the refusal names neither the pointer nor a fix: %s", bad, errOut)
		}
		if c.shape && !strings.Contains(errOut, shapeRule) {
			t.Errorf("index.current %q: the refusal does not name the shape rule (%q): %s", bad, shapeRule, errOut)
		}
	}
	if b2, err := os.ReadFile(outside); err != nil || len(b2) != len(b) {
		t.Errorf("Open changed %s, outside the data dir", outside)
	}
}

// indexChild runs hug mem in a child of this test binary (HUG_CHILD_ARGS).
func indexChild(test string, args ...string) *exec.Cmd {
	b, _ := json.Marshal(args)
	c := exec.Command(os.Args[0], "-test.run=^"+test+"$")
	c.Env = append(os.Environ(), "HUG_CHILD_ARGS="+string(b), "GOMAXPROCS=1")
	return c
}

// childEntry is the child side of a test that starts hug mem in a process
// of its own: it runs Main and exits.
func childEntry() {
	if os.Getenv("HUG_CHILD_ARGS") == "" {
		return
	}
	var args []string
	json.Unmarshal([]byte(os.Getenv("HUG_CHILD_ARGS")), &args)
	os.Exit(childMain(args))
}

// seedNative writes n memories of 8 words each to memories.json.
func seedNative(t *testing.T, n int, tag string) {
	t.Helper()
	words := strings.Fields("quartz harbor ledger velvet cobalt meadow lantern orbit saffron tundra beacon marble falcon prism willow ember garnet canyon")
	var sb strings.Builder
	sb.WriteString(`{"version":1,"memories":[`)
	for i := 0; i < n; i++ {
		if i > 0 {
			sb.WriteByte(',')
		}
		var text strings.Builder
		for j := 0; j < 8; j++ {
			text.WriteString(words[(i*7+j*j+i/len(words))%len(words)])
			text.WriteByte(' ')
		}
		fmt.Fprintf(&text, "%s %d", tag, i)
		fmt.Fprintf(&sb, `{"id":"mem_%s_%04d","sid":"","content":%q,"category":"fact","scope":"global","active":true,"strength":1,"created":"2026-11-01T00:00:00Z","updated":"2026-11-01T00:00:00Z"}`, tag, i, text.String())
	}
	sb.WriteString(`]}`)
	if err := os.MkdirAll(config.DataDir(), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(config.DataDir(), "memories.json"), []byte(sb.String()), 0o600); err != nil {
		t.Fatal(err)
	}
}

// waitBuild waits until a rebuild's .new file exists.
func waitBuild(t *testing.T, done <-chan error, out *bytes.Buffer) string {
	t.Helper()
	for {
		news, _ := filepath.Glob(filepath.Join(config.DataDir(), "index-*.db.new"))
		if len(news) > 0 {
			return filepath.Base(news[0])
		}
		select {
		case err := <-done:
			t.Fatalf("hug mem index --rebuild ended before it began a .new file: %v: %s", err, out.String())
		case <-time.After(10 * time.Millisecond):
		}
	}
}

// batchGate holds a pass's batch embed call while armed: the first one to
// come waits until the test lets it go, so a rebuild provably sits inside
// its build while the test works beside it.
type batchGate struct {
	armed atomic.Bool
	held  chan chan struct{}
	mu    sync.Mutex
	open  []chan struct{}
}

func (g *batchGate) hold() {
	if !g.armed.CompareAndSwap(true, false) {
		return
	}
	open := make(chan struct{})
	g.mu.Lock()
	g.open = append(g.open, open)
	g.mu.Unlock()
	g.held <- open
	<-open
}

func (g *batchGate) letAllGo() {
	g.mu.Lock()
	defer g.mu.Unlock()
	for _, o := range g.open {
		select {
		case <-o:
		default:
			close(o)
		}
	}
}

// waitPath waits for path to exist, while the child (done) runs.
func waitPath(t *testing.T, done <-chan error, out *bytes.Buffer, path, what string) {
	t.Helper()
	for {
		if _, err := os.Stat(path); err == nil {
			return
		}
		select {
		case err := <-done:
			t.Fatalf("hug mem index --rebuild ended while the test waited for %s (%s): %v: %s", what, filepath.Base(path), err, out.String())
		case <-time.After(10 * time.Millisecond):
		}
	}
}

// Check 1: a full rebuild runs in one process while another remembers and
// searches, and neither waits for it. Judged by order (5tnm5e), not by how
// long each took: before each remember and search the rebuild is held
// inside its build, one of its embed calls kept unanswered, and both finish
// before that call is let go. A remember that waited for the rebuild would
// never finish (a hang is go test's timeout); one that waits on the live
// write turn is named at once, since the rebuild must not hold it while it
// builds. After the swap, the new generation has every memory remembered
// during the build.
func TestRebuildBesideRememberAndSearch(t *testing.T) {
	childEntry()
	if testing.Short() {
		t.Skip("spawns processes and a rebuild")
	}
	if raceEnabled {
		t.Skip("judged without -race: a child hug takes ~2 s to start under the race detector")
	}
	memHome(t)
	gate := &batchGate{held: make(chan chan struct{}, 1)}
	bowEmbedderWith(t, nil, gate.hold)
	// After the server's Close, so it runs first: a held call returns and
	// Close does not wait on it.
	t.Cleanup(gate.letAllGo)
	seedNative(t, 600, "bulk")
	if out, errOut, code := runCLI(t, "", "index"); code != 0 {
		t.Fatalf("hug mem index: exit %d: %s%s", code, out, errOut)
	}
	g0 := currentIndex(t)
	// The rebuild re-embeds nothing it can copy: a new pipeline makes it
	// embed everything, 600 memories in batches of 32.
	cfg, _ := config.Load()
	cfg.EmbedModel = "fake-bow-2"
	if err := config.Save(cfg); err != nil {
		t.Fatal(err)
	}
	// From here the first batch call is the rebuild's: nothing else embeds.
	gate.armed.Store(true)
	rb := indexChild("TestRebuildBesideRememberAndSearch", "index", "--rebuild")
	var rbOut bytes.Buffer
	rb.Stdout, rb.Stderr = &rbOut, &rbOut
	if err := rb.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { rb.Process.Kill() })
	done := make(chan error, 1)
	go func() { done <- rb.Wait() }()
	var remembered []string
	const rounds = 3
	for i := 0; i < rounds; i++ {
		gate.armed.Store(true)
		var open chan struct{}
		select {
		case open = <-gate.held:
		case err := <-done:
			t.Fatalf("hug mem index --rebuild ended before round %d of %d held it in its build: %v: %s", i+1, rounds, err, rbOut.String())
		}
		if i == 0 {
			news, _ := filepath.Glob(filepath.Join(config.DataDir(), "index-*.db.new"))
			t.Logf("CHECK1 rebuild held in its build, writing %v beside %s", news, g0)
		}
		// The rebuild is in its build: the live write turn is free, or a
		// remember would wait for the whole build.
		release, free, err := flock.TryAcquire(config.DBPath() + ".write.lock")
		if err != nil {
			t.Fatal(err)
		}
		if !free {
			h, _ := store.TurnHolder(config.DBPath())
			t.Fatalf("round %d: the rebuild, held in its build, holds the live write turn (%s): a remember would wait for the whole build", i+1, h)
		}
		release()
		r0 := time.Now()
		out, err := indexChild("TestRebuildBesideRememberAndSearch", "remember", "--new-reason", "a distinct test memory",
			fmt.Sprintf("1qe1xk kestrel firmware handshake rule number %d during a rebuild", i)).CombinedOutput()
		dr := time.Since(r0)
		if err != nil {
			t.Fatalf("remember %d during the rebuild: %v: %s", i, err, out)
		}
		f := strings.Fields(string(out))
		if len(f) < 2 || f[0] != "remembered" {
			t.Fatalf("remember %d: %q", i, out)
		}
		remembered = append(remembered, f[1])
		s0 := time.Now()
		out, err = indexChild("TestRebuildBesideRememberAndSearch", "search", "--all", "-n", "3", "quartz harbor ledger").CombinedOutput()
		ds := time.Since(s0)
		if err != nil || !strings.Contains(string(out), "bulk") {
			t.Fatalf("search %d during the rebuild: %v: %s", i, err, out)
		}
		// Both finished while the rebuild's call was still held.
		select {
		case err := <-done:
			t.Fatalf("hug mem index --rebuild ended while its embed call was held: %v: %s", err, rbOut.String())
		default:
		}
		t.Logf("CHECK1 with the rebuild held in its build: remember %d took %s, search %s", i, dr.Round(time.Millisecond), ds.Round(time.Millisecond))
		close(open)
	}
	if err := <-done; err != nil {
		t.Fatalf("hug mem index --rebuild: %v: %s", err, rbOut.String())
	}
	g1 := currentIndex(t)
	if g1 == g0 {
		t.Fatalf("after the rebuild index.current still names %s: %s", g0, rbOut.String())
	}
	ix := readOnly(t, filepath.Join(config.DataDir(), g1))
	for _, sid := range remembered {
		var active int
		if err := ix.QueryRow(`SELECT active FROM units WHERE sid=?`, sid).Scan(&active); err != nil || active != 1 {
			t.Errorf("%s remembered during the rebuild is not an active unit of %s: %v", sid, g1, err)
		}
	}
	var units int
	ix.QueryRow(`SELECT count(*) FROM units WHERE active=1`).Scan(&units)
	if units != 600+len(remembered) {
		t.Errorf("%s has %d active units, want %d", g1, units, 600+len(remembered))
	}
	t.Logf("CHECK1 %d remembers and %d searches with the rebuild held in its build; %s swapped in for %s with %d active units", len(remembered), len(remembered), g1, g0, units)
}

// Check 2: a rebuild killed mid-way (SIGKILL, not a timeout) leaves the old
// generation in use, unchanged; the next run deletes the half-built file
// and starts clean (mutant b: it must not open the leftover).
func TestRebuildKilledLeavesOldIndex(t *testing.T) {
	childEntry()
	if testing.Short() {
		t.Skip("spawns a rebuild and kills it")
	}
	memHome(t)
	bowEmbedder(t, nil, 150*time.Millisecond)
	seedNative(t, 300, "bulk")
	if out, errOut, code := runCLI(t, "", "index"); code != 0 {
		t.Fatalf("hug mem index: exit %d: %s%s", code, out, errOut)
	}
	g0 := currentIndex(t)
	before, _, _ := runCLI(t, "", "search", "--all", "--json", "quartz harbor ledger")
	cfg, _ := config.Load()
	cfg.EmbedModel = "fake-bow-2"
	if err := config.Save(cfg); err != nil {
		t.Fatal(err)
	}
	rb := indexChild("TestRebuildKilledLeavesOldIndex", "index", "--rebuild")
	// The child stops where its new file has no journal or lock yet, as a
	// slow runner does (CI 48397417512: ubuntu -race, GOMAXPROCS=1), until
	// a byte arrives on its stdin (4qxnpt).
	paused := filepath.Join(t.TempDir(), "build-paused")
	rb.Env = append(rb.Env, "HUG_TEST_BUILD_PAUSE="+paused)
	release, err := rb.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	defer release.Close()
	var rbOut bytes.Buffer
	rb.Stdout, rb.Stderr = &rbOut, &rbOut
	if err := rb.Start(); err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() { done <- rb.Wait() }()
	leftover := waitBuild(t, done, &rbOut)
	// Kill it once it is writing the new file: its pass has taken the
	// build's lock, so the file has company (4qxnpt). Never on a timer: a
	// kill 300 ms after the file appeared landed while it was still bare.
	waitPath(t, done, &rbOut, paused, "the rebuild to stop at its bare file")
	if bare, _ := filepath.Glob(filepath.Join(config.DataDir(), leftover+"*")); len(bare) != 1 {
		t.Fatalf("where the rebuild stopped its file is not bare: %v (want only %s)", bare, leftover)
	}
	if _, err := release.Write([]byte{1}); err != nil {
		t.Fatal(err)
	}
	waitPath(t, done, &rbOut, filepath.Join(config.DataDir(), leftover+".index.lock"), "the rebuild's pass to take its lock")
	if err := rb.Process.Kill(); err != nil {
		t.Fatal(err)
	}
	if err := <-done; err == nil {
		t.Fatalf("the rebuild finished before the kill: %s", rbOut.String())
	}
	if g := currentIndex(t); g != g0 {
		t.Fatalf("after the killed rebuild index.current names %s, want %s", g, g0)
	}
	cfg.EmbedModel = "fake-bow"
	if err := config.Save(cfg); err != nil {
		t.Fatal(err)
	}
	after, errOut, code := runCLI(t, "", "search", "--all", "--json", "quartz harbor ledger")
	if code != 0 || after != before {
		t.Fatalf("search after the killed rebuild differs (exit %d, %s):\n got: %s\nwant: %s", code, errOut, after, before)
	}
	t.Logf("CHECK2 rebuild killed while writing %s; index.current still %s; search unchanged; files: %v", leftover, g0, indexFiles(t))
	// What the dead build left: the file, its journals and its locks.
	dead, _ := filepath.Glob(filepath.Join(config.DataDir(), leftover+"*"))
	var deadNames []string
	for _, f := range dead {
		deadNames = append(deadNames, filepath.Base(f))
	}
	if len(dead) < 2 {
		t.Fatalf("the killed rebuild left %v: want %s with its journal or locks", deadNames, leftover)
	}
	// Starting clean (crab 22:32Z): any open of the store, before any new
	// build, deletes every leftover and keeps reading the old generation.
	if _, errOut, code := runCLI(t, "", "stats"); code != 0 {
		t.Fatalf("hug mem stats after the killed rebuild: exit %d: %s", code, errOut)
	}
	if _, errOut, code := runCLI(t, "", "index"); code != 0 {
		t.Fatalf("hug mem index after the killed rebuild: exit %d: %s", code, errOut)
	}
	for _, f := range dead {
		if _, err := os.Stat(f); err == nil {
			t.Errorf("after the killed rebuild a pass left %s in place (mutant b): a dead build's files must go", filepath.Base(f))
		}
	}
	if g := currentIndex(t); g != g0 {
		t.Fatalf("after the pass index.current names %s, want %s still", g, g0)
	}
	t.Logf("CHECK2 the next pass deleted the dead build's %v; %s still in use", deadNames, g0)
	// A leftover holding a planted row: the next run must not build on it.
	lf := filepath.Join(config.DataDir(), leftover)
	if db, err := sql.Open("sqlite", store.FileURI(lf)); err == nil {
		db.Exec(`CREATE TABLE IF NOT EXISTS planted(x)`)
		db.Close()
	}
	out, errOut, code := runCLI(t, "", "index", "--rebuild")
	if code != 0 {
		t.Fatalf("the next hug mem index --rebuild: exit %d: %s%s", code, out, errOut)
	}
	g1 := currentIndex(t)
	if g1 == g0 {
		t.Fatalf("the next rebuild did not swap: index.current %s", g1)
	}
	if want := strings.TrimSuffix(leftover, ".new"); g1 != want {
		t.Errorf("the next rebuild swapped in %s, want %s: it did not delete the leftover and start clean (mutant b)", g1, want)
	}
	if _, err := os.Stat(lf); err == nil {
		t.Errorf("the next run left %s in place", leftover)
	}
	if _, ok := tablesOf(t, readOnly(t, filepath.Join(config.DataDir(), g1)))["planted"]; ok {
		t.Errorf("%s has the leftover's planted table: the next run built on the half-built file", g1)
	}
	news, _ := filepath.Glob(filepath.Join(config.DataDir(), "index-*.db.new"))
	if len(news) > 0 {
		t.Errorf("after the next rebuild .new files remain: %v", news)
	}
	t.Logf("CHECK2 the next rebuild deleted %s and swapped in %s; files: %v", leftover, g1, indexFiles(t))
}

// mcpLike is a long-running hug: hug mem mcp over pipes, as an agent's MCP
// server runs for hours with its generation open.
type mcpLike struct {
	t   *testing.T
	cmd *exec.Cmd
	in  io.WriteCloser
	out *bufio.Reader
	id  int
}

func startMCPLike(t *testing.T, test string) *mcpLike {
	t.Helper()
	c := indexChild(test, "mcp")
	in, err := c.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	outPipe, err := c.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	c.Stderr = os.Stderr
	if err := c.Start(); err != nil {
		t.Fatal(err)
	}
	m := &mcpLike{t: t, cmd: c, in: in, out: bufio.NewReader(outPipe)}
	t.Cleanup(func() { m.close() })
	m.call("initialize", map[string]any{"protocolVersion": "2025-06-18", "capabilities": map[string]any{}, "clientInfo": map[string]any{"name": "test", "version": "1"}})
	fmt.Fprintln(m.in, `{"jsonrpc":"2.0","method":"notifications/initialized"}`)
	return m
}

func (m *mcpLike) call(method string, params any) map[string]any {
	m.t.Helper()
	m.id++
	b, _ := json.Marshal(map[string]any{"jsonrpc": "2.0", "id": m.id, "method": method, "params": params})
	if _, err := m.in.Write(append(b, '\n')); err != nil {
		m.t.Fatal(err)
	}
	for {
		line, err := m.out.ReadBytes('\n')
		if err != nil {
			m.t.Fatalf("mcp %s: %v", method, err)
		}
		var r map[string]any
		if json.Unmarshal(line, &r) != nil {
			continue
		}
		if id, ok := r["id"].(float64); ok && int(id) == m.id {
			return r
		}
	}
}

// tool calls a memory tool and returns its text.
func (m *mcpLike) tool(name string, args map[string]any) string {
	m.t.Helper()
	r := m.call("tools/call", map[string]any{"name": name, "arguments": args})
	b, _ := json.Marshal(r)
	return string(b)
}

func (m *mcpLike) close() {
	if m.cmd.Process == nil || m.cmd.ProcessState != nil {
		return
	}
	m.in.Close()
	done := make(chan struct{})
	go func() { m.cmd.Wait(); close(done) }()
	select {
	case <-done:
	case <-time.After(10 * time.Second):
		m.cmd.Process.Kill()
		<-done
	}
}

// Ruling 1b and mutant g: a reader keeps the generation it opened across a
// swap and reads correct results from it; that generation is deleted only
// after the reader closes, and never while it holds it.
func TestReaderKeepsItsGenerationAcrossSwap(t *testing.T) {
	childEntry()
	if testing.Short() {
		t.Skip("spawns a hug mcp")
	}
	home := memHome(t)
	seedNative(t, 40, "kept")
	if out, errOut, code := runCLI(t, "", "index"); code != 0 {
		t.Fatalf("hug mem index: exit %d: %s%s", code, out, errOut)
	}
	g0 := currentIndex(t)
	m := startMCPLike(t, "TestReaderKeepsItsGenerationAcrossSwap")
	first := m.tool("memory_search", map[string]any{"query": "quartz harbor ledger", "cwd": home})
	if !strings.Contains(first, "kept") {
		t.Fatalf("mcp search before the swap: %s", first)
	}
	use := filepath.Join(config.DataDir(), g0+".use")
	if rel, free, err := flock.TryAcquire(use); err != nil || free {
		if free {
			rel()
		}
		t.Fatalf("with hug mcp reading %s, an exclusive lock on %s was free (err %v): Open does not hold it (mutant f)", g0, filepath.Base(use), err)
	}
	if out, errOut, code := runCLI(t, "", "index", "--rebuild"); code != 0 {
		t.Fatalf("hug mem index --rebuild: exit %d: %s%s", code, out, errOut)
	}
	g1 := currentIndex(t)
	if g1 == g0 {
		t.Fatalf("index.current still %s after the rebuild", g0)
	}
	// The cleanup runs at every pass start; one more pass while the
	// reader holds g0 must leave it.
	if _, errOut, code := runCLI(t, "", "index"); code != 0 {
		t.Fatalf("hug mem index: exit %d: %s", code, errOut)
	}
	if _, err := os.Stat(filepath.Join(config.DataDir(), g0)); err != nil {
		t.Fatalf("%s was deleted while hug mcp held it: %v (files %v)", g0, err, indexFiles(t))
	}
	again := m.tool("memory_search", map[string]any{"query": "quartz harbor ledger", "cwd": home})
	if !strings.Contains(again, "kept") {
		t.Fatalf("mcp search after the swap: %s", again)
	}
	m.close()
	if _, errOut, code := runCLI(t, "", "index"); code != 0 {
		t.Fatalf("hug mem index: exit %d: %s", code, errOut)
	}
	if _, err := os.Stat(filepath.Join(config.DataDir(), g0)); err == nil {
		t.Errorf("%s still exists after its reader closed and a pass ran: files %v", g0, indexFiles(t))
	}
	t.Logf("SWAP reader held %s across the swap to %s; deleted after it closed; files: %v", g0, g1, indexFiles(t))
}

// Ruling 4: two processes, one long-running (hug mcp) and one CLI, start in
// both orders on a moved store, and both read and write. A read-only
// attachment of a WAL file needs its -shm; this says whether hug can rely
// on which process opened first.
func TestTwoProcessesEitherOrder(t *testing.T) {
	childEntry()
	if testing.Short() {
		t.Skip("spawns a hug mcp")
	}
	for _, mcpFirst := range []bool{true, false} {
		name := "cli-first"
		if mcpFirst {
			name = "mcp-first"
		}
		t.Run(name, func(t *testing.T) {
			home := memHome(t)
			v136Store(t)
			var m *mcpLike
			if mcpFirst {
				m = startMCPLike(t, "TestTwoProcessesEitherOrder")
				m.tool("memory_stats", map[string]any{})
			}
			out, errOut, code := runCLI(t, "", "remember", "--new-reason", "test", "1qe1xk either order cli note quartz")
			if code != 0 {
				t.Fatalf("%s: cli remember: exit %d: %s%s", name, code, out, errOut)
			}
			if !mcpFirst {
				m = startMCPLike(t, "TestTwoProcessesEitherOrder")
			}
			r := m.tool("memory_remember", map[string]any{"content": "1qe1xk either order mcp note quartz", "new_reason": "test", "place": "global", "cwd": home})
			if strings.Contains(r, `"isError":true`) {
				t.Fatalf("%s: mcp remember: %s", name, r)
			}
			if s := m.tool("memory_search", map[string]any{"query": "either order cli note", "cwd": home}); !strings.Contains(s, "either order cli note") {
				t.Errorf("%s: mcp search does not see the cli's memory: %s", name, s)
			}
			out, errOut, code = runCLI(t, "", "search", "--all", "either order mcp note")
			if code != 0 || !strings.Contains(out, "either order mcp note") {
				t.Errorf("%s: cli search does not see the mcp's memory (exit %d): %s%s", name, code, out, errOut)
			}
			currentIndex(t)
			t.Logf("ATTACH %s: both processes wrote and read each other's memory", name)
		})
	}
}

// Ruling 5: forget writes muninn.db and memories.json first and the index
// (the unit inactive) after, in a step of its own. A process killed
// between the two (HUG_TEST_SPLIT_PAUSE stops it there) leaves the unit
// active in the index; the next pass deactivates it.
func TestForgetKilledBetweenFilesNextPassDeactivates(t *testing.T) {
	childEntry()
	memHome(t)
	v136Store(t)
	sid := lines(t, filepath.Join(v136Dir, "related.txt"))[0]
	if _, errOut, code := runCLI(t, "", "stats"); code != 0 {
		t.Fatalf("hug mem stats: exit %d: %s", code, errOut)
	}
	g := currentIndex(t)
	gap := filepath.Join(t.TempDir(), "gap")
	c := indexChild("TestForgetKilledBetweenFilesNextPassDeactivates", "forget", sid)
	c.Env = append(c.Env, "HUG_TEST_SPLIT_PAUSE="+gap)
	var out bytes.Buffer
	c.Stdout, c.Stderr = &out, &out
	if err := c.Start(); err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() { done <- c.Wait() }()
	killedAtGap(t, c, done, gap, &out)
	var active int
	if err := readOnly(t, filepath.Join(config.DataDir(), g)).QueryRow(`SELECT active FROM units WHERE sid=?`, sid).Scan(&active); err != nil || active != 1 {
		t.Fatalf("killed between the writes, unit %s has active=%d (%v) in %s: the gap is not between the two files", sid, active, err, g)
	}
	if _, errOut, code := runCLI(t, "", "index"); code != 0 {
		t.Fatalf("hug mem index: exit %d: %s", code, errOut)
	}
	if err := readOnly(t, filepath.Join(config.DataDir(), currentIndex(t))).QueryRow(`SELECT active FROM units WHERE sid=?`, sid).Scan(&active); err != nil || active != 0 {
		t.Fatalf("after the next pass, unit %s has active=%d (%v), want 0", sid, active, err)
	}
	t.Logf("SPLIT forget of %s killed between muninn.db and the index; the next pass set it inactive", sid)
}

// killedAtGap waits for a child to reach HUG_TEST_SPLIT_PAUSE's gap and
// kills it there (SIGKILL).
func killedAtGap(t *testing.T, c *exec.Cmd, done <-chan error, gap string, out *bytes.Buffer) {
	t.Helper()
	for {
		if _, err := os.Stat(gap); err == nil {
			break
		}
		select {
		case err := <-done:
			t.Fatalf("the child ended (%v) without stopping between the muninn.db write and the index write: %s", err, out.String())
		case <-time.After(10 * time.Millisecond):
		}
	}
	if err := c.Process.Kill(); err != nil {
		t.Fatal(err)
	}
	<-done
}
