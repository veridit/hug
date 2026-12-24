package ingest

import (
	"os"
	"path/filepath"
	"sync"
	"testing"

	"github.com/veridit/hug/muninn/internal/shortid"
	"github.com/veridit/hug/muninn/internal/trigger"
)

// fr2205 C2: the write path on a migrated store. Synthetic data only.

func TestRememberOnFilesWritesOneFileAndNoMemoriesJSON(t *testing.T) {
	native, _, s := migrated(t, 4)
	m, reinforced, w, err := RememberWritten(native, Remembering{Content: "a new synthetic fact", Category: "fact", Scope: "global"})
	if err != nil || reinforced {
		t.Fatalf("remember: reinforced=%v err=%v", reinforced, err)
	}
	got, err := s.Read(m.ID)
	if err != nil || got.Content != "a new synthetic fact" || !got.Active || got.SID == "" {
		t.Fatalf("file %v: %+v", err, got)
	}
	if !w.Files || len(w.Changed) != 1 || w.Changed[0].ID != m.ID {
		t.Errorf("Written = files %v changed %d: want files and the one memory", w.Files, len(w.Changed))
	}
	if !journalIDs(t, s)[m.ID] {
		t.Errorf("%s is not in the journal", m.ID)
	}
	if _, err := os.Stat(native); err == nil {
		t.Errorf("remember wrote %s on a migrated store", native)
	}
}

func TestRememberOnFilesReinforcesTheSameText(t *testing.T) {
	native, _, s := migrated(t, 3)
	r := Remembering{Content: "same synthetic text", Category: "fact", Scope: "global"}
	a, _, _, err := RememberWritten(native, r)
	if err != nil {
		t.Fatal(err)
	}
	b, reinforced, w, err := RememberWritten(native, r)
	if err != nil || !reinforced || b.ID != a.ID || b.Strength != 2 {
		t.Fatalf("second: id %s want %s, reinforced %v, strength %d, err %v", b.ID, a.ID, reinforced, b.Strength, err)
	}
	if !w.Files || len(w.Changed) != 1 {
		t.Errorf("reinforce Written changed %d, want 1", len(w.Changed))
	}
	ids, _ := s.IDs()
	if len(ids) != 4 {
		t.Errorf("%d files, want 4 (3 migrated + 1)", len(ids))
	}
}

func TestRememberOnFilesSameTextAtOnceIsOneMemoryReinforced(t *testing.T) {
	native, _, s := migrated(t, 2)
	const n = 6
	var wg sync.WaitGroup
	errs := make(chan error, n)
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, _, _, err := RememberWritten(native, Remembering{Content: "raced synthetic text", Category: "fact", Scope: "global"})
			errs <- err
		}()
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		if err != nil {
			t.Fatal(err)
		}
	}
	all, _ := s.List()
	var found []NativeMemory
	for _, m := range all {
		if m.Content == "raced synthetic text" {
			found = append(found, m)
		}
	}
	if len(found) != 1 || found[0].Strength != n {
		t.Fatalf("%d memories of the raced text (want 1), strength %v (want %d)", len(found), found, n)
	}
}

// The index lags a moment behind a write: the lookup under the text lock must
// still see a memory written a moment ago (crab Q3): index plus journal tail.
func TestRememberOnFilesSeesAWriteTheIndexHasNotConsumed(t *testing.T) {
	native, _, s := migrated(t, 2)
	asked := 0
	fi := &FilesIndex{
		SameText: func(scope, category, content string) ([]string, error) { asked++; return nil, nil },
		Consumed: func() (string, int64) { return "", 0 },
	}
	r := Remembering{Content: "indexed late", Category: "fact", Scope: "global", Files: fi}
	a, _, _, err := RememberWritten(native, r)
	if err != nil {
		t.Fatal(err)
	}
	b, reinforced, _, err := RememberWritten(native, r)
	if err != nil || !reinforced || b.ID != a.ID {
		t.Fatalf("second remember: id %s want %s, reinforced %v, err %v (a duplicate: the lookup missed the write)", b.ID, a.ID, reinforced, err)
	}
	if asked != 2 {
		t.Errorf("the index was asked %d times, want 2", asked)
	}
	if ids, _ := s.IDs(); len(ids) != 3 {
		t.Errorf("%d files, want 3", len(ids))
	}
}

