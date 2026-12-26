package tui

import "testing"

// d3kqnt: a file whose name holds spaces is marked and shown like any other.
func TestAFileWithSpacesIsMarkedAndPictured(t *testing.T) {
	t.Parallel()
	files := []string{"report.md", "doc-059 - Deriv M3 spec.md"}
	for _, c := range []struct{ in, want string }{
		{"see file:doc-059 - Deriv M3 spec.md for it", "see ▸ doc-059 - Deriv M3 spec.md for it"},
		{"it is file:doc-059 - Deriv M3 spec.md.", "it is ▸ doc-059 - Deriv M3 spec.md."},
		{"file:report.md is long and file:other.md too", "▸ report.md is long and file:other.md too"},
		{"file:doc-059 - nothing", "file:doc-059 - nothing"},
	} {
		if got := markAttachments(c.in, files); got != c.want {
			t.Errorf("markAttachments(%q) = %q, want %q", c.in, got, c.want)
		}
	}
	if got := pictureNamed("what does file:doc-059 - Deriv M3 spec.md say?", files); got != "doc-059 - Deriv M3 spec.md" {
		t.Errorf("pictureNamed = %q", got)
	}
	if got := pictureNamed("file:report.md is long", files); got != "report.md" {
		t.Errorf("pictureNamed plain = %q", got)
	}
}

// The viewer's link: file:NAME for a name with spaces is one link, in
// reading order, with its #section; the Deriv.md inside it is no second link.
func TestViewerLinksAFileWithSpaces(t *testing.T) {
	t.Parallel()
	files := []string{"doc-059 - Deriv.md", "plain.md"}
	text := "see file:doc-059 - Deriv.md#Intro\nand file:plain.md, again file:doc-059 - Deriv.md; Deriv.md alone"
	var m model
	stops, _ := m.scanFileLinks("f/", files, text)
	var got []string
	for _, s := range stops {
		got = append(got, s.shown+"="+s.file.name+"@"+s.file.section)
	}
	want := []string{"doc-059 - Deriv.md#Intro=doc-059 - Deriv.md@Intro", "plain.md=plain.md@", "doc-059 - Deriv.md=doc-059 - Deriv.md@"}
	if len(got) != len(want) || got[0] != want[0] || got[1] != want[1] || got[2] != want[2] {
		t.Fatalf("stops = %q, want %q", got, want)
	}
	if text[stops[0].at:stops[0].at+len("doc-059")] != "doc-059" || stops[0].at > stops[1].at {
		t.Errorf("offsets out of order or off: %d, %d", stops[0].at, stops[1].at)
	}
	// With no such file nothing changes.
	stops, _ = m.scanFileLinks("f/", []string{"plain.md"}, "x file:plain.md y")
	if len(stops) != 1 || stops[0].shown != "plain.md" {
		t.Errorf("plain: %+v", stops)
	}
}
