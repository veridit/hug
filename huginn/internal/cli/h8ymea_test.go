package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// h8ymea check 3: evidence an earlier attach put somewhere in the task's
// folder (here backlog-evidence/OLD-7/, as on seid-lang) counts as in
// place: setup has only citations left, and once import files rewrites
// them the step is done without copying a file.
func TestSetupFilesStepDoneWhenOnlyCitationsWereLeft(t *testing.T) {
	t.Parallel()
	a := app(t)
	execute(t, a, "init")
	id := execute(t, a, "new", "Has evidence", "--goal", "G", "--purpose", "P", "--principle", "Q", "--accept", "C")["task"].(Reply)["id"].(string)
	ev := filepath.Join(a.Cwd, "evidence", id, "run")
	if e := os.MkdirAll(ev, 0o755); e != nil {
		t.Fatal(e)
	}
	src := filepath.Join(ev, "a.log")
	if e := os.WriteFile(src, []byte("ok\n"), 0o644); e != nil {
		t.Fatal(e)
	}
	execute(t, a, "attach", id, src, "--name", "backlog-evidence/OLD-7/run/a.log")
	execute(t, a, "note", id, "see evidence/"+id+"/run/a.log")
	s, _ := setupStep(t, a, "import task files")
	if s.Done || !strings.Contains(s.Detail, "0 files to copy, 1 already in place, 1 citations to rewrite") {
		t.Fatalf("before: %+v", s)
	}
	r := execute(t, a, "import", "files", "evidence", "--cite", "evidence")
	if !strings.Contains(r["next"].(string), "hug task lint") {
		t.Fatalf("import files: %v", r)
	}
	s, _ = setupStep(t, a, "import task files")
	if !s.Done || !strings.Contains(s.Detail, "0 files to copy, 1 already in place, 0 citations to rewrite") {
		t.Fatalf("after: %+v", s)
	}
	show := execute(t, a, "show", id, "--file", "backlog-evidence/OLD-7/run/a.log")
	if show["content"] != "ok\n" {
		t.Fatalf("attached copy: %v", show)
	}
}

// h8ymea check 5 in setup: a conflict keeps the step open and names the
// file, and import files says so in its next: line.
func TestSetupFilesStepConflictIsNotDone(t *testing.T) {
	t.Parallel()
	a := app(t)
	execute(t, a, "init")
	id := execute(t, a, "new", "Has evidence", "--goal", "G", "--purpose", "P", "--principle", "Q", "--accept", "C")["task"].(Reply)["id"].(string)
	ev := filepath.Join(a.Cwd, "evidence", id)
	if e := os.MkdirAll(ev, 0o755); e != nil {
		t.Fatal(e)
	}
	src := filepath.Join(ev, "a.log")
	if e := os.WriteFile(src, []byte("edited since\n"), 0o644); e != nil {
		t.Fatal(e)
	}
	execute(t, a, "attach", id, src, "--name", "old/a.log")
	if e := os.WriteFile(src, []byte("ok\n"), 0o644); e != nil {
		t.Fatal(e)
	}
	s, _ := setupStep(t, a, "import task files")
	if s.Done || !strings.Contains(s.Detail, "1 files conflict") || !strings.Contains(s.Detail, "old/a.log") {
		t.Fatalf("conflict: %+v", s)
	}
	r := execute(t, a, "import", "files", "evidence", "--dry-run")
	if !strings.Contains(r["next"].(string), "1 files conflict") {
		t.Fatalf("import files --dry-run: %v", r)
	}
}
