package importer

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/veridit/hug/huginn/internal/task"
)

// a7gwcr: import files --cite rewrites old paths inside the copied text
// files too, not only in task files (Jørgen 2026-12-07 on caew87: importing
// means the paths point at the copy, for any Backlog asset folder).

// The copied files. notes.md and b.log are text citing their own task's
// files, the other task's, a file never in ev/ and two prefixed paths
// (an absolute path and a script variable) that are not citations of DIR.
// shot.png is an image that holds an old path: copied byte-exact.
const (
	copiedNotes = "Ran ev/DEMO-001/run/a.log; DEMO-002 has ev/DEMO-002/b.log.\n" +
		"Never kept: ev/DEMO-001/gone.log\n" +
		"Elsewhere: /home/x/repo/ev/DEMO-001/run/a.log and $ROOT/ev/DEMO-001/run/a.log\n"
	copiedB   = "self ev/DEMO-002/b.log, other ev/DEMO-001/run/a.log\n"
	copiedPNG = "\x89PNG\r\n\x1a\n\x00\x00\x00\rIHDR ev/DEMO-001/run/a.log \x00\xff"
)

// copiedBoard is filesBoard plus the copied files above in ev/, and, when
// held is not "", the same source bytes already in each task's folder under
// held/<task>/ (an earlier import that copied without rewriting, as on
// seid-lang). It returns the board, DEMO-001's and DEMO-002's folders and ev/.
func copiedBoard(t *testing.T, held string) (*task.Store, string, string, string) {
	t.Helper()
	dst, one, ev := filesBoard(t)
	write(t, filepath.Join(ev, "DEMO-001", "notes.md"), []byte(copiedNotes))
	write(t, filepath.Join(ev, "DEMO-001", "shot.png"), []byte(copiedPNG))
	write(t, filepath.Join(ev, "DEMO-002", "b.log"), []byte(copiedB))
	d, e := dst.Get("DEMO-002")
	if e != nil {
		t.Fatal(e)
	}
	two := filepath.Join(dst.Root, filepath.FromSlash(task.FolderOf(d.Task)))
	if held != "" {
		for _, f := range []struct{ folder, from, rel string }{
			{one, "DEMO-001", "run/a.log"}, {one, "DEMO-001", "notes.md"}, {one, "DEMO-001", "shot.png"}, {two, "DEMO-002", "b.log"},
		} {
			b, e := os.ReadFile(filepath.Join(ev, f.from, filepath.FromSlash(f.rel)))
			if e != nil {
				t.Fatal(e)
			}
			write(t, filepath.Join(f.folder, held, f.from, filepath.FromSlash(f.rel)), b)
		}
	}
	return dst, one, two, ev
}

// at is where a file of task from sits in its folder under the layout.
func at(held, from, rel string) string {
	if held == "" {
		return rel
	}
	return held + "/" + from + "/" + rel
}

func readAt(t *testing.T, folder, rel string) string {
	t.Helper()
	b, e := os.ReadFile(filepath.Join(folder, filepath.FromSlash(rel)))
	if e != nil {
		t.Fatal(e)
	}
	return string(b)
}

