package team

import (
	"bytes"
	"encoding/json"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

// press feeds keys to the picker as a person would and returns the model.
func press(m picker, keys ...string) picker {
	for _, k := range keys {
		var msg tea.KeyMsg
		switch k {
		case "enter":
			msg = tea.KeyMsg{Type: tea.KeyEnter}
		case "esc":
			msg = tea.KeyMsg{Type: tea.KeyEsc}
		case "down":
			msg = tea.KeyMsg{Type: tea.KeyDown}
		case "up":
			msg = tea.KeyMsg{Type: tea.KeyUp}
		default:
			msg = tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(k)}
		}
		next, _ := m.Update(msg)
		m = next.(picker)
	}
	return m
}

func (r *rig) writeLive(name, role string, pid int) {
	r.t.Helper()
	os.MkdirAll(r.c.liveDir(), 0o755)
	raw, _ := json.Marshal(Live{Name: name, Pid: pid, Role: role, Board: r.c.Board, Started: "2030-01-02T03:04:00Z"})
	if err := os.WriteFile(r.c.livePath(name), raw, 0o644); err != nil {
		r.t.Fatal(err)
	}
}

func setHook[T any](t *testing.T, p *T, v T) {
	t.Helper()
	old := *p
	t.Cleanup(func() { *p = old })
	*p = v
}

// gitRepo makes r.c.Cwd a repository with a commit, as Main needs.
func (r *rig) gitRepo() {
	r.t.Helper()
	for _, g := range [][]string{{"init", "-q"}, {"-c", "user.name=T", "-c", "user.email=t@example.invalid", "commit", "-q", "--allow-empty", "-m", "init"}} {
		if o, err := exec.Command("git", append([]string{"-C", r.c.Cwd}, g...)...).CombinedOutput(); err != nil {
			r.t.Fatalf("git %v: %s %v", g, o, err)
		}
	}
	r.t.Setenv("HUG_HOME", filepath.Join(filepath.Dir(r.c.Cwd), "home"))
}

func pigLog(t *testing.T, r *rig) string {
	t.Helper()
	b, _ := os.ReadFile(r.log)
	return string(b)
}

// Check 2: choosing a role in the picker starts what hug team run ROLE starts,
// with the flags that were given.
func TestPickerChoiceStartsTheSameMemberAsTeamRunRole(t *testing.T) {
	r := newRig(t)
	r.gitRepo()
	run := func(args ...string) string {
		os.Remove(r.log)
		var out, errOut bytes.Buffer
		if code := Main(append([]string{"run"}, args...), "v1", &out, &errOut); code != 0 {
			t.Fatalf("exit %d: %s%s", code, out.String(), errOut.String())
		}
		return pigLog(t, r)
	}
	flags := []string{"--name", "wren", "--model", "anthropic/m-picker", "--cwd", r.c.Cwd, "--pig", r.c.Pig}
	want := run(append([]string{"mechanic"}, flags...)...)
	if !strings.Contains(want, "m-picker") {
		t.Fatalf("hug team run mechanic did not pass --model on: %q", want)
	}
	setHook(t, &isTerminal, func() bool { return true })
	var shown picker
	setHook(t, &runPicker, func(m picker, _ io.Reader, _ io.Writer) (*pickEntry, error) {
		shown = m
		for i, e := range m.entries {
			if e.Arg == "mechanic" {
				m.cur = i
			}
		}
		return press(m, "enter").chosen, nil
	})
	got := run(flags...)
	if len(shown.entries) == 0 {
		t.Fatal("the picker was not shown")
	}
	if got != want {
		t.Fatalf("the picker started\n%s\nhug team run mechanic starts\n%s", got, want)
	}
}

// Esc starts nothing: no pig runs, the exit is 0 and it says so.
func TestPickerEscStartsNothing(t *testing.T) {
	r := newRig(t)
	r.gitRepo()
	setHook(t, &isTerminal, func() bool { return true })
	setHook(t, &runPicker, func(m picker, _ io.Reader, _ io.Writer) (*pickEntry, error) {
		return press(m, "esc").chosen, nil
	})
	var out, errOut bytes.Buffer
	if code := Main([]string{"run", "--cwd", r.c.Cwd, "--pig", r.c.Pig}, "v1", &out, &errOut); code != 0 || !strings.Contains(out.String(), "nothing started") {
		t.Fatalf("exit %d: %s%s", code, out.String(), errOut.String())
	}
	if l := pigLog(t, r); l != "" {
		t.Fatalf("Esc started a pig: %q", l)
	}
}

