package tui

import (
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
)

// y5hkqc (jhf 2026-12-20): a task page shows its epic on the line right
// above the title, as the crumbs read overview › epic › task, and the meta
// line no longer carries epic:. A task without an epic has no epic line.
func TestEpicSitsAboveTheTitle(t *testing.T) {
	t.Setenv("NO_COLOR", "1")
	m, ids := idBoard(t)
	m.styles = newTheme()
	rule := regexp.MustCompile(`^─+$`)
	header := func(id string) (lines []string, r int) {
		d := openID(t, m, id)
		d.width, d.height = 100, 30
		d.resize()
		d.syncDetail()
		lines = strings.Split(ansi.Strip(d.View()), "\n")
		for i, l := range lines {
			if rule.MatchString(strings.TrimRight(l, " ")) {
				return lines, i
			}
		}
		t.Fatalf("no rule:\n%s", strings.Join(lines, "\n"))
		return nil, 0
	}
	lines, r := header(ids["Main"])
	if want := "epic " + ids["Epic"] + "  Epic"; strings.TrimRight(lines[r-1], " ") != want {
		t.Fatalf("line above the title's rule = %q, want %q:\n%s", lines[r-1], want, strings.Join(lines[:r+2], "\n"))
	}
	if strings.TrimSpace(lines[r+1]) != "Main" {
		t.Fatalf("title %q, want Main", lines[r+1])
	}
	if strings.Contains(strings.Join(lines[1:r-1], "\n"), "epic") {
		t.Fatalf("the epic shows in the context lines too:\n%s", strings.Join(lines[:r], "\n"))
	}
	golden := []string{"== Main (in Epic) at 100x30", strings.Join(lines[:r+2], "\n")}

	lines, r = header(ids["Linked"])
	for _, l := range lines[:r] {
		if strings.HasPrefix(l, "epic ") || strings.Contains(l, "epic:") {
			t.Fatalf("Linked has no epic, yet shows %q:\n%s", l, strings.Join(lines[:r+2], "\n"))
		}
	}
	golden = append(golden, "== Linked (no epic) at 100x30", strings.Join(lines[:r+2], "\n"))
	text := strings.NewReplacer(idsReplacer(ids)...).Replace(strings.Join(golden, "\n"))
	text = regexp.MustCompile(`\d{4}-\d\d-\d\d(T\d\d:\d\d)?`).ReplaceAllStringFunc(text, func(d string) string { return strings.Repeat("#", len(d)) })
	text = regexp.MustCompile(`since \d\d:\d\d`).ReplaceAllString(text, "since ##:##")
	goldenFile(t, filepath.Join("testdata", "detail", "epic-line.txt"), text)
}
