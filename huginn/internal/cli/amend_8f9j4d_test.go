package cli

import (
	"strings"
	"testing"
)

// 8f9j4d, end to end: every check ticked, the reviewer answers AMEND. The
// task's next: line names the amend, done is refused with a fix: line; a
// later APPROVE gives done back.
func TestAmendAnswerNextAndDone(t *testing.T) {
	a := app(t)
	execute(t, a, "init")
	id := execute(t, a, "new", "Reviewed", "--goal", "G", "--purpose", "P", "--principle", "Q", "--accept", "one")["task"].(Reply)["id"].(string)
	execute(t, a, "take", id, "--model", "test-model", "--as", "wyvern")
	execute(t, a, "check", id, "1", "--as", "wyvern")
	if code, out := runText(a, "review", id, "--by", "finch", "--as", "wyvern"); code != 0 {
		t.Fatalf("review: exit %d\n%s", code, out)
	}
	code, out := runText(a, "answer", id, "AMEND: three holder paths are still open", "--as", "finch")
	if code != 0 {
		t.Fatalf("answer: exit %d\n%s", code, out)
	}
	if strings.Contains(out, "hug task done "+id) {
		t.Fatalf("the answer's output suggests done after AMEND:\n%s", out)
	}
	code, out = runText(a, "show", id)
	if code != 0 || strings.Contains(out, "next: hug task done "+id) || !strings.Contains(out, "next: hug task review "+id+" --by finch") {
		t.Fatalf("show after AMEND: exit %d\n%s", code, out)
	}
	code, out = runText(a, "done", id, "--as", "wyvern")
	if code == 0 || !strings.Contains(out, "AMEND") || !strings.Contains(out, "fix: hug task review "+id+" --by finch") {
		t.Fatalf("done after AMEND: exit %d\n%s", code, out)
	}
	if code, out := runText(a, "review", id, "--by", "finch", "--as", "wyvern"); code != 0 {
		t.Fatalf("review again: exit %d\n%s", code, out)
	}
	if code, out := runText(a, "answer", id, "APPROVE", "--as", "finch"); code != 0 {
		t.Fatalf("approve: exit %d\n%s", code, out)
	}
	if code, out := runText(a, "show", id); code != 0 || strings.Contains(out, "next: hug task review") {
		t.Fatalf("show after APPROVE: exit %d\n%s", code, out)
	}
	if code, out := runText(a, "done", id, "--as", "wyvern"); code != 0 {
		t.Fatalf("done after APPROVE: exit %d\n%s", code, out)
	}
}
