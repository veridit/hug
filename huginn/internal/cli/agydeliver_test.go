package cli

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/veridit/hug/huginn/agylive"
	"github.com/veridit/hug/huginn/agylive/agytest"
	"github.com/veridit/hug/huginn/internal/harness"
)

// sqrsna: requests, answers, outcomes and reviews reach a live Antigravity
// conversation as they reach jcode and PiG. A conversation is one more
// place a name can be live (anrxa8: still one recipient). hug knows a
// conversation's server only from a hug command run in an agy shell
// (ANTIGRAVITY_CONVERSATION_ID, _LS_ADDRESS, _CSRF_TOKEN in its env), and
// counts it live only when that server answers GetConversation for it.

const (
	agyConv  = "2a281348-e49c-428c-95d3-eb47f934860d"
	agyToken = "csrf-5e1f0a77-secret"
)

// agyRig is one agy conversation for a test: its server, a fake agentapi
// and hug's Antigravity state folder.
type agyRig struct {
	ls        *agytest.LS
	exe, log  string
	sent      string
	base      string
	shellEnv  map[string]string
	transcrip string
}

func newAgyRig(t *testing.T) *agyRig {
	t.Helper()
	r := &agyRig{ls: agytest.NewLS(t, agyToken), base: filepath.Join(t.TempDir(), "antigravity")}
	r.exe, r.log, r.sent = agytest.AgentAPI(t, agyToken)
	r.ls.Set(agyConv, "RUN_STATE_IDLE", false)
	r.shellEnv = map[string]string{
		"ANTIGRAVITY_AGENT":           "1",
		"ANTIGRAVITY_CONVERSATION_ID": agyConv,
		"ANTIGRAVITY_LS_ADDRESS":      r.ls.Addr(),
		"ANTIGRAVITY_CSRF_TOKEN":      agyToken,
		"ANTIGRAVITY_AGENTAPI_EXE":    r.exe,
	}
	r.transcrip = filepath.Join(t.TempDir(), "brain", agyConv, ".system_generated", "logs", "transcript_full.jsonl")
	return r
}

// inShell runs a hug command as the agent in the agy conversation does:
// its run_command shell's environment, name as HUG_USER ("" for none).
func (r *agyRig) inShell(t *testing.T, a *App, name string, args ...string) Reply {
	t.Helper()
	saved := map[string]string{}
	for k, v := range r.shellEnv {
		saved[k] = a.Env[k]
		a.Env[k] = v
	}
	prevUser := a.Env["HUG_USER"]
	if name != "" {
		a.Env["HUG_USER"] = name
	}
	defer func() {
		for k := range r.shellEnv {
			if saved[k] == "" {
				delete(a.Env, k)
			} else {
				a.Env[k] = saved[k]
			}
		}
		a.Env["HUG_USER"] = prevUser
	}()
	return execute(t, a, args...)
}

// agyBoard is a board whose coordinator is crab, with a task wolf takes in
// its agy conversation (hug task take in its shell: that binds wolf to the
// conversation and its server). jc, when set, is a jcode daemon too.
func agyBoard(t *testing.T, r *agyRig, jc *fakeJcode) (*App, string) {
	t.Helper()
	a := app(t)
	a.AgyDir = r.base
	if jc != nil {
		a.JcodeHomes = []string{jc.at(t, a)}
	} else {
		a.JcodeHomes = []string{t.TempDir()}
	}
	a.PigAgentDirs = []string{}
	execute(t, a, "init")
	execute(t, a, "coordinator", "crab")
	if code, out := runText(a, "people", "add", "jhf", "jorgen@veridit.no"); code != 0 {
		t.Fatalf("people add: %d\n%s", code, out)
	}
	id := execute(t, a, "new", "Agy work", "--goal", "g", "--purpose", "p", "--principle", "q",
		"--accept", "one holds", "--accept", "two holds", "--accept", "jhf confirms")["task"].(Reply)["id"].(string)
	r.inShell(t, a, "", "take", id, "--as", "wolf", "--model", "gemini-4")
	r.seen(t, agyConv, a.Cwd)
	return a, id
}

// seen records what hug's hook in conversation conv sees: it works in cwd
// (1kgdex: hug delivers a board's item only to a conversation in the
// board's repository).
func (r *agyRig) seen(t *testing.T, conv, cwd string) {
	t.Helper()
	if err := agylive.Seen(r.base, conv, 0, "", cwd); err != nil {
		t.Fatal(err)
	}
}

