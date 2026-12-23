package team

import (
	"math/rand"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/veridit/hug/internal/fresh"
	"github.com/veridit/hug/internal/names"
)

// repo is the repository the rig's member works in: a checkout made here.
func (r *rig) repo() string {
	os.MkdirAll(filepath.Join(r.c.Cwd, ".git"), 0o755)
	return canonicalPath(repoRoot(r.c.Cwd))
}

func freshDir(r *rig) string { return filepath.Join(r.c.DataDir, "team", "fresh") }

// az7zxy check 1: a start that picks the name records when, for hug msg.
func TestPickedNameIsMarkedFreshAtTheStart(t *testing.T) {
	r := newRig(t)
	r.c.Name = ""
	r.c.Rand = rand.New(rand.NewSource(1))
	repo := r.repo() // a checkout, made before the run
	if err := r.c.Run("mechanic"); err != nil {
		t.Fatal(err)
	}
	name := forkedName(r)
	got, ok := fresh.Since(freshDir(r), name, repo)
	if want := r.c.Now(); !ok || !got.Equal(want) {
		t.Fatalf("fresh mark of %s = %v, %v; want the start %v", name, got, ok, want)
	}
}

// az7zxy check 3: a name given with --name takes over as ever: an earlier
// mark for it is gone.
func TestGivenNameClearsItsFreshMark(t *testing.T) {
	r := newRig(t)
	r.c.Name = "wren"
	if err := fresh.Mark(freshDir(r), "wren", r.repo(), time.Date(2029, 1, 1, 0, 0, 0, 0, time.UTC)); err != nil {
		t.Fatal(err)
	}
	if err := r.c.Run("mechanic"); err != nil {
		t.Fatal(err)
	}
	if got, ok := fresh.Since(freshDir(r), "wren", r.repo()); ok {
		t.Fatalf("a member started with --name wren still has a fresh mark %v", got)
	}
}

// az7zxy check 2: a handover starts the next session of the same run: the
// mark keeps the time of the first start, so what was sent between the two
// sessions reaches the member.
func TestHandoverKeepsTheFreshTimeOfTheFirstStart(t *testing.T) {
	r, _, _ := handoverRig(t, []string{"handover"}, func(int) string { return "p" })
	r.c.Name = ""
	r.c.Rand = rand.New(rand.NewSource(1))
	repo := r.repo() // a checkout, made before the run
	tick := r.c.Now()
	r.c.Now = func() time.Time { t := tick; tick = tick.Add(time.Hour); return t }
	var first time.Time // the mark while the first session runs
	rec := r.c.Exec
	r.c.Exec = func(p string, a []string, d string, env []string) error {
		if first.IsZero() {
			for _, n := range names.List {
				if at, ok := fresh.Since(freshDir(r), n, repo); ok {
					first = at
				}
			}
		}
		return rec(p, a, d, env)
	}
	if err := r.c.Run("engineer"); err != nil {
		t.Fatal(err)
	}
	if len(r.exec) != 2 {
		t.Fatalf("%d forks, want 2", len(r.exec))
	}
	got, ok := fresh.Since(freshDir(r), forkedName(r), repo)
	if first.IsZero() || !ok || !got.Equal(first) {
		t.Fatalf("after the handover the fresh mark is %v, %v; want the first start %v", got, ok, first)
	}
}
