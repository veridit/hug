package tui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/veridit/hug/huginn/internal/task"
)

// tagBoard is a board whose hug.toml lists parser before compiler:
//
//	Lex       parser
//	Both      compiler parser (listed order puts it under parser)
//	Codegen   compiler
//	Odd       zzz (not on the list: its own heading)
//	Bare      no tags
func tagBoard(t *testing.T) (model, map[string]string) {
	t.Helper()
	s := &task.Store{Root: t.TempDir()}
	if err := os.WriteFile(filepath.Join(s.Root, task.ConfigName), []byte("tags = [\"parser\", \"compiler\"]\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	ids := map[string]string{}
	for _, c := range []struct {
		title string
		tags  []string
	}{{"Lex", []string{"parser"}}, {"Both", []string{"compiler", "parser"}}, {"Codegen", []string{"compiler"}}, {"Odd", []string{"zzz"}}, {"Bare", nil}} {
		r, err := s.New(task.NewOptions{Title: c.title, Goal: "g", Acceptance: []string{"a"}, Labels: c.tags})
		if err != nil {
			t.Fatal(err)
		}
		ids[c.title] = r.Task.ID
	}
	m := newModel(s, Options{User: "tester"})
	m.width, m.height = 100, 30
	m.resize()
	m.setView("list")
	m.move(0, true)
	return m, ids
}

func visibleTitles(m model) []string {
	var out []string
	for _, t := range m.visible {
		out = append(out, t.Title)
	}
	return out
}

// txjkrm check 4: : tag compiler keeps the tasks tagged compiler and the
// chip reads tag:compiler; an unknown tag is refused.
func TestTagFilter(t *testing.T) {
	t.Parallel()
	m, _ := tagBoard(t)
	m = commandLine(m, "tag compiler")
	if got := strings.Join(visibleTitles(m), ","); got != "Both,Codegen" && got != "Codegen,Both" {
		t.Fatalf("tag compiler: %q\n%s", got, screen(m))
	}
	if !strings.Contains(m.chipText(), "tag:compiler") {
		t.Fatalf("chip %q", m.chipText())
	}
	if !strings.Contains(screen(m), "tag:compiler") && !strings.Contains(screen(m), "tag compiler") {
		t.Fatalf("the screen does not name the tag filter:\n%s", screen(m))
	}
	m = press(m, "c")
	if len(m.visible) != 5 {
		t.Fatalf("c did not clear: %v", visibleTitles(m))
	}
	m = commandLine(m, "tag nosuch")
	if !strings.Contains(m.message, "unknown tag: nosuch") || len(m.visible) != 5 {
		t.Fatalf("unknown tag: %q %v", m.message, visibleTitles(m))
	}
	// The palette offers tag values, not label.
	if vs := m.values("tag"); strings.Join(vs, ",") != "compiler,parser,zzz" {
		t.Fatalf("tag values %v", vs)
	}
}

// txjkrm check 4, as 0r39a5 has it (Jørgen 2026-12-02 19:37Z, 19:40Z):
// no grouping to choose; rows sharing a tag sit under it. parser and
// compiler are on 2 rows each: the tie goes a-z, so compiler heads Both
// and Codegen, though hug.toml lists parser first; parser is then left on
// Lex alone and makes no heading, nor does zzz.
func TestGroupingByTag(t *testing.T) {
	t.Parallel()
	m, ids := tagBoard(t)
	s := screen(m)
	lines := strings.Split(s, "\n")
	h := lineOf(lines, "#compiler  [2]")
	if h < 0 || !strings.Contains(lines[h+1], ids["Both"]) || !strings.Contains(lines[h+2], ids["Codegen"]) {
		t.Fatalf("Both and Codegen are not under #compiler:\n%s", s)
	}
	for _, no := range []string{"#parser  [", "#zzz  [", "no tag", "grouped by"} {
		if strings.Contains(s, no) {
			t.Fatalf("%q is shown:\n%s", no, s)
		}
	}
	// The heading stands where its first row stands: Lex is first.
	if l := lineOf(lines, ids["Lex"]); l < 0 || l > h {
		t.Fatalf("Lex is not above the heading:\n%s", s)
	}
	if m = press(m, "g"); strings.Contains(screen(m), "grouped by") {
		t.Fatalf("g groups:\n%s", screen(m))
	}
	m = commandLine(m, "grouping tag")
	if !strings.Contains(m.message, "grouping is automatic") || !strings.Contains(m.message, "fix: : tag") {
		t.Fatalf(": grouping tag: %q", m.message)
	}
}
