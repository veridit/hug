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
	runs := append(piginbox.Runs(pigDirs), piginbox.NamedRuns(pigDirs)...)
	if l == nil && len(runs) > 0 {
		l = &task.Liveness{Names: map[string]task.Session{}, Aliases: map[string]string{}}
	}
	if l != nil && len(runs) > 0 {
		l.PigRead = true
	}
	for _, r := range runs {
		// Either folder places the run here: a false "gone" moves live work.
		l.AddRun(r.Name, headerFolder(r), roots, now)
		l.AddRun(r.Name, r.Cwd, roots, now)
	}
	return l
}

// headerFolder is the cwd in run p's session file's first line
// ({type: session, cwd}), as hug msg who reads it (msg pigHeader), or "".
// Kept here, not in piginbox: that file is copied into the pig extension.
func headerFolder(p piginbox.Presence) string {
	if p.SessionFile == "" {
		return ""
	}
	f, err := os.Open(p.SessionFile)
	if err != nil {
		return ""
	}
	defer f.Close()
	line, _ := bufio.NewReader(io.LimitReader(f, 64<<10)).ReadBytes('\n')
	var h struct{ Type, Cwd string }
	if json.Unmarshal(line, &h) == nil && h.Type == "session" {
		return h.Cwd
	}
	return ""
}