// noToken fails when the CSRF token is anywhere hug writes for people or
// the board: the task files and History, every reply, stdout and stderr.
func noToken(t *testing.T, a *App, what string, replies ...Reply) {
	t.Helper()
	filepath.Walk(filepath.Join(a.Cwd, TaskDir), func(p string, fi os.FileInfo, _ error) error {
		if fi != nil && !fi.IsDir() {
			if b, _ := os.ReadFile(p); strings.Contains(string(b), agyToken) {
				t.Fatalf("%s: the CSRF token is on the board in %s", what, p)
			}
		}
		return nil
	})
	for _, r := range replies {
		if b, _ := json.Marshal(r); strings.Contains(string(b), agyToken) {
			s := string(b)
			t.Fatalf("%s: the CSRF token is in a reply: %s", what, s)
		}
	}
	for _, w := range []any{a.Out, a.Err} {
		if s, ok := w.(interface{ String() string }); ok && strings.Contains(s.String(), agyToken) {
			t.Fatalf("%s: the CSRF token was printed", what)
		}
	}
	if out := git(t, a.Cwd, "log", "--all", "-p"); strings.Contains(out, agyToken) {
		t.Fatalf("%s: the CSRF token is in git history", what)
	}
}

// sqrsna check 2 / mutant (b): a hug command in an agy shell binds the
// conversation (0600 runtime state, with the token) to the name it runs
// as; the token is in that state only: not on the board, in History or
// receipts, not on stdout or stderr. Every hug task command binds (crab
// ruling 1), not only take.
func TestAgyShellBindsTheConversation(t *testing.T) {
	t.Parallel()
	r := newAgyRig(t)
	a, id := agyBoard(t, r, nil)
	b, ok := agylive.Load(r.base, agyConv)
	if !ok || !b.Bound() || b.LSAddress != r.ls.Addr() || b.CSRFToken != agyToken || b.AgentAPI != r.exe {
		t.Fatalf("after hug task take in the agy shell: %+v %v, want the conversation bound to its server", b, ok)
	}
	if len(b.Names) != 1 || b.Names[0] != "wolf" {
		t.Fatalf("names %v, want [wolf] (the taker)", b.Names)
	}
	// Any hug task command binds, under the name it runs as.
	r.inShell(t, a, "crab", "show", id)
	if b, _ = agylive.Load(r.base, agyConv); strings.Join(b.Names, ",") != "wolf,crab" {
		t.Fatalf("after hug task show as crab: %v, want wolf,crab", b.Names)
	}
	// Outside an agy shell nothing is bound.
	before, _ := os.ReadFile(filepath.Join(r.base, "live", agyConv+".json"))
	execute(t, a, "show", id)
	if after, _ := os.ReadFile(filepath.Join(r.base, "live", agyConv+".json")); string(after) != string(before) {
		t.Fatal("a command outside an agy shell changed the binding")
	}
	noToken(t, a, "binding")
}

// sqrsna check 3: wolf is doing the task in a live agy conversation: a
// request and an answer reach it there (agentapi send-message, the token
// in its env), the receipt names the conversation and its server, and
// nobody else is told (anrxa8, mutant d): no jcode message to crab, nothing
// pending for anyone. The token is nowhere on the board (mutant b).
func TestRequestReachesLiveAgyConversation(t *testing.T) {
	t.Parallel()
	jc := newFakeJcode(t)
	jc.session(t, "crab", 2000, true)
	r := newAgyRig(t)
	a, id := agyBoard(t, r, jc)
	req := execute(t, a, "request", id, "rename the flag", "--as", "jhf")
	via := "pending, delivered to wolf (agy:" + agyConv + ") through Antigravity LS at " + r.ls.Addr() + " (RUN_STATE_IDLE)"
	if req["receipt"] != via {
		t.Fatalf("request receipt:\n got %v\nwant %s", req["receipt"], via)
	}
	sent := agytest.Sent(r.sent)
	if len(sent) != 1 || !strings.Contains(sent[0], "  rename the flag\n") || !strings.Contains(sent[0], "hug task resolve "+id+" 1") || !strings.Contains(sent[0], "[hug "+id+" request 1 ") {
		t.Fatalf("agentapi sent %q", sent)
	}
	calls := agytest.Calls(r.log)
	if len(calls) != 1 || !strings.Contains(calls[0], "agentapi send-message") || !strings.Contains(calls[0], agyConv) || !strings.Contains(calls[0], "|token=yes|") || strings.Contains(calls[0], agyToken) {
		t.Fatalf("agentapi calls %q, want one send-message to %s with the token in its env only", calls, agyConv)
	}
	execute(t, a, "ask", id, "--to", "jhf", "alias the old name?", "--as", "wolf")
	ans := execute(t, a, "answer", id, "no", "--as", "jhf")
	if !strings.HasPrefix(toStringAny(ans["receipt"]), "pending, delivered to wolf (agy:"+agyConv+")") {
		t.Fatalf("answer receipt %v", ans["receipt"])
	}
	if n := len(agytest.Sent(r.sent)); n != 2 {
		t.Fatalf("agentapi sent %d messages, want 2", n)
	}
	if msgs := jc.messages(); len(msgs) != 0 {
		t.Fatalf("crab's jcode session was told too: %q", msgs)
	}
	f := taskFile(t, a, id)
	if strings.Contains(f, "to crab") || !strings.Contains(f, " request 1 delivered to wolf (agy:"+agyConv+"): Antigravity LS at "+r.ls.Addr()) {
		t.Fatalf("History:\n%s", f)
	}
	for _, n := range []string{"crab", "wolf"} {
		if c := pendingCount(t, jc.home, n); c != 0 {
			t.Fatalf("%s's pending folder holds %d items", n, c)
		}
	}
	noToken(t, a, "delivery", req, ans)
}

