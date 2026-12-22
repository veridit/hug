package tui

import (
	"fmt"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
)

// wm44xf check 1-3: in the file view r opens the request box over the
// file, prefilled with the file's path in the task; Enter stores a
// request on the task whose text starts with it; Esc leaves the same file
// shown and writes nothing; the bar and ? name r request.
func TestFileViewRequestNamesTheFile(t *testing.T) {
	t.Setenv("NO_COLOR", "1")
	for _, w := range []int{80, 140} {
		m := attachedViewer(t, w)
		m.opts.User = "jhf"
		files := m.filesOf(mustSelected(t, m))
		m.file = 1
		m = press(m, " ")
		name := files[1]
		head := m.glanceHead
		if row, ok := paletteRow(m, "request"); !ok || row.key != "r" { // off the bar (chevj1)
			t.Fatalf("at %d the file view's palette has no 'request' row showing r: %v %q", w, ok, row.key)
		}
		if rows := m.contextHelp().rows; !strings.Contains(fmt.Sprint(rows), "request") {
			t.Fatalf("at %d the file help lacks r request: %v", w, rows)
		}
		m = press(m, "r")
		if m.prompt != requestPrompt || !m.glance {
			t.Fatalf("at %d r: prompt %q glance %v", w, m.prompt, m.glance)
		}
		screen := ansi.Strip(m.View())
		if !strings.Contains(screen, "request: "+name+": ") {
			t.Fatalf("at %d the box is not prefilled with %q:\n%s", w, name, screen)
		}
		if len(strings.Split(screen, "\n")) != m.height {
			t.Fatalf("at %d the screen is not %d lines with the box open:\n%s", w, m.height, screen)
		}
		// Esc: the same file, nothing written.
		esc := press(m, "esc")
		if esc.prompt != "" || !esc.glance || esc.glanceHead != head || len(mustSelected(t, esc).Requests) != 0 {
			t.Fatalf("at %d Esc: prompt %q glance %v head %q requests %v", w, esc.prompt, esc.glance, esc.glanceHead, mustSelected(t, esc).Requests)
		}
		// Enter on the bare prefix sends nothing.
		if e := press(m, "enter"); !strings.Contains(e.message, "no request sent") || len(mustSelected(t, e).Requests) != 0 {
			t.Fatalf("at %d the bare prefix: %q", w, e.message)
		}
		for _, r := range "too dark" {
			m = press(m, string(r))
		}
		m = press(m, "enter")
		tk := mustSelected(t, m)
		if len(tk.Requests) != 1 || tk.Requests[0].Text != name+": too dark" || tk.Requests[0].By != "jhf" {
			t.Fatalf("at %d stored %+v, want %q", w, tk.Requests, name+": too dark")
		}
		if page := ansi.Strip(m.detailText(tk)); !strings.Contains(page, name+": too dark") {
			t.Fatalf("at %d the task page does not list the request with the file name:\n%s", w, page)
		}
		if !m.glance || m.glanceHead != head {
			t.Fatalf("at %d the file view did not stay on %q (glance %v, head %q)", w, head, m.glance, m.glanceHead)
		}
	}
}
