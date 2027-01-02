package tui

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
	"github.com/veridit/hug/huginn/internal/task"
)

// r6ksdf (Jørgen, 1 January, ysct15 request 3): Enter in the palette runs the
// row the list marks, not the letters typed. Since ysct15 the rows match any
// part of an id, and the command did not.

// middle4 is four letters from the middle of an id: a part that is no
// prefix of it and that no other id of the board holds.
func middle4(t *testing.T, m model, id string) string {
	t.Helper()
	for _, part := range []string{id[1:5], id[2:6]} { // neither is a prefix
		n := 0
		for _, v := range m.all {
			if strings.Contains(strings.ToLower(v.ID), strings.ToLower(part)) {
				n++
			}
		}
		if n == 1 {
			return part
		}
	}
	t.Fatalf("%s: both middle parts are in another id of the board", id)
	return ""
}

// enterOn types line in the palette, goes down downs rows, and presses Enter.
func enterOn(m model, line string, downs int) model {
	m = press(m, ":", line)
	for i := 0; i < downs; i++ {
		m = press(m, "down")
	}
	return press(m, "enter")
}

// check 1: link dependency, dependent and parent with four middle letters.
func TestEnterOnAPartOfAnIdLinksTheMarkedTask(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		kind, target string
		want         func(ids map[string]string) []string
	}{
		{"dependency", "Free", func(i map[string]string) []string { return []string{"dep", i["Alpha"], "--add", i["Free"]} }},
		{"dependent", "Free", func(i map[string]string) []string { return []string{"dep", i["Free"], "--add", i["Alpha"]} }},
		{"parent", "Epic", func(i map[string]string) []string { return []string{"set", i["Alpha"], "--parent", i["Epic"]} }},
	} {
		m, ids := linkBoard(t)
		part := middle4(t, m, ids[c.target])
		m = enterOn(m, "link "+c.kind+" "+part, 0)
		if m.confirm != runKey || !slices.Equal(m.pendingArgs, c.want(ids)) {
			t.Errorf("link %s %s: Enter asks %q %v, want %v (the whole id, not the letters)", c.kind, part, m.confirm, m.pendingArgs, c.want(ids))
			continue
		}
		if screen := ansi.Strip(m.View()); !strings.Contains(screen, ids[c.target]) || strings.Contains(m.message, "not-found") {
			t.Errorf("link %s: the confirm line does not name the whole id %s:\n%s", c.kind, ids[c.target], screen)
		}
	}
}

// check 2: goto, unlink and the epic filter.
func TestEnterOnAPartOfAnIdGotoUnlinkAndEpicFilter(t *testing.T) {
	t.Parallel()
	m, ids := linkBoard(t)
	// unlink: Alpha depends on Base.
	u := enterOn(m, "unlink "+middle4(t, m, ids["Base"]), 0)
	if want := []string{"dep", ids["Alpha"], "--remove", ids["Base"]}; u.confirm != runKey || !slices.Equal(u.pendingArgs, want) {
		t.Errorf("unlink: Enter asks %q %v, want %v", u.confirm, u.pendingArgs, want)
	}
	// goto opens the task.
	g := enterOn(m, "goto "+middle4(t, m, ids["Free"]), 0)
	if tk, ok := g.selected(); !ok || tk.ID != ids["Free"] || !g.detail {
		t.Errorf("goto: the page shows %v (detail %v), want %s; message %q", tk.ID, g.detail, ids["Free"], g.message)
	}
	// the epic filter: Epic has the child Kid.
	e := enterOn(m, "filter epic "+middle4(t, m, ids["Epic"]), 0)
	// hug stores the epic filter as "ID title", as on v2701.0.0.
	// The board's own default state filter may be there too: the epic chip is
	// the last.
	if want := ids["Epic"] + " Epic"; len(e.chips) == 0 || e.chips[len(e.chips)-1].field != "epic" || e.chips[len(e.chips)-1].value != want {
		t.Errorf("epic filter: chips %v, want epic %q (message %q)", e.chips, want, e.message)
	}
	if screen := ansi.Strip(e.View()); !strings.Contains(screen, "Kid") || strings.Contains(screen, "Free") {
		t.Errorf("the epic filter shows more than the epic's tasks:\n%s", screen)
	}
}

