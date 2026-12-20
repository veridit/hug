package cli

import (
	"os/exec"
	"strings"
	"testing"
)

// 33320s check 2: a member whose harness says HUG_MODEL=claude-sonnet-5-5 is
// recorded as that model, whatever --model its own belief gives; one line
// names both.
func TestTakeRecordsHarnessModelOverSelfReport(t *testing.T) {
	t.Parallel()
	a, id := takeFixture(t)
	a.Env["HUG_MODEL"] = "claude-sonnet-5-5"
	a.Env["HUG_EFFORT"] = "high"
	a.Env["HUG_TEAM_ROLE"] = "mechanic"
	r := execute(t, a, "take", id, "--as", "robin", "--model", "claude-opus-4-5/low")
	tk := r["task"].(Reply)
	if tk["model"] != "claude-sonnet-5-5" || tk["effort"] != "high" {
		t.Fatalf("recorded model %v effort %v, want claude-sonnet-5-5 high", tk["model"], tk["effort"])
	}
	say := a.Err.(interface{ String() string }).String()
	want := "hug: --model claude-opus-4-5/low disagrees with HUG_MODEL=claude-sonnet-5-5; recording claude-sonnet-5-5/high\n"
	if say != want {
		t.Fatalf("said %q, want %q", say, want)
	}
	// The same model with its effort is no disagreement: nothing is said.
	a.Err.(interface{ Reset() }).Reset()
	execute(t, a, "note", id, "n", "--model", "claude-sonnet-5-5/medium")
	if s := a.Err.(interface{ String() string }).String(); s != "" {
		t.Fatalf("agreeing --model said %q", s)
	}
}

// 33320s check 3: the commit-msg gate refuses a Model: trailer that names
// another model than the harness's HUG_MODEL, and its fix names the right one.
func TestCommitMsgGateRefusesTrailerAgainstHarnessModel(t *testing.T) {
	t.Parallel()
	a := app(t)
	dir := realDir(t, a.Cwd)
	execute(t, a, "install", "commit-msg")
	try := func(env []string, trailer string) (string, bool) {
		c := exec.Command("git", "-C", dir, "commit", "--allow-empty", "-m", "x", "-m", trailer)
		c.Env = append(c.Environ(), env...)
		out, e := c.CombinedOutput()
		return string(out), e == nil
	}
	h := []string{"HUG_MODEL=claude-sonnet-5-5", "HUG_EFFORT=high", "HUG_TEAM_ROLE=mechanic"}
	out, ok := try(h, "Model: claude-opus-4-5/low")
	if ok || !strings.Contains(out, "commit refused: Model: claude-opus-4-5/low disagrees with HUG_MODEL=claude-sonnet-5-5") || !strings.Contains(out, "--trailer 'Model: claude-sonnet-5-5/high'") {
		t.Fatalf("disagreeing trailer: ok=%v\n%s", ok, out)
	}
	if out, ok := try(h, "Model: human"); ok || !strings.Contains(out, "disagrees with HUG_MODEL=claude-sonnet-5-5") {
		t.Fatalf("human trailer under a model: ok=%v\n%s", ok, out)
	}
	if out, ok := try(h, "Model: claude-sonnet-5-5/low"); !ok {
		t.Fatalf("the harness's model was refused:\n%s", out)
	}
	// Round 2: HUG_MODEL exported without HUG_TEAM_ROLE (a person, a non-team
	// agent) leaves the gate as on main: Model: human and any model go.
	own := []string{"HUG_MODEL=claude-sonnet-5-5", "HUG_EFFORT=high", "HUG_TEAM_ROLE="}
	if out, ok := try(own, "Model: human"); !ok {
		t.Fatalf("Model: human refused without HUG_TEAM_ROLE:\n%s", out)
	}
	if out, ok := try(own, "Model: claude-opus-4-5/low"); !ok {
		t.Fatalf("explicit trailer refused without HUG_TEAM_ROLE:\n%s", out)
	}
	if out, ok := try([]string{"HUG_MODEL="}, "Model: claude-opus-4-5/low"); !ok {
		t.Fatalf("no HUG_MODEL must leave the gate as it was:\n%s", out)
	}
}

// 33320s round 2, take side: HUG_MODEL exported by a person or a non-team
// agent (no HUG_TEAM_ROLE) does not override their explicit --model.
func TestTakeKeepsExplicitModelWithoutTeamRole(t *testing.T) {
	t.Parallel()
	a, id := takeFixture(t)
	a.Env["HUG_MODEL"] = "claude-sonnet-5-5"
	a.Env["HUG_EFFORT"] = "high"
	a.Env["HUG_TEAM_ROLE"] = ""
	r := execute(t, a, "take", id, "--as", "robin", "--model", "human")
	if m := r["task"].(Reply)["model"]; m != "human" {
		t.Fatalf("recorded model %v, want human (no HUG_TEAM_ROLE)", m)
	}
	if s := a.Err.(interface{ String() string }).String(); s != "" {
		t.Fatalf("said %q, want nothing", s)
	}
}
