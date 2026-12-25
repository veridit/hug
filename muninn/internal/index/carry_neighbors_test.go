package index_test

import (
	"context"
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/veridit/hug/muninn/internal/index"
	"github.com/veridit/hug/muninn/internal/index/indextest"
	"github.com/veridit/hug/muninn/internal/ingest"
	"github.com/veridit/hug/muninn/internal/store"
)

const carryN = 2000

type carryOpts struct {
	pending  bool // live holds unfinished neighbour work for some units
	otherPip bool // live's vectors come from another model
}

func carryText(r *rand.Rand) string {
	w := make([]string, 12)
	for i := range w {
		w[i] = fmt.Sprintf("w%d", r.Intn(300))
	}
	return strings.Join(w, " ")
}

// carryMigration builds a live index of carryN synthetic memories, changes,
// adds, retires and removes some in memories.json (the live index does not
// know), migrates, changes the same kinds of memory again between the seed
// and the switch, and returns the files index and the lists planned.
func carryMigration(t *testing.T, o carryOpts) (*store.DB, int) {
	t.Helper()
	ctx := context.Background()
	r := rand.New(rand.NewSource(7))
	dir := t.TempDir()
	native := filepath.Join(dir, "memories.json")
	now := time.Now().UTC()
	mem := func(i int, text string) ingest.NativeMemory {
		return ingest.NativeMemory{ID: fmt.Sprintf("mem_%016x", i), Active: true, Scope: "carry", Category: "fact", Content: text, Created: now, Updated: now}
	}
	var mems []ingest.NativeMemory
	for i := 0; i < carryN; i++ {
		mems = append(mems, mem(i, carryText(r)))
	}
	if err := ingest.SaveNative(native, mems); err != nil {
		t.Fatal(err)
	}
	live, err := store.Open(filepath.Join(dir, "muninn.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer live.Close()
	ix := &index.Indexer{DB: live, Embedder: bowEmbedder{}}
	if _, err := ix.Run(ctx, index.Options{NativePath: native}); err != nil {
		t.Fatal(err)
	}
	var lists int
	if err := live.QueryRow(`SELECT count(DISTINCT unit_id) FROM neighbors`).Scan(&lists); err != nil || lists < carryN-10 {
		t.Fatalf("live index has %d lists (%v), want about %d", lists, err, carryN)
	}
	if o.pending {
		// Unfinished work: units 100..109 are queued and their lists are stale.
		for id := 100; id < 110; id++ {
			if _, err := live.Exec(`INSERT INTO index_pending(unit_id, removed) VALUES(?,0)`, id); err != nil {
				t.Fatal(err)
			}
		}
		if _, err := live.Exec(`UPDATE neighbors SET sim=0.123 WHERE unit_id BETWEEN 100 AND 109`); err != nil {
			t.Fatal(err)
		}
	}
	if o.otherPip {
		if _, err := live.Exec(`UPDATE index_meta SET value='another-model' WHERE key='pipeline_hash'`); err != nil {
			t.Fatal(err)
		}
	}
	// Drift the live index does not know: 3 changed, 3 added, 2 retired, 2 removed.
	mems[200].Content = carryText(r)
	mems[201].Content = carryText(r)
	mems[202].Content = mems[203].Content // a text whose vector exists: only the hash tells it changed
	mems[300].Active, mems[301].Active = false, false
	// Changed here, restored between the seed and the switch: the list the
	// pass computes for the first text must not be taken for the carried one.
	back := mems[800].Content
	mems[800].Content = carryText(r)
	mems = append(mems[:400], mems[402:]...)
	for i := carryN; i < carryN+3; i++ {
		mems = append(mems, mem(i, carryText(r)))
	}
	if err := ingest.SaveNative(native, mems); err != nil {
		t.Fatal(err)
	}
	fs := ingest.FileStore{Root: filepath.Join(dir, "memories")}
	planned := 0
	index.SetPlannedLists(func(n int) { planned += n })
	index.SetBeforeFinish(func() {
		// Between the seed and the switch: changed, retired and added (a file
		// deleted here leaves its list behind, with or without carrying: pruned
		// sources keep their edges, pipeline.go removeSources).
		for _, i := range []int{500, 501, 502} {
			m, err := fs.Read(fmt.Sprintf("mem_%016x", i))
			if err != nil {
				t.Fatal(err)
			}
			m.Content = carryText(r)
			if err := fs.WriteJournaled(m); err != nil {
				t.Fatal(err)
			}
		}
		m800, err := fs.Read(fmt.Sprintf("mem_%016x", 800))
		if err != nil {
			t.Fatal(err)
		}
		m800.Content = back
		if err := fs.WriteJournaled(m800); err != nil {
			t.Fatal(err)
		}
		for _, i := range []int{600, 601} {
			m, _ := fs.Read(fmt.Sprintf("mem_%016x", i))
			m.Active = false
			if err := fs.WriteJournaled(m); err != nil {
				t.Fatal(err)
			}
		}
		for i := carryN + 10; i < carryN+13; i++ {
			if err := fs.WriteJournaled(mem(i, carryText(r))); err != nil {
				t.Fatal(err)
			}
		}
	})
	defer index.SetBeforeFinish(nil)
	defer index.SetPlannedLists(nil)
	tmpl := &index.Indexer{Embedder: bowEmbedder{}}
	index.ControlledGraphOrder(tmpl)
	if _, err := ingest.MigrateToFilesWith(native, func() error {
		_, _, err := index.BuildFilesIndex(ctx, live, tmpl, fs, index.Options{NativePath: native})
		return err
	}); err != nil {
		t.Fatal(err)
	}
	live.Close()
	after, err := store.Open(live.Path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { after.Close() })
	if !strings.HasPrefix(after.Generation(), "files.") {
		t.Fatalf("the migrated store reads %q", after.Generation())
	}
	// Every step changed something: the late edits reached the switched index.
	var body string
	var added int
	after.QueryRow(`SELECT body FROM units WHERE key='mem_0000000000000320'`).Scan(&body)
	after.QueryRow(`SELECT count(*) FROM units WHERE key IN ('mem_00000000000007da','mem_00000000000007db','mem_00000000000007dc')`).Scan(&added)
	if !strings.Contains(body, back) || added != 3 {
		t.Fatalf("the edits between the seed and the switch did not arrive: restored text %v, %d of 3 late memories", strings.Contains(body, back), added)
	}
	return after, planned
}

// exj7gq: the migration carries the neighbour lists of units that did not
// change, and the carried graph equals one built from scratch.
func TestMigrationCarriesNeighbourListsAndEqualsAFromScratchGraph(t *testing.T) {
	db, planned := carryMigration(t, carryOpts{})
	indextest.CheckNeighbors(t, db, 0)
	if planned >= carryN/2 {
		t.Errorf("%d neighbour lists planned for %d memories, 20 of which changed: want fewer than %d (the rest is carried)", planned, carryN, carryN/2)
	}
}

// A unit whose live neighbour work was unfinished carries nothing: its stale
// list is computed again.
func TestMigrationCarriesNothingForUnitsWithPendingWork(t *testing.T) {
	db, planned := carryMigration(t, carryOpts{pending: true})
	indextest.CheckNeighbors(t, db, 0)
	if planned >= carryN/2 || planned < 10 {
		t.Errorf("%d lists planned, want between 10 and %d", planned, carryN/2)
	}
}

// Vectors of another model: nothing is carried, every list is computed.
func TestMigrationCarriesNothingWhenThePipelineDiffers(t *testing.T) {
	db, planned := carryMigration(t, carryOpts{otherPip: true})
	indextest.CheckNeighbors(t, db, 0)
	if planned < carryN-20 {
		t.Errorf("%d lists planned, want at least %d (all)", planned, carryN-20)
	}
}

// 9qktw9: a memory file deleted after the switch is pruned with its unit;
// its own list goes and the lists that named it are refilled, so the graph
// equals one built from scratch.
func TestDeletedMemoryFileDetachesItsEdges(t *testing.T) {
	ctx := context.Background()
	db, _ := carryMigration(t, carryOpts{})
	fs := ingest.FileStore{Root: filepath.Join(filepath.Dir(db.Path), "memories")}
	var named int
	if err := db.QueryRow(`SELECT count(*) FROM neighbors WHERE nbr_id=(SELECT id FROM units WHERE key=?)`, "mem_0000000000000100").Scan(&named); err != nil || named == 0 {
		t.Fatalf("no list names the memory to delete (%d, %v): the test changes nothing", named, err)
	}
	p, err := fs.Path("mem_0000000000000100")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(p); err != nil {
		t.Fatal(err)
	}
	ix := &index.Indexer{DB: db, Embedder: bowEmbedder{}}
	st, err := ix.Run(ctx, index.Options{FilesRoot: fs.Root})
	if err != nil {
		t.Fatal(err)
	}
	if st.Removed != 1 {
		t.Fatalf("the pass removed %d units, want 1", st.Removed)
	}
	indextest.CheckNeighbors(t, db, 0)
}