// sqrsna check 3: the board coordinator is an agy agent. An outcome and a
// review reach crab's live conversation (crab ran a hug command in its
// shell with HUG_USER=crab).
func TestOutcomeAndReviewReachAgyCoordinator(t *testing.T) {
	t.Parallel()
	r := newAgyRig(t)
	a := app(t)
	a.AgyDir, a.JcodeHomes, a.PigAgentDirs = r.base, []string{t.TempDir()}, []string{}
	execute(t, a, "init")
	execute(t, a, "coordinator", "crab")
	r.inShell(t, a, "crab", "ls")
	r.seen(t, agyConv, a.Cwd)
	id := execute(t, a, "new", "Tags", "--goal", "g", "--purpose", "p", "--principle", "q", "--accept", "a", "--accept", "b")["task"].(Reply)["id"].(string)
	execute(t, a, "take", id, "--as", "nautilus", "--model", "m")
	execute(t, a, "ask", id, "--to", "jhf", "--check", "2", "which rows?", "--as", "nautilus")
	if rc := execute(t, a, "answer", id, "the open ones", "--as", "jhf")["receipt"]; !strings.HasPrefix(toStringAny(rc), "pending, delivered to crab (agy:"+agyConv+")") {
		t.Fatalf("answer receipt %v", rc)
	}
	a.Env["HUG_USER"] = "nautilus"
	if rc := execute(t, a, "note", id, "rows now list the open ones first")["outcome_receipt"]; !strings.HasPrefix(toStringAny(rc), "pending, delivered to crab (agy:"+agyConv+")") {
		t.Fatalf("outcome receipt %v", rc)
	}
	execute(t, a, "check", id, "1", "evidence: one", "--as", "nautilus")
	rv := execute(t, a, "check", id, "2", "evidence: two", "--as", "nautilus")["review_receipt"]
	if !strings.HasPrefix(toStringAny(rv), "pending, delivered to crab (agy:"+agyConv+")") {
		t.Fatalf("review receipt %v", rv)
	}
	sent := agytest.Sent(r.sent)
	if len(sent) != 3 || !strings.Contains(sent[1], "acted on jhf's answer") || !strings.Contains(sent[2], "it is in review by you") {
		t.Fatalf("agentapi sent %d: %q", len(sent), sent)
	}
	noToken(t, a, "coordinator")
}

// sqrsna check 3 / mutant (a): a conversation hug cannot prove live is
// not delivered: its server gone (refused), the conversation archived or
// not found, or the session never bound (crab ruling 4: "not bound").
// Each records "pending, not delivered: REASON", agentapi never runs,
// and the item goes to the coordinator (anrxa8), or, with no live
// coordinator either, waits for the next start of either.
func TestAgyNotLiveIsNotDelivered(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		name string
		set  func(r *agyRig)
		why  string
	}{
		{"server gone", func(r *agyRig) { r.ls.Close() }, "refused"},
		{"archived", func(r *agyRig) { r.ls.Set(agyConv, "RUN_STATE_IDLE", true) }, "archived"},
		{"not found", func(r *agyRig) { r.ls.Set("other", "RUN_STATE_IDLE", false); agytest.ForgetConv(r.ls, agyConv) }, "not found"},
		{"not bound", func(r *agyRig) { agylive.Unbind(r.base, agyConv, false) }, "not bound"},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			jc := newFakeJcode(t)
			crab := jc.session(t, "crab", 2000, true)
			r := newAgyRig(t)
			a, id := agyBoard(t, r, jc)
			c.set(r)
			req := execute(t, a, "request", id, "rename the flag", "--as", "jhf")
			rc := toStringAny(req["receipt"])
			if !strings.HasPrefix(rc, "pending, delivered to crab ("+crab+")") || !strings.Contains(rc, "not delivered live to wolf, who is doing it: ") || !strings.Contains(rc, c.why) {
				t.Fatalf("receipt %q, want crab got it and why wolf's conversation did not (%q)", rc, c.why)
			}
			if n := agytest.Calls(r.log); len(n) != 0 {
				t.Fatalf("agentapi ran for a conversation not proven live: %q", n)
			}
			f := taskFile(t, a, id)
			if !strings.Contains(f, " request 1 not delivered to wolf: ") || !strings.Contains(f, c.why) || strings.Contains(f, "delivered to wolf (agy:") {
				t.Fatalf("History:\n%s", f)
			}
			if msgs := jc.messages(); len(msgs) != 1 {
				t.Fatalf("crab got %d messages, want 1", len(msgs))
			}
			noToken(t, a, c.name, req)
		})
	}
}

