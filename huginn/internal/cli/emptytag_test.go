package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// h7c6jz check 1: a task file carrying an empty tag (written before the
// write paths refused it) is cleaned by the fix: line lint prints, and the
// line runs as printed.
func TestLintEmptyTagFixRuns(t *testing.T) {
	t.Parallel()
	a := app(t)
	execute(t, a, "init")
	id := execute(t, a, "new", "Empty", "--goal", "g", "--purpose", "p", "--principle", "q", "--accept", "a", "--label", "perf")["task"].(Reply)["id"].(string)
	execute(t, a, "tags", "add", "perf")
	m, _ := globID(filepath.Join(a.Cwd, TaskDir), id)
	if len(m) != 1 {
		t.Fatalf("task file: %v", m)
	}
	path := m[0]
	b, _ := os.ReadFile(path)
	if !strings.Contains(string(b), `labels: ["perf"]`) {
		t.Fatalf("fixture:\n%s", b)
	}
	if e := os.WriteFile(path, []byte(strings.Replace(string(b), `labels: ["perf"]`, `labels: ["perf",""]`, 1)), 0o644); e != nil {
		t.Fatal(e)
	}
	_, out := runText(a, "lint", id)
	if !strings.Contains(out, "[unlisted-tag]") {
		t.Fatalf("lint names no finding for the empty tag:\n%s", out)
	}
	var fixes []string
	for _, l := range strings.Split(out, "\n") {
		for _, p := range []string{"fix: ", "or: ", "next: "} {
			if s, ok := strings.CutPrefix(strings.TrimSpace(l), p); ok && strings.HasPrefix(s, "hug task ") {
				fixes = append(fixes, s)
			}
		}
	}
	if len(fixes) == 0 {
		t.Fatalf("no fix line:\n%s", out)
	}
	for _, fx := range fixes {
		if strings.HasSuffix(fx, "tags add ") || strings.HasSuffix(fx, "tags add") {
			t.Fatalf("a fix line adds a tag with no name: %q\n%s", fx, out)
		}
	}
	fix := strings.Fields(strings.TrimPrefix(fixes[0], "hug task "))
	if code, o := runText(a, fix...); code != 0 {
		t.Fatalf("fix line %q refused (exit %d):\n%s", fixes[0], code, o)
	}
	if f := taskFile(t, a, id); !strings.Contains(f, `labels: ["perf"]`) {
		t.Fatalf("empty tag still there after %q:\n%s", fixes[0], f)
	}
	if _, o := runText(a, "lint"); !strings.HasPrefix(o, "no findings") {
		t.Fatalf("lint after the fix:\n%s", o)
	}
}

// h7c6jz check 2: no write path writes an empty or blank tag.
func TestEmptyTagRefusedOnEveryWritePath(t *testing.T) {
	t.Parallel()
	a := app(t)
	execute(t, a, "init")
	id := execute(t, a, "new", "Blank", "--goal", "g", "--purpose", "p", "--principle", "q", "--accept", "a")["task"].(Reply)["id"].(string)
	for _, v := range []string{"", " "} {
		for _, args := range [][]string{
			{"set", id, "--tag", v},
			{"set", id, "--tag", v + "=x"},
			{"set", id, "--label", v},
			{"new", "Other", "--goal", "g", "--purpose", "p", "--principle", "q", "--accept", "a", "--label", v},
			{"tags", "add", v},
		} {
			code, out := runText(a, args...)
			if code == 0 || !strings.Contains(out, "fix: hug task ") {
				t.Errorf("%q: exit %d, want a refusal with a fix:\n%s", args, code, out)
			}
		}
	}
	if f := taskFile(t, a, id); strings.Contains(f, `""`) && strings.Contains(f, `labels: [`) && !strings.Contains(f, "labels: []") {
		t.Fatalf("an empty tag was written:\n%s", f)
	}
	if ls, _ := filepath.Glob(filepath.Join(a.Cwd, TaskDir, "*", "*.md")); len(ls) != 1 {
		t.Fatalf("a refused new still wrote a task: %v", ls)
	}
}
