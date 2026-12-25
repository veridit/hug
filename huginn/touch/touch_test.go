package touch

import (
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

var t0 = time.Date(2026, 12, 25, 10, 0, 0, 0, time.UTC)

// g7db6z: a touch is one JSON line in the month's file; Read gives it back.
func TestRecordThenReadRoundTrips(t *testing.T) {
	dir := t.TempDir()
	in := Touch{At: t0, Member: "sheep", Session: "s1", SessionFile: "/x/s1.jsonl", Folder: "/p", Board: "/p/.git", Task: "abc123", Cmd: "note"}
	Record(dir, in)
	got, err := Read(dir, t0.AddDate(0, 0, -1), t0.AddDate(0, 0, 1))
	if err != nil || len(got) != 1 || got[0] != in {
		t.Fatalf("Read = %+v, %v; want [%+v]", got, err, in)
	}
	if _, e := os.Stat(filepath.Join(dir, "touches", "2026-12.jsonl")); e != nil {
		t.Fatalf("the month's file: %v", e)
	}
}

// A touch never fails a command: a folder that cannot be written is no panic and no error.
func TestRecordInAnUnwritableFolderIsSilent(t *testing.T) {
	f := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(f, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	Record(filepath.Join(f, "under-a-file"), Touch{At: t0, Task: "abc123", Cmd: "take"})
	Record("", Touch{At: t0, Task: "abc123", Cmd: "take"}) // no data dir: nothing written
}

// Many hug processes append at once: every line stays whole.
func TestParallelAppendsAreAllWholeLines(t *testing.T) {
	dir := t.TempDir()
	var wg sync.WaitGroup
	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			Record(dir, Touch{At: t0, Member: "m", Session: strings.Repeat("s", 300), Task: "abc123", Cmd: "note"})
		}()
	}
	wg.Wait()
	got, err := Read(dir, t0.Add(-time.Hour), t0.Add(time.Hour))
	if err != nil || len(got) != 100 {
		t.Fatalf("Read = %d touches, %v; want 100", len(got), err)
	}
}

// A half line at the end (a killed writer) is skipped, the lines before it read.
func TestAHalfLastLineIsSkipped(t *testing.T) {
	dir := t.TempDir()
	Record(dir, Touch{At: t0, Task: "abc123", Cmd: "take"})
	f, _ := os.OpenFile(filepath.Join(dir, "touches", "2026-12.jsonl"), os.O_APPEND|os.O_WRONLY, 0o644)
	_, _ = f.WriteString(`{"at":"2026-12-25T10:00:0`)
	f.Close()
	got, err := Read(dir, t0.Add(-time.Hour), t0.Add(time.Hour))
	if err != nil || len(got) != 1 {
		t.Fatalf("Read = %d, %v; want the 1 whole line", len(got), err)
	}
}

// Trim: the first touch of a new month's file removes files older than 13 months; none else.
func TestANewMonthTrimsFilesOlderThanThirteenMonths(t *testing.T) {
	dir := t.TempDir()
	d := filepath.Join(dir, "touches")
	if err := os.MkdirAll(d, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, m := range []string{"2025-10", "2025-11", "2025-12", "2026-11"} {
		_ = os.WriteFile(filepath.Join(d, m+".jsonl"), []byte("\n"), 0o644)
	}
	_ = os.WriteFile(filepath.Join(d, "notes.txt"), nil, 0o644)
	Record(dir, Touch{At: t0, Task: "abc123", Cmd: "take"}) // 2026-12 is new: cutoff 2025-11
	for m, want := range map[string]bool{"2025-10": false, "2025-11": true, "2025-12": true, "2026-11": true, "2026-12": true} {
		_, e := os.Stat(filepath.Join(d, m+".jsonl"))
		if (e == nil) != want {
			t.Errorf("%s exists = %v, want %v", m, e == nil, want)
		}
	}
	if _, e := os.Stat(filepath.Join(d, "notes.txt")); e != nil {
		t.Error("a file that is not a month file was removed")
	}
	// A second touch in the same month trims nothing and lists nothing: it is one append.
	_ = os.WriteFile(filepath.Join(d, "2020-01.jsonl"), nil, 0o644)
	Record(dir, Touch{At: t0, Task: "abc123", Cmd: "note"})
	if _, e := os.Stat(filepath.Join(d, "2020-01.jsonl")); e != nil {
		t.Error("an append in an existing month trimmed")
	}
}

// Read spans months and returns touches in time order.
func TestReadSpansMonths(t *testing.T) {
	dir := t.TempDir()
	Record(dir, Touch{At: t0.AddDate(0, -1, 0), Task: "aaaaaa", Cmd: "take"})
	Record(dir, Touch{At: t0, Task: "bbbbbb", Cmd: "take"})
	got, _ := Read(dir, t0.AddDate(0, -2, 0), t0.AddDate(0, 1, 0))
	if len(got) != 2 || got[0].Task != "aaaaaa" || got[1].Task != "bbbbbb" {
		t.Fatalf("Read = %+v", got)
	}
	if got, _ := Read(dir, t0.Add(-time.Hour), t0.Add(time.Hour)); len(got) != 1 {
		t.Fatalf("a window of one hour = %d touches, want 1", len(got))
	}
}
