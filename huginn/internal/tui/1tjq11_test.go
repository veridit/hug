package tui

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/veridit/hug/huginn/internal/task"
)

// 1tjq11 (Jørgen 2026-11-22 21:37Z, 21:49Z): on a big task's page every
// key took most of a second (p39w4a in Seid, 668 KB and 759 notes: one j
// p50 769 ms). A key on the page answers within 50 ms, on a generated
// task as big: about 700 KB with 750 notes, ids, task:ID links and file
// names in its text, a question asked of the reader and open requests.

// bigTaskKeyPiece is the most of the page a key may work out again: the
// piece of it the key changed (a focus mark, a line of the box), one
// wrap piece (wrapChunk) and its line.
const bigTaskKeyPiece = 2 * wrapChunk

// bigBoard is a board with a few small tasks and one big one (its id
// returned), the big task asked of jhf, opened at 180x50.
func bigBoard(tb testing.TB) (model, string) {
	tb.Helper()
	tb.Setenv("NO_COLOR", "1")
	s := &task.Store{Root: tb.TempDir()}
	if err := os.WriteFile(filepath.Join(s.Root, "DESIGN.md"), []byte("# Design\n\n## Imported data\nx\n"), 0o644); err != nil {
		tb.Fatal(err)
	}
	var small []string
	for i := 0; i < 6; i++ {
		r, err := s.New(task.NewOptions{Title: fmt.Sprintf("Small task %d", i), Goal: "a small goal", Acceptance: []string{"it holds"}})
		if err != nil {
			tb.Fatal(err)
		}
		small = append(small, r.Task.ID)
	}
	r, err := s.New(task.NewOptions{
		Title:      "Typed-module bytes depend on load history",
		Goal:       "Identical source gives identical bytes, see task:" + small[0] + " and " + small[1] + ".",
		Purpose:    "One reproducible compiled form; DESIGN.md#Imported data names it.",
		Principle:  "Only content and dependencies determine identity, as " + small[2] + " says.",
		Details:    bigText("Details paragraph", 40, small),
		Acceptance: []string{"The same module compiles to the same bytes (" + small[3] + ")", "The cause is named with file:line", "The variant chain disappears"},
	})
	if err != nil {
		tb.Fatal(err)
	}
	id := r.Task.ID
	for i := 0; i < 4; i++ {
		if _, err := s.Request(id, fmt.Sprintf("request %d: make this clearer, see %s", i, small[i%len(small)]), "jhf"); err != nil {
			tb.Fatal(err)
		}
	}
	if _, err := s.TakeAs(id, "orangutan", "claude-opus-5-5"); err != nil {
		tb.Fatal(err)
	}
	if _, err := s.Ask(id, task.Question{What: "Do I split the lane into pieces, as " + small[4] + " did?", For: "jhf"}, "orangutan"); err != nil {
		tb.Fatal(err)
	}
	// The notes and history written straight into the file: 750 notes
	// through Store.Note would rewrite a growing file 750 times.
	path := filepath.Join(s.Root, filepath.FromSlash(r.Task.Path))
	b, err := os.ReadFile(path)
	if err != nil {
		tb.Fatal(err)
	}
	text := string(b)
	notes := bigNotes(750, small)
	text = strings.Replace(text, "\n## Notes\n", "\n## Notes\n\n"+notes, 1)
	var hist strings.Builder
	for i := 0; i < 120; i++ {
		fmt.Fprintf(&hist, "- 2026-11-%02dT%02d:%02d doing/active -> doing/waiting (wait); was waiting_on: %s\n", 1+i%28, i%24, i%60, small[i%len(small)])
	}
	text = strings.Replace(text, "\n## History\n", "\n## History\n"+hist.String(), 1)
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		tb.Fatal(err)
	}
	if n := len(text); n < 650_000 || n > 760_000 {
		tb.Fatalf("the big task is %d bytes, want about 700 KB", n)
	}
	// Run in a checkout, as hug tui is: a word that may name one of its
	// files is looked up there.
	m := newModel(s, Options{User: "jhf", Checkout: s.Root})
	m.width, m.height = 180, 50
	m.resize()
	m = press(m, "#", id, "enter")
	if sel, ok := m.selected(); !ok || sel.ID != id || !m.detail {
		tb.Fatalf("could not open %s: %q", id, m.message)
	}
	return m, id
}

// bigText is n paragraphs of prose naming ids, links and files.
func bigText(what string, n int, ids []string) string {
	var b strings.Builder
	for i := 0; i < n; i++ {
		fmt.Fprintf(&b, "%s %d: the checked reference carries a fingerprint (typecheck.ml:%d), never a locator; %s and task:%s agree, DESIGN.md says why. `canon_hash` must match.\n\n", what, i, 7000+i, ids[i%len(ids)], ids[(i+1)%len(ids)])
	}
	return b.String()
}

