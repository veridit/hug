package project

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/veridit/hug/internal/gitquiet"
	"github.com/veridit/hug/muninn/internal/ingest"
)

func branchGit(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
	cmd.Env = append(os.Environ(), "GIT_TERMINAL_PROMPT=0", "GIT_AUTHOR_NAME=synthetic", "GIT_COMMITTER_NAME=synthetic", "GIT_AUTHOR_EMAIL=synthetic@example.invalid", "GIT_COMMITTER_EMAIL=synthetic@example.invalid")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %s: %v", args, out, err)
	}
	return strings.TrimSpace(string(out))
}

// listsWorktree says whether git worktree list --porcelain names dir. git
// prints C:/Users/runneradmin/... on Windows where Go has
// C:\Users\RUNNER~1\... (4emme8): compare the folders, not the strings.
func listsWorktree(list, dir string) bool {
	want, err := os.Stat(dir)
	if err != nil {
		return false
	}
	for _, line := range strings.Split(list, "\n") {
		path, ok := strings.CutPrefix(strings.TrimRight(line, "\r"), "worktree ")
		if !ok {
			continue
		}
		if got, err := os.Stat(filepath.FromSlash(path)); err == nil && os.SameFile(got, want) {
			return true
		}
	}
	return false
}
func TestBranchSyncTwoClonesKeepCodeClean(t *testing.T) {
	base := t.TempDir()
	remote := filepath.Join(base, "remote.git")
	if err := os.MkdirAll(remote, 0700); err != nil {
		t.Fatal(err)
	}
	branchGit(t, remote, "init", "--bare", "--initial-branch=main")
	gitquiet.Remote(t, remote)
	a, b := filepath.Join(base, "alice"), filepath.Join(base, "bob")
	os.MkdirAll(a, 0700)
	gitInit(t, a)
	branchGit(t, a, "remote", "add", "origin", remote)
	branchGit(t, a, "push", "origin", "HEAD:main")
	branchGit(t, base, "clone", remote, b)
	pa, err := Find(a, false)
	if err != nil {
		t.Fatal(err)
	}
	pb, err := Find(b, false)
	if err != nil || pa.ID != pb.ID {
		t.Fatalf("identity mismatch %+v %+v %v", pa, pb, err)
	}
	alice, bob := filepath.Join(base, "alice-native.json"), filepath.Join(base, "bob-native.json")
	ingest.Remember(alice, "Quartz releases require a checklist.", "decision", pa.Scope(), nil)
	ingest.Remember(alice, "Private synthetic preference.", "preference", "global", nil)
	secret := "sk-" + strings.Repeat("z", 30)
	ingest.Remember(alice, secret, "fact", pa.Scope(), nil)
	if _, err := SyncBranch(pa, alice, BranchOptions{}); err != nil {
		t.Fatal(err)
	}
	if got := branchGit(t, a, "status", "--porcelain"); got != "" {
		t.Fatalf("code worktree dirty: %s", got)
	}
	if got := branchGit(t, filepath.Dir(pa.File()), "symbolic-ref", "--short", "HEAD"); got != NotesBranch {
		t.Fatalf("wrong branch %s", got)
	}
	data, err := os.ReadFile(pa.File())
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(data), secret) || strings.Contains(string(data), "Private") {
		t.Fatal("export leaked nonproject/secret text")
	}
	if _, err := SyncBranch(pb, bob, BranchOptions{}); err != nil {
		t.Fatal(err)
	}
	ingest.Remember(bob, "Quartz deploys use a signed artifact.", "fact", pb.Scope(), nil)
	if _, err := SyncBranch(pb, bob, BranchOptions{}); err != nil {
		t.Fatal(err)
	}
	if _, err := SyncBranch(pa, alice, BranchOptions{}); err != nil {
		t.Fatal(err)
	}
	lines, err := ReadFile(pa.File())
	if err != nil || len(lines) != 2 {
		t.Fatalf("cross-clone lines=%d err=%v", len(lines), err)
	}
	for _, root := range []string{a, b} {
		if got := branchGit(t, root, "status", "--porcelain"); got != "" {
			t.Fatalf("code worktree dirty: %s", got)
		}
	}
	if got := branchGit(t, a, "ls-tree", "--name-only", NotesBranch); got != "memories.jsonl" {
		t.Fatalf("unexpected branch contents: %s", got)
	}
	t.Log("PROJECT branch: two clones exchange only project memories on hug/memory, both code worktrees clean")
}

