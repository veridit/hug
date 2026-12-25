package search_test

import (
	"context"
	"errors"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"

	"github.com/veridit/hug/muninn/internal/embed"
	"github.com/veridit/hug/muninn/internal/index"
	"github.com/veridit/hug/muninn/internal/search"
	"github.com/veridit/hug/muninn/internal/store"
	"github.com/veridit/hug/muninn/internal/testutil"
)

// bkeg94-search: the prompt's embedding (a wait for Ollama) starts as soon as
// the hook knows it will search, beside the index pass. Search uses that
// answer when its own query text is the same, and embeds as before when not.

// gated embeds like the fake, counts calls, says when a call has started,
// and holds it until release is closed or the call's context ends.
type gated struct {
	testutil.FakeEmbedder
	network  bool
	fail     bool
	calls    atomic.Int64
	started  chan struct{}
	release  chan struct{}
	finished atomic.Int64
}

func newGated(network bool) *gated {
	return &gated{network: network, started: make(chan struct{}, 8), release: make(chan struct{})}
}

func (g *gated) NetworkBound() bool { return g.network }

func (g *gated) Embed(ctx context.Context, texts []string) ([][]float32, error) {
	defer g.finished.Add(1)
	g.calls.Add(1)
	g.started <- struct{}{}
	select {
	case <-g.release:
	case <-ctx.Done():
		return nil, ctx.Err()
	}
	if g.fail {
		return nil, errors.New("embedder down")
	}
	return g.FakeEmbedder.Embed(ctx, texts)
}

// waitStarted waits for an Embed call to begin. It fails the test, rather than
// hanging, when none does (the five seconds only run out on a failure).
func (g *gated) waitStarted(t *testing.T) {
	t.Helper()
	select {
	case <-g.started:
	case <-time.After(5 * time.Second):
		t.Fatal("no Embed call was started by the prefetch")
	}
}

var _ embed.NetworkBound = (*gated)(nil)

