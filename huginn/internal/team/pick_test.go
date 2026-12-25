package team

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math/rand"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/veridit/hug/internal/names"
)

// repoWithBoard makes r.c.Cwd a repository checkout whose board holds one
// task file per spec: names (assignee and held_by) and the date the task was
// last touched. notes, if not empty, is the Notes section.
func (r *rig) board(files map[string]string) {
	r.t.Helper()
	if err := os.MkdirAll(filepath.Join(r.c.Cwd, ".git"), 0o755); err != nil {
		r.t.Fatal(err)
	}
	for id, body := range files {
		p := filepath.Join(r.c.Cwd, ".hug", "tasks", id[:1], id+".md")
		os.MkdirAll(filepath.Dir(p), 0o755)
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			r.t.Fatal(err)
		}
	}
}

func taskFile(id, state, updated string, assignee []string, notes string) string {
	a, _ := json.Marshal(assignee)
	s := fmt.Sprintf("---\nid: %s\ntitle: \"t\"\nstate: %q\nassignee: %s\nheld_by: %s\ncreated: 2020-01-01\nupdated: %s\n---\n\n## Goal\ng\n\n", id, state, a, a, updated)
	if notes != "" {
		s += "## Notes\n\n" + notes + "\n\n"
	}
	return s + "## History\n- " + updated + " todo -> doing/active (take)\n"
}

func allBut(keep string) []string {
	var out []string
	for _, n := range names.List {
		if n != keep {
			out = append(out, n)
		}
	}
	return out
}

func forkedName(r *rig) string {
	f := r.lastFork()
	for i, a := range f {
		if a == "--name" {
			return f[i+1]
		}
	}
	return ""
}

// 2z2kdh check 1: with no name, hug picks a name from the list that no task
// on the board has as assignee or note author in the last 30 days.
func TestRunPicksANameTheBoardDoesNotUse(t *testing.T) {
	r := newRig(t)
	r.c.Name = ""
	r.c.Rand = rand.New(rand.NewSource(1))
	// "Now" is 2030-01-02. Everyone but "lynx"-like free pick is busy: the
	// assignees of a recent task, the author of a recent note, the holders of
	// an old one (older than 30 days: free again).
	free, old, noted := "otter", "fox", "owl"
	busy := []string{}
	for _, n := range allBut(free) {
		if n != old && n != noted {
			busy = append(busy, n)
		}
	}
	r.board(map[string]string{
		"aaaaaa": taskFile("aaaaaa", "doing", "2029-12-30", busy, ""),
		"bbbbbb": taskFile("bbbbbb", "done", "2029-11-01", []string{free}, old+" 2029-11-02: an old note"),
		"cccccc": taskFile("cccccc", "done", "2029-12-20", nil, "crab 2029-12-21: note\n\n"+noted+" 2029-12-25 a later note"),
	})
	// otter and fox held a task 62 days ago, owl wrote a note 8 days ago: owl
	// is in use, and across many picks it is never the one chosen.
	picked := map[string]bool{}
	for seed := int64(0); seed < 40; seed++ {
		r.c.Rand = rand.New(rand.NewSource(seed))
		r.exec = nil
		if err := r.c.Run("mechanic"); err != nil {
			t.Fatal(err)
		}
		got := forkedName(r)
		if got != free && got != old {
			t.Fatalf("seed %d picked %q; free were %q and %q (old holders)", seed, got, free, old)
		}
		picked[got] = true
		if e := strings.Join(r.envs[len(r.envs)-1], "\n"); !strings.Contains(e, "HUG_USER="+got) {
			t.Fatalf("the member does not run as %s: %s", got, e)
		}
	}
	if !picked[free] || !picked[old] {
		t.Fatalf("40 picks gave %v; both %q (old assignee) and %q (old note author) are free", picked, free, old)
	}
}

// Ruling 3: never a digit suffix: when every name is in use, Run refuses.
func TestRunRefusesWhenEveryNameIsInUse(t *testing.T) {
	r := newRig(t)
	r.c.Name = ""
	r.board(map[string]string{"aaaaaa": taskFile("aaaaaa", "doing", "2029-12-30", names.List, "")})
	err := r.c.Run("mechanic")
	if err == nil || !strings.Contains(err.Error(), "\nfix: ") {
		t.Fatalf("Run = %v; want a refusal with a fix: line", err)
	}
	if len(r.exec) != 0 {
		t.Fatalf("forked %v although no name was free", r.exec)
	}
}

