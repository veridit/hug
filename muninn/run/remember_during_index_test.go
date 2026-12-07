package run

import (
	"encoding/json"
	"fmt"
	"hash/fnv"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/veridit/hug/internal/timing"
	"github.com/veridit/hug/muninn/internal/app"
	"github.com/veridit/hug/muninn/internal/config"
	"github.com/veridit/hug/muninn/internal/ingest"
	"github.com/veridit/hug/muninn/internal/store"
)

// t0qap9 check 4: a remember from another process during a full reindex
// succeeds within 5 s. `hug mem index` runs in one child process against
// a fake Ollama whose batch calls are slow, so the pass takes several
// seconds; once it is embedding, `hug mem remember` runs in a second child.
// Before t0qap9 the pass held the write turn from start to end, so the
// remember waited for all of it.
func TestRememberDuringFullReindexSucceedsWithin5s(t *testing.T) {
	if os.Getenv("HUG_CHILD_ARGS") != "" {
		var args []string
		json.Unmarshal([]byte(os.Getenv("HUG_CHILD_ARGS")), &args)
		os.Exit(childMain(args))
	}
	if testing.Short() {
		t.Skip("spawns 2 processes and a multi-second index pass")
	}
	if raceEnabled {
		// The race detector makes each child hug ~2 s to start and run
		// (measured: 1.85-3.3 s per remember, load 30): the 5 s budget then
		// measures the detector. The plain test jobs (macOS, Windows) judge it.
		t.Skip("wall-clock budget: judged without -race")
	}
	timing.Budget(t)
	home := memHome(t)
	t.Setenv("HUG_NO_EMBED", "")
	var batches atomic.Int64
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/tags" {
			w.Write([]byte(`{"models":[]}`))
			return
		}
		var req struct {
			Input []string `json:"input"`
		}
		json.NewDecoder(r.Body).Decode(&req)
		if len(req.Input) > 1 {
			batches.Add(1)
			time.Sleep(120 * time.Millisecond) // the pass's batches: slow
		}
		out := make([][]float32, len(req.Input))
		for i, text := range req.Input {
			v := make([]float32, 32)
			for _, word := range strings.Fields(strings.ToLower(text)) {
				h := fnv.New32a()
				h.Write([]byte(word))
				v[h.Sum32()%32]++
			}
			v[0] += 0.01
			out[i] = v
		}
		json.NewEncoder(w).Encode(map[string]any{"embeddings": out})
	}))
	defer srv.Close()
	cfg, _ := config.Load()
	cfg.Embedder, cfg.OllamaURL, cfg.EmbedModel = "ollama", srv.URL, "fake-slow"
	if err := config.Save(cfg); err != nil {
		t.Fatal(err)
	}
	// 2,000 memories: about 63 slow batches, 7.5 s of embedding.
	const n = 2000
	words := strings.Fields("quartz harbor ledger velvet cobalt meadow lantern orbit saffron tundra beacon marble falcon prism willow ember garnet canyon")
	now := time.Now().UTC()
	mems := make([]ingest.NativeMemory, n)
	for i := range mems {
		var sb strings.Builder
		for j := 0; j < 8; j++ {
			sb.WriteString(words[(i*7+j*j+i/len(words))%len(words)])
			sb.WriteByte(' ')
		}
		fmt.Fprintf(&sb, "note %d", i)
		mems[i] = ingest.NativeMemory{ID: fmt.Sprintf("mem_bulk_%04d", i), Content: sb.String(), Category: "fact", Scope: "global", Active: true, Created: now, Updated: now}
	}
	if err := ingest.SaveNative(app.NativePath(), mems); err != nil {
		t.Fatal(err)
	}
	// Each child samples its stacks (rsb08b): a slow remember shows what
	// it and the pass waited on at the same moments.
	stacks := t.TempDir()
	child := func(args ...string) *exec.Cmd {
		b, _ := json.Marshal(args)
		c := exec.Command(os.Args[0], "-test.run=^TestRememberDuringFullReindexSucceedsWithin5s$")
		c.Env = append(os.Environ(), "HUG_CHILD_ARGS="+string(b), "GOMAXPROCS=1", stacksEnv+"="+stacks)
		return c
	}
	type span struct{ a, b int64 }
	var slow []span
	idx := child("index")
	var idxOut strings.Builder
	idx.Stdout, idx.Stderr = &idxOut, &idxOut
	t0 := time.Now()
	if err := idx.Start(); err != nil {
		t.Fatal(err)
	}
	indexDone := make(chan error, 1)
	go func() { indexDone <- idx.Wait() }()
	// Remember, one after another, from the pass's start until it ends:
	// its sources, embedding and neighbour steps each get some.
	var took []time.Duration
	var outs []string
	var during []int64 // slow batches seen when each remember began
	running := true
	for i := 0; running; i++ {
		seen := batches.Load()
		r0 := time.Now()
		out, err := child("remember", "--new-reason", "a distinct test memory", fmt.Sprintf("t0qap9 kestrel firmware handshake rule number %d during a reindex", i)).CombinedOutput()
		d := time.Since(r0)
		if err != nil {
			t.Fatalf("remember %d during the reindex failed after %s: %v: %s", i, d, err, out)
		}
		outs = append(outs, strings.TrimSpace(string(out)))
		if d > 2*time.Second {
			// After 2 s hug prints who holds the write turn (TurnNotice):
			// a slow remember says whether it waited on the turn or not.
			t.Logf("CHECK4 remember %d took %s (batches %d..%d); its output:\n%s", i, d.Round(time.Millisecond), seen, batches.Load(), out)
			slow = append(slow, span{r0.UnixNano(), r0.Add(d).UnixNano()})
		}
		select {
		case err := <-indexDone:
			if err != nil {
				t.Fatalf("hug mem index: %v: %s", err, idxOut.String())
			}
			running = false
			t.Logf("CHECK4 the remember that saw the pass end took %s", d.Round(time.Millisecond))
		default:
			took, during = append(took, d), append(during, seen)
			// One remember every 400 ms or so: enough to land in every
			// step of the pass, without taking the CPU that tests of other
			// packages running beside this one need (macOS CI runner).
			time.Sleep(300 * time.Millisecond)
		}
		if time.Since(t0) > 3*time.Minute {
			t.Fatal("hug mem index ran over 3 minutes")
		}
	}
	pass := time.Since(t0)
	worst := time.Duration(0)
	for _, d := range took {
		worst = max(worst, d)
	}
	t.Logf("CHECK4 %d remembers finished during a %s full reindex; slowest %s; batches seen at their starts %v; times %v",
		len(took), pass.Round(time.Millisecond), worst.Round(time.Millisecond), during, took)
	if len(slow) > 0 {
		files := readStacks(stacks)
		for _, s := range slow {
			t.Logf("CHECK4 stacks from %.3fs to %.3fs after the pass began (each child's Main span, then each change of its hug goroutines):\n%s",
				float64(s.a-t0.UnixNano())/1e9, float64(s.b-t0.UnixNano())/1e9, stacksBetween(files, s.a, s.b, t0))
		}
	}
	if worst > 5*time.Second {
		t.Fatalf("a remember took %s during a full reindex, want at most 5 s", worst)
	}
	// Some remembers ran before the first slow batch (sources), some while
	// the pass embedded, and the pass itself ran long enough to prove it.
	if len(took) < 3 || during[0] != 0 || during[len(during)-1] < 3 {
		t.Fatalf("remembers did not span the pass: batches seen %v", during)
	}
	// The remembered memory is indexed, with its vector, and a pass finds
	// nothing left to do.
	db, err := store.Open(config.DBPath())
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	var units, vecs, queued int
	db.QueryRow(`SELECT COUNT(*) FROM units u JOIN embeddings e ON e.content_hash=u.content_hash WHERE u.body LIKE '%kestrel firmware handshake%'`).Scan(&vecs)
	db.QueryRow(`SELECT COUNT(*) FROM units WHERE active=1`).Scan(&units)
	db.QueryRow(`SELECT (SELECT COUNT(*) FROM index_pending) + (SELECT COUNT(*) FROM index_deltas)`).Scan(&queued)
	// Each remember stored a new memory or reinforced one stored before.
	stored, reinforced := 0, 0
	for _, o := range outs {
		switch {
		case strings.HasPrefix(o, "remembered ") || strings.Contains(o, "\nremembered "):
			stored++
		case strings.HasPrefix(o, "reinforced ") || strings.Contains(o, "\nreinforced "):
			reinforced++
		default:
			t.Fatalf("remember printed neither: %s", o)
		}
	}
	if units != n+stored || vecs != stored || queued != 0 {
		t.Fatalf("after the reindex: %d active units (want %d), %d remembered memories with a vector (want %d), %d queued index rows (want 0)", units, n+stored, vecs, stored, queued)
	}
	t.Logf("CHECK4 index after the pass: %d active units = %d + %d remembered (%d remembers reinforced one), each with its vector, 0 queued index rows", units, n, stored, reinforced)
	_ = home
}
