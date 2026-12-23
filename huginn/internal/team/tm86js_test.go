package team

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// handsOver is what hug does when the member runs hug task note ID
// --handover under hug team run: the restart marker with the handover flag.
func handsOver(t *testing.T, env []string, task string) {
	t.Helper()
	for _, e := range env {
		if p, ok := strings.CutPrefix(e, "HUG_TEAM_RESTART="); ok {
			os.MkdirAll(filepath.Dir(p), 0o755)
			if err := os.WriteFile(p, []byte(`{"member":"wren","task":"`+task+`","at":"2030-01-02T03:04:05Z","handover":true}`+"\n"), 0o644); err != nil {
				t.Fatal(err)
			}
			return
		}
	}
	t.Fatal("the fork has no HUG_TEAM_RESTART")
}

// handoverRig runs the member through script: pig n ends the way script[n]
// says ("handover", "done", anything else: quits). progress is what the run
// sees the task gained at each handover.
func handoverRig(t *testing.T, script []string, progress func(n int) string) (*rig, *[]string, *[]string) {
	return handoverRigErr(t, script, progress, func(int) bool { return false })
}

// handoverRigErr is handoverRig where Progress fails when fails(n).
func handoverRigErr(t *testing.T, script []string, progress func(n int) string, fails func(n int) bool) (*rig, *[]string, *[]string) {
	r := newRig(t)
	r.c.Task = "abc123"
	var told, assigned []string
	r.c.Notify = func(text string) error { told = append(told, text); return nil }
	r.c.AssignTask = func(name, dir, task string) (string, error) {
		assigned = append(assigned, name+" "+task)
		return "Title", nil
	}
	n := 0
	r.c.Progress = func(name, dir, task string) (string, error) {
		if fails(n) {
			return "", fmt.Errorf("hug task ls: exit 1")
		}
		return progress(n), nil
	}
	rec := r.c.Exec
	r.c.Exec = func(p string, a []string, d string, env []string) error {
		rec(p, a, d, env)
		n++
		if n <= len(script) {
			switch script[n-1] {
			case "handover":
				handsOver(t, env, "abc123")
			case "handover-other":
				handsOver(t, env, "other1")
			case "done":
				endsTask(t, env, "abc123")
			}
		}
		return nil
	}
	return r, &told, &assigned
}

// tm86js check 1: a handover then idle restarts the member on the same task,
// with a start message that says it continues after a handover.
func TestRunRestartsOnTheSameTaskAfterAHandover(t *testing.T) {
	r, told, assigned := handoverRig(t, []string{"handover"}, func(int) string { return "p" })
	if err := r.c.Run("engineer"); err != nil {
		t.Fatal(err)
	}
	if len(r.exec) != 2 {
		t.Fatalf("%d forks, want 2 (a handover, then the fresh session):\n%v", len(r.exec), r.exec)
	}
	second := strings.Join(r.exec[1], " ")
	for _, want := range []string{"Your task is abc123", "after a handover", "last handover note", "already exist"} {
		if !strings.Contains(second, want) {
			t.Fatalf("the restart's start message lacks %q: %s", want, second)
		}
	}
	for _, not := range []string{"worktree add", "take the next one queued", "Take it now"} {
		if strings.Contains(second, not) {
			t.Fatalf("the restart's start message has %q: %s", not, second)
		}
	}
	if !strings.Contains(r.out.String(), "handover") {
		t.Fatalf("hug did not say why it forks again:\n%s", r.out.String())
	}
	sess := func(a []string) string {
		for i, x := range a {
			if x == "--fork" {
				return a[i+1]
			}
		}
		return ""
	}
	if sess(r.exec[0]) == "" || sess(r.exec[0]) != sess(r.exec[1]) {
		t.Fatalf("the forks are not of one base: %q %q", sess(r.exec[0]), sess(r.exec[1]))
	}
	if len(*assigned) != 2 || (*assigned)[0] != (*assigned)[1] {
		t.Fatalf("AssignTask calls %q: the same member on the same task each time", *assigned)
	}
	// The second pig quit without a marker: that is told, as ever (g3j22b), not a cap.
	if len(*told) != 1 || !strings.Contains((*told)[0], "ended without hug task done") {
		t.Fatalf("told %q", *told)
	}
	if _, err := os.Stat(r.c.MarkerPath()); !os.IsNotExist(err) {
		t.Fatal("the marker was left behind")
	}
}

// tm86js check 2: the third handover with nothing gained since stops the run
// and tells the coordinator once, with a fix that starts it again.
func TestRunStopsAtAThirdHandoverWithNoProgress(t *testing.T) {
	r, told, _ := handoverRig(t, []string{"handover", "handover", "handover", "handover"}, func(int) string { return "same" })
	if err := r.c.Run("engineer"); err != nil {
		t.Fatal(err)
	}
	if len(r.exec) != 3 {
		t.Fatalf("%d forks, want 3 (the first and two restarts; no third restart)", len(r.exec))
	}
	if len(*told) != 1 {
		t.Fatalf("the coordinator was told %d times, want once: %q", len(*told), *told)
	}
	m := (*told)[0]
	if !strings.Contains(m, "abc123") || !strings.Contains(m, "handover") || !strings.Contains(m, "\nfix: hug team run engineer --name wren --task abc123") {
		t.Fatalf("the message: %s", m)
	}
}

