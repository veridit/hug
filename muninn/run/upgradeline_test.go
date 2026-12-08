package run

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// 19z3db: after hug upgrades, hug itself tells the agent on a board with
// hug upgrade work pending, in the recall hook, once per session per
// board, with the fix; nobody relays it.

const upgradeTask = "---\nid: \"abc123\"\ntitle: \"Board nudges\"\nstate: \"todo\"\nrank: \"a\"\n---\n\n## Goal\nG\n\n## Purpose\nP\n\n## Principle\nQ\n\n## Acceptance\n- [ ] one\n"

// oldBoard is a repository whose board has one task with a group: line,
// as an older hug wrote it before v0.7.125 (the release with the groups
// migration): hug upgrade has board work there. It returns the repo and
// a func that runs hug upgrade --apply's effect on the board (the line
// removed, committed).
func oldBoard(t *testing.T) (string, func()) {
	t.Helper()
	repo := t.TempDir()
	g := func(dir string, args ...string) {
		t.Helper()
		c := exec.Command("git", append([]string{"-C", dir}, args...)...)
		c.Env = append(os.Environ(), "GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@e", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@e")
		if out, err := c.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	g(repo, "init", "-q", "-b", "main")
	g(repo, "commit", "-q", "--allow-empty", "-m", "init")
	g(repo, "worktree", "add", "-q", "--orphan", "-b", "hug/tasks", ".hug/tasks")
	b := filepath.Join(repo, ".hug/tasks")
	put := func(rel, s string) {
		os.MkdirAll(filepath.Dir(filepath.Join(b, rel)), 0o755)
		if err := os.WriteFile(filepath.Join(b, rel), []byte(s), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	put("hug.toml", "layout = 3\n")
	put("a/abc123.md", strings.Replace(upgradeTask, "rank: \"a\"\n", "rank: \"a\"\ngroup: \"later\"\n", 1))
	g(b, "add", "-A")
	g(b, "commit", "-q", "-m", "an older hug's board")
	return repo, func() {
		put("a/abc123.md", upgradeTask)
		g(b, "commit", "-qam", "hug upgrade: groups become tags in 1 tasks")
	}
}

// promptHook runs harness name's prompt hook (claude, codex, pig) for one
// message in session sid at cwd and returns what it printed.
func promptHook(t *testing.T, name, sid, cwd, msg string) string {
	t.Helper()
	b, _ := json.Marshal(map[string]string{"session_id": sid, "prompt": msg, "cwd": cwd, "hook_event_name": "UserPromptSubmit"})
	r, w, _ := os.Pipe()
	w.Write(b)
	w.Close()
	prev := os.Stdin
	os.Stdin = r
	defer func() { os.Stdin = prev }()
	out, err := captureSurface(t, func() error { return runHook(name, 10*time.Second) })
	if err != nil {
		t.Fatalf("%s hook: %v", name, err)
	}
	return out
}

// antigravityTurn runs agy's PreInvocation hook for one message.
func antigravityTurn(t *testing.T, conv, cwd, msg string) string {
	t.Helper()
	b, _ := json.Marshal(map[string]any{"conversationId": conv, "lastUserInput": msg, "cwd": cwd, "hookEventName": "PreInvocation", "invocationNum": 1})
	r, w, _ := os.Pipe()
	w.Write(b)
	w.Close()
	prev := os.Stdin
	os.Stdin = r
	defer func() { os.Stdin = prev }()
	out, err := captureSurface(t, func() error { return runHook("antigravity", 10*time.Second) })
	if err != nil {
		t.Fatalf("antigravity hook: %v", err)
	}
	return out
}

const upgradeSaid = "has hug upgrade work pending (1 task file on an old layout)"
const upgradeFix = "fix: hug upgrade, then hug upgrade --apply"

// names reports whether hook output out names the repository at repo: by
// its folder's name and its parent's, since a JSON hook output escapes a
// Windows path's backslashes and git may give it in its short 8.3 form
// (C:\Users\RUNNER~1, CI 47944320484).
func names(out, repo string) bool {
	return strings.Contains(out, filepath.Base(filepath.Dir(repo))) && strings.Contains(out, filepath.Base(repo))
}

// Checks 1 and 2, mutants (a), (b), (c): the first prompt of a session on
// an old board names the pending upgrade with its fix line, in every
// harness hug hooks; the session's next prompt does not say it again; a
// new session does; a second board in the same session is its own; once
// hug upgrade --apply has run, no session hears it.
func TestHookSaysPendingUpgradeOncePerSessionPerBoard(t *testing.T) {
	memHome(t)
	repo, apply := oldBoard(t)
	other, _ := oldBoard(t)
	sub := filepath.Join(repo, "src")
	os.MkdirAll(sub, 0o755)
	for _, h := range []string{"claude", "codex", "pig"} {
		out := promptHook(t, h, h+"-s1", sub, "carry on with the parser")
		if !strings.Contains(out, upgradeSaid) || !strings.Contains(out, upgradeFix) || !names(out, repo) {
			t.Fatalf("%s: the first prompt on an old board does not name the upgrade (mutant a):\n%s", h, out)
		}
		if again := promptHook(t, h, h+"-s1", sub, "and the lexer"); strings.Contains(again, "hug upgrade") {
			t.Fatalf("%s: said twice in one session on one board (mutant b):\n%s", h, again)
		}
		if out := promptHook(t, h, h+"-s1", other, "now the other repo"); !strings.Contains(out, upgradeSaid) || !names(out, other) {
			t.Fatalf("%s: a second board in the session is not told:\n%s", h, out)
		}
	}
	if out := antigravityTurn(t, "agy1", repo, "carry on"); !strings.Contains(out, upgradeSaid) || !strings.Contains(out, "hug upgrade --apply") {
		t.Fatalf("antigravity: not told:\n%s", out)
	}
	apply()
	for _, h := range []string{"claude", "codex", "pig"} {
		if out := promptHook(t, h, h+"-s2", repo, "carry on with the parser"); strings.Contains(out, "hug upgrade") {
			t.Fatalf("%s: told after hug upgrade had nothing to do (mutant c):\n%s", h, out)
		}
	}
}

// Check 2, the other way round: a session that started while the board was
// current is told once, at its first prompt after the board falls behind
// (a hug release in mid-session); nothing pending leaves no memory behind.
func TestHookSaysUpgradeWhenTheBoardFallsBehind(t *testing.T) {
	memHome(t)
	repo, apply := oldBoard(t)
	apply()
	if out := promptHook(t, "claude", "mid", repo, "start"); strings.Contains(out, "hug upgrade") {
		t.Fatalf("a current board is told:\n%s", out)
	}
	b := filepath.Join(repo, ".hug/tasks")
	p := filepath.Join(b, "a/abc123.md")
	os.WriteFile(p, []byte(strings.Replace(upgradeTask, "state: \"todo\"\n", "status: \"todo\"\n", 1)), 0o644)
	c := exec.Command("git", "-C", b, "commit", "-qam", "older hug")
	c.Env = append(os.Environ(), "GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@e", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@e")
	if out, err := c.CombinedOutput(); err != nil {
		t.Fatalf("%v %s", err, out)
	}
	if out := promptHook(t, "claude", "mid", repo, "go on"); !strings.Contains(out, upgradeSaid) {
		t.Fatalf("the board fell behind mid-session and the session is not told:\n%s", out)
	}
}

// jcode: the line reaches the session with its turn's first tool result,
// like every recall block (z9q42h), once.
func TestJcodeHookSaysPendingUpgradeOnce(t *testing.T) {
	memHome(t)
	repo, _ := oldBoard(t)
	home := filepath.Join(t.TempDir(), ".jcode")
	os.MkdirAll(filepath.Join(home, "sessions"), 0o700)
	j := &jcodeTurns{t: t, home: home, sid: "session_upgr_1", stamp: filepath.Join(home, "stamp")}
	t.Setenv("JCODE_HOME", home)
	t.Setenv("JCODE_HOOK_SESSION_ID", j.sid)
	t.Setenv("JCODE_HOOK_CWD", repo)
	out := staleTurn(t, j, "m1", "carry on with the parser")
	if !strings.Contains(out, upgradeSaid) || !strings.Contains(out, upgradeFix) {
		t.Fatalf("jcode: the first tool result does not name the upgrade:\n%s", out)
	}
	if again := staleTurn(t, j, "m2", "and the lexer"); strings.Contains(again, "hug upgrade") {
		t.Fatalf("jcode: said twice:\n%s", again)
	}
}
