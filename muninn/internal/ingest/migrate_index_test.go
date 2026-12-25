package ingest

import (
	"errors"
	"os"
	"slices"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/veridit/hug/muninn/internal/store"
)

// fr2205, crab AMEND 4: the index of the files is built after the files are
// verified and before the marker, with no lock, while memories.json still
// serves. An error stops the migration: no marker, memories.json untouched.
func TestMigrateBuildsTheIndexBeforeTheMarker(t *testing.T) {
	native, _ := migFixture(t, 30)
	calls := 0
	rep, err := MigrateToFilesWith(native, func() error {
		calls++
		if fileExists(store.MigratedMarker(strings.TrimSuffix(native, "memories.json"))) {
			t.Error("the marker exists while the index is built")
		}
		if _, err := os.Stat(native); err != nil {
			t.Errorf("memories.json is gone while the index is built: %v", err)
		}
		got, err := FileStore{Root: filesRoot(native)}.List()
		if err != nil || len(got) != 30 {
			t.Errorf("%d files while the index is built (%v), want the 30 copied and verified", len(got), err)
		}
		if release, ok, err := tryLockFile(native + ".lock"); err != nil || !ok {
			t.Errorf("memories.json.lock is held while the index is built (ok=%v err=%v)", ok, err)
		} else {
			release()
		}
		return nil
	})
	if err != nil || calls != 1 || rep.Count != 30 {
		t.Fatalf("calls=%d count=%d err=%v, want one call, 30 memories", calls, rep.Count, err)
	}
}

func TestMigrateStopsWhenTheIndexCannotBeBuilt(t *testing.T) {
	native, _ := migFixture(t, 30)
	orig, _ := os.ReadFile(native)
	_, err := MigrateToFilesWith(native, func() error { return errors.New("disk full") })
	if err == nil || !strings.Contains(err.Error(), "disk full") || !strings.Contains(err.Error(), "fix:") {
		t.Fatalf("error %v, want the cause and a fix: line", err)
	}
	if fileExists(store.MigratedMarker(strings.TrimSuffix(native, "memories.json"))) {
		t.Error("a marker was written although the index was not built")
	}
	if now, _ := os.ReadFile(native); string(now) != string(orig) {
		t.Error("memories.json changed")
	}
	// A second run builds it and finishes.
	if _, err := MigrateToFilesWith(native, func() error { return nil }); err != nil {
		t.Fatalf("the run after the failure: %v", err)
	}
}

// What changes between the index build and the lock is in the journal, so
// the next pass reads those files: the index was built from the snapshot.
func TestMigrateJournalsWhatChangedAfterTheIndexWasBuilt(t *testing.T) {
	native, mems := migFixture(t, 30)
	_, err := MigrateToFilesWith(native, func() error {
		return UpdateNative(native, func(ms []NativeMemory) ([]NativeMemory, bool, error) {
			out := []NativeMemory{}
			for _, m := range ms {
				switch m.ID {
				case mems[1].ID:
					continue
				case mems[2].ID:
					m.Content, m.Updated = "edited after the index", m.Updated.Add(time.Hour)
				}
				out = append(out, m)
			}
			out = append(out, NativeMemory{ID: "mem_00000000000000fe", Content: "added after the index", Active: true, Created: time.Now().UTC(), Updated: time.Now().UTC()})
			return out, true, nil
		})
	})
	if err != nil {
		t.Fatal(err)
	}
	_, ids, _, err := FileStore{Root: filesRoot(native)}.JournalFrom(0)
	if err != nil {
		t.Fatal(err)
	}
	sort.Strings(ids)
	ids = slices.Compact(ids) // WriteJournaled names an id before and after its file
	want := []string{mems[1].ID, mems[2].ID, "mem_00000000000000fe"}
	sort.Strings(want)
	if strings.Join(ids, ",") != strings.Join(want, ",") {
		t.Errorf("journal %v, want %v (forgotten, edited, added since the index build)", ids, want)
	}
}
