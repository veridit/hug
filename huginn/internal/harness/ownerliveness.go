package harness

import (
	"bufio"
	"encoding/json"
	"io"
	"os"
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
		l.AddRun(r.Name, runFolder(r), roots, now)
	}
	return l
}

// runFolder is the folder run p works in: the cwd in its session file's
// first line ({type: session, cwd}) when that names one, else the run
// record's Cwd; the same source hug msg who uses to place a run
// (msg pigHeader). Kept here, not in piginbox: that file is copied into
// the pig extension.
func runFolder(p piginbox.Presence) string {
	if p.SessionFile != "" {
		if f, err := os.Open(p.SessionFile); err == nil {
			defer f.Close()
			line, _ := bufio.NewReader(io.LimitReader(f, 64<<10)).ReadBytes('\n')
			var h struct{ Type, Cwd string }
			if json.Unmarshal(line, &h) == nil && h.Type == "session" && h.Cwd != "" {
				return h.Cwd
			}
		}
	}
	return p.Cwd
}