// Check 1: a copied text file citing CITE/<task>/<path> gets file: links
// to its own task's files and task: links to others, to where each file is;
// a citation with no copy and a path that only ends in CITE/... stay as
// written; an image is copied byte-exact and never rewritten.
func TestImportFilesRewritesCopiedFiles(t *testing.T) {
	for _, held := range []string{"", "backlog-evidence", "ev"} {
		t.Run("held="+held, func(t *testing.T) {
			dst, one, two, ev := copiedBoard(t, held)
			copied, unchanged := 4, 0
			if held != "" {
				copied, unchanged = 0, 4
			}
			before := hashes(t, dst.Root)
			dry, e := ImportFiles(ev, "ev", dst, true)
			if e != nil {
				t.Fatal(e)
			}
			if after := hashes(t, dst.Root); len(after) != len(before) {
				t.Fatalf("dry run wrote: %d files before, %d after", len(before), len(after))
			}
			// Task files: 2 rewritten, 1 left (gone.log). notes.md: 2 and 1.
			// b.log: 2. The prefixed paths are no citations at all.
			if dry.Copied != copied || dry.Unchanged != unchanged || len(dry.Conflicts) != 0 || dry.Citations != 6 || dry.CitationsLeft != 2 || dry.FilesRewritten != 2 {
				t.Fatalf("dry run: %+v", dry)
			}
			r, e := ImportFiles(ev, "ev", dst, false)
			if e != nil {
				t.Fatal(e)
			}
			dry.DryRun = false
			if r.Copied != dry.Copied || r.Unchanged != dry.Unchanged || r.Citations != dry.Citations || r.CitationsLeft != dry.CitationsLeft || r.FilesRewritten != dry.FilesRewritten {
				t.Fatalf("run %+v differs from its dry run %+v", r, dry)
			}
			wantNotes := "Ran file:" + at(held, "DEMO-001", "run/a.log") + "; DEMO-002 has task:DEMO-002/" + at(held, "DEMO-002", "b.log") + ".\n" +
				"Never kept: ev/DEMO-001/gone.log\n" +
				"Elsewhere: /home/x/repo/ev/DEMO-001/run/a.log and $ROOT/ev/DEMO-001/run/a.log\n"
			if got := readAt(t, one, at(held, "DEMO-001", "notes.md")); got != wantNotes {
				t.Fatalf("notes.md:\n got %q\nwant %q", got, wantNotes)
			}
			// b.log sits in DEMO-002's folder: its own file is file:, DEMO-001's task:.
			wantB := "self file:" + at(held, "DEMO-002", "b.log") + ", other task:DEMO-001/" + at(held, "DEMO-001", "run/a.log") + "\n"
			if got := readAt(t, two, at(held, "DEMO-002", "b.log")); got != wantB {
				t.Fatalf("b.log:\n got %q\nwant %q", got, wantB)
			}
			if got := readAt(t, one, at(held, "DEMO-001", "shot.png")); got != copiedPNG {
				t.Fatalf("image rewritten: %q", got)
			}
			if got := readAt(t, one, at(held, "DEMO-001", "run/a.log")); got != "ok\n" {
				t.Fatalf("a.log changed: %q", got)
			}
			if m := missingFiles(t, dst); len(m) != 0 {
				t.Fatalf("lint missing-file after the import: %v", m)
			}
			// Every link written into a copied file reads, by the rule task
			// files use, as a file that is there.
			linksResolve(t, dst, "DEMO-001", readAt(t, one, at(held, "DEMO-001", "notes.md")), 2)
			linksResolve(t, dst, "DEMO-002", readAt(t, two, at(held, "DEMO-002", "b.log")), 2)
		})
	}
}

// linksResolve checks that text, read as a file of task self, has want
// file:/task: links and each names a file on disk.
func linksResolve(t *testing.T, dst *task.Store, self, text string, want int) {
	t.Helper()
	ts, e := dst.Tasks()
	if e != nil {
		t.Fatal(e)
	}
	owner, e := task.Resolve(ts, self)
	if e != nil {
		t.Fatal(e)
	}
	refs := task.FileRefs([]byte(text), owner.ID)
	if len(refs) != want {
		t.Fatalf("%d links in %q, want %d: %+v", len(refs), text, want, refs)
	}
	for _, r := range refs {
		to, e := task.Resolve(ts, r.Task)
		if e != nil {
			t.Fatalf("%s: %v", r.Raw, e)
		}
		if _, e := os.Stat(filepath.Join(dst.Root, filepath.FromSlash(task.FolderOf(to)), filepath.FromSlash(r.Name))); e != nil {
			t.Fatalf("%s names no file: %v", r.Raw, e)
		}
	}
}

