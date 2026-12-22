package task

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func rawOf(t *testing.T, s *Store, id string) string {
	t.Helper()
	d, _, err := s.load(id)
	if err != nil {
		t.Fatal(err)
	}
	return string(d.Bytes())
}

// 65kjn8 checks 4 and 6: RenameFile moves the file and every reference to
// it on the board follows: file:OLD in the task's notes, requests and
// plain-name links, task:ID/OLD in other tasks; another file whose name
// ends like OLD, and a citation marked (lost), stay as they are.
func TestRenameFileFollowsEveryReference(t *testing.T) {
	s, a := newStore(t)
	r, err := s.New(NewOptions{Title: "Other", Goal: "cites", Acceptance: []string{"x"}})
	if err != nil {
		t.Fatal(err)
	}
	b := r.Task.ID
	if _, _, err := s.Attach(a, "paste-1332.png.txt", []byte("one\n"), "", false); err != nil {
		t.Fatal(err)
	}
	if _, _, err := s.Attach(a, "other-paste-1332.png.txt", []byte("two\n"), "", false); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Note(a, "see file:paste-1332.png.txt and paste-1332.png.txt#Top; not file:other-paste-1332.png.txt; gone file:paste-1332.png.txt (lost); detached file:paste-1332.png.txt (sha256:abcd1234); backup paste-1332.png.txt.bak and old-paste-1332.png.txt and paste-1332.png.txt-v2"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Request(a, "please read file:paste-1332.png.txt", "crab"); err != nil {
		t.Fatal(err)
	}
	if _, _, err := s.Attach(b, "paste-1332.png.txt", []byte("b's own\n"), "", false); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Note(b, "evidence task:"+a+"/paste-1332.png.txt and its own file:paste-1332.png.txt, task:"+b+"/paste-1332.png.txt"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Request(b, "check task:"+a+"/paste-1332.png.txt", "crab"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.RenameFile(a, "paste-1332.png.txt", "capture-wording.txt"); err != nil {
		t.Fatalf("rename: %v", err)
	}
	if got, err := s.ReadFile(a, "capture-wording.txt"); err != nil || string(got) != "one\n" {
		t.Fatalf("new name reads %q %v", got, err)
	}
	if _, err := s.ReadFile(a, "paste-1332.png.txt"); err == nil {
		t.Fatal("the old name still reads")
	}
	own := rawOf(t, s, a)
	for _, want := range []string{"file:capture-wording.txt (", "and capture-wording.txt#Top", "please read file:capture-wording.txt", "not file:other-paste-1332.png.txt", "gone file:paste-1332.png.txt (lost)", "detached file:paste-1332.png.txt (sha256:abcd1234)", "backup paste-1332.png.txt.bak and old-paste-1332.png.txt and paste-1332.png.txt-v2"} {
		if !strings.Contains(own, want) {
			t.Errorf("owner lacks %q:\n%s", want, own)
		}
	}
	// Only the citations marked (lost) or detached keep the old name.
	if strings.Count(own, "file:paste-1332.png.txt") != 2 {
		t.Errorf("owner still cites the old name:\n%s", own)
	}
	other := rawOf(t, s, b)
	if got := strings.Count(other, "task:"+a+"/capture-wording.txt"); got != 2 || strings.Contains(other, "task:"+a+"/paste-1332.png.txt") {
		t.Errorf("other task: %d new citations, old left:\n%s", got, other)
	}
	// What names the other task's own file of the same name stays.
	for _, keep := range []string{"its own file:paste-1332.png.txt,", "task:" + b + "/paste-1332.png.txt"} {
		if !strings.Contains(other, keep) {
			t.Errorf("the other task's own citation %q was rewritten:\n%s", keep, other)
		}
	}
}

// RenameFile refuses a missing file, an existing target and the same
// name, each with a fix: line, and writes nothing.
func TestRenameFileRefusals(t *testing.T) {
	s, a := newStore(t)
	for _, n := range []string{"a.txt", "b.txt"} {
		if _, _, err := s.Attach(a, n, []byte(n), "", false); err != nil {
			t.Fatal(err)
		}
	}
	before := rawOf(t, s, a)
	for _, c := range []struct{ old, new, kind string }{{"nope.txt", "c.txt", "file-not-found"}, {"a.txt", "b.txt", "file-exists"}, {"a.txt", "a.txt", "invalid-file-name"}, {"a.txt", "../x.txt", "invalid-file-name"}} {
		_, err := s.RenameFile(a, c.old, c.new)
		te, ok := err.(*Error)
		if !ok || te.Kind != c.kind || te.Fix == "" {
			t.Errorf("rename %s %s: %v, want kind %s with a fix", c.old, c.new, err, c.kind)
		}
	}
	if rawOf(t, s, a) != before {
		t.Error("a refused rename wrote the task")
	}
	if _, err := os.Stat(filepath.Join(s.Root, filepath.FromSlash(FolderFor(a)), "a.txt")); err != nil {
		t.Errorf("a.txt moved by a refused rename: %v", err)
	}
}

// A picture keeps an image name: renaming shot.png to shot.txt is refused as
// attach refuses it, and nothing moves.
func TestRenameFileKeepsAnImageAnImage(t *testing.T) {
	s, a := newStore(t)
	png := append([]byte("\x89PNG\r\n\x1a\n"), make([]byte, 8)...)
	if _, _, err := s.Attach(a, "shot.png", png, "", false); err != nil {
		t.Fatal(err)
	}
	if _, err := s.RenameFile(a, "shot.png", "shot.txt"); err == nil {
		t.Fatal("an image was renamed to .txt")
	}
	if _, err := s.ReadFile(a, "shot.png"); err != nil {
		t.Fatalf("a refused rename moved the file: %v", err)
	}
	if _, err := s.RenameFile(a, "shot.png", "capture.png"); err != nil {
		t.Fatalf("a picture keeps its extension: %v", err)
	}
}
