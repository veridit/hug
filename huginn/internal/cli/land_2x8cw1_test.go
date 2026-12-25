package cli

import (
	"os"
	"strings"
	"testing"
)

// 2x8cw1: a green land writes a commit status on the exact SHA just before it
// pushes main (gh api repos/O/R/statuses/SHA, context hug/land, state success,
// 'CI run N; macOS on HOST'), so main's CI run can say already tested. A land
// that stops writes none; a status that cannot be written is one line, and the
// land goes on.

// statusCalls: the lines of the fake gh's log that write a commit status.
func (f *landFix) statusCalls() []string {
	var out []string
	for _, l := range strings.Split(f.calls(), "\n") {
		if strings.Contains(l, "/statuses/") {
			out = append(out, l)
		}
	}
	return out
}

func TestLandRecordsThePassOnTheExactShaBeforeMainMoves(t *testing.T) {
	f := newLandFix(t, "")
	f.macFix(macGreen, shardsCheck)
	id, _ := f.task("Feature", "feature.txt", "feature\n")
	f.setView(viewMacQueued) // GitHub never ran the macOS job: it ran here
	before := f.mainSHA()
	code, out := f.land(id)
	if code != 0 || f.mainSHA() == before {
		t.Fatalf("the land did not land: exit %d\n%s", code, out)
	}
	host, _ := os.Hostname()
	got := f.statusCalls()
	if len(got) != 1 {
		t.Fatalf("want one status written, got %d:\n%s", len(got), f.calls())
	}
	want := "api repos/{owner}/{repo}/statuses/" + f.mainSHA() + " -f state=success -f context=hug/land -f description=CI run 701; macOS on " + host
	if got[0] != want {
		t.Fatalf("the status call is\n  %s\nwant\n  %s", got[0], want)
	}
	at, _ := os.ReadFile(f.fake + "/status-main-at")
	if strings.TrimSpace(string(at)) != before {
		t.Fatalf("main was %q when the status was written, want %q (the status goes before the push)", strings.TrimSpace(string(at)), before)
	}
}

// One rule, not only when macOS ran here: a land whose jobs all ran on GitHub
// records its run too.
func TestLandRecordsThePassWhenGitHubRanEverything(t *testing.T) {
	t.Parallel()
	f := newLandFix(t, "")
	id, _ := f.task("Feature", "feature.txt", "feature\n")
	code, out := f.land(id)
	if code != 0 {
		t.Fatalf("the land did not land: exit %d\n%s", code, out)
	}
	got := f.statusCalls()
	if len(got) != 1 || !strings.HasSuffix(got[0], " -f description=CI run 701") || !strings.Contains(got[0], "statuses/"+f.mainSHA()+" ") {
		t.Fatalf("want one status on main's SHA ending 'CI run 701', got %q", got)
	}
}

func TestLandThatStopsRecordsNoPass(t *testing.T) {
	t.Parallel()
	f := newLandFix(t, "")
	id, _ := f.task("Feature", "feature.txt", "feature\n")
	f.setView(viewRed)
	before := f.mainSHA()
	code, out := f.land(id)
	if code == 0 || f.mainSHA() != before {
		t.Fatalf("a red land landed: exit %d\n%s", code, out)
	}
	if got := f.statusCalls(); len(got) != 0 {
		t.Fatalf("a land that stopped on a red job wrote a status: %q", got)
	}
}

func TestLandWhereMainMovedRecordsNoPass(t *testing.T) {
	t.Parallel()
	f := newLandFix(t, "")
	id, _ := f.task("Feature", "feature.txt", "feature\n")
	f.onWait = func(n int) {
		if n == 1 {
			f.moveMain("other.txt", "other\n")
		}
	}
	f.pending(701, 1)
	code, out := f.land(id)
	if code != 0 {
		t.Fatalf("the land did not go through on the second round: exit %d\n%s", code, out)
	}
	got := f.statusCalls()
	if len(got) != 1 || !strings.Contains(got[0], "statuses/"+f.mainSHA()+" ") {
		t.Fatalf("want one status, on the SHA that reached main (not on the round main moved under), got %q", got)
	}
}

func TestLandGoesOnWhenTheStatusCannotBeWritten(t *testing.T) {
	t.Parallel()
	f := newLandFix(t, "")
	id, _ := f.task("Feature", "feature.txt", "feature\n")
	f.write("status-fail", "")
	before := f.mainSHA()
	code, out := f.land(id)
	if code != 0 || f.mainSHA() == before {
		t.Fatalf("a status that cannot be written stopped the land: exit %d\n%s", code, out)
	}
	n := 0
	for _, l := range strings.Split(out, "\n") {
		if strings.Contains(l, "could not record the pass") && strings.Contains(l, "main will run in full") {
			n++
		}
	}
	if n != 1 {
		t.Fatalf("want one line 'could not record the pass ... main will run in full', got %d:\n%s", n, out)
	}
	if !strings.Contains(out, "HTTP 403") {
		t.Fatalf("the line does not say what gh said:\n%s", out)
	}
}
