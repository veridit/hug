package cli

import (
	"strings"
	"testing"
)

// nbgd6x: a task's tags are seen in show and in ls lines, open or done, and
// ls --tag X is ls --label X.
func seenTagBoard(t *testing.T) (a *App, tagged, plain string) {
	t.Helper()
	a = boardApp(t)
	execute(t, a, "tags", "add", "v26.12.0")
	execute(t, a, "tags", "add", "area-x")
	tagged = execute(t, a, "new", "Has tags", "--goal", "g", "--purpose", "p", "--principle", "q", "--accept", "a", "--tag", "v26.12.0", "--tag", "area-x")["task"].(Reply)["id"].(string)
	plain = execute(t, a, "new", "Has none", "--goal", "g", "--purpose", "p", "--principle", "q", "--accept", "a")["task"].(Reply)["id"].(string)
	return
}

func TestShowPrintsTheTagsAndNothingNewWithoutThem(t *testing.T) {
	t.Parallel()
	a, tagged, plain := seenTagBoard(t)
	if _, out := runText(a, "show", tagged); !strings.Contains(out, "\ntags: v26.12.0, area-x\n") && !strings.Contains(out, "\ntags: area-x, v26.12.0\n") {
		t.Errorf("show lacks the tags line:\n%s", out)
	}
	if _, out := runText(a, "show", plain); strings.Contains(out, "tags") {
		t.Errorf("a task without tags prints a tags line:\n%s", out)
	}
}

func TestLsPrintsTheTagsOfOpenAndDoneTasksAndTagIsLabel(t *testing.T) {
	t.Parallel()
	a, tagged, plain := seenTagBoard(t)
	row := func(out, id string) string {
		for _, l := range strings.Split(out, "\n") {
			if strings.HasPrefix(l, id) {
				return l
			}
		}
		return ""
	}
	_, out := runText(a, "ls")
	if l := row(out, tagged); !strings.Contains(l, "#v26.12.0") || !strings.Contains(l, "#area-x") {
		t.Errorf("open row lacks its tags: %q", l)
	}
	if l := row(out, plain); strings.Contains(l, "#") {
		t.Errorf("a row without tags has a tag mark: %q", l)
	}
	execute(t, a, "take", tagged, "--as", "wren", "--model", "m")
	execute(t, a, "check", tagged, "1", "the check holds, shown by this test")
	execute(t, a, "done", tagged, "--as", "wren")
	_, out = runText(a, "ls", "--state", "done")
	if l := row(out, tagged); !strings.Contains(l, "#v26.12.0") {
		t.Errorf("done row lacks its tags: %q\n%s", l, out)
	}
	for _, cmd := range []string{"ls", "search", "next", "board"} {
		args := []string{cmd}
		if cmd == "search" {
			args = append(args, "has")
		}
		c1, viaTag := runText(a, append(args, "--tag", "v26.12.0")...)
		c2, viaLabel := runText(a, append(args, "--label", "v26.12.0")...)
		if c1 != c2 || viaTag != viaLabel || strings.Contains(viaTag, "unknown flag") {
			t.Errorf("%s --tag differs from --label (exit %d vs %d):\n%s\n----\n%s", cmd, c1, c2, viaTag, viaLabel)
		}
	}
}

// The plan's own marker is a label too: it is not a tag to show.
func TestThePlanMarkerIsNotShownAsATag(t *testing.T) {
	t.Parallel()
	a, tagged, _ := seenTagBoard(t)
	execute(t, a, "plan", "--add", tagged)
	_, ls := runText(a, "ls")
	_, show := runText(a, "show", tagged)
	if strings.Contains(ls, "#plan") || strings.Contains(show, ", plan") || !strings.Contains(show, "tags: v26.12.0, area-x\n") {
		t.Errorf("the plan marker shows as a tag:\n%s\n%s", ls, show)
	}
}
