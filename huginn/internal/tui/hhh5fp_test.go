package tui

import (
	"regexp"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
)

// hhh5fp checks 1, 2, 4 (jhf 2026-12-21): between the two rules a task page
// shows the epic row and the task row as the board does, ids in one column,
// "└" before the title; the breadcrumb ends above the task, without its id;
// the tags are #tag words on the created line. A task with no epic shows its
// own row only, without "└".
func TestTitleBlockReadsLikeTheBoard(t *testing.T) {
	t.Setenv("NO_COLOR", "1")
	m, ids := idBoard(t)
	m.styles = newTheme()
	for i := range m.all {
		if m.all[i].ID == ids["Main"] {
			m.all[i].Labels = []string{"docs", "ui"}
		}
	}
	rule := regexp.MustCompile(`^─+$`)
	page := func(id string) (lines []string, r int) {
		d := openID(t, m, id)
		d.width, d.height = 100, 30
		d.resize()
		d.syncDetail()
		lines = strings.Split(ansi.Strip(d.View()), "\n")
		for i := range lines {
			lines[i] = strings.TrimRight(lines[i], " ")
		}
		for i := range lines {
			if rule.MatchString(lines[i]) {
				return lines, i
			}
		}
		t.Fatalf("no rule:\n%s", strings.Join(lines, "\n"))
		return nil, 0
	}
	whole := func(lines []string, r int) string { return strings.Join(lines[:r+4], "\n") }

	lines, r := page(ids["Main"])
	if want := ids["Epic"] + "   Epic"; lines[r+1] != want {
		t.Fatalf("epic row = %q, want %q:\n%s", lines[r+1], want, whole(lines, r))
	}
	if want := ids["Main"] + "   └ Main"; lines[r+2] != want {
		t.Fatalf("task row = %q, want %q:\n%s", lines[r+2], want, whole(lines, r))
	}
	if !strings.Contains(lines[r+3], "└ waiting on") || !rule.MatchString(lines[r+4]) { // its stage line hangs under the title (zpywwm)
		t.Fatalf("no stage line and rule under the task row:\n%s", whole(lines, r))
	}
	for _, l := range lines[:r] {
		if strings.HasPrefix(l, "epic ") || strings.Contains(l, "epic:") {
			t.Fatalf("an epic line above the rule: %q:\n%s", l, whole(lines, r))
		}
	}
	if strings.Contains(lines[0], ids["Main"]) || !strings.Contains(lines[0], "list ›") {
		t.Fatalf("breadcrumb %q must end above the task, without its id", lines[0])
	}
	var created []string
	for _, l := range lines[:r] {
		if strings.Contains(l, "#docs") {
			created = append(created, l)
		}
	}
	if len(created) != 1 || !strings.HasPrefix(created[0], "created ") || !strings.HasSuffix(created[0], "· main · #docs #ui") {
		t.Fatalf("tags must sit once on the created line, got %q:\n%s", created, whole(lines, r))
	}

	lines, r = page(ids["Linked"])
	if want := ids["Linked"] + "   Linked"; lines[r+1] != want {
		t.Fatalf("task row without an epic = %q, want %q:\n%s", lines[r+1], want, whole(lines, r))
	}
	if !rule.MatchString(lines[r+2]) {
		t.Fatalf("a task without an epic has one row between the rules:\n%s", whole(lines, r))
	}
	if strings.Contains(strings.Join(lines[:r+3], "\n"), "└") && strings.Contains(lines[r+1], "└") {
		t.Fatalf("└ without an epic:\n%s", whole(lines, r))
	}
	if strings.Contains(lines[0], ids["Linked"]) {
		t.Fatalf("breadcrumb %q carries the task id", lines[0])
	}
}
