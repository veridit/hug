package cli

import (
	"strings"
	"testing"
)

// 75mxf3 check 7: hug task ls --release TAG lists the tickets a tag holds,
// the open shipped one included; --releases lists the releases; neither
// takes a value they do not need, and ls still starts 2 git processes.
func TestLsReleaseListsMembers(t *testing.T) {
	a, person, agent := releaseBoard(t)
	deduced(t, a)
	code, out := runText(a, "ls", "--release", "v0.1.1")
	if code != 0 || !strings.Contains(out, person) || !strings.Contains(out, agent) {
		t.Fatalf("ls --release v0.1.1 (exit %d), want both %s and %s:\n%s", code, person, agent, out)
	}
	other := execute(t, a, "new", "Unshipped", "--goal", "g", "--purpose", "p", "--principle", "q", "--accept", "x")["task"].(Reply)["id"].(string)
	if _, out = runText(a, "ls", "--release", "v0.1.1"); strings.Contains(out, other) {
		t.Fatalf("ls --release lists an unshipped task:\n%s", out)
	}
	code, out = runText(a, "ls", "--releases")
	if code != 0 || !strings.Contains(out, "v0.1.1") || !strings.Contains(out, "2 tickets") || !strings.Contains(out, "1 asked") {
		t.Fatalf("ls --releases (exit %d), want v0.1.1, 2 tickets, 1 asked:\n%s", code, out)
	}
	count := gitCounter(t)
	calls := count(func() { execute(t, a, "ls", "--releases") })
	if len(calls) != 2 {
		t.Fatalf("ls --releases starts %d git processes, want 2:\n  %s", len(calls), strings.Join(calls, "\n  "))
	}
}

// 75mxf3 check 10: listing releases leaves every task file byte-identical.
func TestLsReleaseWritesNothing(t *testing.T) {
	t.Parallel()
	a, person, agent := releaseBoard(t)
	deduced(t, a)
	before := map[string]string{person: taskFile(t, a, person), agent: taskFile(t, a, agent)}
	runText(a, "ls", "--releases")
	runText(a, "ls", "--release", "v0.1.1")
	for id, was := range before {
		if now := taskFile(t, a, id); now != was {
			t.Errorf("task %s changed by listing releases", id)
		}
	}
}

// 75mxf3 check 11 (crab change 3): an ask on a ticket titled "Release vX"
// is refused when its question names another board ticket, with the ask
// that belongs on that ticket as the fix; other questions stay allowed.
func TestAskOnReleaseTicketNamingAnotherTicketRefused(t *testing.T) {
	t.Parallel()
	a, person, _ := releaseBoard(t)
	rel := execute(t, a, "new", "Release v0.1.1", "--goal", "g", "--purpose", "p", "--principle", "q", "--accept", "x")["task"].(Reply)["id"].(string)
	execute(t, a, "take", rel, "--as", "crab", "--model", "m")
	code, out := runText(a, "ask", rel, "--to", "jhf", "Does "+person+" work for you?", "--as", "crab")
	if code == 0 || !strings.Contains(out, "fix: hug task ask "+person) {
		t.Fatalf("ask naming %s on the release ticket (exit %d), want refusal with fix: hug task ask %s:\n%s", person, code, person, out)
	}
	if code, out = runText(a, "ask", rel, "--to", "jhf", "Is the release notes page what you wanted?", "--as", "crab"); code != 0 {
		t.Fatalf("a question naming no ticket on the release ticket: exit %d\n%s", code, out)
	}
	if code, out = runText(a, "ask", person, "--to", "jhf", "Does it work for you?", "--as", "crab"); code != 0 {
		t.Fatalf("the same question on the shipped ticket: exit %d\n%s", code, out)
	}
}
