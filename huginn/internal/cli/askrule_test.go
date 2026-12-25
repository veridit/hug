package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// keqgsn check 1: the text hug setup writes into AGENTS.md, and this
// repository's own block, name the command for a question to a person, so an
// agent that has one puts it on a ticket, not in chat.
func TestAskRuleWording(t *testing.T) {
	t.Parallel()
	repo, err := os.ReadFile(filepath.Join("..", "..", "..", "AGENTS.md"))
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct{ where, text string }{
		{"repository AGENTS.md", string(repo)},
		{"AGENTS.md section (hug setup)", agentSection},
	} {
		if !strings.Contains(strings.Join(strings.Fields(c.text), " "), AskRule) {
			t.Errorf("%s does not say %q", c.where, AskRule)
		}
	}
}
