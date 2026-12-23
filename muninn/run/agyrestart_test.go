package run

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/veridit/hug/huginn/agylive"
	huginn "github.com/veridit/hug/huginn/run"
)

// 8bmevh: a restarted Antigravity conversation. agy hands its server's
// address and token only to the shells it starts, so after a restart hug
// cannot push (cause note: finch 2026-12-10, crab ruling 2026-12-23). What
// hug can do: say once per agy run to run one hug command outside the
// sandbox, and hand a filed message over at the conversation's next turn.
// Synthetic agy, hook and server only; no token is read from anywhere.

// restart is agy --conversation=C in a new agy: the hook's parent is
// another process than the agy hug saw (a resume fires no SessionStart).
func (r *agyHookRig) restart(pid int) {
	r.t.Helper()
	prev := agyParent
	agyParent = func() int { return pid }
	r.t.Cleanup(func() { agyParent = prev })
}

// realAgy is the test process again as the agy above the hug commands the
// rig runs, so that hug verifies them.
func (r *agyHookRig) realAgy() { agyParent = os.Getppid }

// msgSend runs hug msg send as fox, the agent of conversation hookConv2, from
// its own shell: another conversation than the one it writes to.
func (r *agyHookRig) msgSend(to, text string) map[string]any {
	r.t.Helper()
	r.ls.Set(hookConv2, "RUN_STATE_IDLE", false)
	for k, v := range map[string]string{"ANTIGRAVITY_CONVERSATION_ID": hookConv2, "ANTIGRAVITY_LS_ADDRESS": r.ls.Addr(), "ANTIGRAVITY_CSRF_TOKEN": hookToken, "ANTIGRAVITY_AGENTAPI_EXE": r.exe} {
		r.t.Setenv(k, v)
		defer r.t.Setenv(k, "")
	}
	// agy wrote the run_command call to fox's transcript before the shell
	// ran it: hug verifies the caller by that open call.
	args := []string{"send", to, text, "--json"}
	cmd := "hug msg"
	for _, a := range args {
		cmd += " " + strconv.Quote(a)
	}
	step, _ := json.Marshal(map[string]any{"step_index": 1, "source": "MODEL", "type": "PLANNER_RESPONSE", "status": "DONE",
		"tool_calls": []map[string]any{{"name": "run_command", "args": map[string]any{"CommandLine": cmd, "Cwd": r.repo, "WaitMsBeforeAsync": 5000}}}})
	tr := r.transcriptOf(hookConv2)
	if err := os.MkdirAll(filepath.Dir(tr), 0o700); err != nil {
		r.t.Fatal(err)
	}
	if err := os.WriteFile(tr, append(step, '\n'), 0o600); err != nil {
		r.t.Fatal(err)
	}
	var code int
	out, _ := captureSurface(r.t, func() error {
		code = huginn.MsgMain(args)
		return nil
	})
	var m map[string]any
	if err := json.Unmarshal([]byte(out), &m); err != nil || code != 0 {
		r.t.Fatalf("hug msg send %s: exit %d, %v\n%s", to, code, err, out)
	}
	return m
}