// With an index the lookup never scans the files: it reads the ones it names.
func TestRememberOnFilesUsesTheIndexAndNoScan(t *testing.T) {
	native, mems, _ := migrated(t, 3)
	fi := &FilesIndex{
		SameText: func(scope, category, content string) ([]string, error) {
			if content == mems[0].Content {
				return []string{mems[0].ID}, nil
			}
			return nil, nil
		},
		Consumed: func() (string, int64) { return "", 1 << 40 },
	}
	b, reinforced, _, err := RememberWritten(native, Remembering{Content: mems[0].Content, Category: "fact", Scope: "global", Files: fi})
	if err != nil || !reinforced || b.ID != mems[0].ID {
		t.Fatalf("id %s want %s reinforced %v err %v", b.ID, mems[0].ID, reinforced, err)
	}
}

func TestRememberOnFilesDifferentTextsDoNotWaitForEachOther(t *testing.T) {
	native, _, s := migrated(t, 1)
	unlock, err := s.LockText("global", "fact", "held text")
	if err != nil {
		t.Fatal(err)
	}
	defer unlock()
	// A text whose lock stripe is not the held one: the call returns at once
	// (a wait would hang the test until its timeout).
	for i := 0; ; i++ {
		text := "other text " + string(rune('a'+i))
		if s.textLockName("global", "fact", text) == s.textLockName("global", "fact", "held text") {
			continue
		}
		if _, _, _, err := RememberWritten(native, Remembering{Content: text, Category: "fact", Scope: "global"}); err != nil {
			t.Fatal(err)
		}
		return
	}
}

func TestForgetOnFilesBySidRetiresTheMemoryAndItsTwin(t *testing.T) {
	native, mems, s := migrated(t, 4)
	parent, err := s.Read(mems[0].ID)
	if err != nil {
		t.Fatal(err)
	}
	twin := NativeMemory{ID: "imp_0000000000000001", Content: parent.Content, Category: parent.Category, Scope: parent.Scope,
		Active: true, Origin: "repo:proj/" + parent.ID, Created: parent.Created, Updated: parent.Updated}
	if err := s.WriteJournaled(twin); err != nil {
		t.Fatal(err)
	}
	f, err := ForgetManyChanged(native, []string{parent.SID})
	if err != nil {
		t.Fatal(err)
	}
	if !f.Done[parent.SID] || !f.Files || len(f.Changed) != 2 {
		t.Fatalf("done %v files %v changed %d, want the sid, files, 2 (memory and twin)", f.Done, f.Files, len(f.Changed))
	}
	for _, id := range []string{parent.ID, twin.ID} {
		got, _ := s.Read(id)
		if got.Active {
			t.Errorf("%s is still active", id)
		}
		if !journalIDs(t, s)[id] {
			t.Errorf("%s is not in the journal", id)
		}
	}
	other, _ := s.Read(mems[2].ID)
	if !other.Active {
		t.Errorf("an unrelated memory was retired")
	}
}

func TestForgetOnFilesAnInactiveOrUnknownRefIsNotDone(t *testing.T) {
	native, mems, _ := migrated(t, 4)
	f, err := ForgetManyChanged(native, []string{mems[3].ID, "nosuchid"}) // mems[3] is inactive
	if err != nil {
		t.Fatal(err)
	}
	if len(f.Done) != 0 || len(f.Changed) != 0 {
		t.Errorf("done %v changed %d, want nothing", f.Done, len(f.Changed))
	}
}

func TestForgetOnFilesResolvesThroughTheIndexWithoutAScan(t *testing.T) {
	native, mems, s := migrated(t, 3)
	fi := &FilesIndex{Resolve: func(ref string) ([]string, error) {
		if ref == "viaindex" {
			return []string{mems[0].ID}, nil
		}
		return nil, nil
	}}
	f, err := ForgetManyChangedWith(native, []string{"viaindex"}, fi)
	if err != nil || !f.Done["viaindex"] {
		t.Fatalf("done %v err %v", f.Done, err)
	}
	if got, _ := s.Read(mems[0].ID); got.Active {
		t.Errorf("not retired")
	}
}

