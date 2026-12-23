package land

import "testing"

// gckywj: the owner of a generated file is the folder before its testdata/;
// a failing package counts when it is the owner or lies below it. This
// repository's own paths and globs.
func TestOwnerOfGeneratedFilesAndWhichPackagesCount(t *testing.T) {
	globs := []string{"huginn/internal/tui/testdata/*/*.txt", "huginn/internal/tui/testdata/tmux/*/*.txt"}
	var owners []string
	for _, f := range []string{
		"huginn/internal/tui/testdata/board/a.txt",
		"huginn/internal/tui/testdata/tmux/80x24-color/board.txt",
	} {
		if !matchesAny(globs, f) {
			t.Fatalf("%s is not listed by the globs", f)
		}
		owners = append(owners, ownerOf(f))
	}
	for _, o := range owners {
		if o != "huginn/internal/tui" {
			t.Fatalf("owner %q, want huginn/internal/tui", o)
		}
	}
	for dir, want := range map[string]bool{
		"huginn/internal/tui":      true,
		"huginn/internal/tui/tmux": true,
		"huginn/internal/cli":      false,
		"huginn/internal/tuix":     false,
		"huginn":                   false,
	} {
		if got := ownedBy(owners, dir); got != want {
			t.Errorf("ownedBy(%q) = %v, want %v", dir, got, want)
		}
	}
	if o := ownerOf("pkg/screens/a.txt"); o != "pkg/screens" {
		t.Errorf("a file with no testdata/ is owned by its own folder: %q", o)
	}
	if ownedBy([]string{ownerOf("testdata/a.txt")}, "huginn/internal/cli") {
		t.Error("a root testdata/ owns the root package only, not every package")
	}
}
