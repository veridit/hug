package team

import (
	"regexp"
	"strings"
	"testing"
)

// TestMembersWaitOnIdleCPUNotLoad (91v8xg): on 2026-12-22 two members slept
// in loops for a load average under 30 (one for over 9 minutes) while the Mac
// showed load 190 with 41% of its CPU idle: macOS load counts threads waiting
// on I/O. No built-in text may tell a member to wait on the load; common.md
// names idle CPU, the 20% that scripts/pretest and the tmux guard use
// (r1vgmr), and a bound.
func TestMembersWaitOnIdleCPUNotLoad(t *testing.T) {
	texts := map[string]string{"common": defaultCommon}
	for _, role := range Roles {
		texts[role] = defaultText(role)
	}
	onLoad := regexp.MustCompile(`(?i)load (is|under|below|over|above)|1-minute load|\buptime\b`)
	for name, text := range texts {
		if m := onLoad.FindString(text); m != "" {
			t.Errorf("%s.md tells a member to wait on the load average (%q)", name, m)
		}
	}
	for _, want := range []string{"20% of the CPU is idle", "at most 3 minutes", "not the load average"} {
		if !strings.Contains(defaultCommon, want) {
			t.Errorf("common.md lacks %q", want)
		}
	}
}