// A new tick or commit between handovers (what Progress reads) resets the count.
func TestRunHandoverCountResetsWhenTheTaskGainedSomething(t *testing.T) {
	r, told, _ := handoverRig(t, []string{"handover", "handover", "handover", "handover", "handover"}, func(n int) string { return fmt.Sprintf("p%d", n) })
	if err := r.c.Run("engineer"); err != nil {
		t.Fatal(err)
	}
	if len(r.exec) != 6 {
		t.Fatalf("%d forks, want 6: five handovers each after progress, then the sixth pig quits", len(r.exec))
	}
	if len(*told) != 1 || !strings.Contains((*told)[0], "ended without hug task done") {
		t.Fatalf("told %q: only the last pig's quit", *told)
	}
}

// Progress between the first and the second handover only: the count starts
// again, so two more restarts follow before the stop.
func TestRunHandoverCountStartsAgainAfterProgress(t *testing.T) {
	// handover 1 sees p0, handover 2 sees p1 (new), 3 and 4 see p1, 5 sees p1: stop at the fifth.
	r, told, _ := handoverRig(t, []string{"handover", "handover", "handover", "handover", "handover", "handover"}, func(n int) string {
		if n <= 1 {
			return "p0"
		}
		return "p1"
	})
	if err := r.c.Run("engineer"); err != nil {
		t.Fatal(err)
	}
	if len(r.exec) != 4 {
		t.Fatalf("%d forks, want 4: p0 (restart 1), p1 new (restart 1 of the new count), p1 (restart 2), p1 (stop)", len(r.exec))
	}
	if len(*told) != 1 || !strings.Contains((*told)[0], "\nfix: hug team run") {
		t.Fatalf("told %q", *told)
	}
}

// done still behaves as before: after a handover restart, a done restarts
// with the next-task message, and the handover count does not carry over.
func TestRunDoneAfterAHandoverTakesTheNextTask(t *testing.T) {
	r, _, _ := handoverRig(t, []string{"handover", "done"}, func(int) string { return "p" })
	if err := r.c.Run("engineer"); err != nil {
		t.Fatal(err)
	}
	if len(r.exec) != 3 {
		t.Fatalf("%d forks, want 3", len(r.exec))
	}
	second, third := strings.Join(r.exec[1], " "), strings.Join(r.exec[2], " ")
	if !strings.Contains(second, "after a handover") {
		t.Fatalf("second: %s", second)
	}
	if strings.Contains(third, "after a handover") || strings.Contains(third, "Your task is") || !strings.Contains(third, "take the next one queued for you") {
		t.Fatalf("third: %s", third)
	}
}

// The count is per task: a handover of another task starts it again.
func TestRunHandoverCountIsPerTask(t *testing.T) {
	r, told, _ := handoverRig(t, []string{"handover", "handover", "handover-other", "handover-other", "handover-other"}, func(int) string { return "same" })
	if err := r.c.Run("engineer"); err != nil {
		t.Fatal(err)
	}
	if len(r.exec) != 5 {
		t.Fatalf("%d forks, want 5: two restarts of abc123, then two of other1, then the stop", len(r.exec))
	}
	if len(*told) != 1 || !strings.Contains((*told)[0], "other1") {
		t.Fatalf("told %q, want one message about other1", *told)
	}
}

// A done ends the count: the next task's handovers are counted from none.
func TestRunDoneEndsTheHandoverCount(t *testing.T) {
	r, told, _ := handoverRig(t, []string{"handover", "handover", "done", "handover", "handover"}, func(int) string { return "same" })
	if err := r.c.Run("engineer"); err != nil {
		t.Fatal(err)
	}
	if len(r.exec) != 6 {
		t.Fatalf("%d forks, want 6: two handover restarts, a done restart, two more handover restarts, the sixth pig quits", len(r.exec))
	}
	if len(*told) != 1 || !strings.Contains((*told)[0], "ended without hug task done") {
		t.Fatalf("told %q: only the last pig's quit", *told)
	}
}

// A Progress that fails now and then means nothing gained was seen: it does
// not start the count again, so the third handover still stops the run.
func TestRunHandoverCountSurvivesAFailingProgress(t *testing.T) {
	r, told, _ := handoverRigErr(t, []string{"handover", "handover", "handover", "handover"}, func(int) string { return "same" }, func(n int) bool { return n%2 == 0 })
	if err := r.c.Run("engineer"); err != nil {
		t.Fatal(err)
	}
	if len(r.exec) != 3 {
		t.Fatalf("%d forks, want 3: a failing Progress must not reset the count", len(r.exec))
	}
	if len(*told) != 1 || !strings.Contains((*told)[0], "\nfix: hug team run") {
		t.Fatalf("told %q", *told)
	}
}
