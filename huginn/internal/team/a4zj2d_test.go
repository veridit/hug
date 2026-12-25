//go:build !windows

package team

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// a4zj2d (d): two projects may run the same member name at once. Identity is
// the repository's path, not its folder's name: two checkouts share one.
func twoRepos(t *testing.T) (a, b string) {
	root := t.TempDir()
	a, b = filepath.Join(root, "a", "proj", ".git"), filepath.Join(root, "b", "proj", ".git")
	for _, g := range []string{a, b} {
		if err := os.MkdirAll(g, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	return a, b
}

func registerIn(t *testing.T, r *stopRig, board, name string) {
	t.Helper()
	c := r.c
	c.Board, c.Name = board, name
	if _, _, err := c.register("engineer"); err != nil {
		t.Fatal(err)
	}
}

func TestSameNameLiveInTwoReposWithTheSameBasename(t *testing.T) {
	r := newStopRig(t)
	a, b := twoRepos(t)
	r.c.Procs = procsOf(map[int]string{os.Getpid(): "/opt/bin/hug team run engineer --name fox"})
	registerIn(t, r, a, "fox")
	registerIn(t, r, b, "fox")
	got := r.c.liveMembers()
	if len(got) != 2 || got[0].Name != "fox" || got[1].Name != "fox" || got[0].Board == got[1].Board {
		t.Fatalf("liveMembers = %+v; want fox live in both repositories", got)
	}
}

func TestAnOldFormLiveFileIsReadBesideANewOne(t *testing.T) {
	r := newStopRig(t)
	a, b := twoRepos(t)
	r.c.Procs = procsOf(map[int]string{os.Getpid(): "/opt/bin/hug team run engineer --name fox"})
	os.MkdirAll(r.c.liveDir(), 0o755)
	old, _ := json.Marshal(Live{Pid: os.Getpid(), Role: "engineer", Board: a})
	if err := os.WriteFile(filepath.Join(r.c.liveDir(), "fox.json"), old, 0o644); err != nil {
		t.Fatal(err)
	}
	registerIn(t, r, b, "fox")
	if got := r.c.liveMembers(); len(got) != 2 {
		t.Fatalf("liveMembers = %+v; want the old file's fox and the new one's", got)
	}
	// stop in b ends b's, and a's old file stays
	cb := r.c
	cb.Board = a
	if l, _ := cb.liveOf("fox"); l == nil || l.Board != a {
		t.Fatalf("liveOf in a = %+v; want the old file's run", l)
	}
}

func TestStopInOneRepoLeavesTheSameNameInTheOther(t *testing.T) {
	r := newStopRig(t)
	a, b := twoRepos(t)
	ma := startMember(t, r.dir, "fox")
	mb := startMember(t, t.TempDir(), "fox")
	os.MkdirAll(r.c.liveDir(), 0o755)
	for _, x := range []struct {
		board string
		pid   int
	}{{a, ma.run}, {b, mb.run}} {
		l := Live{Pid: x.pid, Role: "engineer", Board: x.board}
		raw, _ := json.Marshal(l)
		c := r.c
		c.Board = x.board
		if err := os.WriteFile(c.livePath("fox"), raw, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	r.c.Board = a
	if err := r.c.Stop("fox"); err != nil {
		t.Fatal(err)
	}
	<-ma.gone
	if !mb.alive(mb.run) || !mb.alive(mb.pig) {
		t.Fatalf("stopping fox in repo a ended fox in repo b")
	}
}

func TestStopRefusesANameOnlyAnotherRepoRuns(t *testing.T) {
	r := newStopRig(t)
	a, b := twoRepos(t)
	m := startMember(t, r.dir, "fox")
	os.MkdirAll(r.c.liveDir(), 0o755)
	raw, _ := json.Marshal(Live{Pid: m.run, Role: "engineer", Board: b})
	cb := r.c
	cb.Board = b
	os.WriteFile(cb.livePath("fox"), raw, 0o644)
	r.c.Board = a
	err := r.c.Stop("fox")
	if err == nil || !strings.Contains(err.Error(), filepath.Dir(b)) || !strings.Contains(err.Error(), "fix:") {
		t.Fatalf("Stop = %v; want a refusal naming %s with a fix", err, filepath.Dir(b))
	}
	if !m.alive(m.run) {
		t.Fatal("a refused stop ended the other repo's member")
	}
}

func TestLsCountsThisReposMembersOnly(t *testing.T) {
	r := newStopRig(t)
	a, b := twoRepos(t)
	r.c.Procs = procsOf(map[int]string{os.Getpid(): "/opt/bin/hug team run engineer --name fox"})
	registerIn(t, r, b, "fox")
	r.c.Board = a
	if err := r.c.Ls(); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(r.out.String(), "engineer  0 live\n") {
		t.Fatalf("ls in a: %q; fox runs in b", r.out.String())
	}
}

func TestMarkersAreKeyedByTheRepoToo(t *testing.T) {
	r := newStopRig(t)
	a, b := twoRepos(t)
	ca, cb := r.c, r.c
	ca.Board, ca.Name, cb.Board, cb.Name = a, "fox", b, "fox"
	if ca.MarkerPath() == cb.MarkerPath() || ca.IdleMarkerPath() == cb.IdleMarkerPath() {
		t.Fatalf("fox in two repos shares a marker: %s %s", ca.MarkerPath(), ca.IdleMarkerPath())
	}
}

// a4zj2d (a): hug's own texts and first message name the board's
// coordinator (hug.toml [board] coordinator), not crab; none set, nobody is
// promised to write.
func repoWithCoordinator(t *testing.T, r *rig, coordinator string) {
	t.Helper()
	repo := t.TempDir()
	os.MkdirAll(filepath.Join(repo, ".git"), 0o755)
	if coordinator != "" {
		os.WriteFile(filepath.Join(repo, "hug.toml"), []byte("[board]\ncoordinator = \""+coordinator+"\"\n"), 0o644)
	}
	r.c.Cwd = repo
}

func TestBuiltInTextsNameTheBoardsCoordinator(t *testing.T) {
	for _, coord := range []string{"otter", ""} {
		r := newRig(t)
		repoWithCoordinator(t, r, coord)
		for _, role := range []string{"engineer", "architect", "mechanic"} {
			common, text, err := r.c.texts(role)
			if err != nil {
				t.Fatal(err)
			}
			all := common + text
			if strings.Contains(all, "crab") || strings.Contains(all, "{co}") {
				t.Errorf("coordinator %q, %s: the texts name crab or keep a placeholder:\n%s", coord, role, all)
			}
			if coord != "" && !strings.Contains(common, "otter is the foreman") {
				t.Errorf("common text lacks 'otter is the foreman': %s", common)
			}
		}
	}
}

func TestRestartMessageNamesTheCoordinatorOrNobody(t *testing.T) {
	for coord, want := range map[string]string{"otter": "otter will message you", "": "say so in one line and stop."} {
		r := newRig(t)
		repoWithCoordinator(t, r, coord)
		r.c.Next = true
		if err := r.c.Fork("engineer"); err != nil {
			t.Fatal(err)
		}
		f := r.lastFork()
		m := f[len(f)-1]
		if strings.Contains(m, "crab") || !strings.Contains(m, want) {
			t.Errorf("coordinator %q: message %q; want %q and no crab", coord, m, want)
		}
		if coord == "" && strings.Contains(m, "will message you") {
			t.Errorf("no coordinator, yet the message promises a message: %q", m)
		}
	}
}

// a4zj2d (f): hug team ls lists the project's members with their role, and
// says which run here.
func TestLsListsTheProjectsMembers(t *testing.T) {
	r := newRig(t)
	dir := filepath.Join(filepath.Dir(r.c.Cwd), ".hug", "team")
	os.MkdirAll(dir, 0o755)
	os.WriteFile(filepath.Join(dir, "members.json"), []byte(`{"wren":{"role":"engineer"},"fox":{"role":"engineer"},"owl":{"role":"architect","harness":"agy"}}`), 0o644)
	os.WriteFile(filepath.Join(dir, "engineer.md"), []byte("E"), 0o644)
	os.WriteFile(filepath.Join(dir, "common.md"), []byte("C"), 0o644)
	r.c.Name = "fox"
	r.c.Procs = procsOf(map[int]string{os.Getpid(): "/opt/bin/hug team run engineer --name fox"})
	if _, un, err := r.c.register("engineer"); err != nil {
		t.Fatal(err)
	} else {
		defer un()
	}
	if err := r.c.Ls(); err != nil {
		t.Fatal(err)
	}
	out := r.out.String()
	for _, want := range []string{"members in .hug/team/members.json:\n", "\nfox  engineer  live\n", "\nowl  architect  runs in agy\n", "\nwren  engineer\n"} {
		if !strings.Contains(out, want) {
			t.Errorf("ls lacks %q:\n%s", want, out)
		}
	}
	if strings.Index(out, "\nfox ") > strings.Index(out, "\nwren ") {
		t.Errorf("members are not sorted:\n%s", out)
	}
}

// b5xz4c takeover: the run replaces itself with the installed hug and keeps
// its pid. The old hug wrote live/NAME.json; the new one registers
// NAME.KEY.json. One file must be left, one row in ls, no refusal.
func TestTakeoverLeavesOneLiveFileForTheMember(t *testing.T) {
	r := newStopRig(t)
	a, _ := twoRepos(t)
	r.c.Procs = procsOf(map[int]string{os.Getpid(): "/opt/bin/hug team run engineer --name fox"})
	os.MkdirAll(r.c.liveDir(), 0o755)
	write := func(file, board string, pid int) {
		raw, _ := json.Marshal(Live{Pid: pid, Role: "engineer", Board: board})
		if err := os.WriteFile(filepath.Join(r.c.liveDir(), file), raw, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("fox.json", a, os.Getpid())   // this run, as v46 wrote it
	write("owl.json", a, os.Getpid()+1) // another member of this repository: stays
	registerIn(t, r, a, "fox")
	ents, _ := os.ReadDir(r.c.liveDir())
	var files []string
	for _, e := range ents {
		if strings.HasSuffix(e.Name(), ".json") {
			files = append(files, e.Name())
		}
	}
	if len(files) != 2 || files[0] == "fox.json" || files[1] == "fox.json" {
		t.Fatalf("live files after the takeover: %v; want fox's new one and owl.json", files)
	}
	r.c.Board = a
	r.c.Out.(*bytes.Buffer).Reset()
	r.c.Ls()
	if !strings.Contains(r.out.String(), "engineer  1 live: fox\n") {
		t.Fatalf("ls: %q; want fox once", r.out.String())
	}
}

// The same pid under the same name in ANOTHER repository's old file is not
// this run's: it stays.
func TestTakeoverKeepsAnOldFileOfAnotherRepository(t *testing.T) {
	r := newStopRig(t)
	a, b := twoRepos(t)
	os.MkdirAll(r.c.liveDir(), 0o755)
	raw, _ := json.Marshal(Live{Pid: os.Getpid(), Role: "engineer", Board: b})
	os.WriteFile(filepath.Join(r.c.liveDir(), "fox.json"), raw, 0o644)
	registerIn(t, r, a, "fox")
	if _, err := os.Stat(filepath.Join(r.c.liveDir(), "fox.json")); err != nil {
		t.Fatalf("a run in repo a removed repo b's old file: %v", err)
	}
}

// The old session's restart marker is restart/NAME.json. By the takeover it
// has been taken (the run reads it before it decides to continue and carries
// Task and Next over); a file left at that path belongs to no new run: it is
// not read by a member of that name in any repository.
func TestAnOldFormRestartMarkerIsNotAnotherReposFinishedTask(t *testing.T) {
	r := newRig(t)
	old := filepath.Join(r.c.DataDir, "team", "restart", "wren.json")
	os.MkdirAll(filepath.Dir(old), 0o755)
	os.WriteFile(old, []byte(`{"member":"wren","task":"abc123","at":"2030-01-02T03:04:05Z"}`+"\n"), 0o644)
	if err := r.c.Run("mechanic"); err != nil {
		t.Fatal(err)
	}
	if len(r.exec) != 1 {
		t.Fatalf("%d forks; want 1: another repository's old marker must not restart this member", len(r.exec))
	}
}

// The takeover hands a finished task and a handover over: the run takes the
// marker before it decides, so the old path holds nothing at the exec.
func TestTakeoverHasTakenTheMarkerAndCarriesIt(t *testing.T) {
	r, calls, _ := takeoverRig(t, func(p string) { fakeHug(t, p, "v2.0.0") })
	if err := r.c.Run("mechanic"); err != nil {
		t.Fatal(err)
	}
	if len(*calls) != 1 {
		t.Fatalf("%d takeovers", len(*calls))
	}
	for _, p := range []string{r.c.MarkerPath(), filepath.Join(r.c.DataDir, "team", "restart", "wren.json")} {
		if _, err := os.Stat(p); err == nil {
			t.Fatalf("marker %s is still there at the takeover", p)
		}
	}
}

// liveOf judges the pid (crab's review of 34c6d9d84).
func TestStopIgnoresADeadFileOfAnotherRepository(t *testing.T) {
	r := newStopRig(t)
	a, b := twoRepos(t)
	dead := exec.Command("true")
	dead.Run()
	cb := r.c
	cb.Board = b
	os.MkdirAll(r.c.liveDir(), 0o755)
	raw, _ := json.Marshal(Live{Pid: dead.ProcessState.Pid(), Role: "engineer", Board: b})
	os.WriteFile(cb.livePath("fox"), raw, 0o644)
	r.c.Board = a
	err := r.c.Stop("fox")
	if err == nil || strings.Contains(err.Error(), "another repository") || !strings.Contains(err.Error(), "fix: hug team ls") {
		t.Fatalf("Stop = %v; a dead run elsewhere is no 'runs in another repository'", err)
	}
}

func TestStopPrefersTheLivingFileOfThisRepository(t *testing.T) {
	for _, deadIsOld := range []bool{true, false} {
		r := newStopRig(t)
		a, _ := twoRepos(t)
		m := startMember(t, r.dir, "fox")
		dead := exec.Command("true")
		dead.Run()
		os.MkdirAll(r.c.liveDir(), 0o755)
		r.c.Board = a
		for _, f := range []struct {
			file string
			pid  int
		}{{"fox.json", m.run}, {filepath.Base(r.c.livePath("fox")), dead.ProcessState.Pid()}} {
			if deadIsOld {
				if f.file == "fox.json" {
					f.pid = dead.ProcessState.Pid()
				} else {
					f.pid = m.run
				}
			}
			raw, _ := json.Marshal(Live{Pid: f.pid, Role: "engineer", Board: a})
			os.WriteFile(filepath.Join(r.c.liveDir(), f.file), raw, 0o644)
		}
		if err := r.c.Stop("fox"); err != nil {
			t.Fatalf("deadIsOld=%v: %v", deadIsOld, err)
		}
		<-m.gone
	}
}

// Stop from A ends A's fox and stop from B ends B's, whatever order the
// files come in.
func TestStopEndsItsOwnRepositorysMemberFromEitherRepository(t *testing.T) {
	for _, from := range []int{0, 1} {
		r := newStopRig(t)
		boards := make([]string, 2)
		boards[0], boards[1] = twoRepos(t)
		ms := []*member{startMember(t, r.dir, "fox"), startMember(t, t.TempDir(), "fox")}
		os.MkdirAll(r.c.liveDir(), 0o755)
		for i := range ms {
			c := r.c
			c.Board = boards[i]
			raw, _ := json.Marshal(Live{Pid: ms[i].run, Role: "engineer", Board: boards[i]})
			os.WriteFile(c.livePath("fox"), raw, 0o644)
		}
		r.c.Board = boards[from]
		if err := r.c.Stop("fox"); err != nil {
			t.Fatal(err)
		}
		if want := fmt.Sprintf("ended fox (pid %d,", ms[from].run); !strings.Contains(r.out.String(), want) {
			t.Fatalf("stop from repo %d said %q; want %q", from, r.out.String(), want)
		}
		<-ms[from].gone
		if o := ms[1-from]; !o.alive(o.run) {
			t.Fatalf("stop from repo %d ended the member of repo %d", from, 1-from)
		}
	}
}
