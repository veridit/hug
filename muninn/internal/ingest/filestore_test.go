package ingest

import (
	"bytes"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/veridit/hug/muninn/internal/shortid"
	"github.com/veridit/hug/muninn/internal/trigger"
)

func fsMem(id, content string) NativeMemory {
	t := time.Date(2026, 12, 1, 10, 0, 0, 123, time.UTC)
	return NativeMemory{ID: id, SID: "abcdef", Content: content, Category: "fact", Type: "rule", Tags: []string{"a", "b"},
		Scope: "global", Active: true, Strength: 2, Created: t, Updated: t.Add(time.Hour), Origin: "engram:x",
		Holds: "until 2027-01-01", Trigger: &trigger.Trigger{When: "editing go"}, CaptureEvents: []string{"r1"}}
}

func TestFileStorePathIsHashFolderAndID(t *testing.T) {
	s := FileStore{Root: t.TempDir()}
	got, err := s.Path("mem_0123456789abcdef")
	if err != nil {
		t.Fatal(err)
	}
	want := filepath.Join(s.Root, shortid.Full("mem_0123456789abcdef")[:2], "mem_0123456789abcdef.md")
	if got != want {
		t.Fatalf("path %q, want %q", got, want)
	}
}

func TestFileStoreRefusesBadIDs(t *testing.T) {
	s := FileStore{Root: t.TempDir()}
	if _, err := s.Path("Mem_ok-1"); err != nil {
		t.Fatalf("a good id is refused: %v", err)
	}
	for _, id := range []string{"", "../x", "a/b", "a b", "a.b", `a\b`, "a\x00b", "é"} {
		if _, err := s.Path(id); err == nil {
			t.Errorf("Path(%q) accepted", id)
		}
		if err := s.Write(fsMem(id, "x")); err == nil {
			t.Errorf("Write(%q) accepted", id)
		}
	}
}

func TestFileStoreRoundTripKeepsEveryField(t *testing.T) {
	s := FileStore{Root: t.TempDir()}
	for name, content := range map[string]string{
		"plain":      "hello",
		"crlf":       "a\r\nb\r\n",
		"nofinalnl":  "no newline at the end",
		"finalnl":    "ends with newline\n",
		"fence":      "before\n---\nafter\n---",
		"fencestart": "---\n{\"id\":\"evil\"}\n---\nx",
		"empty":      "",
		"unicode":    "ø æ å \u2028 \"quoted\" \\ back",
	} {
		m := fsMem("mem_"+name, content)
		if err := s.Write(m); err != nil {
			t.Fatalf("%s: write: %v", name, err)
		}
		got, err := s.Read(m.ID)
		if err != nil {
			t.Fatalf("%s: read: %v", name, err)
		}
		if !reflect.DeepEqual(got, m) {
			t.Errorf("%s: read back differs:\n got %+v\nwant %+v", name, got, m)
		}
	}
}

func TestFileStoreFormatOneFieldPerLineContentVerbatim(t *testing.T) {
	s := FileStore{Root: t.TempDir()}
	m := fsMem("mem_fmt", "line one\nline two")
	if err := s.Write(m); err != nil {
		t.Fatal(err)
	}
	p, _ := s.Path(m.ID)
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.HasPrefix(b, []byte("---\n{\n")) || !bytes.HasSuffix(b, []byte("\n}\n---\nline one\nline two")) {
		t.Fatalf("shape:\n%s", b)
	}
	head := strings.SplitN(string(b), "\n}\n---\n", 2)[0]
	if strings.Contains(head, "line one") {
		t.Fatalf("content is in the front matter:\n%s", head)
	}
	for _, l := range strings.Split(head, "\n")[2:] {
		if !strings.HasPrefix(l, "  \"") {
			t.Errorf("front matter line is not one field: %q", l)
		}
	}
}

func TestFileStoreUnknownFieldsSurviveARewrite(t *testing.T) {
	s := FileStore{Root: t.TempDir()}
	m := fsMem("mem_unk", "text")
	p, _ := s.Path(m.ID)
	if err := os.MkdirAll(filepath.Dir(p), 0o700); err != nil {
		t.Fatal(err)
	}
	raw := "---\n{\n  \"id\": \"mem_unk\",\n  \"future_field\": {\"k\": [1, 2]},\n  \"active\": true\n}\n---\ntext"
	if err := os.WriteFile(p, []byte(raw), 0o600); err != nil {
		t.Fatal(err)
	}
	m.Content = "edited"
	if err := s.Write(m); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(p)
	if !strings.Contains(string(b), `"future_field": {"k"`) {
		t.Fatalf("unknown field lost:\n%s", b)
	}
	if got, err := s.Read(m.ID); err != nil || got.Content != "edited" {
		t.Fatalf("read after rewrite: %v %q", err, got.Content)
	}
}

