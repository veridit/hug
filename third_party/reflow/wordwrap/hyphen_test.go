package wordwrap

import (
	"strings"
	"testing"
)

// hug (zybbxp): a hyphen counts toward the line like any rune, so no line is
// longer than the limit. Upstream v0.3.0 left it uncounted: each hyphen let
// the line run one column over.
func TestHyphenCountsTowardLine(t *testing.T) {
	cases := []struct {
		in    string
		limit int
		want  string
	}{
		{"a-b-c-d xyz", 7, "a-b-c-d\nxyz"},
		{"aa-bb-cc-dd ee", 11, "aa-bb-cc-dd\nee"},
		{"aa-bb cc dd", 9, "aa-bb cc\ndd"},
	}
	for _, c := range cases {
		got := String(c.in, c.limit)
		if got != c.want {
			t.Errorf("String(%q, %d) = %q, want %q", c.in, c.limit, got, c.want)
		}
		for _, l := range strings.Split(got, "\n") {
			if len(l) > c.limit {
				t.Errorf("String(%q, %d): line %q is over the limit", c.in, c.limit, l)
			}
		}
	}
}
