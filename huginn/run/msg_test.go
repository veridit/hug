package run

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/veridit/hug/huginn/internal/cli"
)

// j2ks7d, crab ruling F5: hug task's view of agents (Agents) refuses a
// command run with an agent's variables when no agent hug can verify runs
// it (this test process has no agy or pig above it), so hug task never
// takes, asks, answers or notes as the person or the model there. With no
// such variable it is no agent, as before.
func TestAgentsRefuseUnverifiedAgentMarkers(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("HUG_HOME", "")
	t.Setenv("XDG_DATA_HOME", "")
	for _, k := range []string{"JCODE_HOME", "JCODE_SESSION_ID", "PI_SESSION_ID", "PI_SESSION_FILE", "ANTIGRAVITY_AGENT",
		"ANTIGRAVITY_CONVERSATION_ID", "ANTIGRAVITY_LS_ADDRESS", "ANTIGRAVITY_CSRF_TOKEN", "ANTIGRAVITY_APP_DATA_DIR", "ANTIGRAVITY_AGENTAPI_EXE", "CLAUDECODE", "CLAUDE_CODE_SESSION_ID", "CODEX_THREAD_ID"} {
		t.Setenv(k, "")
	}
	if _, ok, err := Agents().Caller(context.Background()); ok || err != nil {
		t.Fatalf("no agent variables: Caller ok %v err %v, want no agent and no error", ok, err)
	}
	// ykxvxk: Claude Code's and Codex's variables with no session hug knows:
	// refused, with the fix that registers the session.
	for k, app := range map[string]string{"CLAUDECODE": "claude", "CLAUDE_CODE_SESSION_ID": "claude", "CODEX_THREAD_ID": "codex"} {
		t.Run(k, func(t *testing.T) {
			t.Setenv(k, "1")
			_, ok, err := Agents().Caller(context.Background())
			var oe *cli.OperationError
			if ok || !errors.As(err, &oe) || !strings.Contains(oe.Problem, "does not know") || !strings.Contains(oe.Fix, "hug mem install "+app) {
				t.Errorf("%s set, no session known: Caller ok %v err %v, want refused with a fix naming hug mem install %s", k, ok, err, app)
			}
		})
	}
	for _, k := range []string{"ANTIGRAVITY_AGENT", "PI_SESSION_ID"} {
		t.Run(k, func(t *testing.T) {
			t.Setenv(k, "1")
			_, ok, err := Agents().Caller(context.Background())
			var oe *cli.OperationError
			if ok || !errors.As(err, &oe) || oe.Problem == "" || !strings.HasPrefix(oe.Fix, "task_") {
				t.Errorf("%s set, no agent above: Caller ok %v err %v, want refused (OperationError, fix naming hug's MCP tool first)", k, ok, err)
			}
		})
	}
}
