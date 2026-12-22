package cli

import (
	"regexp"
	"strings"
	"testing"
)

// apqx10 check 1 (jhf 2026-12-21 13:12, cv7nwz): a struck check counts
// nowhere. Four checks, one struck, two ticked: hug task ls says 2/3, not
// 2/4.
func TestLsProgressSkipsStruckChecks(t *testing.T) {
	t.Parallel()
	a := app(t)
	id := execute(t, a, "new", "Four checks", "--goal", "g", "--purpose", "P", "--principle", "Q",
		"--accept", "one", "--accept", "two", "--accept", "three", "--accept", "four")["task"].(Reply)["id"].(string)
	execute(t, a, "strike", id, "1", "--reason", "not relevant")
	execute(t, a, "check", id, "2")
	execute(t, a, "check", id, "3")
	code, out := runText(a, "ls")
	if code != 0 {
		t.Fatalf("exit %d:\n%s", code, out)
	}
	row := regexp.MustCompile(`(?m)^` + id + `\b.*$`).FindString(out)
	if f := strings.Fields(row); len(f) < 4 || f[3] != "2/3" {
		t.Fatalf("want 2/3 as field 4 of the ls row, got %q", row)
	}
}