// Q4: --name wins and is used as given.
func TestRunKeepsAGivenName(t *testing.T) {
	r := newRig(t)
	r.c.Name = "wren"
	r.board(map[string]string{"aaaaaa": taskFile("aaaaaa", "doing", "2029-12-30", []string{"wren"}, "")})
	if err := r.c.Run("mechanic"); err != nil {
		t.Fatal(err)
	}
	if forkedName(r) != "wren" {
		t.Fatalf("name = %q, want wren", forkedName(r))
	}
}

// Q1: a live session's name is in use; a file whose pid is dead is not.
func TestRunSkipsLiveSessionNamesButNotDeadOnes(t *testing.T) {
	r := newRig(t)
	r.c.Name = ""
	r.board(map[string]string{"aaaaaa": taskFile("aaaaaa", "doing", "2029-12-30", allBut("otter"), "")})
	os.MkdirAll(r.c.liveDir(), 0o755)
	write := func(name string, pid int) {
		b, _ := json.Marshal(map[string]any{"pid": pid, "role": "mechanic", "board": r.c.Board, "started": "2030-01-02T00:00:00Z"})
		os.WriteFile(filepath.Join(r.c.liveDir(), name+".json"), b, 0o644)
	}
	write("otter", os.Getpid())
	if err := r.c.Run("mechanic"); err == nil {
		t.Fatalf("Run picked %q although the only free name is held by a live session", forkedName(r))
	}
	cmd := exec.Command("true")
	cmd.Run()
	write("otter", cmd.Process.Pid) // exited and waited for: dead
	if err := r.c.Run("mechanic"); err != nil {
		t.Fatal(err)
	}
	if forkedName(r) != "otter" {
		t.Fatalf("name = %q, want otter: its live file names a dead pid", forkedName(r))
	}
}

// Q1/Q3: while the member runs there is DATA/team/live/NAME.json with pid,
// role, board and start (NAME.KEY.json since a4zj2d); when Run ends it is gone.
func TestRunKeepsALiveFileWhileTheMemberRuns(t *testing.T) {
	r := newRig(t)
	r.c.Name = "wren"
	var during Live
	rec := r.c.Exec
	r.c.Exec = func(p string, a []string, d string, env []string) error {
		b, err := os.ReadFile(r.c.livePath("wren"))
		if err != nil {
			t.Errorf("no live file while the member runs: %v", err)
		} else if err := json.Unmarshal(b, &during); err != nil {
			t.Errorf("live file %q: %v", b, err)
		}
		return rec(p, a, d, env)
	}
	if err := r.c.Run("mechanic"); err != nil {
		t.Fatal(err)
	}
	if during.Pid != os.Getpid() || during.Role != "mechanic" || during.Board != r.c.Board || during.Started == "" {
		t.Fatalf("live file = %+v; want pid %d, role mechanic, board %s, a start time", during, os.Getpid(), r.c.Board)
	}
	if _, err := os.Stat(r.c.livePath("wren")); !os.IsNotExist(err) {
		t.Fatalf("live file stays after the run ended: %v", err)
	}
}

// Q2: one line per role, every role even at 0.
func TestLsShowsEveryRoleWithItsLiveCount(t *testing.T) {
	r := newRig(t)
	os.MkdirAll(r.c.liveDir(), 0o755)
	for _, m := range []struct{ name, role string }{{"lynx", "mechanic"}, {"badger", "mechanic"}, {"gone", "mechanic"}} {
		pid := os.Getpid()
		if m.name == "gone" {
			cmd := exec.Command("true")
			cmd.Run()
			pid = cmd.Process.Pid
		}
		b, _ := json.Marshal(map[string]any{"pid": pid, "role": m.role, "board": r.c.Board, "started": "2030-01-02T00:00:00Z"})
		os.WriteFile(filepath.Join(r.c.liveDir(), m.name+".json"), b, 0o644)
	}
	if err := r.c.Ls(); err != nil {
		t.Fatal(err)
	}
	want := "architect  0 live\nengineer  0 live\nforeman  0 live\nmechanic  2 live: badger, lynx\n"
	if r.out.String() != want {
		t.Fatalf("hug team ls printed\n%s\nwant\n%s", r.out.String(), want)
	}
}

