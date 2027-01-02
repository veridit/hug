package task

import "testing"

// rc312v (1 January, 0kk336 and ysct15): hug task ask refused laid-out
// questions whose numbered steps hold a question mark of their own: a step
// quoting what the screen says, a step quoting what an agent is asked. With
// the question on the first line, laid-out steps are steps. Two real
// questions in running text are still two.
func TestStepsWithAQuestionMarkOfTheirOwnAreOneQuestion(t *testing.T) {
	t.Parallel()
	screen := "Does linking a task by part of its id work for you now?\n\nI have tried these steps in `hug tui`:\n\n" +
		"1. Open any task and type `:link dependency 4e7f`\n" +
		"2. It offers `h4e7f1` and the line says: Add this link?\n" +
		"3. Press Enter once, or Esc to leave it\n" +
		"4. Nothing is changed with Esc\n\n" +
		"Tick the check if it is right, or say what is not."
	agent := "May I try your own idea instead: ask the agent itself, before it hands in?\n\n" +
		"1. An agent wants to hand in\n" +
		"2. It is asked: what did you tick without seeing it work?\n" +
		"3. It fixes that, or writes why not\n" +
		"4. Then I review as before\n\n" +
		"(a) Yes, try it on ten tasks\n(b) No, leave it"
	for name, q := range map[string]string{"what the screen says": screen, "what an agent is asked": agent} {
		if qs := severalQuestions(q); qs != nil {
			t.Errorf("%s: taken for %d questions %q, want one", name, len(qs), qs)
		}
	}
}

func TestTwoQuestionsInRunningTextAreStillTwo(t *testing.T) {
	t.Parallel()
	for name, q := range map[string]string{
		"one line":                      "1. Shall I ship it? 2. Shall I wait?",
		"question on the first line":    "Two things? 1. Shall I ship it? 2. Shall I wait?",
		"no question on the first line": "Decide these\n\n1. Shall I ship it?\n2. Shall I wait?",
		"list of questions, a lead-in":  "About the release:\n1. Is the changelog right?\n2. Should it go today?",
	} {
		if qs := severalQuestions(q); len(qs) != 2 {
			t.Errorf("%s: %d questions %q, want 2", name, len(qs), qs)
		}
	}
}
