package harness

import (
	"time"

	"github.com/veridit/hug/huginn/internal/task"
)

// AddTeamLive counts the hug team runs in dataDir/team/live that run for the
// board at common as live sessions seen at now (7q13bz). (stub)
func AddTeamLive(l *task.Liveness, dataDir, common string, now time.Time) *task.Liveness {
	return l
}
