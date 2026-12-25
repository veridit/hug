package cli

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// 8vw5fy points 3 and 4: next offers a listed defect's task after the plan
// and before the rest; plan prints the listed ones not in it; done on an
// epic is refused while a row belongs to it or a descendant.

func TestNextOffersAListedDefectAfterThePlanAndBeforeTheRest(t *testing.T) {
	t.Parallel()
	a := boardApp(t)
	feature := newTicket(t, a, "A feature, first in rank")
	planned := newTicket(t, a, "Planned")
	defect := newTicket(t, a, "A listed defect, last in rank")
	if got := nextID(t, a); got != feature {
		t.Fatalf("before any list, next = %s, want %s", got, feature)
	}
	defectsBoardFiles(t, a, `["k.tsv"]`, map[string]string{"k.tsv": "row\t" + defect + "\n"})
	if got := nextID(t, a); got != defect {
		t.Errorf("with the row, next = %s, want the defect %s before the feature", got, defect)
	}
	execute(t, a, "plan", planned)
	if got := nextID(t, a); got != planned {
		t.Errorf("with a plan, next = %s, want the planned %s before the defect", got, planned)
	}
}

func TestNextCostsNothingWithoutDefectsAndTwoQuickGitCallsWith(t *testing.T) {
	a := boardApp(t)
	id := newTicket(t, a, "Held")
	var calls [][]string
	defectGitTrace = func(args []string) { calls = append(calls, args) }
	defer func() { defectGitTrace = nil }()
	nextID(t, a)
	if len(calls) != 0 {
		t.Errorf("no [defects]: next started git %v", calls)
	}
	defectsBoardFiles(t, a, `["k.tsv"]`, map[string]string{"k.tsv": "row\t" + id + "\n"})
	calls = nil
	nextID(t, a)
	if len(calls) != 2 || calls[0][0] != "rev-parse" || calls[1][0] != "ls-files" {
		t.Errorf("with [defects], next started %v, want one rev-parse and one ls-files, no history log", calls)
	}
}

func TestNextWithAFailingListStillAnswers(t *testing.T) {
	a := boardApp(t)
	id := newTicket(t, a, "Held")
	defectsBoardFiles(t, a, `["k.tsv"]`, map[string]string{"k.tsv": "row\t" + id + "\n"})
	defectGitFail = func([]string) error { return errors.New("simulated") }
	defer func() { defectGitFail = nil }()
	if got := nextID(t, a); got != id {
		t.Errorf("next = %s, want %s: a broken list must not stop next", got, id)
	}
}

func TestPlanPrintsTheListedDefectsThatAreNotInIt(t *testing.T) {
	t.Parallel()
	a := boardApp(t)
	in := newTicket(t, a, "In the plan")
	out := newTicket(t, a, "Listed, not planned")
	defectsBoardFiles(t, a, `["k.tsv"]`, map[string]string{"k.tsv": "r\t" + in + "\nr\t" + out + "\n"})
	execute(t, a, "plan", in)
	code, text := runText(a, "plan")
	if code != 0 || !strings.Contains(text, out+"  1 row  Listed, not planned") || strings.Contains(text, in+"  1 row") {
		t.Errorf("exit %d, want only %s among the known defects not in the plan:\n%s", code, out, text)
	}
}

