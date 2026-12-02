package callerdir

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestCheck: an absolute existing folder passes, cleaned; a relative path,
// a missing folder and a file are refused, each with a fix: line naming the
// tool and cwd (5kn3n7, the shape of task_take's cwd).
func TestCheck(t *testing.T) {
	dir := t.TempDir()
	got, err := Check(" "+dir+"/sub/.. ", "memory_remember")
	if err != nil || got != filepath.Clean(dir) {
		t.Fatalf("Check(dir) = %q, %v; want %q", got, err, filepath.Clean(dir))
	}
	file := filepath.Join(dir, "f")
	if err := os.WriteFile(file, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ in, want string }{
		{"relative/dir", "must be an absolute path"},
		{"", "must be an absolute path"},
		{filepath.Join(dir, "missing"), "cannot be read"},
		{file, "is a file, not a folder"},
	} {
		_, err := Check(tc.in, "memory_remember")
		if err == nil || !strings.Contains(err.Error(), tc.want) || !strings.Contains(err.Error(), "\nfix: memory_remember with cwd set to") {
			t.Errorf("Check(%q) = %v; want %q and a fix: line", tc.in, err, tc.want)
		}
	}
	m := Missing("so place here is your project", `memory_remember with cwd set to DIR`)
	if s := m.Error(); !strings.HasPrefix(s, "no cwd given: say which folder you work in, so place here is your project") || !strings.HasSuffix(s, "\nfix: memory_remember with cwd set to DIR") {
		t.Errorf("Missing: %q", s)
	}
}
