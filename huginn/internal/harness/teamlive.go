package harness

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/veridit/hug/huginn/internal/task"
)

// AddTeamLive counts the hug team runs in dataDir/team/live that run for
// the board at common (the repository's .git folder) as live sessions seen
// at now (7q13bz): a member whose file is there and whose pid is still that
// process is working, whatever an older session of its name says, and
// whether or not its PiG run has registered yet. A file of another board,
// or of a pid that is gone, counts for nothing. Returns l, made when nil.
func AddTeamLive(l *task.Liveness, dataDir, common string, now time.Time) *task.Liveness {
	dir := filepath.Join(dataDir, "team", "live")
	ents, _ := os.ReadDir(dir)
	for _, e := range ents {
		name, ok := strings.CutSuffix(e.Name(), ".json")
		if !ok {
			continue
		}
		b, err := os.ReadFile(filepath.Join(dir, e.Name()))
		var f struct {
			Pid     int    `json:"pid"`
			Board   string `json:"board"`
			Started string `json:"started"`
		}
		if err != nil || json.Unmarshal(b, &f) != nil || f.Pid <= 0 || common == "" || filepath.Clean(f.Board) != filepath.Clean(common) {
			continue
		}
		at, _ := time.Parse(time.RFC3339, f.Started)
		if !Same(f.Pid, at, PIDRunning, ProcStart) {
			continue
		}
		if l == nil {
			l = &task.Liveness{Names: map[string]task.Session{}, Aliases: map[string]string{}}
		}
		if l.Names == nil {
			l.Names = map[string]task.Session{}
		}
		l.Names[strings.ToLower(name)] = task.Session{Seen: now}
	}
	return l
}
