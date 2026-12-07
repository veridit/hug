package index_test

import (
	"context"
	"fmt"
	"math/rand"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/veridit/hug/internal/timing"
	"github.com/veridit/hug/muninn/internal/embed"
	"github.com/veridit/hug/muninn/internal/index"
	"github.com/veridit/hug/muninn/internal/ingest"
	"github.com/veridit/hug/muninn/internal/store"
	"github.com/veridit/hug/muninn/internal/testutil"
)

// markEmbedder calls first before its first Embed: the pass has left the
// communities stage (finish: communityStep, then embedSteps).
type markEmbedder struct {
	embed.Embedder
	first func()
	once  sync.Once
}

func (m *markEmbedder) Embed(ctx context.Context, texts []string) ([][]float32, error) {
	m.once.Do(m.first)
	return m.Embedder.Embed(ctx, texts)
}

// communityFixture writes n memories of 14 random words each from a large
// vocabulary: a cold pass makes a concept graph of about 2,700 concepts and
// 15,000 unit community rows, far more than one short step writes.
func communityFixture(t *testing.T, n int) (string, *store.DB) {
	t.Helper()
	dir := t.TempDir()
	db, err := store.Open(filepath.Join(dir, "m.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	native := filepath.Join(dir, "native.json")
	r := rand.New(rand.NewSource(5))
	now := time.Now().UTC()
	mems := make([]ingest.NativeMemory, n)
	for i := range mems {
		var sb strings.Builder
		for j := 0; j < 14; j++ {
			fmt.Fprintf(&sb, "word%c%c%c ", 'a'+r.Intn(26), 'a'+r.Intn(26), 'a'+r.Intn(4))
		}
		mems[i] = ingest.NativeMemory{ID: fmt.Sprintf("mem_%05d", i), Content: sb.String(), Category: "fact", Scope: "global", Active: true, Created: now, Updated: now}
	}
	if err := ingest.SaveNative(native, mems); err != nil {
		t.Fatal(err)
	}
	return native, db
}

// bzfx0p acceptance 1: saving the concept graph never holds hug's write
// turn longer than the other index steps do (stepBudget plus one write).
// rsb08b stress run 47752579797 (macOS): one communityStep save step
// (saveGraph and refreshUnitCommunities in one transaction) held the turn
// 2.8 s while a remember waited 4.4 s.
//
// The judge is the write turn's own events (store.TurnTrace), and the
// yardstick is the same pass's other steps (sources, embed, neighbour
// lists), which stop at stepBudget plus one write: under the same load at
// the same time, a community hold may be at most twice the longest of
// theirs (a ratio: under -race on CI one write alone is ~100 ms, so the
// longest other hold was 130 ms and a community one 144 ms; locally the
// one-step save was 209 ms against 23 ms). With stepBudget at 20 ms this
// store's save needs several steps, so it must also take the turn more
// than once.
func TestCommunitySaveHoldsTheTurnOneStepAtATime(t *testing.T) {
	timing.Budget(t)
	defer index.SetStepBudget(20 * time.Millisecond)()
	native, db := communityFixture(t, 1500)

	var mu sync.Mutex
	stage := "sources"
	var take time.Time
	var takeStage string
	holds := map[string][]time.Duration{}
	store.TurnTrace = func(e string) {
		mu.Lock()
		defer mu.Unlock()
		switch e {
		case "take":
			take, takeStage = time.Now(), stage
		case "drop":
			holds[takeStage] = append(holds[takeStage], time.Since(take))
		}
	}
	defer func() { store.TurnTrace = nil }()
	index.StageBegins(func(s string) {
		mu.Lock()
		stage = s
		mu.Unlock()
	})
	defer index.StageBegins(nil)
	// The swap step (bzfx0p, crab check c) is the hold that ends just
	// before its hook runs.
	swaps := map[int]bool{}
	index.SaveStepDone(func(kind string) error {
		mu.Lock()
		defer mu.Unlock()
		if kind == "swap" {
			swaps[len(holds["communities"])-1] = true
		}
		return nil
	})
	defer index.SaveStepDone(nil)
	em := &markEmbedder{Embedder: &testutil.FakeEmbedder{Dim: 64}, first: func() {
		mu.Lock()
		stage = "after"
		mu.Unlock()
	}}
	ix := &index.Indexer{DB: db, Embedder: em}
	st, err := ix.Run(context.Background(), index.Options{NativePath: native})
	if err != nil {
		t.Fatal(err)
	}
	store.TurnTrace = nil
	var vertices, unitComms int
	db.QueryRow(`SELECT COUNT(*) FROM graph_vertex`).Scan(&vertices)
	db.QueryRow(`SELECT COUNT(*) FROM unit_communities`).Scan(&unitComms)
	longest := func(ds []time.Duration) time.Duration {
		var m time.Duration
		for _, d := range ds {
			m = max(m, d)
		}
		return m
	}
	other := max(longest(holds["sources"]), longest(holds["after"]))
	comm := holds["communities"]
	t.Logf("BZFX0P %d concepts, %d unit community rows; communities: %d turn holds, longest %s; other steps: %d+%d holds, longest %s; %v",
		vertices, unitComms, len(comm), longest(comm).Round(time.Microsecond), len(holds["sources"]), len(holds["after"]),
		other.Round(time.Microsecond), st)
	if len(comm) == 0 || len(holds["sources"]) == 0 || len(holds["after"]) == 0 {
		t.Fatalf("a stage took no turn: %v", holds)
	}
	if len(comm) < 2 {
		t.Errorf("the communities save took the turn %d time(s) for %d concepts and %d unit community rows: it is not split by stepBudget (%s)",
			len(comm), vertices, unitComms, 20*time.Millisecond)
	}
	if len(swaps) != 1 {
		t.Errorf("the save swapped its staged tables in %d steps, want 1 (holds %v)", len(swaps), swaps)
	}
	bound := 2 * other
	for i, d := range comm {
		if swaps[i] {
			t.Logf("BZFX0P swap step: hold %d of %d, %s", i+1, len(comm), d.Round(time.Microsecond))
		}
		if d > bound {
			t.Errorf("communities turn hold %d of %d lasted %s, over twice the other steps' longest %s",
				i+1, len(comm), d.Round(time.Microsecond), other.Round(time.Microsecond))
		}
	}
}
