package harness

import (
	"path/filepath"
	"testing"
)

// finch's review of 1kgdex, A2: a folder outside every repository is in
// no repository, not even "the same one" as another folder outside every
// repository (both git common dirs are "").
func TestInRepoOutsideAnyRepoIsNone(t *testing.T) {
	folder := t.TempDir()
	notRepo := filepath.Join(t.TempDir(), "no-repo-here")
	if g := GitCommonDir(folder); g != "" {
		t.Fatalf("precondition: %s is inside the repository %s; the test needs a folder outside every repository", folder, g)
	}
	if InRepo(folder, notRepo) {
		t.Errorf("InRepo(%s, %s) = true: two folders outside every repository are not one repository", folder, notRepo)
	}
}