// Check 6: at each new agy run of a conversation hug knew before, the hook
// says once to run one hug command outside the sandbox, naming
// BypassSandbox: true; the same run is not told again; after the command
// (the server bound) the next run is told again.
func TestAgyHookHintsOncePerRun(t *testing.T) {
	r := newAgyHookRig(t)
	hinted := func(steps []string) bool {
		n := 0
		for _, s := range steps {
			if strings.Contains(s, "BypassSandbox: true") {
				n++
			}
		}
		if n > 1 {
			t.Fatalf("the hint twice in one hook: %q", steps)
		}
		return n == 1
	}
	if got := r.hook("wolf", "SessionStart", hookConv, ""); !hinted(got) {
		t.Fatalf("first run, SessionStart: %q, want the hint naming BypassSandbox: true", got)
	}
	if got := r.hook("wolf", "PreInvocation", hookConv, "x"); hinted(got) {
		t.Fatalf("same run, PreInvocation: %q, want no second hint", got)
	}
	r.restart(1 << 30)
	if got := r.hook("wolf", "PreInvocation", hookConv, "x"); !hinted(got) {
		t.Fatalf("second run (agy resumed, no SessionStart): %q, want the hint at its first PreInvocation", got)
	}
	if got := r.hook("wolf", "PreInvocation", hookConv, "x"); hinted(got) {
		t.Fatalf("second run, next turn: %q, want no second hint", got)
	}
	r.restart(1<<30 + 1)
	if got := r.hook("wolf", "PreInvocation", hookConv, "x"); !hinted(got) {
		t.Fatalf("third run: %q, want the hint again (once per run, not once for ever)", got)
	}
	// One hug command in its shell binds the server: the next run, whose
	// agy hug sees again, is told again, and a bound run is not.
	r.realAgy()
	r.hook("wolf", "PreInvocation", hookConv, "x") // the run hug commands verify
	r.ls.Set(hookConv, "RUN_STATE_IDLE", false)
	r.hugCode(hookConv, "next")
	if b, _ := agylive.Load(agyBase(), hookConv); !b.Bound() {
		t.Fatalf("hug task next in the agy shell did not bind: %+v", b)
	}
	if got := r.hook("wolf", "PreInvocation", hookConv, "x"); hinted(got) {
		t.Fatalf("bound run: %q, want no hint", got)
	}
}

// Checks 3 and 5: a send to a restarted conversation says it is filed for
// its next turn and why; the conversation's next PreInvocation carries the
// message once, a second does not repeat it; after one hug command in its
// shell the next send is pushed live.
func TestAgyRestartedGetsFiledMessageAtNextTurn(t *testing.T) {
	r := newAgyHookRig(t)
	r.hook("fox", "SessionStart", hookConv2, "")
	r.hook("wolf", "SessionStart", hookConv, "")
	r.restart(1 << 30)
	r.hook("wolf", "PreInvocation", hookConv, "x") // the new run is recorded; server unknown

	rep := r.msgSend("wolf", "are you back?")
	msg, _ := rep["message"].(string)
	if rep["pushed"] != false || !strings.Contains(msg, "filed for its next turn") || !strings.Contains(msg, "Antigravity conversation "+hookConv) {
		t.Fatalf("send to a restarted conversation: pushed=%v message=%q, want filed for its next turn, naming the conversation", rep["pushed"], msg)
	}
	if fix, _ := rep["fix"].(string); !strings.Contains(fix, "BypassSandbox: true") {
		t.Fatalf("send's fix = %q, want a line naming BypassSandbox: true", fix)
	}
	steps := r.hook("wolf", "PreInvocation", hookConv, "x")
	var carried []string
	for _, s := range steps {
		if strings.Contains(s, "are you back?") {
			carried = append(carried, s)
		}
	}
	if len(carried) != 1 || !strings.Contains(carried[0], "hug msg reply") {
		t.Fatalf("next PreInvocation injected %q, want the message once with its reply line", steps)
	}
	for _, s := range r.hook("wolf", "PreInvocation", hookConv, "x") {
		if strings.Contains(s, "are you back?") {
			t.Fatalf("the turn after repeated the message: %q", s)
		}
	}
	// One hug command in its shell: its server is known, the next send is live.
	r.realAgy()
	r.hook("wolf", "PreInvocation", hookConv, "x")
	r.ls.Set(hookConv, "RUN_STATE_IDLE", false)
	r.hugCode(hookConv, "next")
	rep = r.msgSend("wolf", "welcome back")
	if rep["pushed"] != true {
		t.Fatalf("send after the rebind: %v, want pushed live", rep)
	}
}

// A later failure while handing messages over must not drop the ones
// already claimed (their receipts are filed): they reach the hook's output.
func TestAgyHookKeepsClaimedMessagesOnError(t *testing.T) {
	r := newAgyHookRig(t)
	prev := deliverMsgAgy
	deliverMsgAgy = func(conv, folder string) ([]string, error) {
		return []string{"claimed one"}, errors.New("second receipt failed")
	}
	t.Cleanup(func() { deliverMsgAgy = prev })
	steps := r.hook("wolf", "PreInvocation", hookConv, "x")
	found := false
	for _, s := range steps {
		found = found || s == "claimed one"
	}
	if !found {
		t.Fatalf("the hook printed %q after a failing delivery, want the claimed message among them", steps)
	}
}
