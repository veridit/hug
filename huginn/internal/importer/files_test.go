package importer

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/veridit/hug/huginn/internal/task"
)

// filesBoard imports DEMO-001 and DEMO-002, each citing ev/DEMO-001/run/a.log
// and a file that was never in ev/, and returns the board, DEMO-001's folder
// on disk and the source folder ev/ holding DEMO-001/run/a.log.
func filesBoard(t *testing.T) (*task.Store, string, string) {
	t.Helper()
	src := t.TempDir()
	dst := &task.Store{Root: t.TempDir()}
	one := strings.Replace(fixture, "Synthetic notes.", "Ran it: ev/DEMO-001/run/a.log and ev/DEMO-001/gone.log", 1)
	two := strings.Replace(strings.ReplaceAll(fixture, "DEMO-001", "DEMO-002"), "dependencies: [DEMO-002]", "dependencies: []", 1)
	two = strings.Replace(two, "Synthetic notes.", "As DEMO-001 showed: ev/DEMO-001/run/a.log", 1)
	write(t, filepath.Join(src, "one.md"), []byte(one))
	write(t, filepath.Join(src, "two.md"), []byte(two))
	run(t, src, dst, Options{})
	d, e := dst.Get("DEMO-001")
	if e != nil {
		t.Fatal(e)
	}
	ev := filepath.Join(t.TempDir(), "ev")
	write(t, filepath.Join(ev, "DEMO-001", "run", "a.log"), []byte("ok\n"))
	return dst, filepath.Join(dst.Root, filepath.FromSlash(task.FolderOf(d.Task))), ev
}

func taskText(t *testing.T, dst *task.Store, ref string) string {
	t.Helper()
	d, e := dst.Get(ref)
	if e != nil {
		t.Fatal(e)
	}
	return string(d.Bytes())
}

func missingFiles(t *testing.T, dst *task.Store) []string {
	t.Helper()
	fs, e := dst.LintFiles(nil)
	if e != nil {
		t.Fatal(e)
	}
	var out []string
	for _, f := range fs {
		if task.FindingCode(f.Problem) == "missing-file" {
			out = append(out, f.Problem)
		}
	}
	return out
}

// h8ymea check 4: a file already in the task's folder with the same bytes
// and the same path ending, at any depth, is in place: not copied again, and
// its citations are rewritten to where it is. No folder name is special.
func TestImportFilesInPlaceAnyDepth(t *testing.T) {
	for _, layout := range []string{"run/a.log", "backlog-evidence/DEMO-001/run/a.log", "older/import/x/run/a.log"} {
		t.Run(layout, func(t *testing.T) {
			dst, folder, ev := filesBoard(t)
			write(t, filepath.Join(folder, filepath.FromSlash(layout)), []byte("ok\n"))
			before := hashes(t, folder)
			r, e := ImportFiles(ev, "ev", dst, true)
			if e != nil {
				t.Fatal(e)
			}
			if r.Copied != 0 || r.Unchanged != 1 || len(r.Conflicts) != 0 || r.Citations != 2 || r.CitationsLeft != 1 {
				t.Fatalf("dry run: %+v", r)
			}
			if r, e = ImportFiles(ev, "ev", dst, false); e != nil || r.Copied != 0 || r.Unchanged != 1 || r.Citations != 2 {
				t.Fatalf("run: %+v %v", r, e)
			}
			if after := hashes(t, folder); len(after) != len(before) {
				t.Fatalf("copied a file that was in place: %d files before, %d after", len(before), len(after))
			}
			if s := taskText(t, dst, "DEMO-001"); !strings.Contains(s, "file:"+layout) || strings.Contains(s, "ev/DEMO-001/run/a.log") {
				t.Fatalf("own citation not rewritten to file:%s:\n%s", layout, s)
			}
			if s := taskText(t, dst, "DEMO-002"); !strings.Contains(s, "task:DEMO-001/"+layout) {
				t.Fatalf("other task's citation not rewritten to task:DEMO-001/%s:\n%s", layout, s)
			}
			// The file that was never in ev/ keeps its citation: rewriting
			// it would only make a missing-file finding.
			if s := taskText(t, dst, "DEMO-001"); !strings.Contains(s, "ev/DEMO-001/gone.log") {
				t.Fatalf("citation of a file with no copy was rewritten:\n%s", s)
			}
			if m := missingFiles(t, dst); len(m) != 0 {
				t.Fatalf("lint missing-file after the import: %v", m)
			}
			if r, e = ImportFiles(ev, "ev", dst, true); e != nil || r.Copied+r.Citations != 0 || r.Unchanged != 1 {
				t.Fatalf("second run not idempotent: %+v %v", r, e)
			}
		})
	}
}

