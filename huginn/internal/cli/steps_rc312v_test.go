package cli

import (
	"strings"
	"testing"
)

// rc312v: hug task ask takes a question laid out in steps whose own lines
// quote a question mark, and still refuses two real questions.
func TestAskTakesStepsThatQuoteAQuestionMark(t *testing.T) {
	t.Parallel()
	a := boardApp(t)
	execute(t, a, "people", "add", "jhf", "jorgen@veridit.no", "--name", "Jørgen H. Fjeld")
	id := newStaleTask(t, a, "Asks", "built")
	execute(t, a, "take", id, "--as", "crab", "--model", "m")
	q := "Does linking by part of an id work for you now?\n\n1. Type `:link dependency 4e7f`\n2. The line says: Add this link?\n3. Press Enter once, or Esc to leave\n\nTick the check if it is right."
	if code, out := runText(a, "ask", id, "--to", "jhf", q, "--as", "crab", "--model", "m"); code != 0 {
		t.Fatalf("the laid-out question was refused: exit %d\n%s", code, out)
	}
	two := "Decide these\n\n1. Shall I ship it?\n2. Shall I wait?"
	if code, out := runText(a, "ask", id, "--to", "jhf", two, "--as", "crab", "--model", "m"); code == 0 || !strings.Contains(out, "2 questions in one ask") {
		t.Fatalf("two real questions were taken: exit %d\n%s", code, out)
	}
}