func TestFileStoreEditKeepsPathAndLeavesNoTemp(t *testing.T) {
	s := FileStore{Root: t.TempDir()}
	m := fsMem("mem_edit", "v1")
	if err := s.Write(m); err != nil {
		t.Fatal(err)
	}
	before, _ := s.Path(m.ID)
	m.Content, m.Strength, m.Updated = "v2", 9, m.Updated.Add(time.Hour)
	if err := s.Write(m); err != nil {
		t.Fatal(err)
	}
	after, _ := s.Path(m.ID)
	if before != after {
		t.Fatalf("path moved: %q -> %q", before, after)
	}
	ents, _ := os.ReadDir(filepath.Dir(after))
	if len(ents) != 1 || ents[0].Name() != "mem_edit.md" {
		t.Fatalf("folder holds %d entries, want only mem_edit.md: %v", len(ents), ents)
	}
	if got, _ := s.Read(m.ID); got.Content != "v2" || got.Strength != 9 {
		t.Fatalf("edit not stored: %+v", got)
	}
}

func TestFileStoreListReadsAll(t *testing.T) {
	s := FileStore{Root: t.TempDir()}
	for _, id := range []string{"mem_a", "mem_b", "imp_c"} {
		if err := s.Write(fsMem(id, id)); err != nil {
			t.Fatal(err)
		}
	}
	got, err := s.List()
	if err != nil || len(got) != 3 {
		t.Fatalf("List: %d memories, err %v, want 3", len(got), err)
	}
}

// Check 1 of fr2205: a writer stopped just before its rename does not make
// another writer of a different memory wait.
func TestFileStoreDifferentMemoriesDoNotWaitForEachOther(t *testing.T) {
	s := FileStore{Root: t.TempDir()}
	inA, release := make(chan struct{}), make(chan struct{})
	beforeRename = func(id string) {
		if id == "mem_a" {
			close(inA)
			<-release
		}
	}
	defer func() { beforeRename = func(string) {} }()
	var wg sync.WaitGroup
	wg.Add(1)
	aErr := make(chan error, 1)
	go func() { defer wg.Done(); aErr <- s.Write(fsMem("mem_a", "a")) }()
	select {
	case <-inA: // A is inside its write, holding whatever a write holds
	case err := <-aErr:
		t.Fatalf("write A ended without reaching its rename: %v", err)
	}
	done := make(chan error, 1)
	go func() { done <- s.Write(fsMem("mem_b", "b")) }()
	if err := <-done; err != nil { // returns only if B never waits for A
		t.Fatal(err)
	}
	close(release)
	wg.Wait()
	if _, err := s.Read("mem_a"); err != nil {
		t.Fatal(err)
	}
}

func TestFileStoreJournalGenerationTailAndNeverTruncated(t *testing.T) {
	s := FileStore{Root: t.TempDir()}
	if gen, ids, next, err := s.JournalFrom(0); err != nil || gen != "" || len(ids) != 0 || next != 0 {
		t.Fatalf("missing journal: %q %v %d %v", gen, ids, next, err)
	}
	if err := s.AppendJournal("mem_a", "mem_b"); err != nil {
		t.Fatal(err)
	}
	gen, ids, next, err := s.JournalFrom(0)
	if err != nil || gen == "" || !reflect.DeepEqual(ids, []string{"mem_a", "mem_b"}) {
		t.Fatalf("tail: %q %v %v", gen, ids, err)
	}
	if err := s.AppendJournal("mem_c"); err != nil {
		t.Fatal(err)
	}
	gen2, ids2, _, err := s.JournalFrom(next)
	if err != nil || gen2 != gen || !reflect.DeepEqual(ids2, []string{"mem_c"}) {
		t.Fatalf("second tail from %d: %q %v %v (generation was %q)", next, gen2, ids2, err, gen)
	}
	b, _ := os.ReadFile(filepath.Join(s.Root, ".changes"))
	if !strings.HasPrefix(string(b), "gen "+gen+"\n") {
		t.Fatalf("line 1 is not the generation: %q", b)
	}
}

func TestFileStoreTextLockSerializesSameTextOnly(t *testing.T) {
	s := FileStore{Root: t.TempDir()}
	rel, err := s.LockText("global", "fact", "same text")
	if err != nil {
		t.Fatal(err)
	}
	got := make(chan struct{})
	go func() {
		r, err := s.LockText("global", "fact", "same text")
		if err == nil {
			r()
		}
		close(got)
	}()
	other, err := s.LockText("global", "fact", "other text") // must not wait
	if err != nil {
		t.Fatal(err)
	}
	other()
	select {
	case <-got:
		t.Fatal("a second writer of the same text got the lock while the first held it")
	default:
	}
	rel()
	<-got
}

// crab 7: one damaged file is skipped, counted and named; the rest is listed.
func TestFileStoreScanSkipsADamagedFile(t *testing.T) {
	s := FileStore{Root: t.TempDir()}
	for _, id := range []string{"mem_0000000000000001", "mem_0000000000000002", "mem_0000000000000003"} {
		if err := s.Write(fsMem(id, "text "+id)); err != nil {
			t.Fatal(err)
		}
	}
	p, _ := s.Path("mem_0000000000000002")
	if err := os.WriteFile(p, []byte("---\n{not json\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	got, damaged, err := s.Scan()
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || len(damaged) != 1 || damaged[0] != p {
		t.Errorf("scan: %d memories, damaged %v, want 2 and [%s]", len(got), damaged, p)
	}
	if l, err := s.List(); err != nil || len(l) != 2 {
		t.Errorf("List with a damaged file: %d, %v, want 2 and no error", len(l), err)
	}
}
