package cli

import "testing"

// t9133j: a todo task set to a member (what hug team run --task does) is listed
// by hug task next --mine for that member, and for no other.
func TestNextMineListsATaskSetToTheMember(t *testing.T) {
	t.Parallel()
	a := app(t)
	execute(t, a, "init")
	id := execute(t, a, "new", "Mine", "--goal", "G", "--purpose", "P", "--principle", "Q", "--accept", "C")["task"].(Reply)["id"].(string)
	if code, out := runText(a, "next", "--mine", "--as", "raccoon"); code == 0 {
		t.Fatalf("next --mine listed an unassigned task for raccoon:\n%s", out)
	}
	execute(t, a, "set", id, "--assignee", "raccoon")
	if got := execute(t, a, "next", "--mine", "--as", "raccoon")["task"].(Reply)["id"]; got != id {
		t.Fatalf("next --mine = %v, want %s", got, id)
	}
	if code, out := runText(a, "next", "--mine", "--as", "jaguar"); code == 0 {
		t.Fatalf("next --mine listed raccoon's task for jaguar:\n%s", out)
	}
}
