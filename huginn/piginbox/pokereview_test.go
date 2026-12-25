package piginbox

import (
	"fmt"
	"strings"
	"testing"
)

// 33yvtg step B: all own checks ticked with their evidence, and no counting
// review covers the last commit: the poke asks for a review, naming the
// task, the commit and the commands. hug reads this from the row
// (review_cover, review_tip); it makes no model call.
func coverRow(cover, tip string) []byte {
	return []byte(fmt.Sprintf(`{"id":"abc123","state":"doing","stage":"active","notes":"check 1: SHA abc","review_cover":%q,"review_tip":%q,"acceptance":[{"text":"one","state":"ticked","checked":true}]}`+"\n", cover, tip))
}

func TestPokeAsksForAReviewOfTheLastCommit(t *testing.T) {
	t.Parallel()
	got, _ := (&Poker{}).Poke(coverRow("none", "0123456789abcdef"), "h1", "")
	for _, want := range []string{"abc123", "0123456789ab", "no review covers it", "hug task review abc123 --by NAME", "hug task show abc123"} {
		if !strings.Contains(got, want) {
			t.Errorf("poke lacks %q:\n%s", want, got)
		}
	}
}

func TestPokeSaysACommitCameAfterTheReview(t *testing.T) {
	t.Parallel()
	got, _ := (&Poker{}).Poke(coverRow("older", "0123456789abcdef"), "h1", "")
	if !strings.Contains(got, "newer than the last review") || !strings.Contains(got, "hug task review abc123 --by NAME") {
		t.Errorf("poke for a commit after the approval:\n%s", got)
	}
}

func TestPokeIsOnlyForTheReviewWhenTheReviewCoversTheCommit(t *testing.T) {
	t.Parallel()
	got, _ := (&Poker{}).Poke(coverRow("covered", "0123456789abcdef"), "h1", "")
	if strings.Contains(got, "hug task review") || !strings.Contains(got, "hug task done abc123") {
		t.Errorf("a reviewed task is told to review again, or not to finish:\n%s", got)
	}
}

func TestReviewPokesAreThreeThenTheCoordinatorIsTold(t *testing.T) {
	t.Parallel()
	p := &Poker{}
	for i := 1; i <= 3; i++ {
		if got, capped := p.Poke(coverRow("none", "0123456789abcdef"), "h1", ""); got == "" || capped || !strings.Contains(got, fmt.Sprintf("poke %d of 3", i)) {
			t.Fatalf("poke %d: %q capped %v", i, got, capped)
		}
	}
	if got, capped := p.Poke(coverRow("none", "0123456789abcdef"), "h1", ""); got != "" || !capped {
		t.Fatalf("a fourth poke: %q capped %v", got, capped)
	}
}

func TestPokeDiffIsAgainstMainFromTheRowsCommit(t *testing.T) {
	t.Parallel()
	tip := "0123456789abcdef0123456789abcdef01234567"
	got, _ := (&Poker{}).Poke(coverRow("none", tip), "h1", "")
	if !strings.Contains(got, "git diff origin/main..."+tip) || strings.Contains(got, "origin/abc123") {
		t.Errorf("poke diff:\n%s", got)
	}
}

func TestPokeLeavesTheDiffOutWithoutACommit(t *testing.T) {
	t.Parallel()
	got, _ := (&Poker{}).Poke(coverRow("none", ""), "h1", "")
	if strings.Contains(got, "git diff") || !strings.Contains(got, "hug task show abc123") {
		t.Errorf("poke of work with no commit:\n%s", got)
	}
}
