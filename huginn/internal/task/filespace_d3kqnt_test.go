package task

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// d3kqnt: a file whose name holds spaces is found by every reader of a file:
// link. The three lines are copied from the Seid board (orangutan, 26
// December): the name ends where the attach note says, at " (N bytes,
// sha256:".
var seidLines = []struct{ name, line string }{
	{"backlog-docs/performance/deriv-memory/doc-059 - Deriv-M3-exact-value-control-specification-and-review-gates.md",
		"file:backlog-docs/performance/deriv-memory/doc-059 - Deriv-M3-exact-value-control-specification-and-review-gates.md (8687 bytes, sha256:003aeef5) original path .backlog/docs/performance/deriv-memory/doc-059 - Deriv-M3-exact-value-control-specification-and-review-gates.md"},
	{"backlog-docs/performance/deriv-memory/doc-067 - Deriv-F8-capacity-packet-integrated-public-receipts-and-requirement-matrix.md",
		"file:backlog-docs/performance/deriv-memory/doc-067 - Deriv-F8-capacity-packet-integrated-public-receipts-and-requirement-matrix.md (12952 bytes, sha256:ddd02ffe) original path .backlog/docs/performance/deriv-memory/doc-067 - Deriv-F8-capacity-packet-integrated-public-receipts-and-requirement-matrix.md"},
	{"backlog-docs/performance/deriv-memory/doc-066 - Deriv-F2-public-n1-n4-capacity-observations-and-qualified-parent-baseline.md",
		"file:backlog-docs/performance/deriv-memory/doc-066 - Deriv-F2-public-n1-n4-capacity-observations-and-qualified-parent-baseline.md (13117 bytes, sha256:32ed3d36) original path .backlog/docs/performance/deriv-memory/doc-066 - Deriv-F2-public-n1-n4-capacity-observations-and-qualified-parent-baseline.md"},
}

func spaceMissing(t *testing.T, s *Store) []string {
	t.Helper()
	fs, err := s.LintFiles(nil)
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, f := range fs {
		if FindingCode(f.Problem) == "missing-file" {
			out = append(out, f.Problem+" | fix: "+f.FixLine())
		}
	}
	return out
}

func TestAttachedNamesWithSpacesAreNotMissing(t *testing.T) {
	t.Parallel()
	s, id := newStore(t)
	for _, l := range seidLines {
		if _, _, err := s.Attach(id, l.name, []byte("x\n"), "", false); err != nil {
			t.Fatal(err)
		}
		s.Note(id, l.line)
	}
	if got := spaceMissing(t, s); len(got) != 0 {
		t.Fatalf("the files are there: want no missing-file, got %q", got)
	}
}

func TestMissingFileWithSpacesNamesTheWholeName(t *testing.T) {
	t.Parallel()
	s, id := newStore(t)
	l := seidLines[0]
	if _, _, err := s.Attach(id, l.name, []byte("x\n"), "", false); err != nil {
		t.Fatal(err)
	}
	s.Note(id, l.line)
	tk, err := s.Get(id)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(filepath.Join(s.Root, filepath.FromSlash(FolderOf(tk.Task)), filepath.FromSlash(l.name))); err != nil {
		t.Fatal(err)
	}
	got := spaceMissing(t, s)
	if len(got) != 1 || !strings.HasPrefix(got[0], "file:"+l.name+": file not found") || !strings.Contains(got[0], "--name '"+l.name+"'") {
		t.Fatalf("want one finding with the whole name and a quoted --name, got %q", got)
	}
}

