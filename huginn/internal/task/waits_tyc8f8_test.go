package task

import (
	"strings"
	"testing"
)

// tyc8f8: only a lone CI run gets the line that ends the wait; any other
// unmet condition keeps the read, known or not (the State seam: a load on a
// system with no load average, a branch this clone lacks).
func TestUnmetFixesNamesTheRemoveLineOnlyForALoneCIRun(t *testing.T) {
	t.Parallel()
	ci := WaitDetail{Text: "ci run 50608783763 finished", Unknown: true, Seen: "unknown: CI run 50608783763 is checked by hug team run, not by a read"}
	noLoad := WaitDetail{Text: "load below 1", Unknown: true, Seen: "unknown: no load average on this system"}
	noBranch := WaitDetail{Text: "branch x merged", Unknown: true, Seen: "unknown: no branch x in this clone"}
	date := WaitDetail{Text: "date 2099-01-01", Seen: "2099-01-01 is in the future"}
	for _, c := range []struct {
		name   string
		unmet  []WaitDetail
		remove bool
	}{
		{"a lone CI run", []WaitDetail{ci}, true},
		{"a load with no load average", []WaitDetail{noLoad}, false},
		{"a branch the clone lacks", []WaitDetail{noBranch}, false},
		{"a date", []WaitDetail{date}, false},
		{"a CI run and a date", []WaitDetail{ci, date}, false},
		{"a CI run and a load", []WaitDetail{ci, noLoad}, false},
	} {
		fixes := unmetFixes("abc123", c.unmet)
		got := strings.Contains(fixes[0], "--remove")
		if got != c.remove {
			t.Errorf("%s: first fix %q, remove line %v, want %v", c.name, fixes[0], got, c.remove)
		}
		if !c.remove && fixes[0] != "hug task show abc123" {
			t.Errorf("%s: first fix %q, want the read", c.name, fixes[0])
		}
	}
}
