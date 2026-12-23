package cli

import (
	"strings"
	"testing"
)

// The two sentences that say how to tag (np32aj ruling 4), word for word:
// hug setup's AGENTS.md section carries them, and so does the team's
// common.md (huginn/internal/team/texts/common.md, checked in the team
// package against the same words).
const TagAdvice = "Tag each task you file: one area tag, plus a workflow tag (pr, half-done, owner-decision, next-release) when the board cannot say it otherwise. hug task tags lists the board's tags; hug task new --tag NAME tags at birth, hug task set ID --tag NAME later."

func TestAgentSectionSaysHowToTag(t *testing.T) {
	t.Parallel()
	if n := strings.Count(agentSection, TagAdvice); n != 1 {
		t.Fatalf("the AGENTS.md section carries the tag advice %d times, want once:\n%s", n, agentSection)
	}
}