// Check 5: without a terminal the old refusal and its fix line stay.
func TestTeamRunWithoutARoleAndWithoutATerminalRefuses(t *testing.T) {
	r := newRig(t)
	r.gitRepo()
	setHook(t, &isTerminal, func() bool { return false })
	setHook(t, &runPicker, func(picker, io.Reader, io.Writer) (*pickEntry, error) {
		t.Fatal("the picker ran without a terminal")
		return nil, nil
	})
	var out, errOut bytes.Buffer
	if code := Main([]string{"run", "--cwd", r.c.Cwd}, "v1", &out, &errOut); code != 2 || !strings.Contains(errOut.String(), "needs a ROLE") || !strings.Contains(errOut.String(), "fix: hug team run ") {
		t.Fatalf("exit %d: %s", code, errOut.String())
	}
}

// Check 3: a live file whose process has ended is not shown as running.
func TestPickerDoesNotShowAMemberWhoseProcessEnded(t *testing.T) {
	r := newRig(t)
	r.writeLive("otter", "engineer", os.Getpid())
	r.writeLive("heron", "mechanic", 4242424)
	lines := strings.Join(r.c.runningLines(), "\n")
	if !strings.Contains(lines, "otter  engineer") {
		t.Fatalf("a running member is missing: %q", lines)
	}
	if strings.Contains(lines, "heron") {
		t.Fatalf("a member whose process ended is shown: %q", lines)
	}
}

// A running member shows its task with title and what it waits on.
func TestPickerShowsTheTaskAndWhatItWaitsOn(t *testing.T) {
	r := newRig(t)
	r.writeLive("otter", "engineer", os.Getpid())
	setHook(t, &DoingRows, func(name, dir string) ([]byte, error) {
		if name != "otter" {
			t.Fatalf("rows asked for %q", name)
		}
		return []byte(`{"id":"abc123","title":"Fix the thing","stage":"waiting","waits":[{"text":"CI run 77","met":false}]}` + "\n"), nil
	})
	lines := strings.Join(r.c.runningLines(), "\n")
	if !strings.Contains(lines, "otter  engineer  abc123 Fix the thing · waits on CI run 77") {
		t.Fatalf("running lines: %q", lines)
	}
}

// Check 4: a foreman running in pig, or in another harness, is named and cannot
// be chosen, and hug team run foreman refuses with a fix line.
func TestPickerNamesARunningForemanAndWillNotStartAnother(t *testing.T) {
	for _, where := range []string{"pig", "jcode"} {
		t.Run(where, func(t *testing.T) {
			r := newRig(t)
			foremanRepo(t, r, foremanToml)
			r.c.Board = filepath.Join(r.c.Cwd, ".git")
			if where == "pig" {
				r.writeLive("crab", "foreman", os.Getpid())
				setHook(t, &LiveSessions, func(string, string) ([]string, error) { return nil, nil })
			} else {
				liveCrab(t, nil)
			}
			m := r.c.pickerModel(80)
			var f pickEntry
			for _, e := range m.entries {
				if e.Arg == Foreman {
					f = e
				}
			}
			if !f.Off || f.Brief != "crab is running: end that session first" {
				t.Fatalf("foreman line: %+v", f)
			}
			if m.entries[m.cur].Arg == Foreman {
				t.Fatalf("the cursor starts on the foreman")
			}
			for i, e := range m.entries {
				if e.Arg == Foreman {
					m.cur = i
				}
			}
			if got := press(m, "enter").chosen; got != nil {
				t.Fatalf("Enter on a running foreman chose %+v", got)
			}
			m = r.c.pickerModel(80)
			for _, k := range []string{"j", "j", "j", "j", "j", "k", "k", "k", "k", "k", "k", "down", "up"} {
				if m = press(m, k); m.entries[m.cur].Off {
					t.Fatalf("after %q the cursor stands on %q, which cannot be chosen", k, m.entries[m.cur].Arg)
				}
			}
			if where == "jcode" {
				r.c.Name = ""
				err := r.c.Run("foreman")
				if err == nil || !strings.Contains(err.Error(), "\nfix: ") || !strings.Contains(err.Error(), "crab is live already") {
					t.Fatalf("hug team run foreman: %v", err)
				}
			}
		})
	}
}

// The coordinator running in another harness is listed under Running now.
func TestPickerListsTheCoordinatorRunningElsewhere(t *testing.T) {
	r := newRig(t)
	foremanRepo(t, r, foremanToml)
	liveCrab(t, nil)
	if got := strings.Join(r.c.runningLines(), "\n"); !strings.Contains(got, "crab  foreman  jcode session fox") {
		t.Fatalf("running: %q", got)
	}
}

