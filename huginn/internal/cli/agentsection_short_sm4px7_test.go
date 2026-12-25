package cli

import (
	"strings"
	"testing"
)

// beforeSM4PX7Chars is the length of the section v2612.0.44 plus 4gzfyc
// shipped (6764 characters); sm4px7 says the new text is at most half.
const beforeSM4PX7Chars = 6764

// sm4px7 check 1: the section says the same rules in at most half the
// characters, and still names every command an agent must run, so a cut that
// drops a rule fails here by name.
func TestAgentSectionIsHalfTheShippedLength(t *testing.T) {
	t.Parallel()
	if n := len(agentSection); n > beforeSM4PX7Chars/2 {
		t.Errorf("agentSection is %d characters, want at most %d", n, beforeSM4PX7Chars/2)
	}
	for _, rule := range []string{
		"hug task next", "hug task take ID --model MODEL", "--model human", "--as NAME",
		"hug task show ID", `hug task check ID N "evidence"`, `hug task note ID "text"`,
		"hug task strike ID N --reason", "hug task take B --with A", "24 hours",
		"hug task done ID", "--reflect", "Todos are your own next steps",
		"hug task new", "--accept", "at most 140 characters", "under 80 characters",
		"hug task tags", "--tag NAME", "hug task attach ID FILE",
		"hug task set ID --parent EPIC", "hug task promote ID N", "hug task ls --epic EPIC",
		"task_update", "task_requests", "hug task requests", "hug task resolve ID N",
		"hug task ask ID --to NAME", "one question per ask", "hug task answer ID N",
		"hug task ls --asked", "hug task ask order --to NAME", "hug task coordinator",
		"hug task requests ID", "TASK-123", "by hand",
	} {
		if !strings.Contains(agentSection, rule) {
			t.Errorf("agentSection lost %q", rule)
		}
	}
}