func TestBranchMigrationDryRunIdempotenceAndMarkers(t *testing.T) {
	root := t.TempDir()
	gitInit(t, root)
	if err := os.MkdirAll(filepath.Join(root, ".muninn"), 0700); err != nil {
		t.Fatal(err)
	}
	os.WriteFile(filepath.Join(root, ".muninn/project"), []byte("synthetic-project\n"), 0600)
	os.WriteFile(filepath.Join(root, ".muninn/client"), []byte("synthetic-client\n"), 0600)
	now := time.Now().UTC()
	data, _ := json.Marshal(Line{ID: "shared", Content: "Quartz migrations keep client markers.", Category: "decision", Active: true, Created: now, Updated: now})
	legacy := filepath.Join(root, ".muninn/memories.jsonl")
	os.WriteFile(legacy, append(data, '\n'), 0600)
	branchGit(t, root, "add", ".muninn")
	branchGit(t, root, "commit", "-m", "synthetic legacy")
	p, err := Find(root, false)
	if err != nil {
		t.Fatal(err)
	}
	native := filepath.Join(t.TempDir(), "native.json")
	before := branchGit(t, root, "rev-parse", "HEAD")
	if _, err := SyncBranch(p, native, BranchOptions{}); err == nil {
		t.Fatal("legacy migration was implicit")
	}
	st, err := SyncBranch(p, native, BranchOptions{DryRun: true, Migrate: true})
	if err != nil || !st.Migrated {
		t.Fatalf("dry-run=%+v err=%v", st, err)
	}
	if _, err := os.Stat(filepath.Join(root, NotesDir)); !os.IsNotExist(err) {
		t.Fatal("dry-run created branch mount")
	}
	if _, err := os.Stat(native); !os.IsNotExist(err) {
		t.Fatal("dry-run mutated native store")
	}
	if got := branchGit(t, root, "rev-parse", "HEAD"); got != before {
		t.Fatal("dry-run committed main")
	}
	if _, err := SyncBranch(p, native, BranchOptions{Migrate: true}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(legacy); !os.IsNotExist(err) {
		t.Fatal("legacy file remains")
	}
	for name, want := range map[string]string{"project": "synthetic-project\n", "client": "synthetic-client\n"} {
		got, err := os.ReadFile(filepath.Join(root, ".muninn", name))
		if err != nil || string(got) != want {
			t.Fatalf("marker %s changed", name)
		}
	}
	if got := branchGit(t, root, "rev-list", "--count", before+"..HEAD"); got != "1" {
		t.Fatalf("migration made %s code commits", got)
	}
	if got := branchGit(t, root, "status", "--porcelain"); got != "" {
		t.Fatalf("migration dirty main: %s", got)
	}
	after := branchGit(t, root, "rev-parse", "HEAD")
	notesHead := branchGit(t, filepath.Dir(p.File()), "rev-parse", "HEAD")
	st, err = SyncBranch(p, native, BranchOptions{Migrate: true})
	if err != nil || st.Migrated {
		t.Fatalf("migration retry=%+v err=%v", st, err)
	}
	if branchGit(t, root, "rev-parse", "HEAD") != after || branchGit(t, filepath.Dir(p.File()), "rev-parse", "HEAD") != notesHead {
		t.Fatal("idempotent migration added commits")
	}
	t.Log("PROJECT migration: dry-run writes nothing, one code removal commit, branch copy retained, markers preserved, retry idempotent")
}

// 065wwn: memories follow the same rule as tasks. hug mem sync from a linked
// worktree (git worktree add --detach) writes and commits into the main
// worktree's .hug/memory checkout, never a second checkout or a plain
// folder in the linked worktree; the main worktree then reads that memory.
func TestBranchSyncFromLinkedWorktreeUsesMainCheckout(t *testing.T) {
	for _, first := range []string{"main", "linked"} {
		t.Run(first+" first", func(t *testing.T) {
			base := t.TempDir()
			main := filepath.Join(base, "main")
			os.MkdirAll(main, 0700)
			gitInit(t, main)
			main, _ = filepath.EvalSymlinks(main)
			linked := filepath.Join(base, "linked")
			branchGit(t, main, "worktree", "add", "--detach", linked, "HEAD")
			pm, err := Find(main, false)
			if err != nil {
				t.Fatal(err)
			}
			pl, err := Find(linked, false)
			if err != nil || pl.ID != pm.ID {
				t.Fatalf("identity mismatch %+v %+v %v", pm, pl, err)
			}
			want := filepath.Join(main, NotesDir, "memories.jsonl")
			if pl.File() != want || pm.File() != want {
				t.Fatalf("File(): linked %s main %s, want %s", pl.File(), pm.File(), want)
			}
			native := filepath.Join(base, "native.json")
			if first == "main" {
				ingest.Remember(native, "Synthetic main memory.", "fact", pm.Scope(), nil)
				if _, err := SyncBranch(pm, native, BranchOptions{}); err != nil {
					t.Fatal(err)
				}
			}
			ingest.Remember(native, "Synthetic linked memory.", "fact", pl.Scope(), nil)
			if _, err := SyncBranch(pl, native, BranchOptions{}); err != nil {
				t.Fatal(err)
			}
			if _, err := os.Stat(filepath.Join(linked, NotesDir)); !os.IsNotExist(err) {
				t.Fatalf("linked worktree got its own %s: %v", NotesDir, err)
			}
			show := branchGit(t, main, "show", NotesBranch+":memories.jsonl")
			if !strings.Contains(show, "Synthetic linked memory.") {
				t.Fatalf("linked memory not committed on %s:\n%s", NotesBranch, show)
			}
			list := branchGit(t, main, "worktree", "list", "--porcelain")
			if n := strings.Count(list, "worktree "); n != 3 {
				t.Fatalf("want main, linked and one notes checkout, got %d:\n%s", n, list)
			}
			if !listsWorktree(list, filepath.Join(main, NotesDir)) {
				t.Fatalf("notes checkout not in the main worktree:\n%s", list)
			}
			for _, root := range []string{main, linked} {
				if got := branchGit(t, root, "status", "--porcelain"); got != "" {
					t.Fatalf("code worktree %s dirty: %s", root, got)
				}
			}
			// A second store syncing from main sees the memory written from linked.
			other := filepath.Join(base, "other.json")
			if _, err := SyncBranch(pm, other, BranchOptions{}); err != nil {
				t.Fatal(err)
			}
			mems, err := ingest.LoadNative(other)
			if err != nil {
				t.Fatal(err)
			}
			found := false
			for _, m := range mems {
				found = found || m.Content == "Synthetic linked memory."
			}
			if !found {
				t.Fatalf("main did not import the linked memory: %+v", mems)
			}
		})
	}
}

// tn8bmn check 1: a forget that lands while a background sync pushes stays
// forgotten. On 2026-11-18 a forget of xr634s printed "forgot", then the
// next pass read the pushed (still active) line back over it: MarkSynced
// had stamped the forgotten state as "equal to the file". The interleaving
// is the real one: snapshot, file written and pushed, the forget lands,
// MarkSynced, next pass.
func TestForgetDuringSyncPushStaysForgotten(t *testing.T) {
	base := t.TempDir()
	remote := filepath.Join(base, "remote.git")
	if err := os.MkdirAll(remote, 0700); err != nil {
		t.Fatal(err)
	}
	branchGit(t, remote, "init", "--bare", "--initial-branch=main")
	gitquiet.Remote(t, remote)
	root := filepath.Join(base, "alice")
	os.MkdirAll(root, 0700)
	gitInit(t, root)
	branchGit(t, root, "remote", "add", "origin", remote)
	branchGit(t, root, "push", "origin", "HEAD:main")
	p, err := Find(root, false)
	if err != nil {
		t.Fatal(err)
	}
	native := filepath.Join(base, "native.json")
	m, _, err := ingest.Remember(native, "Synthetic rule that is forgotten mid-push.", "fact", p.Scope(), nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := SyncBranch(p, native, BranchOptions{}); err != nil {
		t.Fatal(err)
	}
	// The second pass: its snapshot has the memory active; the forget lands
	// after the push, before MarkSynced.
	real := markSynced
	t.Cleanup(func() { markSynced = real })
	markSynced = func(p Project, nativePath string, st SyncStats) error {
		if done, err := ingest.Forget(nativePath, m.ID); err != nil || !done {
			t.Fatalf("forget mid-push: %v %v", done, err)
		}
		return real(p, nativePath, st)
	}
	ingest.Remember(native, "Synthetic second memory, so the second pass pushes.", "fact", p.Scope(), nil)
	if _, err := SyncBranch(p, native, BranchOptions{}); err != nil {
		t.Fatal(err)
	}
	markSynced = real
	if _, err := SyncBranch(p, native, BranchOptions{}); err != nil {
		t.Fatal(err)
	}
	mems, err := ingest.LoadNative(native)
	if err != nil {
		t.Fatal(err)
	}
	for _, got := range mems {
		if got.ID == m.ID && got.Active {
			t.Fatalf("%s is active again after the next pass: the forget was lost", got.SID)
		}
	}
	lines, err := ReadFile(p.File())
	if err != nil {
		t.Fatal(err)
	}
	for _, l := range lines {
		if l.ID == m.ID && l.Active {
			t.Fatalf("the notes file still says %s is active", l.ID)
		}
	}
}
