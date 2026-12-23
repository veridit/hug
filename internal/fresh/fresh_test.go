package fresh

import (
	"os"
	"strings"
	"testing"
	"time"
)

// A repository path of 300 characters with a colon in it (C:\... on
// Windows) marks and reads back, and no file name holds a colon or passes
// 255 characters.
func TestLongRepositoryPathWithAColonMarksAndReadsBack(t *testing.T) {
	dir := t.TempDir()
	repo := "C:/" + strings.Repeat("deep/", 60) + "repo"
	if len(repo) < 300 {
		t.Fatalf("test path is %d characters", len(repo))
	}
	at := time.Date(2030, 1, 2, 3, 4, 5, 0, time.UTC)
	if err := Mark(dir, "otter", repo, at); err != nil {
		t.Fatal(err)
	}
	got, ok := Since(dir, "otter", repo)
	if !ok || !got.Equal(at) {
		t.Fatalf("Since = %v, %v; want %v", got, ok, at)
	}
	if _, ok := Since(dir, "otter", repo+"2"); ok {
		t.Error("another repository has the mark")
	}
	es, _ := os.ReadDir(dir)
	if len(es) != 1 {
		t.Fatalf("%d files, want 1", len(es))
	}
	if n := es[0].Name(); strings.ContainsAny(n, ":/\\") || len(n) > 255 {
		t.Errorf("file name %q has a colon or separator, or is over 255", n)
	}
	b, _ := os.ReadFile(dir + "/" + es[0].Name())
	if !strings.Contains(string(b), repo) {
		t.Errorf("the repository is not written in %s", b)
	}
	Clear(dir, "otter", repo)
	if _, ok := Since(dir, "otter", repo); ok {
		t.Error("Clear left the mark")
	}
}
