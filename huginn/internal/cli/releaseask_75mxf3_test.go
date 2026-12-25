package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// 75mxf3 check 9: every agent-facing text says where an owner-confirm
// question goes: on the shipped ticket, answered from the release view,
// never on a release ticket.
func TestReleaseAskRuleWording(t *testing.T) {
	t.Parallel()
	repo, err := os.ReadFile(filepath.Join("..", "..", "..", "AGENTS.md"))
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct{ where, text string }{
		{"repository AGENTS.md", string(repo)},
		{"AGENTS.md section (hug setup)", agentSection},
		{"help ask", commandHelp("ask")},
		{"help deduce", commandHelp("deduce")},
	} {
		if !strings.Contains(strings.Join(strings.Fields(c.text), " "), ReleaseAskRule) {
			t.Errorf("%s does not say %q", c.where, ReleaseAskRule)
		}
	}
}
