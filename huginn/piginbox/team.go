package piginbox

import (
	"strconv"
	"strings"
	"sync"
)

// This file is the one place that says who a team member is and when a team
// member's session compacts (atbme8; snn616 uses TeamMember too). The
// extension's handlers call it, so a rule changes here and nowhere else.

// TeamMember reports the name this PiG session works under: HUG_USER, set by
// `hug team fork` and by whoever starts a member by hand (the same variable
// that makes the session hug msg's NAME). A session without it is not a team
// member: no hug rule for members applies to it.
func TeamMember(getenv func(string) string) (name string, ok bool) {
	name = strings.TrimSpace(getenv("HUG_USER"))
	return name, name != ""
}

// DefaultCompactAt is the context size, in tokens, above which a team
// member's session compacts: at about 150k a call re-reads 150k, not the
// 600-980k a long session reached (ezjqqz: those calls were 78% of the cost).
const DefaultCompactAt = 150_000

// CompactAt is the member threshold in tokens: HUG_COMPACT_AT when it is a
// whole number (0: never compact by this rule), else DefaultCompactAt.
func CompactAt(getenv func(string) string) int {
	if v := strings.TrimSpace(getenv("HUG_COMPACT_AT")); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n >= 0 {
			return n
		}
	}
	return DefaultCompactAt
}

// CompactInstructions steer the summary a team member's compaction writes:
// what a member needs to go on is the task's own state, not the conversation.
const CompactInstructions = "This is a hug team member's session. Keep, exactly: the task id(s) and what each task's notes say is done and open; the branch, worktree path and every SHA and CI run id; commands that failed and their output lines; the next step. Drop exploration that led nowhere and long tool output."

// Compactor decides, at the end of each agent run, whether to start a
// compaction, and never starts a second while one runs.
type Compactor struct {
	At int // tokens; 0 never

	mu      sync.Mutex
	running bool
}

// AgentEnd starts a compaction when tokens (the context size after the run, nil
// when unknown, as right after a compaction) is over At and none is running.
// start receives the function to call when the compaction ended, either way.
// It reports whether it started one.
func (c *Compactor) AgentEnd(tokens *int, start func(done func())) bool {
	if c.At <= 0 || tokens == nil || *tokens <= c.At {
		return false
	}
	c.mu.Lock()
	if c.running {
		c.mu.Unlock()
		return false
	}
	c.running = true
	c.mu.Unlock()
	start(func() {
		c.mu.Lock()
		c.running = false
		c.mu.Unlock()
	})
	return true
}
