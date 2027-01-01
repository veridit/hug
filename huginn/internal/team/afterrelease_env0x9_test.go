package team

import (
	"strings"
	"testing"
	"time"
)

func waitingOnRow(on string) string {
	return `{"id":"abc123","state":"doing","stage":"waiting","notes":"","acceptance":[{"text":"first","state":"open"}],"waiting":{"on":"` + on + `"},"waits":[]}` + "\n"
}

// env0x9 check 1: a landed task waits on "the next release", the wait hug
// itself writes and the release ends (task.LandWaitOn). It is a wait that is
// live: the idle member is not poked and the foreman hears nothing, however
// long the log stays silent.
func TestRunNeverPokesATaskThatWaitsOnTheNextRelease(t *testing.T) {
	r := newLiveRig(t)
	r.rows, r.waits = waitingOnRow("the next release"), nil
	r.c.Exec = func(p string, a []string, d string, env []string) error {
		r.writeLog(activeRow, r.now.Add(-time.Hour))
		for i := 0; i < 10; i++ {
			r.step()
			r.now = r.now.Add(10 * time.Minute)
		}
		return nil
	}
	if err := r.c.Run("mechanic"); err != nil {
		t.Fatal(err)
	}
	if len(r.pokes) != 0 || len(r.notices()) != 0 {
		t.Fatalf("poked %q, told %q for a task that waits on the next release", r.pokes, r.notices())
	}
}

// env0x9 check 2: a wait with free text that names nothing hug can see is
// still told, as today: poked, and the cap ends in a notice.
func TestRunStillPokesAFreeTextWaitThatNamesNothing(t *testing.T) {
	r := newLiveRig(t)
	r.rows, r.waits = waitingOnRow("a better mood"), nil
	r.c.Exec = func(p string, a []string, d string, env []string) error {
		r.writeLog(activeRow, r.now.Add(-time.Hour))
		for i := 0; i < 10; i++ {
			r.step()
			r.now = r.now.Add(5 * time.Minute)
		}
		return nil
	}
	if err := r.c.Run("mechanic"); err != nil {
		t.Fatal(err)
	}
	if len(r.pokes) == 0 || !strings.Contains(r.pokes[0], "names nothing hug can see pending") {
		t.Fatalf("pokes %q; want the member poked that the wait names nothing hug can see", r.pokes)
	}
}
