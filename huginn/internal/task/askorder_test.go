package task

import "testing"

// s789h7: a task's open questions to a person come in the order of their
// slots (QuestionsTo, which hug task next uses), not the file's.
func TestQuestionsToFollowsPlace(t *testing.T) {
	tk := Task{ID: "abcdef", Questions: []AskedQuestion{
		{N: 1, To: "jhf", At: "2026-01-02T09:30"},
		{N: 2, To: "jhf", At: "2026-01-03T09:30", Place: "2026-01-01T09:30 abcdef#1"},
	}}
	got := QuestionsTo(tk, "jhf")
	if len(got) != 2 || got[0].N != 2 || got[1].N != 1 {
		t.Fatalf("QuestionsTo = %+v, want question 2 (placed first) then 1", got)
	}
}
