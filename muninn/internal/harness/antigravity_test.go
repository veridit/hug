package harness

import (
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"testing"
)

// 6g9cec review (crab 06:18Z): conversationId is agy's input. One that is
// not a plain name ("", ".", "..", "../x", "a/b", `a\b`) is never claimed,
// and nothing is written anywhere: not in the turns folder, not beside it,
// not above it.
func TestClaimAntigravityTurnRefusesPathIDs(t *testing.T) {
	root := t.TempDir()
	parent := filepath.Join(root, "data")
	os.MkdirAll(parent, 0o700)
	os.WriteFile(filepath.Join(parent, "keep"), []byte("x"), 0o600)
	dir := filepath.Join(parent, "antigravity-turns")
	listing := func() []string {
		var out []string
		filepath.WalkDir(root, func(p string, d fs.DirEntry, _ error) error {
			out = append(out, p)
			return nil
		})
		sort.Strings(out)
		return out
	}
	before := listing()
	for _, conv := range []string{"", ".", "..", "../x", "../../x", "a/b", `a\b`, `..\x`} {
		for i := 0; i < 2; i++ {
			if ClaimAntigravityTurn(dir, conv, "What is the kettle called?") {
				t.Fatalf("conversationId %q was claimed (call %d); want refused", conv, i+1)
			}
		}
		if after := listing(); len(after) != len(before) {
			t.Fatalf("conversationId %q wrote files:\nbefore %v\nafter  %v", conv, before, after)
		}
	}
	// A plain id is claimed once per message: the guard is not all there is.
	if !ClaimAntigravityTurn(dir, "c7f1df44-339e", "m") || ClaimAntigravityTurn(dir, "c7f1df44-339e", "m") {
		t.Fatal("a plain conversationId: want claimed once, then not")
	}
}
