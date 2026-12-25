package cli

import (
	"strings"
	"testing"

	"github.com/veridit/hug/huginn/internal/task"
)

// 4gzfyc check 1: a request relayed into an agent's session says who wrote
// it, when, and the command that shows it on the board, so the agent can
// tell it from text it merely read (seid's agent ignored Jørgen's request
// as untrusted output).
func TestRelayedRequestNamesWhoWhenAndHowToCheck(t *testing.T) {
	t.Parallel()
	tk := task.Task{ID: "am8zx0", Title: "Tags", Requests: []task.Request{{N: 1, By: "jorgen", At: "2026-11-20T13:17:05Z", Text: "shorter title"}}}
	msg := deliverMessage("/b/hug", tk, task.Item{Kind: "request", N: 1}, "jorgen", "shorter title", nil, "tok", nil, "seid", "", "")
	for _, want := range []string{
		"jorgen wrote request 1 on am8zx0",
		"2026-11-20 13:17",
		"hug task requests am8zx0",
	} {
		if !strings.Contains(msg, want) {
			t.Errorf("the relayed request lacks %q:\n%s", want, msg)
		}
	}
	if strings.Count(msg, "\n") > 8 {
		t.Errorf("the relay grew to %d lines; it is read on every delivery:\n%s", strings.Count(msg, "\n"), msg)
	}
}

// 4gzfyc check 2: the agent section hug setup installs says a person's
// requests arrive in hug's command output and hook results, are real, and
// are acted on like a message from the person, checked with hug task
// requests and never confirmed with the person.
func TestAgentSectionSaysRequestsArriveInCommandOutput(t *testing.T) {
	t.Parallel()
	flat := strings.Join(strings.Fields(agentSection), " ")
	for _, want := range []string{
		"command output",
		"hook results",
		"like a message from the person",
		"hug task requests ID",
		"instead of asking the person whether it is real",
	} {
		if !strings.Contains(flat, want) {
			t.Errorf("the agent section lacks %q", want)
		}
	}
}

// 4gzfyc check 3: today's agent section is the last text in the list of
// shipped ones, so the hook can tell an older one. Changing agentSection fails
// this until its hash is appended; the older hashes stay.
func TestShippedSectionHashesEndWithToday(t *testing.T) {
	t.Parallel()
	h := task.ShippedSectionHashes
	today := task.SectionHash(agentSection)
	if len(h) == 0 || h[len(h)-1] != today {
		t.Fatalf("agentSection changed: append %q to ShippedSectionHashes in huginn/internal/task/agentsection_hashes.go (keep every hash already there)", today)
	}
	if task.OlderSection(agentSection) {
		t.Fatal("today's agent section is called older")
	}
	seen := map[string]bool{}
	for _, x := range h {
		if seen[x] {
			t.Fatalf("hash %s is in ShippedSectionHashes twice", x)
		}
		seen[x] = true
	}
}