// A word no row offers that task.Resolve still finds (a slug, an alias, a
// prefix) runs as typed, as on v2701.0.0; 'set parent none' keeps its row.
func TestEnterOnASlugAliasOrNoneRunsAsTyped(t *testing.T) {
	t.Parallel()
	m, ids := linkBoard(t)
	var slug string
	for _, v := range m.all {
		if v.ID == ids["Free"] {
			slug = v.Slug
		}
	}
	if slug == "" {
		t.Fatal("the Free task has no slug")
	}
	g := enterOn(m, "goto "+slug, 0)
	if tk, ok := g.selected(); !ok || tk.ID != ids["Free"] || !g.detail {
		t.Errorf("goto %s: the page shows %v (detail %v), want %s; message %q", slug, tk.ID, g.detail, ids["Free"], g.message)
	}
	for i := range m.all {
		if m.all[i].ID == ids["Free"] {
			m.all[i].Aliases = []string{"TASK-9001"}
		}
	}
	a := enterOn(m, "goto TASK-9001", 0)
	if tk, ok := a.selected(); !ok || tk.ID != ids["Free"] || !a.detail {
		t.Errorf("goto TASK-9001 (an alias): the page shows %v (detail %v), want %s; message %q", tk.ID, a.detail, ids["Free"], a.message)
	}
	l := enterOn(m, "link dependency "+slug, 0)
	// 2vjb3c: the slug is also a word of the title, so the link step lists the
	// task and Enter runs its row: the same task, named by its id.
	if want := []string{"dep", ids["Alpha"], "--add", ids["Free"]}; l.confirm != runKey || !slices.Equal(l.pendingArgs, want) {
		t.Errorf("link dependency %s: Enter asks %q %v (message %q), want %v", slug, l.confirm, l.pendingArgs, l.message, want)
	}
	n := enterOn(openID(t, m, ids["Kid"]), "set parent none", 0)
	if want := []string{"set", ids["Kid"], "--parent", "none"}; n.confirm != runKey || !slices.Equal(n.pendingArgs, want) {
		t.Errorf("set parent none: Enter asks %q %v (message %q), want %v", n.confirm, n.pendingArgs, n.message, want)
	}
}

// check 3: two rows match, arrow to the second, Enter: the second runs.
func TestEnterRunsTheSecondRowWhenTheSecondIsMarked(t *testing.T) {
	t.Parallel()
	m, ids := linkBoard(t)
	// Thirty more tasks: among 37 ids two always share a letter, so the
	// test always runs (no skip left to chance).
	for i := 0; i < 30; i++ {
		if _, err := m.store.New(task.NewOptions{Title: fmt.Sprintf("More %d", i), Goal: "g", Acceptance: []string{"a check"}}); err != nil {
			t.Fatal(err)
		}
	}
	m.refresh(m.detailPath)
	// a letter that the palette offers two link dependency rows for
	offered := func(part string) []completion {
		var out []completion
		for _, c := range press(m, ":", "link dependency "+part).completions() {
			if strings.HasPrefix(c.value, "link dependency ") && len(c.value) > len("link dependency ") {
				out = append(out, c)
			}
		}
		return out
	}
	var part string
	var rows []completion
	for _, r := range "abcdefghijklmnopqrstuvwxyz0123456789" {
		if rows = offered(string(r)); len(rows) >= 2 {
			part = string(r)
			break
		}
	}
	if part == "" {
		t.Fatal("no letter is in two offered ids, with 37 tasks on the board")
	}
	second := strings.TrimPrefix(rows[1].value, "link dependency ")
	m = enterOn(m, "link dependency "+part, 1)
	if want := []string{"dep", ids["Alpha"], "--add", second}; m.confirm != runKey || !slices.Equal(m.pendingArgs, want) {
		t.Errorf("down, Enter asks %q %v, want the second row %v", m.confirm, m.pendingArgs, want)
	}
}

// check 4: no row matches: it says so and asks nothing; free text is not
// replaced by a row; a whole id typed still runs.
func TestEnterWithNoRowSaysSoAndFreeTextRunsAsTyped(t *testing.T) {
	t.Parallel()
	m, ids := linkBoard(t)
	n := enterOn(m, "link dependency zzzq", 0)
	if n.confirm != "" || len(n.pendingArgs) != 0 || !strings.Contains(n.message, "no open task matches zzzq") {
		t.Errorf("no row: confirm %q args %v message %q, want no confirm and 'no open task matches zzzq'", n.confirm, n.pendingArgs, n.message)
	}
	// free text: a note is run as typed, whatever rows its words could match
	f := enterOn(m, "note "+ids["Free"][1:5]+" is the task to look at", 0)
	if f.confirm != runKey || len(f.pendingArgs) < 3 || f.pendingArgs[0] != "note" || !strings.Contains(f.pendingArgs[len(f.pendingArgs)-1], "is the task to look at") || !strings.Contains(f.pendingArgs[len(f.pendingArgs)-1], ids["Free"][1:5]) {
		t.Errorf("note: Enter asks %q %v, want the note as typed", f.confirm, f.pendingArgs)
	}
	// a whole id, as before
	w := enterOn(m, "link dependency "+ids["Free"], 0)
	if want := []string{"dep", ids["Alpha"], "--add", ids["Free"]}; w.confirm != runKey || !slices.Equal(w.pendingArgs, want) {
		t.Errorf("a whole id: Enter asks %q %v, want %v", w.confirm, w.pendingArgs, want)
	}
	// nothing typed after the kind, a row marked: Enter completes it (a second Enter asks), as before
	c := enterOn(m, "link dependency ", 1)
	if c.confirm != "" || !strings.HasPrefix(c.input.Value(), "link dependency ") || c.input.Value() == "link dependency " {
		t.Errorf("Enter on a marked row with nothing typed: confirm %q, input %q, want the row completed", c.confirm, c.input.Value())
	}
}
