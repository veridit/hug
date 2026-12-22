package tui

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
	"github.com/muesli/termenv"
	"github.com/veridit/hug/huginn/internal/task"
)

// z93kec check 1: a dropped task's row in RECENTLY CLOSED says "dropped"
// and its reason, dim, in the title cell after the title, at 80 and 180
// columns (at 80 the STAGE cell is gone, so the title cell carries the
// word). Goldens testdata/z93kec/overview-<w>.txt.
func TestDroppedRowShowsReason(t *testing.T) {
	t.Parallel()
	const reason = "dup"
	for _, w := range []int{38, 80, 180} {
		s := &task.Store{Root: t.TempDir()}
		var dropped, kept string
		for _, title := range []string{"Kept", "Cut"} {
			r, err := s.New(task.NewOptions{Title: title, Goal: "G", Purpose: "P", Principle: "Q", Acceptance: []string{"C"}})
			if err != nil {
				t.Fatal(err)
			}
			if title == "Cut" {
				dropped = r.Task.ID
			} else {
				kept = r.Task.ID
			}
		}
		if _, err := s.Drop(dropped, reason); err != nil {
			t.Fatal(err)
		}
		m := newModel(s, Options{User: "tester"})
		m.width, m.height = w, 30
		m.styles.renderer.SetColorProfile(termenv.TrueColor) // dim is a colour only there
		m.resize()
		m.setView("overview")
		var row string
		for _, l := range bodyLines(m) {
			if strings.Contains(ansi.Strip(l), dropped) {
				row = l
			}
		}
		plain := ansi.Strip(row)
		where := fmt.Sprintf("at %d columns: %q", w, plain)
		at := strings.Index(plain, "Cut")
		if at < 0 {
			t.Fatalf("%s: no dropped row", where)
		}
		tail := plain[at:]
		if !strings.Contains(tail, "· ") && strings.Contains(tail, reason) {
			t.Fatalf("%s: the title is not followed by its reason", where)
		}
		// The word once per row: the STAGE cell has it, or the title does.
		if n := strings.Count(plain, "dropped"); n != 1 {
			t.Fatalf("%s: the word dropped %d times, want once", where, n)
		}
		// The reason is dim.
		dim := sgrAt(m.styles.dim.Render("x"), 0)
		col := len([]rune(plain[:strings.Index(plain, reason)]))
		if got := sgrAt(row, col); got.fg != dim.fg || got.fg == "" {
			t.Fatalf("%s: the reason is drawn %+v, want the dim %+v", where, got, dim)
		}
		if w == 38 {
			continue // no STAGE cell here: the title says the word (no golden)
		}
		golden(t, filepath.Join("testdata", "z93kec", fmt.Sprintf("overview-%d.txt", w)), "TestDroppedRowShowsReason", strings.NewReplacer(dropped, "DROPPED", kept, "KEPT0").Replace(ansi.Strip(strings.Join(bodyLines(m), "\n")))+"\n") // ids are random
	}
}
