package msg

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/veridit/hug/huginn/internal/team"
)

// 8xb201: hug picks an unnamed session's name from a seed made of its session
// id (team/live.go PickForSession). The fixture made a pig run's id from the pid
// of a real sleep process, so every run drew one of 81 names anew, and now and
// then the name a test uses itself (CI run 51895310253: heron, id ...5487).
// The fixture's ids must not depend on the machine.
func TestFixturePigIDsDoNotDependOnThePid(t *testing.T) {
	a := newWorld(t).pig("/tmp/x")
	b := newWorld(t).pig("/tmp/x")
	if a.id != b.id {
		t.Fatalf("two worlds give their first pig run the ids %s and %s: the id follows a real pid, so the name hug picks for it changes from run to run", a.id, b.id)
	}
}

// The name hug picks for each of the first pig ids must not be one the tests
// of this package use as a name themselves (a quoted word of the name list),
// or a run that names a session after it collides with the unnamed one.
func TestPigIDsAvoidTestNames(t *testing.T) {
	files, _ := filepath.Glob("*_test.go")
	var src strings.Builder
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		src.Write(b)
	}
	cfg := team.Config{DataDir: t.TempDir(), Cwd: t.TempDir(), Procs: func() ([]team.Proc, error) { return nil, nil }}
	seen := map[string]bool{}
	for n := 1; n <= len(pigSeeds); n++ {
		id := pigSessionID(n)
		name, err := cfg.PickForSession(id, nil)
		if err != nil {
			t.Fatalf("%s: %v", id, err)
		}
		seen[name] = true
		if strings.Contains(src.String(), `"`+name+`"`) {
			t.Errorf("pig run %d (%s) is given the name %q, which a test in this package uses itself", n, id, name)
		}
	}
	// Every seed giving one name means the pick reads something besides the id
	// (a board of this repo, the day): the test would prove nothing.
	if len(seen) < 3 {
		t.Errorf("%d seeds give only %d different names %v: the pick does not depend on the id here", len(pigSeeds), len(seen), seen)
	}
}