// The ending is whole path parts: x-a.log is not a.log, and the same bytes
// under another name are not the file either.
func TestImportFilesPathEndingIsWholeParts(t *testing.T) {
	for _, other := range []string{"run/x-a.log", "xrun/a.log", "elsewhere/b.log", "a.log"} {
		t.Run(other, func(t *testing.T) {
			dst, folder, ev := filesBoard(t)
			write(t, filepath.Join(folder, filepath.FromSlash(other)), []byte("ok\n"))
			r, e := ImportFiles(ev, "ev", dst, false)
			if e != nil || r.Copied != 1 || r.Unchanged != 0 || len(r.Conflicts) != 0 {
				t.Fatalf("%s counted as run/a.log: %+v %v", other, r, e)
			}
			if b, e := os.ReadFile(filepath.Join(folder, "run", "a.log")); e != nil || string(b) != "ok\n" {
				t.Fatalf("not copied to run/a.log: %q %v", b, e)
			}
			if s := taskText(t, dst, "DEMO-001"); !strings.Contains(s, "file:run/a.log") {
				t.Fatalf("citation not rewritten to the copy:\n%s", s)
			}
		})
	}
}

// h8ymea check 5: the same path ending with other bytes is a conflict:
// reported, never overwritten, nothing copied beside it, and its citations
// stay as written.
func TestImportFilesConflictNotOverwritten(t *testing.T) {
	for _, layout := range []string{"run/a.log", "backlog-evidence/DEMO-001/run/a.log"} {
		t.Run(layout, func(t *testing.T) {
			dst, folder, ev := filesBoard(t)
			held := filepath.Join(folder, filepath.FromSlash(layout))
			write(t, held, []byte("edited since\n"))
			before := hashes(t, dst.Root)
			for _, dry := range []bool{true, false} {
				r, e := ImportFiles(ev, "ev", dst, dry)
				if e != nil {
					t.Fatal(e)
				}
				if r.Copied != 0 || r.Unchanged != 0 || len(r.Conflicts) != 1 || r.Citations != 0 || r.CitationsLeft != 3 {
					t.Fatalf("dry %v: %+v", dry, r)
				}
				if c := r.Conflicts[0]; !strings.Contains(c, "DEMO-001/run/a.log") || !strings.Contains(c, layout) {
					t.Fatalf("conflict does not name the source and the held file: %q", c)
				}
			}
			if b, _ := os.ReadFile(held); string(b) != "edited since\n" {
				t.Fatalf("overwritten: %q", b)
			}
			after := hashes(t, dst.Root)
			if len(after) != len(before) {
				t.Fatalf("wrote beside the conflict: %d files before, %d after", len(before), len(after))
			}
			for p, h := range before {
				if after[p] != h {
					t.Fatalf("changed %s", p)
				}
			}
		})
	}
}

// Several copies in the folder: the same bytes win over a conflict, then
// the path itself, then the shortest path.
func TestImportFilesPicksOneCopy(t *testing.T) {
	for _, c := range []struct {
		name string
		held map[string]string
		want string
	}{
		{"same bytes beat other bytes", map[string]string{"run/a.log": "edited\n", "old/run/a.log": "ok\n"}, "old/run/a.log"},
		{"the path itself first", map[string]string{"run/a.log": "ok\n", "a/run/a.log": "ok\n"}, "run/a.log"},
		{"then the shortest", map[string]string{"zz/yy/run/a.log": "ok\n", "b/run/a.log": "ok\n"}, "b/run/a.log"},
	} {
		t.Run(c.name, func(t *testing.T) {
			dst, folder, ev := filesBoard(t)
			for p, b := range c.held {
				write(t, filepath.Join(folder, filepath.FromSlash(p)), []byte(b))
			}
			r, e := ImportFiles(ev, "ev", dst, false)
			if e != nil || r.Copied != 0 || r.Unchanged != 1 || len(r.Conflicts) != 0 {
				t.Fatalf("%+v %v", r, e)
			}
			if s := taskText(t, dst, "DEMO-001"); !strings.Contains(s, "file:"+c.want+" ") {
				t.Fatalf("want file:%s:\n%s", c.want, s)
			}
		})
	}
}

// A cited folder is rewritten to where its files are when they all sit
// under one folder, and left as written when they are split.
func TestImportFilesCitedFolder(t *testing.T) {
	for _, c := range []struct {
		name string
		held map[string]string
		want string
	}{
		{"one place", map[string]string{"x/run/a.log": "ok\n", "x/run/b.log": "b\n"}, "file:x/run/"},
		{"split", map[string]string{"x/run/a.log": "ok\n", "y/run/b.log": "b\n"}, "ev/DEMO-001/run/"},
	} {
		t.Run(c.name, func(t *testing.T) {
			dst, folder, ev := filesBoard(t)
			write(t, filepath.Join(ev, "DEMO-001", "run", "b.log"), []byte("b\n"))
			for p, b := range c.held {
				write(t, filepath.Join(folder, filepath.FromSlash(p)), []byte(b))
			}
			d, e := dst.Get("DEMO-001")
			if e != nil {
				t.Fatal(e)
			}
			p := filepath.Join(dst.Root, filepath.FromSlash(d.Task.Path))
			b, _ := os.ReadFile(p)
			write(t, p, []byte(strings.Replace(string(b), "Ran it:", "All runs: ev/DEMO-001/run/ and", 1)))
			if r, e := ImportFiles(ev, "ev", dst, false); e != nil || r.Copied != 0 || r.Unchanged != 2 {
				t.Fatalf("%+v %v", r, e)
			}
			if s := taskText(t, dst, "DEMO-001"); !strings.Contains(s, "All runs: "+c.want+" and") {
				t.Fatalf("want %s:\n%s", c.want, s)
			}
		})
	}
}
