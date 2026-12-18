package harness

import (
	"time"

	"github.com/veridit/hug/huginn/internal/task"
	"github.com/veridit/hug/huginn/piginbox"
)

// OwnerLiveness is the one session list every owner decision reads
// (9ahvgt, 03jf9f): the jcode sessions of this repository (roots) in
// JCODE_HOME (jcodeHome) and every instance DiscoverJcode finds under
// home, plus the live pig runs in pigDirs that work in roots, counted as
// live sessions. hug task lint, next, take and the recall hook all call it,
// so they agree on who is gone.
func OwnerLiveness(jcodeHome, home string, roots, pigDirs []string, now time.Time) *task.Liveness {
	var more []string
	if home != "" {
		for _, i := range DiscoverJcode(home, nil) {
			more = append(more, i.Home)
		}
	}
	l := task.JcodeLivenessAt(jcodeHome, roots, more...)
	for _, r := range piginbox.Runs(pigDirs) {
		l.AddRun(r.Name, piginbox.RunFolder(r), roots, now)
	}
	return l
}