func memoryStore(t *testing.T, g *gated) *store.DB {
	t.Helper()
	db, err := store.Open(filepath.Join(t.TempDir(), "m.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	src, _, _, err := db.Source("native", "/synthetic/m.json")
	if err != nil {
		t.Fatal(err)
	}
	pipeline := index.PipelineHash(g.Model())
	db.SetMeta("pipeline_hash", pipeline)
	for i, body := range []string{"banana pie recipe", "deploys go through staging", "cake and dessert notes", "norwegian reply rule", "pastry shop opening hours"} {
		hash := string(rune('a'+i)) + "hash"
		if _, err := db.UpsertUnit(store.Unit{SID: "s" + hash, Origin: "o" + hash, SourceID: src, Key: "k" + hash, ContentHash: hash, Kind: "memory", Body: body, Scope: "global", Active: true}); err != nil {
			t.Fatal(err)
		}
		v, _ := g.FakeEmbedder.Embed(context.Background(), []string{body})
		if err := db.PutEmbedding(hash, pipeline, len(v[0]), embed.EncodeF32(v[0]), embed.Quantize(v[0]), embed.Sketch(v[0])); err != nil {
			t.Fatal(err)
		}
	}
	return db
}

func searchOptions() search.Options {
	o := search.DefaultOptions()
	o.Limit, o.MinScore, o.Scopes = 5, 0, []string{"global"}
	return o
}

func ids(res []search.Result) []int64 {
	var out []int64
	for _, r := range res {
		out = append(out, r.Unit.ID)
	}
	return out
}

func TestAPrefetchedQueryIsEmbeddedOnceAndBeforeSearchRuns(t *testing.T) {
	ctx := context.Background()
	g := newGated(true)
	db := memoryStore(t, g)
	g.calls.Store(0)
	s := &search.Searcher{DB: db, Embedder: g}
	stop := s.PrefetchQuery(ctx, "banana pie", searchOptions())
	defer stop()
	g.waitStarted(t) // Embed is running before Search was called: that is the overlap
	close(g.release)
	res, err := s.Search(ctx, "banana pie", searchOptions())
	if err != nil {
		t.Fatal(err)
	}
	if n := g.calls.Load(); n != 1 {
		t.Errorf("Embed was called %d times for one prompt, want 1", n)
	}
	plain := newGated(true)
	close(plain.release)
	want, err := (&search.Searcher{DB: db, Embedder: plain}).Search(ctx, "banana pie", searchOptions())
	if err != nil {
		t.Fatal(err)
	}
	if len(res) == 0 || !res[0].SemanticOn {
		t.Fatalf("the semantic arm did not run: the test checks nothing: %+v", res)
	}
	got, w := ids(res), ids(want)
	if len(got) != len(w) {
		t.Fatalf("results differ with a prefetch: %v, without %v", got, w)
	}
	for i := range got {
		if got[i] != w[i] || res[i].Total != want[i].Total {
			t.Errorf("result %d differs with a prefetch: %v/%v, without %v/%v", i, got[i], res[i].Total, w[i], want[i].Total)
		}
	}
}

func TestAPrefetchedVectorIsNotUsedWhenThePipelineMovedOn(t *testing.T) {
	ctx := context.Background()
	g := newGated(true)
	db := memoryStore(t, g)
	g.calls.Store(0)
	close(g.release)
	s := &search.Searcher{DB: db, Embedder: g}
	stop := s.PrefetchQuery(ctx, "banana pie", searchOptions())
	g.waitStarted(t)
	stop() // the prefetch is done: its vector is the old pipeline's
	db.SetMeta("pipeline_hash", "another-pipeline")
	db.SetMeta("pipeline_query_prefix", "older prompt: ")
	if _, err := s.Search(ctx, "banana pie", searchOptions()); err != nil {
		t.Fatal(err)
	}
	if n := g.calls.Load(); n != 2 {
		t.Errorf("Embed was called %d times; the pipeline changed after the prefetch, so Search must embed its own text (want 2)", n)
	}
}

func TestAFailedPrefetchGivesTheSameResultsAsAFailedEmbed(t *testing.T) {
	ctx := context.Background()
	g := newGated(true)
	db := memoryStore(t, g)
	g.fail = true
	close(g.release)
	s := &search.Searcher{DB: db, Embedder: g}
	stop := s.PrefetchQuery(ctx, "banana pie", searchOptions())
	defer stop()
	g.waitStarted(t)
	with, err := s.Search(ctx, "banana pie", searchOptions())
	if err != nil {
		t.Fatal(err)
	}
	g2 := newGated(true)
	g2.fail = true
	close(g2.release)
	without, err := (&search.Searcher{DB: db, Embedder: g2}).Search(ctx, "banana pie", searchOptions())
	if err != nil {
		t.Fatal(err)
	}
	if len(with) == 0 {
		t.Fatalf("keyword-only found nothing: the test checks nothing")
	}
	for _, r := range with {
		if r.SemanticOn {
			t.Errorf("a failed prefetch left the semantic arm on")
		}
	}
	a, b := ids(with), ids(without)
	if len(a) != len(b) {
		t.Fatalf("with prefetch %v, without %v", a, b)
	}
	for i := range a {
		if a[i] != b[i] {
			t.Errorf("order differs: %v vs %v", a, b)
		}
	}
	if n := g.calls.Load(); n != 1 {
		t.Errorf("a failed prefetch was asked again by Search: %d Embed calls, want 1", n)
	}
}

func TestStoppingAPrefetchCancelsItAndWaits(t *testing.T) {
	g := newGated(true)
	db := memoryStore(t, g)
	s := &search.Searcher{DB: db, Embedder: g}
	stop := s.PrefetchQuery(context.Background(), "banana pie", searchOptions())
	g.waitStarted(t) // blocked in Embed, never released
	stop()
	if g.finished.Load() != 1 {
		t.Errorf("stop returned while the embed call was still running")
	}
	stop() // twice is fine
}

func TestAnEmbedderThatComputesInProcessIsNotPrefetched(t *testing.T) {
	ctx := context.Background()
	g := newGated(false)
	db := memoryStore(t, g)
	g.calls.Store(0)
	close(g.release)
	s := &search.Searcher{DB: db, Embedder: g}
	stop := s.PrefetchQuery(ctx, "banana pie", searchOptions())
	stop()
	if n := g.calls.Load(); n != 0 {
		t.Errorf("an in-process embedder was started beside the pass: %d calls", n)
	}
	if _, err := s.Search(ctx, "banana pie", searchOptions()); err != nil {
		t.Fatal(err)
	}
	if n := g.calls.Load(); n != 1 {
		t.Errorf("Search embedded %d times, want 1", n)
	}
}

func TestABlankQueryIsNotPrefetched(t *testing.T) {
	g := newGated(true)
	db := memoryStore(t, g)
	g.calls.Store(0)
	s := &search.Searcher{DB: db, Embedder: g}
	s.PrefetchQuery(context.Background(), "   ", searchOptions())()
	if n := g.calls.Load(); n != 0 {
		t.Errorf("a blank query was sent to the embedder: %d calls", n)
	}
}
