package msg

import "testing"

// ykxvxk: hug msg run by an agent of Claude Code or Codex is never sent as the
// person at the terminal (the OS user). hug recognises such an agent by a
// process above it whose executable name is exactly "claude" or "codex"; a
// name that merely contains the word, or a claude that is not above hug msg,
// is no agent. (Facts: note on ykxvxk; not proven on a live session.)

// above makes pid a process of the given executable name, started by a
// terminal's shell, and returns a hug msg parent below it: shell -> name ->
// (tool shell). The chain has no jcode daemon, agy or pig.
func (w *world) above(name string) int {
	w.t.Helper()
	agent := w.newPID()
	w.procNames[agent] = name
	shell := w.newPID() // the tool's bash
	w.parents[shell] = agent
	return shell
}

func TestClaudeAndCodexAreNeverThePerson(t *testing.T) {
	w := newWorld(t)
	for _, tc := range []struct{ app, proc string }{{"Claude Code", "claude"}, {"Codex", "codex"}} {
		for _, env := range []map[string]string{
			{"USER": "jhf"},
			{"USER": "jhf", "CLAUDECODE": "1", "CLAUDE_CODE_SESSION_ID": "6d501801-e3ad-46ff-bc39-3682480a2833"},
			{"USER": "jhf", "CODEX_THREAD_ID": "019b0000-0000-7000-8000-000000000042"},
		} {
			r, code, out := w.runAs(w.above(tc.proc), w.repoB, env, "send", "alice", "x")
			if code == 0 || str(r, "from", "name") == "jhf" || str(r, "from", "harness") == "terminal" {
				t.Errorf("%s (%s above hug msg, env %v): sent as the person, want refused (exit %d)\n%s", tc.app, tc.proc, env, code, out)
				continue
			}
			// The refusal says why and names a fix that runs (hug msg ... or msg_...).
			refused(t, w, r, code, out, tc.proc)
		}
	}
	noneFiled(t, w)
}

// The opposite: a person at a terminal, hug's own senders and look-alikes are
// not agents. The name is matched exactly, not as a word in a path or a name.
func TestNoClaudeOrCodexAboveIsThePerson(t *testing.T) {
	w := newWorld(t)
	env := map[string]string{"USER": "jhf"}
	for _, tc := range []struct{ what, proc string }{
		{"a terminal's shell", ""},
		{"hug itself (land, hooks, the TUI)", "hug"},
		{"claudette", "claudette"},
		{"a wrapper with the word", "my-claude-wrapper"},
		{"codex-helper", "codex-helper"},
		{"an editor in a folder named claude", "vim"},
		{"upper case", "Claude"},
	} {
		var shell int
		if tc.proc == "" {
			shell = w.newPID()
		} else {
			shell = w.above(tc.proc)
		}
		r, code, out := w.runAs(shell, w.repoB, env, "send", "alice", "x")
		if code != 0 || str(r, "from", "harness") != "terminal" || str(r, "from", "name") != "jhf" {
			t.Errorf("%s: want sent as jhf at a terminal, exit %d\n%s", tc.what, code, out)
		}
	}
	// A claude that runs but is not above hug msg changes nothing.
	other := w.newPID()
	w.procNames[other] = "claude"
	r, code, out := w.runAs(w.newPID(), w.repoB, env, "send", "alice", "x")
	if code != 0 || str(r, "from", "name") != "jhf" {
		t.Errorf("a claude that is not above hug msg: want sent as jhf, exit %d\n%s", code, out)
	}
}