// Q4 through Main: with no --name the starter's HUG_USER (here the
// coordinator's) is not the member's name.
func TestMainRunIgnoresHugUserWithoutName(t *testing.T) {
	r := newRig(t)
	t.Setenv("HUG_HOME", t.TempDir())
	t.Setenv("HUG_USER", "crab")
	for _, g := range [][]string{{"init", "-q"}, {"-c", "user.name=T", "-c", "user.email=t@example.invalid", "commit", "-q", "--allow-empty", "-m", "init"}} {
		if o, err := exec.Command("git", append([]string{"-C", r.c.Cwd}, g...)...).CombinedOutput(); err != nil {
			t.Fatalf("git %v: %s %v", g, o, err)
		}
	}
	// Every name but fox is in use, so the pick is fox; "crab" is in the list
	// and in use, and the member must not be it.
	r.board(map[string]string{"aaaaaa": taskFile("aaaaaa", "doing", time.Now().UTC().Format("2006-01-02"), allBut("fox"), "")})
	old := Tell
	Tell = nil
	t.Cleanup(func() { Tell = old })
	var out, errOut bytes.Buffer
	if code := Main([]string{"run", "mechanic", "--cwd", r.c.Cwd, "--pig", r.c.Pig}, "v1", &out, &errOut); code != 0 {
		t.Fatalf("exit %d: %s%s", code, out.String(), errOut.String())
	}
	logs := strings.Join(r.builds(), "\n")
	if !strings.Contains(logs, "--fork") || !strings.Contains(logs, "--name fox ") {
		t.Fatalf("the member was started as the coordinator:\n%s", logs)
	}
}

// sqmry3 check 1: a picked name is never a name hug msg who lists (a jcode
// or PiG session of another repository or client), though the board does
// not use it.
func TestRunNeverPicksAWhoName(t *testing.T) {
	r := newRig(t)
	r.c.Name = ""
	free, other := "otter", "fox"
	busy := []string{}
	for _, n := range allBut(free) {
		if n != other {
			busy = append(busy, n)
		}
	}
	r.board(map[string]string{"aaaaaa": taskFile("aaaaaa", "doing", "2029-12-30", busy, "")})
	r.c.WhoNames = func() []string { return []string{other} }
	for seed := int64(0); seed < 40; seed++ {
		r.c.Rand = rand.New(rand.NewSource(seed))
		r.exec = nil
		if err := r.c.Run("mechanic"); err != nil {
			t.Fatal(err)
		}
		if got := forkedName(r); got != free {
			t.Fatalf("seed %d picked %q; %q is live in hug msg who, so only %q is free", seed, got, other, free)
		}
	}
	r.c.WhoNames = func() []string { return []string{other, free} }
	r.exec = nil
	err := r.c.Run("mechanic")
	if err == nil || !strings.Contains(err.Error(), "\nfix: ") || len(r.exec) != 0 {
		t.Fatalf("with every name taken Run = %v, forked %v; want a refusal with a fix: line", err, r.exec)
	}
}

// usedOn is a board where each name of List has one finished task, dated by
// day(name), and a hug.toml whose coordinator is crab.
func (r *rig) usedOn(day func(name string) string) {
	r.t.Helper()
	files := map[string]string{}
	for i, n := range names.List {
		id := fmt.Sprintf("u%05d", i)
		files[id] = taskFile(id, "done", day(n), []string{n}, "")
	}
	r.board(files)
	toml := "[people.jhf]\nname = \"J\"\n\n[board]\ncoordinator = \"crab\"\n"
	if err := os.WriteFile(filepath.Join(r.c.Cwd, ".hug", "tasks", "hug.toml"), []byte(toml), 0o644); err != nil {
		r.t.Fatal(err)
	}
}

// 9rz2we check 1: "now" is 2030-01-02, so every name used on 2029-12-04 or
// later is inside the 30 days. All 80 are; the one unused longest is given,
// and crab, the coordinator, is never given though it rested longest.
func TestRunGivesTheNameUnusedLongestWhenAllWereUsedThisMonth(t *testing.T) {
	r := newRig(t)
	r.c.Name = ""
	r.usedOn(func(n string) string {
		switch n {
		case "crab":
			return "2029-12-04"
		case "kite":
			return "2029-12-05"
		}
		return "2029-12-2" + fmt.Sprint(len(n)%10)
	})
	for seed := int64(0); seed < 40; seed++ {
		r.c.Rand = rand.New(rand.NewSource(seed))
		r.exec = nil
		if err := r.c.Run("mechanic"); err != nil {
			t.Fatalf("seed %d: %v", seed, err)
		}
		if got := forkedName(r); got != "kite" {
			t.Fatalf("seed %d picked %q; kite rested longest (2029-12-05), crab is reserved", seed, got)
		}
	}
}