// Check 2: a re-run on a board that already imported (copies in place with
// the old paths, the seid-lang case, or this rule's own earlier run) fixes
// the files in place and copies nothing; the run after that changes nothing.
func TestImportFilesRerunFixesCopiedFilesOnce(t *testing.T) {
	for _, held := range []string{"", "backlog-evidence", "ev"} {
		t.Run("held="+held, func(t *testing.T) {
			dst, one, _, ev := copiedBoard(t, held)
			if _, e := ImportFiles(ev, "ev", dst, false); e != nil {
				t.Fatal(e)
			}
			if got := readAt(t, one, at(held, "DEMO-001", "notes.md")); strings.HasPrefix(got, "Ran ev/") {
				t.Fatalf("first run left notes.md as written:\n%s", got)
			}
			files := hashes(t, dst.Root)
			for i, dry := range []bool{true, false, false} {
				r, e := ImportFiles(ev, "ev", dst, dry)
				if e != nil {
					t.Fatal(e)
				}
				if r.Copied != 0 || r.Unchanged != 4 || len(r.Conflicts) != 0 || r.Citations != 0 || r.FilesRewritten != 0 || r.CitationsLeft != 2 {
					t.Fatalf("run %d after the import (dry %v) is not a no-op: %+v", i+2, dry, r)
				}
				after := hashes(t, dst.Root)
				if len(after) != len(files) {
					t.Fatalf("run %d wrote files: %d before, %d after", i+2, len(files), len(after))
				}
				for p, h := range files {
					if after[p] != h {
						t.Fatalf("run %d changed %s", i+2, p)
					}
				}
			}
		})
	}
}

// A copied file whose rewritten form was edited since is a conflict, as a
// changed copy is today: reported, never overwritten.
func TestImportFilesEditedCopyIsConflict(t *testing.T) {
	dst, one, _, ev := copiedBoard(t, "")
	if _, e := ImportFiles(ev, "ev", dst, false); e != nil {
		t.Fatal(e)
	}
	p := filepath.Join(one, "notes.md")
	write(t, p, []byte("edited since\n"))
	r, e := ImportFiles(ev, "ev", dst, false)
	if e != nil {
		t.Fatal(e)
	}
	if r.Copied != 0 || r.Unchanged != 3 || len(r.Conflicts) != 1 || !strings.Contains(r.Conflicts[0], "DEMO-001/notes.md") {
		t.Fatalf("%+v", r)
	}
	if got := readAt(t, one, "notes.md"); got != "edited since\n" {
		t.Fatalf("overwritten: %q", got)
	}
}

// Without --cite every file is copied byte-exact, text or not.
func TestImportFilesNoCiteCopiesAsIs(t *testing.T) {
	dst, one, two, ev := copiedBoard(t, "")
	r, e := ImportFiles(ev, "", dst, false)
	if e != nil || r.Copied != 4 || r.Citations+r.FilesRewritten != 0 {
		t.Fatalf("%+v %v", r, e)
	}
	if readAt(t, one, "notes.md") != copiedNotes || readAt(t, two, "b.log") != copiedB || readAt(t, one, "shot.png") != copiedPNG {
		t.Fatal("rewrote a file without --cite")
	}
}

// Two folders in DIR naming one task (its id and its alias) hold the same
// file: it is copied once and found in place the second time, in the dry
// run as in the run, though nothing is written until all are placed.
func TestImportFilesTwoFoldersOneTask(t *testing.T) {
	dst, one, _, ev := copiedBoard(t, "")
	d, e := dst.Get("DEMO-001")
	if e != nil {
		t.Fatal(e)
	}
	write(t, filepath.Join(ev, d.Task.ID, "run", "a.log"), []byte("ok\n"))
	for _, dry := range []bool{true, false} {
		r, e := ImportFiles(ev, "ev", dst, dry)
		if e != nil || r.Copied != 4 || r.Unchanged != 1 || len(r.Conflicts) != 0 {
			t.Fatalf("dry %v: %+v %v", dry, r, e)
		}
	}
	if got := readAt(t, one, "run/a.log"); got != "ok\n" {
		t.Fatalf("a.log: %q", got)
	}
}