// sqrsna check 4 (hug's side): neither wolf's conversation nor crab is
// live: the item waits in the harness-neutral pending folder for wolf (and
// crab), and the next turn start of wolf's agy conversation takes it once
// (DeliverPendingAgy, injected by the hook), then nobody else gets it.
func TestAgyPendingReachesTheConversationsNextTurn(t *testing.T) {
	t.Parallel()
	r := newAgyRig(t)
	a, id := agyBoard(t, r, nil)
	r.ls.Close()
	req := execute(t, a, "request", id, "rename the flag", "--as", "jhf")
	if rc := toStringAny(req["receipt"]); !strings.HasPrefix(rc, "pending, not delivered: ") {
		t.Fatalf("receipt %q", rc)
	}
	items, _ := harness.Pending(harness.NeutralPendingHome(r.base), "wolf")
	if len(items) != 1 {
		t.Fatalf("neutral pending for wolf holds %d items, want 1", len(items))
	}
	ctx := context.Background()
	got, err := DeliverPendingAgy(ctx, r.base, agyConv, []string{"wolf"}, a.JcodeHomes)
	if err != nil || len(got) != 1 || !strings.Contains(got[0].Message, "  rename the flag\n") || got[0].Item != id+" request 1" {
		t.Fatalf("DeliverPendingAgy: %+v %v", got, err)
	}
	f := taskFile(t, a, id)
	if !strings.Contains(f, " request 1 delivered to wolf (agy:"+agyConv+"): at its turn's start") || !strings.Contains(f, " request 1 acknowledged by wolf") {
		t.Fatalf("History after the turn start:\n%s", f)
	}
	if again, err := DeliverPendingAgy(ctx, r.base, agyConv, []string{"wolf"}, a.JcodeHomes); err != nil || len(again) != 0 {
		t.Fatalf("second turn start: %+v %v, want nothing", again, err)
	}
	if again, _ := DeliverPendingAgy(ctx, r.base, "other-conv", []string{"crab"}, a.JcodeHomes); len(again) != 0 {
		t.Fatalf("crab's conversation got it after wolf's: %+v", again)
	}
	noToken(t, a, "pending")
}

// sqrsna check 4: hug's hook in wolf's conversation acknowledges a
// delivered item once its token is in a SYSTEM_MESSAGE step of the
// transcript, also on a reactive wakeup where lastUserInput is the old
// one; a token in the model's own words does not count.
func TestAcknowledgeAgyFromTheTranscript(t *testing.T) {
	t.Parallel()
	r := newAgyRig(t)
	a, id := agyBoard(t, r, nil)
	execute(t, a, "request", id, "rename the flag", "--as", "jhf")
	sent := agytest.Sent(r.sent)
	if len(sent) != 1 {
		t.Fatalf("sent %d", len(sent))
	}
	tok := sent[0][strings.LastIndex(sent[0], "[")+1 : strings.LastIndex(sent[0], "]")]
	ctx := context.Background()
	os.MkdirAll(filepath.Dir(r.transcrip), 0o700)
	os.WriteFile(r.transcrip, []byte(agytest.Step(0, "PLANNER_RESPONSE", "I saw "+tok)+"\n"), 0o600)
	if acked, err := AcknowledgeAgy(ctx, r.base, agyConv, r.transcrip); err != nil || len(acked) != 0 {
		t.Fatalf("a token in the model's words: acked %v %v", acked, err)
	}
	agytest.Received(t, r.transcrip, sent[0])
	acked, err := AcknowledgeAgy(ctx, r.base, agyConv, r.transcrip)
	if err != nil || len(acked) != 1 || acked[0] != id+" request 1" {
		t.Fatalf("acked %v %v", acked, err)
	}
	if f := taskFile(t, a, id); !strings.Contains(f, " request 1 acknowledged by wolf\n") {
		t.Fatalf("History:\n%s", f)
	}
	if ents, _ := os.ReadDir(agylive.InboxDir(r.base, agyConv)); len(ents) != 0 {
		t.Fatalf("the inbox kept %d items after the acknowledgment", len(ents))
	}
	if again, _ := AcknowledgeAgy(ctx, r.base, agyConv, r.transcrip); len(again) != 0 {
		t.Fatalf("acknowledged twice: %v", again)
	}
}

func toStringAny(v any) string { s, _ := v.(string); return s }
