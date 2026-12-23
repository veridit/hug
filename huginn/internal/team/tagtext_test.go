package team

import (
	"strings"
	"testing"
)

// np32aj ruling 4: common.md carries the same two sentences hug setup's
// AGENTS.md section does (cli.TagAdvice).
func TestCommonSaysHowToTag(t *testing.T) {
	const want = "Tag each task you file: one area tag, plus a workflow tag (pr, half-done, owner-decision, next-release) when the board cannot say it otherwise. hug task tags lists the board's tags; hug task new --tag NAME tags at birth, hug task set ID --tag NAME later."
	if n := strings.Count(defaultCommon, want); n != 1 {
		t.Fatalf("common.md carries the tag advice %d times, want once", n)
	}
}