// The blocks: Running now first, then the roles; every line fits the width,
// and the briefs are at most 40 characters, a project role's its first sentence.
func TestPickerFramesFitAndBriefsAreShort(t *testing.T) {
	r := newRig(t)
	repo := foremanRepo(t, r, foremanToml)
	os.MkdirAll(filepath.Join(repo, ".hug", "team"), 0o755)
	os.WriteFile(filepath.Join(repo, ".hug", "team", "gardener.md"), []byte("---\nmodel: x/y\n---\n# Gardener\n\nYou water the plants every single morning before anyone is awake. Then more.\n"), 0o644)
	r.writeLive("otter", "engineer", os.Getpid())
	setHook(t, &DoingRows, func(string, string) ([]byte, error) {
		return []byte(`{"id":"abc123","title":"A task title that is very long and goes on past eighty columns for sure","stage":"doing"}`), nil
	})
	setHook(t, &Queued, func(name, dir string) (string, string, error) { return "zzz999", "Next one", nil })
	r.c.Name = "wren"
	for _, w := range []int{80, 120} {
		v := r.c.pickerModel(w).View()
		for _, l := range strings.Split(v, "\n") {
			if n := cells(l); n >= w {
				t.Fatalf("width %d: line of %d characters: %q", w, n, l)
			}
		}
		if i, j := strings.Index(v, "Running now"), strings.Index(v, "Start a new pig as"); i != 0 || j < i {
			t.Fatalf("blocks out of order:\n%s", v)
		}
		for _, l := range strings.Split(v, "\n") {
			if strings.Contains(l, "…") && !strings.HasPrefix(l, "  ") && !strings.HasPrefix(l, "> ") && !strings.HasPrefix(l, "Start") {
				t.Fatalf("a cut line lost its indent at %d: %q", w, l)
			}
		}
		if !strings.Contains(v, "> architect") || !strings.Contains(v, "takes zzz999 Next one") || !strings.Contains(v, "gardener") {
			t.Fatalf("frame at %d:\n%s", w, v)
		}
	}
	for _, e := range r.c.pickerModel(80).entries {
		if n := len([]rune(e.Brief)); n == 0 || n > BriefMax {
			t.Fatalf("role %s brief %q has %d characters", e.Arg, e.Brief, n)
		}
		if e.Arg == "gardener" && e.Brief != "You water the plants every single morni…" {
			t.Fatalf("project role brief %q", e.Brief)
		}
	}
}

// The would-take line is what hug task next --mine gives that name, and says so
// when a new name has nothing queued.
func TestPickerSaysWhichTaskAnEngineerWouldTake(t *testing.T) {
	r := newRig(t)
	var asked []string
	setHook(t, &Queued, func(name, dir string) (string, string, error) {
		asked = append(asked, name)
		if name == "wren" {
			return "abc123", "Wren's task", nil
		}
		return "", "", nil
	})
	r.c.Name = "wren"
	if got := r.c.wouldTake(); got != "takes abc123 Wren's task" {
		t.Fatalf("named: %q", got)
	}
	r.c.Name = "robin"
	if got := r.c.wouldTake(); got != "nothing is queued for robin" {
		t.Fatalf("named, nothing: %q", got)
	}
	r.c.Name = ""
	if got := r.c.wouldTake(); !strings.Contains(got, "a new name has none") || len(asked) != 2 {
		t.Fatalf("unnamed: %q, asked %v", got, asked)
	}
	r.c.Task = "def456"
	if got := r.c.wouldTake(); got != "takes task def456" {
		t.Fatalf("--task: %q", got)
	}
}

// A member of another repository's board is not running here.
func TestPickerLeavesOutMembersOfAnotherBoard(t *testing.T) {
	r := newRig(t)
	r.writeLive("otter", "engineer", os.Getpid())
	other := r.c
	other.Board = filepath.Join(filepath.Dir(r.c.Board), "elsewhere", ".git")
	raw, _ := json.Marshal(Live{Name: "heron", Pid: os.Getpid(), Role: "mechanic", Board: other.Board, Started: "2030-01-02T03:04:00Z"})
	os.WriteFile(other.livePath("heron"), raw, 0o644)
	lines := strings.Join(r.c.runningLines(), "\n")
	if !strings.Contains(lines, "otter") || strings.Contains(lines, "heron") {
		t.Fatalf("running here: %q", lines)
	}
}

// Keys that arrive together ("jj" in one read) are separate keys.
func TestPickerTakesKeysThatArriveTogether(t *testing.T) {
	r := newRig(t)
	m := r.c.pickerModel(80)
	one := press(press(m, "j"), "j")
	both := press(m, "jj")
	if one.cur != both.cur || both.cur == m.cur {
		t.Fatalf("j j put the cursor on %d, jj on %d (start %d)", one.cur, both.cur, m.cur)
	}
}
