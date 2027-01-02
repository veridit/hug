package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// z31v58: a landed task leaves IN PROGRESS. After hug land succeeds, a task
// whose only open checks are a person's waits on 'the next release' (the
// release's shipped note then asks the person); one with an own check open
// stays active and the land reply names the check; one with no open check
// is left for its owner's done. A repo that has never released asks the
// person at once. hug task done refuses while the newest approval's SHA is
// not on main.

const nextRelease = "the next release"

// peopleBoard adds the person and the coordinator the after-release ask needs.
func (f *landFix) peopleBoard() {
	f.t.Helper()
	execute(f.t, f.a, "people", "add", "jhf", "jorgen@veridit.no", "--name", "Jørgen H. Fjeld")
	execute(f.t, f.a, "coordinator", "crab")
}

// released marks the repo as one that releases: a v* tag on main, and the
// first deduce pass that records where main and the tags are.
func (f *landFix) released() {
	f.t.Helper()
	lgit(f.t, f.a.Cwd, "tag", "v0.1.0")
	deduced(f.t, f.a)
}

// taskChecks is f.task with these acceptance checks; check 1 is ticked.
func (f *landFix) taskChecks(title, file string, accepts ...string) (id, tip string) {
	t := f.t
	args := []string{"new", title, "--goal", "G", "--purpose", "P", "--principle", "Q"}
	for _, a := range accepts {
		args = append(args, "--accept", a)
	}
	id = execute(t, f.a, args...)["task"].(Reply)["id"].(string)
	lgit(t, f.a.Cwd, "checkout", "-q", "-b", f.prefix+id, "main")
	if err := os.WriteFile(filepath.Join(f.a.Cwd, file), []byte(id+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	lgit(t, f.a.Cwd, "add", "-A")
	lgit(t, f.a.Cwd, "commit", "-q", "-m", title+" ("+id+")")
	lgit(t, f.a.Cwd, "push", "-q", "origin", f.prefix+id)
	tip = lgit(t, f.a.Cwd, "rev-parse", "HEAD")
	lgit(t, f.a.Cwd, "checkout", "-q", "main")
	w := "w" + id
	execute(t, f.a, "take", id, "--model", "test-model", "--as", w, "--branch", f.prefix+id)
	execute(t, f.a, "check", id, "1", "--as", w)
	execute(t, f.a, "review", id, "--by", "crab", "--as", w)
	f.answer(id, "APPROVE "+tip[:10]+" (CI 1 3/3)")
	return id, tip
}

const personCheck = "@jhf: confirms on his board after release"

// Check 1: a landed task whose only open check is a person's is waiting on
// the release, not active; an own open check keeps it active and the reply
// names it; no open check leaves it active for done.
func TestLandWaitsOnReleaseForPersonChecks(t *testing.T) {
	t.Parallel()
	f := newLandFix(t, "")
	f.peopleBoard()
	f.released()
	p, _ := f.taskChecks("Person", "p.txt", "built", personCheck)
	execute(t, f.a, "note", p, "question for check 2: Does it work for you?\n  1. Open hug tui\n  2. Look at the page", "--as", "crab")
	o, _ := f.taskChecks("Own", "o.txt", "built", "a tmux test drives it")
	n, _ := f.taskChecks("None", "n.txt", "built")
	for _, id := range []string{p, o, n} {
		if st := stateOf(t, f.a, id); st.Stage == "waiting" {
			t.Fatalf("%s is waiting before the land: %+v", id, st.Fields)
		}
	}
	code, out := f.land(p, o, n)
	if code != 0 {
		t.Fatalf("land: exit %d\n%s", code, out)
	}
	pt := stateOf(t, f.a, p)
	if pt.State != "doing" || pt.Stage != "waiting" || pt.Fields["waiting_on"] != nextRelease {
		t.Fatalf("%s after land: state %q stage %q waiting_on %q; want doing/waiting on %q\n%s", p, pt.State, pt.Stage, pt.Fields["waiting_on"], nextRelease, taskFile(t, f.a, p))
	}
	if ot := stateOf(t, f.a, o); ot.Stage != "active" {
		t.Fatalf("%s has an own check open, stage %q, want active", o, ot.Stage)
	}
	if !strings.Contains(out, o+": ") || !strings.Contains(out, "check 2 is open") {
		t.Fatalf("the land reply does not name %s's open own check 2:\n%s", o, out)
	}
	if nt := stateOf(t, f.a, n); nt.State != "doing" || nt.Stage != "active" {
		t.Fatalf("%s has no open check: want it left doing/active for done, got %q/%q", n, nt.State, nt.Stage)
	}
}

// Check 2: the release's shipped note ends the wait and asks the person.
func TestReleaseEndsLandWaitAndAsksPerson(t *testing.T) {
	t.Parallel()
	f := newLandFix(t, "")
	f.peopleBoard()
	f.released()
	p, _ := f.taskChecks("Person", "p.txt", "built", personCheck)
	execute(t, f.a, "note", p, "question for check 2: Does it work for you?\n  1. Open hug tui\n  2. Look at the page", "--as", "crab")
	if code, out := f.land(p); code != 0 {
		t.Fatalf("land: exit %d\n%s", code, out)
	}
	if st := stateOf(t, f.a, p); st.Stage != "waiting" {
		t.Fatalf("before the release %s is %q, want waiting (this step must change something)", p, st.Stage)
	}
	lgit(t, f.a.Cwd, "pull", "-q", "--ff-only", "origin", "main")
	lgit(t, f.a.Cwd, "tag", "v0.1.1")
	got := deduced(t, f.a)
	st := stateOf(t, f.a, p)
	if st.Stage != "asked" || st.Fields["asked_for"] != "jhf" || st.Fields["asked_check"] != "2" || st.Fields["waiting_on"] != "" {
		t.Fatalf("after v0.1.1 %s: stage %q fields %v\ndeduce: %v\n%s", p, st.Stage, st.Fields, got, taskFile(t, f.a, p))
	}
}

// A repo with no v* tag never releases: the person is asked at once, not
// left waiting for ever.
func TestLandAsksPersonAtOnceWhenRepoDoesNotRelease(t *testing.T) {
	t.Parallel()
	f := newLandFix(t, "")
	f.peopleBoard()
	p, _ := f.taskChecks("Person", "p.txt", "built", personCheck)
	execute(t, f.a, "note", p, "question for check 2: Does it work for you?\n  1. Open hug tui\n  2. Look at the page", "--as", "crab")
	if code, out := f.land(p); code != 0 {
		t.Fatalf("land: exit %d\n%s", code, out)
	}
	st := stateOf(t, f.a, p)
	if st.Stage != "asked" || st.Fields["asked_for"] != "jhf" || st.Fields["asked_check"] != "2" {
		t.Fatalf("%s: stage %q fields %v; want asked of jhf about check 2 (no release to wait for)", p, st.Stage, st.Fields)
	}
}

// Check 3: done on a task whose newest approval names a SHA not on main
// is refused with a fix: that lands it; after the land it closes. A task
// with no approval closes as before; a squashed land, whose note says
// 'on main', counts.
func TestDoneRefusedBeforeLand(t *testing.T) {
	t.Parallel()
	f := newLandFix(t, "")
	x, _ := f.task("Unlanded", "x.txt", "x\n")
	code, out := runText(f.a, "done", x, "--as", "crab")
	if code == 0 || !strings.Contains(out, "fix: hug land "+x) {
		t.Fatalf("done on %s before its land: exit %d, want a refusal with 'fix: hug land %s'\n%s", x, code, x, out)
	}
	if st := stateOf(t, f.a, x); st.State == "done" {
		t.Fatalf("%s is done though its approved SHA is not on main", x)
	}
	if code, out := f.land(x); code != 0 {
		t.Fatalf("land: exit %d\n%s", code, out)
	}
	if code, out := runText(f.a, "done", x, "--as", "crab"); code != 0 {
		t.Fatalf("done after the land: exit %d\n%s", code, out)
	}
	// No approval: closes as today.
	n := newTicket(t, f.a, "Never reviewed")
	execute(t, f.a, "take", n, "--model", "m", "--as", "wn")
	execute(t, f.a, "check", n, "1", "--as", "wn")
	if code, out := runText(f.a, "done", n, "--as", "wn"); code != 0 {
		t.Fatalf("done without approval: exit %d\n%s", code, out)
	}
	// An APPROVE that names no SHA gives nothing to judge by: closes.
	b := newTicket(t, f.a, "Bare approve")
	execute(t, f.a, "take", b, "--model", "m", "--as", "wb")
	execute(t, f.a, "check", b, "1", "--as", "wb")
	execute(t, f.a, "review", b, "--by", "crab", "--as", "wb")
	f.answer(b, "APPROVE")
	if code, out := runText(f.a, "done", b, "--as", "crab"); code != 0 {
		t.Fatalf("done on an APPROVE with no SHA: exit %d\n%s", code, out)
	}
	// A rebased land has other SHAs: a note naming a commit on origin/main
	// made after the approval counts; one naming a commit git does not know
	// counts for nothing.
	s, _ := f.task("Squashed", "s.txt", "s\n")
	execute(t, f.a, "note", s, "hug land (crab): on main 0123456789abcdef0123456789abcdef01234567 (CI RUN 1 3/3)")
	if code, out := runText(f.a, "done", s, "--as", "crab"); code == 0 || !strings.Contains(out, "fix: hug land "+s) {
		t.Fatalf("done with a note naming an unknown commit: exit %d, want a refusal\n%s", code, out)
	}
	// A real commit made after the approval but not on main counts for nothing.
	lgit(t, f.other, "checkout", "-q", "-b", "side")
	lgit(t, f.other, "commit", "-q", "--allow-empty", "-m", "side work")
	lgit(t, f.other, "push", "-q", "origin", "side")
	lgit(t, f.a.Cwd, "fetch", "-q", "origin")
	execute(t, f.a, "note", s, "hug land (crab): on main "+lgit(t, f.a.Cwd, "rev-parse", "origin/side")+" (CI RUN 1 3/3)")
	if code, out := runText(f.a, "done", s, "--as", "crab"); code == 0 {
		t.Fatalf("done with a note naming a commit that is not on origin/main: exit %d, want a refusal\n%s", code, out)
	}
	lgit(t, f.other, "checkout", "-q", "main")
	f.moveMain("squash.txt", "squash\n")
	lgit(t, f.a.Cwd, "fetch", "-q", "origin")
	execute(t, f.a, "note", s, "hug land (crab): on main "+lgit(t, f.a.Cwd, "rev-parse", "origin/main")+" (CI RUN 1 3/3)")
	if code, out := runText(f.a, "done", s, "--as", "crab"); code != 0 {
		t.Fatalf("done with an 'on main' note naming a real commit made after the approval: exit %d\n%s", code, out)
	}
}

// A deduce 'landed SHA on main' note (a land by hand) counts the same way.
func TestDoneAfterDeduceLandedNoteCloses(t *testing.T) {
	t.Parallel()
	f := newLandFix(t, "")
	h, _ := f.task("By hand", "h.txt", "h\n")
	f.moveMain("hand.txt", "hand\n")
	lgit(t, f.a.Cwd, "fetch", "-q", "origin")
	sha := lgit(t, f.a.Cwd, "rev-parse", "origin/main")
	execute(t, f.a, "note", h, "landed "+sha[:7]+" on main 2026-12-22: By hand")
	if code, out := runText(f.a, "done", h, "--as", "crab"); code != 0 {
		t.Fatalf("done with a 'landed' note: exit %d\n%s", code, out)
	}
}

// crab's AMEND on a14c1fa: a land note from an earlier round does not
// excuse a newer approval that is not on main. Round 1 lands (its commit
// dated two hours back); round 2 is approved and unlanded: done refuses;
// land it: done closes.
func TestDoneRefusedForUnlandedSecondRound(t *testing.T) {
	f := newLandFix(t, "")
	x, _ := f.task("Two rounds", "r1.txt", "one\n")
	t.Setenv("GIT_COMMITTER_DATE", time.Now().Add(-2*time.Hour).Format(time.RFC3339))
	if code, out := f.land(x); code != 0 {
		t.Fatalf("land round 1: exit %d\n%s", code, out)
	}
	os.Unsetenv("GIT_COMMITTER_DATE") // t.Setenv restores it at the end
	lgit(t, f.a.Cwd, "fetch", "-q", "origin")
	w := "w" + x
	// Round 1 is on main, so its land removed the branch (qv0wy1): round 2
	// starts a new branch of the same name from main.
	lgit(t, f.a.Cwd, "checkout", "-q", "-b", f.prefix+x, "origin/main")
	if err := os.WriteFile(filepath.Join(f.a.Cwd, "r2.txt"), []byte("two\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	lgit(t, f.a.Cwd, "add", "-A")
	lgit(t, f.a.Cwd, "commit", "-q", "-m", "Round two ("+x+")")
	lgit(t, f.a.Cwd, "push", "-q", "origin", f.prefix+x)
	tip := lgit(t, f.a.Cwd, "rev-parse", "HEAD")
	lgit(t, f.a.Cwd, "checkout", "-q", "main")
	execute(t, f.a, "review", x, "--by", "crab", "--as", w)
	f.answer(x, "APPROVE "+tip[:10]+" (CI 2 3/3)")
	if !strings.Contains(notesOf(t, f.a, x), "on main") {
		t.Fatalf("round 1's land note is missing:\n%s", notesOf(t, f.a, x))
	}
	code, out := runText(f.a, "done", x, "--as", "crab")
	if code == 0 || !strings.Contains(out, "fix: hug land "+x) {
		t.Fatalf("done on round 2 (not on main) with round 1's land note: exit %d, want a refusal\n%s", code, out)
	}
	if code, out := f.land(x); code != 0 {
		t.Fatalf("land round 2: exit %d\n%s", code, out)
	}
	if code, out := runText(f.a, "done", x, "--as", "crab"); code != 0 {
		t.Fatalf("done after round 2's land: exit %d\n%s", code, out)
	}
}

// No origin/main to judge by: done closes as today.
func TestDoneWithoutOriginMainCloses(t *testing.T) {
	t.Parallel()
	a := boardApp(t)
	execute(t, a, "coordinator", "crab")
	id := newTicket(t, a, "No remote")
	execute(t, a, "take", id, "--model", "m", "--as", "w")
	execute(t, a, "check", id, "1", "--as", "w")
	execute(t, a, "review", id, "--by", "crab", "--as", "w")
	execute(t, a, "answer", id, "APPROVE 0123456789 (CI 1 3/3)", "--as", "crab")
	if code, out := runText(a, "done", id, "--as", "crab"); code != 0 {
		t.Fatalf("done with no origin/main: exit %d\n%s", code, out)
	}
}

// 8ae6df: a task not shipped yet is told to the coordinator with the command
// that writes the question for the release.
func TestLandWithoutAQuestionNamesAfterRelease(t *testing.T) {
	t.Parallel()
	f := newLandFix(t, "")
	f.peopleBoard()
	p, _ := f.taskChecks("Person", "p.txt", "built", personCheck)
	if code, out := f.land(p); code != 0 {
		t.Fatalf("land: exit %d\n%s", code, out)
	}
	st := stateOf(t, f.a, p)
	if st.Fields["asked_for"] != "crab" || !strings.Contains(st.Fields["asked_what"], "hug task ask "+p+" --to jhf --check 2 --after-release") {
		t.Fatalf("%s: asked_for %q asked_what %q", p, st.Fields["asked_for"], st.Fields["asked_what"])
	}
}
