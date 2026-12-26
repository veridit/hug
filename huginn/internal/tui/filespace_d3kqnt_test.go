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
