package msg

import "testing"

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
