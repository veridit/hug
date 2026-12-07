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
// The judge is the write turn's own events (store.TurnTrace) and the save's
// own writes (index.SaveWrite: each row, staging op, swap and chunk of unit
// refreshes, timed from its start to its end). A step looks at its clock
// only between two writes, so in each turn hold of the communities stage:
// every write but the last ended within stepBudget of the first write's
// start (the step's clock starts before it, so this is the looser of the
// two), and the hold has at least one write of the save, so no turn is
// held to compute it. Both are about the order of events, not their
// speed: a loaded runner that slows every write slows the clock's reading
// with it (gwgncy, crab ruling 13:08Z; before, a hold might last at most
// twice the other steps' longest, which a loaded ubuntu runner broke in
// run 47822805307 with a 501 ms swap against 141 ms). With stepBudget at
// 20 ms this store's save needs several steps, so it must also take the
// turn more than once, and swap once.
func TestCommunitySaveHoldsTheTurnOneStepAtATime(t *testing.T) {
	timing.Budget(t)
	const budget = 20 * time.Millisecond
	defer index.SetStepBudget(budget)()
	// 600 memories give about 2,600 concepts, the same graph as 1,500
	// (2,704) with fewer unit rows: 7 holds and over 9,000 save writes at
	// 20 ms without -race, about 100 holds with it (gwgncy; it was 1,500).
	native, db := communityFixture(t, 600)

	type write struct{ begin, end time.Time }
	type hold struct {
		take, drop time.Time
		writes     []write
		swap       bool
	}
	var mu sync.Mutex
	stage := "sources"
	var cur *hold
	holds := map[string][]*hold{}
	store.TurnTrace = func(e string) {
		mu.Lock()
		defer mu.Unlock()
		switch e {
		case "take":
			cur = &hold{take: time.Now()}
			holds[stage] = append(holds[stage], cur)
		case "drop":
			if cur != nil {
				cur.drop = time.Now()
				cur = nil
			}
		}
	}
	defer func() { store.TurnTrace = nil }()
	index.StageBegins(func(s string) {
		mu.Lock()
		stage = s
		mu.Unlock()
	})
	defer index.StageBegins(nil)
	writesOutside := 0
	index.SaveWrite(func() func() {
		mu.Lock()
		h := cur
		if h == nil {
			writesOutside++
		}
		mu.Unlock()
		b := time.Now()
		return func() {
			e := time.Now()
			if h != nil {
				mu.Lock()
				h.writes = append(h.writes, write{b, e})
				mu.Unlock()
			}
		}
	})
	defer index.SaveWrite(nil)
	// The swap step (bzfx0p, crab check c) is the hold that ends just
	// before its hook runs.
	swaps := 0
	index.SaveStepDone(func(kind string) error {
		mu.Lock()
		defer mu.Unlock()
		if kind == "swap" {
			swaps++
			if cs := holds["communities"]; len(cs) > 0 {
				cs[len(cs)-1].swap = true
			}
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
	comm := holds["communities"]
	var longest, longestWrite, longestFirstToLast time.Duration
	nwrites := 0
	for _, h := range comm {
		longest = max(longest, h.drop.Sub(h.take))
		nwrites += len(h.writes)
		for _, w := range h.writes {
			longestWrite = max(longestWrite, w.end.Sub(w.begin))
		}
		if n := len(h.writes); n > 1 {
			longestFirstToLast = max(longestFirstToLast, h.writes[n-2].end.Sub(h.writes[0].begin))
		}
	}
	t.Logf("BZFX0P %d concepts, %d unit community rows; communities: %d turn holds, %d save writes, longest hold %s, longest write %s, longest first write start to last-but-one write end %s (stepBudget %s); other steps: %d+%d holds; %v",
		vertices, unitComms, len(comm), nwrites, longest.Round(time.Microsecond), longestWrite.Round(time.Microsecond),
		longestFirstToLast.Round(time.Microsecond), budget, len(holds["sources"]), len(holds["after"]), st)
	if len(comm) == 0 || len(holds["sources"]) == 0 || len(holds["after"]) == 0 {
		t.Fatalf("a stage took no turn: %d sources, %d communities, %d after", len(holds["sources"]), len(comm), len(holds["after"]))
	}
	if writesOutside != 0 {
		t.Errorf("%d save writes ran without this process holding the write turn", writesOutside)
	}
	if len(comm) < 2 {
		t.Errorf("the communities save took the turn %d time(s) for %d concepts and %d unit community rows: it is not split by stepBudget (%s)",
			len(comm), vertices, unitComms, budget)
	}
	if swaps != 1 {
		t.Errorf("the save swapped its staged tables in %d steps, want 1", swaps)
	}
	for i, h := range comm {
		if h.swap {
			t.Logf("BZFX0P swap step: hold %d of %d, %s, %d write(s)", i+1, len(comm), h.drop.Sub(h.take).Round(time.Microsecond), len(h.writes))
		}
		if len(h.writes) == 0 {
			t.Errorf("communities turn hold %d of %d (%s) wrote nothing of the save: the turn is held while the save is computed",
				i+1, len(comm), h.drop.Sub(h.take).Round(time.Microsecond))
			continue
		}
		first := h.writes[0].begin
		for j, w := range h.writes[:len(h.writes)-1] {
			if d := w.end.Sub(first); d > budget {
				t.Errorf("communities turn hold %d of %d went on after its write %d of %d ended %s after the first began, past stepBudget %s: the step does not stop at its budget",
					i+1, len(comm), j+1, len(h.writes), d, budget)
				break
			}
		}
	}
}