func TestHandTypedLinkToAnAttachedNameWithSpaces(t *testing.T) {
	t.Parallel()
	s, id := newStore(t)
	for _, n := range []string{"v2.1 design notes.md", "report.md"} {
		if _, _, err := s.Attach(id, n, []byte("x\n"), "", false); err != nil {
			t.Fatal(err)
		}
	}
	// A hand-typed link has no attach note: the longest attached name that
	// fits wins over the cut one, and a plain word after a name is no part of it.
	s.Note(id, "see file:v2.1 design notes.md for the plan, and file:report.md is long; (file:v2.1 design notes.md).")
	if got := spaceMissing(t, s); len(got) != 0 {
		t.Fatalf("want no missing-file, got %q", got)
	}
	refs := FileRefs([]byte("file:report.md and more"), id)
	if len(refs) != 1 || refs[0].Name != "report.md" {
		t.Fatalf("a plain word after a link is not the name: %+v", refs)
	}
}

func TestRenameFollowsANameWithSpaces(t *testing.T) {
	t.Parallel()
	s, id := newStore(t)
	if _, _, err := s.Attach(id, "v2.1 design notes.md", []byte("x\n"), "", false); err != nil {
		t.Fatal(err)
	}
	s.Note(id, "see file:v2.1 design notes.md for the plan")
	if _, err := s.RenameFile(id, "v2.1 design notes.md", "plan.md"); err != nil {
		t.Fatal(err)
	}
	if got := spaceMissing(t, s); len(got) != 0 {
		t.Fatalf("after the rename: want no missing-file, got %q", got)
	}
	tk, _ := s.Get(id)
	b, _ := os.ReadFile(filepath.Join(s.Root, filepath.FromSlash(tk.Task.Path)))
	if strings.Contains(string(b), "file:v2.1 design notes.md for the plan") {
		t.Fatalf("the citation still names the old file:\n%s", b)
	}
}

// Detach and the (lost) mark know the whole name too: the detach note ends
// it at " (sha256:H)", and a (lost) link has no file to compare with.
func TestDetachAndLostKnowANameWithSpaces(t *testing.T) {
	t.Parallel()
	s, id := newStore(t)
	if _, _, err := s.Attach(id, "a b notes.md", []byte("x\n"), "", false); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Detach(id, "a b notes.md"); err != nil {
		t.Fatal(err)
	}
	if got := spaceMissing(t, s); len(got) != 0 {
		t.Fatalf("attach, detach: want no missing-file, got %q", got)
	}

	s, id = newStore(t)
	if _, _, err := s.Attach(id, "a b notes.md", []byte("x\n"), "", false); err != nil {
		t.Fatal(err)
	}
	tk, _ := s.Get(id)
	if err := os.Remove(filepath.Join(s.Root, filepath.FromSlash(FolderOf(tk.Task)), "a b notes.md")); err != nil {
		t.Fatal(err)
	}
	if got := spaceMissing(t, s); len(got) != 1 {
		t.Fatalf("file removed by hand: want one finding, got %q", got)
	}
	s.Note(id, "file:a b notes.md"+Lost)
	if got := spaceMissing(t, s); len(got) != 0 {
		t.Fatalf("after the (lost) mark: want no finding, got %q", got)
	}
}

// TestTwoLinksOnOneLineAreTwoNames: an attach note's name holds no other
// file:, and what follows the cut name must be a space.
func TestTwoLinksOnOneLineAreTwoNames(t *testing.T) {
	t.Parallel()
	refs := FileRefs([]byte("file:x.md, compare file:y.md (2 bytes, sha256:003aeef5)\n"), "self01")
	if len(refs) != 2 || refs[0].Name != "x.md" || refs[1].Name != "y.md" {
		t.Fatalf("want x.md and y.md, got %+v", refs)
	}
	refs = FileRefs([]byte("file:x.md compare file:y.md (2 bytes, sha256:003aeef5)\n"), "self01")
	if len(refs) != 2 || refs[0].Name != "x.md" {
		t.Fatalf("a second file: ends the first name: got %+v", refs)
	}
	// What follows the cut name must be a space: x.md, then prose ending in
	// something that looks like an attach note is still the link x.md.
	refs = FileRefs([]byte("file:x.md, then prose (2 bytes, sha256:003aeef5)\n"), "self01")
	if len(refs) != 1 || refs[0].Name != "x.md" {
		t.Fatalf("want x.md, got %+v", refs)
	}
}