// bigNotes are n notes of about 870 bytes, each one line, as agents write.
func bigNotes(n int, ids []string) string {
	var b strings.Builder
	for i := 0; i < n; i++ {
		fmt.Fprintf(&b, "2026-11-%02d %02d:%02d (orangutan) ", 1+i%28, i%24, i%60)
		for k := 0; k < 4; k++ {
			fmt.Fprintf(&b, "Probe %d.%d: cold rc0 hash %08x and warm rc1 hash %08x differ; compiler.ml:%d qualified by cid only on collision, see %s and task:%s, evidence in .jcode/scratch/TASK-1960/marker-census.md. ", i, k, i*7919+k, i*104729+k, 1500+i+k, ids[(i+k)%len(ids)], ids[(i+k+1)%len(ids)])
		}
		b.WriteString("\n\n")
	}
	return b.String()
}

// workOf presses k on m once to fill the memo, then again (from the same
// m, so the page stays where it was), and returns what the second key and
// the frame after it worked out rather than took from the memo, by slot.
func workOf(m model, k string) map[string]int {
	_ = press(m, k).View()
	var mu sync.Mutex
	work := map[string]int{}
	count := func(slot string, n int) {
		mu.Lock()
		work[slot] += n
		mu.Unlock()
	}
	pageWorked.Store(&count)
	_ = press(m, k).View()
	pageWorked.Store(nil)
	mu.Lock()
	defer mu.Unlock()
	return work
}

// TestBigTaskKeys: j, k, Tab and a character typed in the request and
// the answer box each work out at most the piece of the page they changed,
// never the page again: its sections, markdown, ids, file names and wraps
// come from the memo (1tjq11). Judged by the bytes each key works out
// (5tnm5e), not by how long it took: a busy runner (CI, khq1fq; 111 ms on
// macOS, run 46192908897) slows a key, it does not make it work more.
func TestBigTaskKeys(t *testing.T) {
	if raceEnabled {
		// Not a time: the race detector makes the 700 KB page and its
		// whole-page oracle take minutes (go test -race -run of it alone:
		// 169 s on a loaded Mac), beside the package's 205 s on ubuntu.
		// macOS and Windows judge it.
		t.Skip("judged without -race: the big page takes minutes under the race detector")
	}
	// A file name's answer from the checkout holds 3 s; here it holds, so
	// a slow runner does not ask again between the two keys.
	old := repoFileFor
	repoFileFor = time.Hour
	t.Cleanup(func() { repoFileFor = old })
	page, _ := bigBoard(t)
	request := press(page, "r")
	if request.prompt != requestPrompt {
		t.Fatalf("r opened %q", request.prompt)
	}
	answer := press(page, "a")
	if answer.prompt != answerPrompt {
		t.Fatalf("a opened %q: %q", answer.prompt, answer.message)
	}
	// The Notes open, the page is a megabyte of text: Tab steps through
	// the ids in it, j scrolls it.
	notes := page
	for n := 0; n < 80 && !strings.Contains(detailPlain(notes), "▸ NOTES"); n++ {
		notes = press(notes, "shift+tab")
	}
	if notes = press(notes, "enter"); !strings.Contains(detailPlain(notes), "▸ NOTES (750) · Enter folds") {
		t.Fatalf("the Notes did not open:\n%.2000s", detailPlain(notes))
	}
	// The megabyte page, wrapped in pieces and marked from the memo, is
	// the page worked out whole, after a Tab and after a j.
	sameAsOracle(t, press(notes, "tab"), "Tab in the open Notes")
	sameAsOracle(t, press(notes, "tab", "j"), "j in the open Notes")
	for _, c := range []struct {
		name string
		m    model
		key  string
	}{
		{"j", page, "j"},
		{"j, Notes open", notes, "j"},
		{"tab, Notes open", notes, "tab"},
		{"k", press(page, "j", "j"), "k"},
		{"tab", page, "tab"},
		{"request box", press(request, "w"), "x"},
		{"answer box", press(answer, "w"), "x"},
	} {
		work := workOf(c.m, c.key)
		t.Logf("%s: worked out %v", c.name, work)
		// The page as plain lines follows the page drawn, a split of it
		// with no scan: every focus mark makes it again.
		total := 0
		for slot, n := range work {
			if slot != "lines" {
				total += n
			}
		}
		if total > bigTaskKeyPiece {
			t.Errorf("%s on a 700 KB task worked out %d bytes of the page again (%v), want at most %d: the memo must keep what the key did not change", c.name, total, work, bigTaskKeyPiece)
		}
	}
	// The same keys without the memo work the page out whole: what the
	// check above would see if the memo kept nothing.
	if work := workOf(unmemoed(notes), "tab"); work["md"]+work["wraps"] < 100_000 {
		t.Fatalf("tab without the memo worked out only %v: the check cannot see a page worked out again", work)
	}
}

// BenchmarkBigTaskJ is one j and the frame after it on the big task.
func BenchmarkBigTaskJ(b *testing.B) {
	m, _ := bigBoard(b)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = press(m, "j").View()
	}
}

// BenchmarkBigTaskRequestChar is one character typed in the request box
// and the frame after it on the big task.
func BenchmarkBigTaskRequestChar(b *testing.B) {
	m, _ := bigBoard(b)
	m = press(m, "r", "w")
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = press(m, "x").View()
	}
}