// 9rz2we check 2: a live member's name and the name of an unfinished task's
// assignee (todo, doing, in review: a doing task at stage review) are never
// given, though they rested longest.
func TestRunNeverGivesALiveNameOrOneHoldingUnfinishedWork(t *testing.T) {
	r := newRig(t)
	r.c.Name = ""
	r.usedOn(func(n string) string {
		switch n {
		case "otter", "fox", "owl", "bear":
			return "2029-12-04"
		case "kite":
			return "2029-12-10"
		}
		return "2029-12-28"
	})
	r.board(map[string]string{
		"fox000": taskFile("fox000", "todo", "2029-12-04", []string{"fox"}, ""),
		"owl000": strings.Replace(taskFile("owl000", "doing", "2029-12-04", []string{"owl"}, ""), "\n---\n", "\nstage: \"review\"\n---\n", 1),
		"bear00": taskFile("bear00", "doing", "2029-12-04", []string{"bear"}, ""),
	})
	os.MkdirAll(r.c.liveDir(), 0o755)
	b, _ := json.Marshal(map[string]any{"pid": os.Getpid(), "role": "mechanic", "board": r.c.Board, "started": "2030-01-02T00:00:00Z"})
	os.WriteFile(filepath.Join(r.c.liveDir(), "otter.json"), b, 0o644)
	for seed := int64(0); seed < 40; seed++ {
		r.c.Rand = rand.New(rand.NewSource(seed))
		r.exec = nil
		if err := r.c.Run("mechanic"); err != nil {
			t.Fatalf("seed %d: %v", seed, err)
		}
		if got := forkedName(r); got != "kite" {
			t.Fatalf("seed %d picked %q; otter is live, fox/owl/bear hold work: kite (2029-12-10) is the longest unused free name", seed, got)
		}
	}
}

// 9rz2we check 3: a name not used in 30 days goes before one used 29 days
// ago, and among those it is random, not the oldest.
func TestRunGivesANameUnusedFor30DaysBeforeAnyUsedLater(t *testing.T) {
	r := newRig(t)
	r.c.Name = ""
	r.usedOn(func(n string) string {
		switch n {
		case "fox":
			return "2029-10-01"
		case "wolf":
			return "2029-12-01"
		case "cat":
			return "2029-12-03" // 30 days before 2030-01-02 is 2029-12-03: not before it, so in use
		}
		return "2029-12-28"
	})
	picked := map[string]bool{}
	for seed := int64(0); seed < 60; seed++ {
		r.c.Rand = rand.New(rand.NewSource(seed))
		r.exec = nil
		if err := r.c.Run("mechanic"); err != nil {
			t.Fatalf("seed %d: %v", seed, err)
		}
		got := forkedName(r)
		if got != "fox" && got != "wolf" {
			t.Fatalf("seed %d picked %q; only fox and wolf were unused for 30 days", seed, got)
		}
		picked[got] = true
	}
	if !picked["fox"] || !picked["wolf"] {
		t.Fatalf("60 picks gave %v; among the names unused for 30 days the choice is random", picked)
	}
}

// je6dqa: the pick for a plain session follows its id (the same session, the
// same name), differs between sessions, and never gives a name held by a live
// msg session or one asked for in also, nor one that sounds like a held one.
func TestPickForSessionFollowsTheIDAndSkipsHeldNames(t *testing.T) {
	c := Config{DataDir: t.TempDir(), Cwd: t.TempDir(), Now: func() time.Time { return time.Date(2026, 12, 25, 9, 0, 0, 0, time.UTC) }}
	seen := map[string]bool{}
	for i := 0; i < 40; i++ {
		id := fmt.Sprintf("session-%d", i)
		a, err := c.PickForSession(id, nil)
		b, _ := c.PickForSession(id, nil)
		if err != nil || a == "" || a != b {
			t.Fatalf("%s: %q then %q (%v), want the same name", id, a, b, err)
		}
		seen[a] = true
	}
	if len(seen) < 15 {
		t.Errorf("40 sessions got %d different names: the pick ignores the id", len(seen))
	}
	first, _ := c.PickForSession("session-1", nil)
	c.WhoNames = func() []string { return []string{first} }
	if got, err := c.PickForSession("session-1", nil); err != nil || got == first || names.Alike(got, first) {
		t.Errorf("with %s held by a live session the pick is %q (%v)", first, got, err)
	}
	c.WhoNames = nil
	if got, err := c.PickForSession("session-1", []string{first}); err != nil || got == first {
		t.Errorf("with %s asked for the pick is %q (%v)", first, got, err)
	}
}
