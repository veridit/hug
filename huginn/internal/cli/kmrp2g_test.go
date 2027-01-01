package cli

import (
	"strings"
	"testing"
)

// kmrp2g: hug task show says needs and needed by; the JSON keeps its names.
func TestShowSaysNeedsAndNeededBy(t *testing.T) {
	t.Parallel()
	a, ids := boardWithTasks(t,
		[]string{"First", "--goal", "g", "--purpose", "p", "--principle", "q", "--accept", "a"},
		[]string{"Second", "--goal", "g", "--purpose", "p", "--principle", "q", "--accept", "a"})
	execute(t, a, "dep", ids[1], "--add", ids[0])
	_, out := runText(a, "show", ids[1])
	if !strings.Contains(out, "needs: "+ids[0]) {
		t.Errorf("show of the needing task lacks 'needs: %s':\n%s", ids[0], out)
	}
	_, out = runText(a, "show", ids[0])
	if !strings.Contains(out, "needed by: "+ids[1]) {
		t.Errorf("show of the needed task lacks 'needed by: %s':\n%s", ids[1], out)
	}
	for _, old := range []string{"dependency:", "dependent:"} {
		if strings.Contains(out, old) {
			t.Errorf("show still prints %q:\n%s", old, out)
		}
	}
}