func TestReplaceTriggerOnFilesEditsOneFileInPlace(t *testing.T) {
	native, mems, s := migrated(t, 4)
	tr := &trigger.Trigger{When: "synthetic trigger"}
	read, _ := s.Read(mems[0].ID)
	if _, found, _, err := ReplaceTriggerWith(native, "", tr, nil); err != nil || found {
		t.Fatalf("an empty ref found a memory: %v %v", found, err)
	}
	m, found, w, err := ReplaceTriggerWith(native, read.SID, tr, nil)
	if err != nil || !found || !w.Files || len(w.Changed) != 1 {
		t.Fatalf("found %v err %v written %+v", found, err, w)
	}
	got, _ := s.Read(mems[0].ID)
	if got.ID != m.ID || got.Trigger == nil || got.Trigger.When != "synthetic trigger" {
		t.Errorf("file trigger = %+v", got.Trigger)
	}
	if got.Created != read.Created || got.SID != read.SID {
		t.Errorf("created or sid changed: %v %s", got.Created, got.SID)
	}
	if !journalIDs(t, s)[m.ID] {
		t.Errorf("not in the journal")
	}
}

// Item 8: a writer that looked, saw no marker, and takes memories.json.lock
// after the migration switched must write the files, not memories.json.
func TestRememberNoticesTheMarkerThatAppearedBeforeItTookTheLock(t *testing.T) {
	native, _ := migFixture(t, 3)
	legacyBeforeLock = func() {
		legacyBeforeLock = func() {}
		if _, err := MigrateToFiles(native); err != nil {
			t.Error(err)
		}
	}
	defer func() { legacyBeforeLock = func() {} }()
	m, _, w, err := RememberWritten(native, Remembering{Content: "written while switching", Category: "fact", Scope: "global"})
	if err != nil {
		t.Fatal(err)
	}
	s := FileStore{Root: filesRoot(native)}
	if got, err := s.Read(m.ID); err != nil || got.Content != "written while switching" || !w.Files {
		t.Fatalf("not a file: %v %+v files=%v", err, got, w.Files)
	}
	if _, err := os.Stat(native); err == nil {
		t.Errorf("memories.json was written after the switch")
	}
}

// The locks are held where the design says: the text lock from the lookup to
// the write, the id lock around a reinforce's read and write. TryAcquire from
// another descriptor fails while a lock is held (flock is per open file).
func TestRememberOnFilesHoldsTheTextLockOverLookupAndWriteAndTheIdLockOverAReinforce(t *testing.T) {
	native, mems, s := migrated(t, 3)
	held := func(name string) bool {
		release, ok, err := tryLockFile(filepath.Join(s.Root, ".locks", name))
		if err != nil {
			t.Fatal(err)
		}
		if ok {
			release()
		}
		return !ok
	}
	stages := map[string]bool{}
	filesHook = func(stage, id string) {
		stages[stage] = true
		switch stage {
		case "looked":
			if !held(s.textLockName("global", "fact", "locked text")) {
				t.Errorf("the text lock is not held after the lookup")
			}
		case "reinforcing":
			if !held("i-" + shortid.Full(id)[:2] + ".lock") {
				t.Errorf("the id lock of %s is not held while it is reinforced", id)
			}
		}
	}
	defer func() { filesHook = func(string, string) {} }()
	if _, _, _, err := RememberWritten(native, Remembering{Content: "locked text", Category: "fact", Scope: "global"}); err != nil {
		t.Fatal(err)
	}
	if _, reinforced, _, err := RememberWritten(native, Remembering{Content: "locked text", Category: "fact", Scope: "global"}); err != nil || !reinforced {
		t.Fatalf("reinforced %v err %v", reinforced, err)
	}
	if !stages["looked"] || !stages["reinforcing"] {
		t.Errorf("hooks reached: %v", stages)
	}
	_ = mems
}
