//go:build !windows

package team

import (
	"encoding/json"
	"os"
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
