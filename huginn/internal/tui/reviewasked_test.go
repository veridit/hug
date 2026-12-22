package tui

import (
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
)

// s6cvz0 check 3: a review waiting on you is in ASKED with the questions,
// counted in the header's "? N for you", and out of WAITING, which keeps
// the reviews of others. stageBoard's bbbbbb is doing/review by Jørgen
// since 09:48; golden at 80 and 140 columns. It held before s6cvz0
// (6ephqk, TestWaitingOnYou asserts it in text); this pins the picture.
func TestAskedListsReviewsWaitingOnYou(t *testing.T) {
	m := stageBoard(t)
	m.opts.User = "Jørgen"
	m.refresh("")
	var golden []string
	for _, w := range []int{80, 140} {
		view := ansi.Strip(viewAt(m, "overview", w))
		asked := section(view, "ASKED")
		if !strings.Contains(view, "? 1 for you") || !regexp.MustCompile(`bbbbbb +Release.* review `).MatchString(asked) {
			t.Fatalf("at %d the review waiting on Jørgen is not in ASKED:\n%s", w, view)
		}
		if strings.Contains(section(view, "WAITING"), "bbbbbb") {
			t.Fatalf("at %d the review is still in WAITING:\n%s", w, view)
		}
		golden = append(golden, "== overview at "+strconv.Itoa(w), view)
	}
	goldenFile(t, "testdata/overview/asked-review.txt", strings.Join(golden, "\n")+"\n")
}