func TestDoneOnAnEpicIsRefusedWhileARowBelongsToItOrAChild(t *testing.T) {
	t.Parallel()
	a := boardApp(t)
	epic := newTicket(t, a, "Epic")
	leaf := newTicket(t, a, "Leaf")
	execute(t, a, "set", leaf, "--parent", epic)
	execute(t, a, "take", leaf, "--model", "claude-sonnet-5-5", "--as", "wren")
	execute(t, a, "check", leaf, "1", "evidence")
	execute(t, a, "done", leaf)
	execute(t, a, "take", epic, "--model", "claude-sonnet-5-5", "--as", "wren")
	execute(t, a, "check", epic, "1", "evidence")
	defectsBoardFiles(t, a, `["k.tsv"]`, map[string]string{"k.tsv": "row\t" + leaf + "\n"})
	for _, id := range []string{epic} {
		code, out := runText(a, "done", id)
		if code == 0 || !strings.Contains(out, "k.tsv:1") || !strings.Contains(out, "fix: hug task defects") {
			t.Errorf("done %s: exit %d, want a refusal naming k.tsv:1 and 'fix: hug task defects':\n%s", id, code, out)
		}
	}
	defectsBoardFiles(t, a, `["k.tsv"]`, map[string]string{"k.tsv": "# gone\n"})
	if code, out := runText(a, "done", epic); code != 0 {
		t.Errorf("row gone: done %s exit %d:\n%s", epic, code, out)
	}
}

func doingWithCheckTicked(t *testing.T, a *App, id string) {
	t.Helper()
	execute(t, a, "take", id, "--model", "claude-sonnet-5-5", "--as", "wren")
	execute(t, a, "check", id, "1", "evidence")
}

func TestDoneOnATaskWithARowIsRefusedNamingFolderAndBranch(t *testing.T) {
	t.Parallel()
	a := boardApp(t)
	id := newTicket(t, a, "Listed")
	doingWithCheckTicked(t, a, id)
	defectsBoardFiles(t, a, `["k.tsv"]`, map[string]string{"k.tsv": "row\t" + id + "\n"})
	code, out := runText(a, "done", id)
	// resolved: git names the folder in its long form, t.TempDir on Windows may not (RUNNER~1)
	if code == 0 || !strings.Contains(out, "k.tsv:1") || !strings.Contains(out, "fix: hug task defects") ||
		!strings.Contains(out, "read in "+resolvedPath(a.Cwd)) || !strings.Contains(out, "branch ") {
		t.Errorf("exit %d, want a refusal naming k.tsv:1, the folder %s and the branch:\n%s", code, a.Cwd, out)
	}
	defectsBoardFiles(t, a, `["k.tsv"]`, map[string]string{"k.tsv": "# gone\n"})
	if code, out := runText(a, "done", id); code != 0 {
		t.Errorf("row gone: exit %d:\n%s", code, out)
	}
}

func TestDoneWithAnUnreadableListIsRefusedNotLetThrough(t *testing.T) {
	a := boardApp(t)
	id := newTicket(t, a, "Listed")
	doingWithCheckTicked(t, a, id)
	defectsBoardFiles(t, a, `["k.tsv"]`, map[string]string{"k.tsv": "row\t" + id + "\n"})
	defectGitFail = func(args []string) error {
		if args[0] == "ls-files" {
			return errors.New("fatal: simulated")
		}
		return nil
	}
	defer func() { defectGitFail = nil }()
	code, out := runText(a, "done", id)
	if code == 0 || !strings.Contains(out, "simulated") || !strings.Contains(out, "fix:") {
		t.Errorf("exit %d, want done refused with git's words and a fix:\n%s", code, out)
	}
	// and a list file that cannot be read
	defectGitFail = nil
	if e := os.Chmod(filepath.Join(a.Cwd, "k.tsv"), 0); e != nil {
		t.Fatal(e)
	}
	if code, out := runText(a, "done", id); code == 0 || !strings.Contains(out, "k.tsv") || !strings.Contains(out, "fix:") {
		t.Errorf("unreadable file: exit %d, want a refusal naming it:\n%s", code, out)
	}
}

func TestDoneWithNoDefectsTableStartsNoGit(t *testing.T) {
	a := boardApp(t)
	id := newTicket(t, a, "Plain")
	doingWithCheckTicked(t, a, id)
	n := 0
	defectGitTrace = func([]string) { n++ }
	defer func() { defectGitTrace = nil }()
	if code, out := runText(a, "done", id); code != 0 || n != 0 {
		t.Errorf("exit %d, %d git calls, want 0 and 0:\n%s", code, n, out)
	}
}
