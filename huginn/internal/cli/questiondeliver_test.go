package cli

import (
	"context"
	"path/filepath"
	"strings"
	"testing"

	"github.com/veridit/hug/huginn/internal/harness"
)

// zkkkmf check 1 (seid-lang j9kwpt, 2026-12-09: Antigravity asked
// orangutan on a todo task nobody held; orangutan was not told and hug
// task requests did not list it): a question to an agent is hug's to
// deliver, like a request. The agent asked (not a person, not the asker)
// gets it in its live session at once, with the command that answers it;
// the coordinator, live too, gets nothing (one recipient). Its receipt is
// History's and the ask reply's; the session's hook acknowledges it; hug
// task requests lists it, and hug task next puts it first for the agent
// asked, until it is answered. An agent with no live session: filed, not
// delivered, kept for its next session, and the coordinator still gets
// nothing (crab 13:13Z: pending-only).
func TestQuestionReachesAgentAsked(t *testing.T) {
	t.Parallel()
	jc := newFakeJcode(t)
	orangutan := jc.session(t, "orangutan", 2000, true)
	jc.session(t, "antigravity", 2000, true)
	jc.session(t, "crab", 2000, true)
	acked := make(chan []string, 4)
	jc.hook = func(sid string) {
		got, err := Acknowledge(context.Background(), jc.home, sid)
		if err != nil {
			got = append(got, "error: "+err.Error())
		}
		acked <- got
	}
	a := app(t)
	a.JcodeHomes = []string{jc.home}
	execute(t, a, "init")
	execute(t, a, "coordinator", "crab")
	id := execute(t, a, "new", "Fix three reds", "--goal", "g", "--purpose", "p", "--principle", "q", "--accept", "a")["task"].(Reply)["id"].(string)
	r := execute(t, a, "ask", id, "--to", "orangutan", "are j78tjm and j9kwpt clear for me?\none at a time?", "--as", "antigravity")
	if r["receipt"] != "pending, delivered to orangutan ("+orangutan+")" {
		t.Fatalf("ask receipt: %v", r["receipt"])
	}
	msgs := jc.messages()
	if len(msgs) != 1 {
		t.Fatalf("daemon got %d messages: %q", len(msgs), msgs)
	}
	sid, msg, _ := strings.Cut(msgs[0], "\x00")
	board := realPath(t, a.Cwd)
	for _, want := range []string{
		"hug: antigravity asked you question 1 on " + id + " (Fix three reds) on board " + filepath.Base(board) + " (" + board + "):\n",
		"  are j78tjm and j9kwpt clear for me?\n  one at a time?\n",
		"Answer it (in " + board + "): hug task answer " + id + " 1 \"the answer\"\n",
		"[hug " + id + " question 1 ",
	} {
		if sid != orangutan || !strings.Contains(msg, want) {
			t.Fatalf("message to %s lacks %q:\n%s", sid, want, msg)
		}
	}
	if got := <-acked; len(got) != 1 || got[0] != id+" question 1" {
		t.Fatalf("acknowledged %v", got)
	}
	f := taskFile(t, a, id)
	for _, want := range []string{" question 1 delivered to orangutan (" + orangutan + ")", " question 1 acknowledged by orangutan\n"} {
		if !strings.Contains(f, want) {
			t.Fatalf("History lacks %q:\n%s", want, f)
		}
	}
	// hug task requests lists it, for anyone, with its receipt and fix.
	_, out := runText(a, "requests")
	for _, want := range []string{
		id + " question 1 by antigravity to orangutan, ",
		"  receipt: acknowledged by orangutan\n",
		"  are j78tjm and j9kwpt clear for me?\n  one at a time?\n",
		"  fix: hug task answer " + id + " 1 \"the answer\"\n",
	} {
		if !strings.Contains(out, want) {
			t.Fatalf("requests lacks %q:\n%s", want, out)
		}
	}
	// hug task next puts it first for orangutan.
	a.Env["HUG_USER"] = "orangutan"
	if n := execute(t, a, "next", "--mine"); n["task"].(Reply)["id"] != id || !strings.Contains(n["next"].(string), "hug task answer "+id+" 1 \"the answer\"") {
		t.Fatalf("next --mine for orangutan: %v", n)
	}
	if n := execute(t, a, "next"); n["task"].(Reply)["id"] != id || !strings.Contains(n["next"].(string), "hug task answer "+id+" 1 \"the answer\"") {
		t.Fatalf("next for orangutan: %v", n)
	}
	// orangutan's first write on the task: in progress.
	execute(t, a, "note", id, "looking at tc.tsv")
	if _, out = runText(a, "requests"); !strings.Contains(out, "  receipt: in progress by orangutan\n") {
		t.Fatalf("requests after orangutan's write:\n%s", out)
	}
	execute(t, a, "answer", id, "1", "yes", "--as", "orangutan")
	if _, out = runText(a, "requests"); strings.Contains(out, "question 1") {
		t.Fatalf("an answered question is still listed:\n%s", out)
	}
	if n, _ := a.Execute(context.Background(), []string{"next", "--mine"}); n != nil && n["task"] != nil && n["task"].(Reply)["id"] == id {
		t.Fatalf("next --mine still offers the answered question: %v", n)
	}
	a.Env["HUG_USER"] = "tester"
	before := len(jc.messages())
	// An agent with no live session: filed, not delivered, kept for its
	// next session; the coordinator gets nothing.
	code, text := runText(a, "ask", id, "--to", "wolf", "and j78tjm?", "--as", "antigravity")
	want := "receipt: filed, not delivered: no jcode session named wolf on this machine; it reaches wolf's next session\n"
	if code != 0 || !strings.Contains(text, want) || !strings.Contains(text, "fix: hug task show "+id+"\n") {
		t.Fatalf("ask of wolf: exit %d, want %q and a fix:\n%s", code, want, text)
	}
	if got := jc.messages(); len(got) != before {
		t.Fatalf("a question nobody could take went to someone: %q", got[before:])
	}
	if f = taskFile(t, a, id); !strings.Contains(f, " question 2 not delivered to wolf: no jcode session named wolf on this machine\n") {
		t.Fatalf("History:\n%s", f)
	}
	if items, _ := harness.Pending(jc.home, "wolf"); len(items) != 1 || items[0].Kind != "question" || items[0].N != 2 {
		t.Fatalf("wolf's next session keeps %+v", items)
	}
	if items, _ := harness.Pending(jc.home, "crab"); len(items) != 0 {
		t.Fatalf("the coordinator's next session keeps %+v", items)
	}
	if _, out = runText(a, "requests"); !strings.Contains(out, id+" question 2 by antigravity to wolf, ") || !strings.Contains(out, "  receipt: pending, not delivered: no jcode session named wolf on this machine\n") {
		t.Fatalf("requests for wolf's question:\n%s", out)
	}
}

// zkkkmf check 1, the rest of "an agent asked": a question to a person
// (hug.toml [people]) is not delivered: hug tui's ASKED and hug task ls
// --asked are theirs, as before.
func TestQuestionToPersonNotDelivered(t *testing.T) {
	t.Parallel()
	jc := newFakeJcode(t)
	jc.session(t, "jhf", 2000, true)
	jc.session(t, "crab", 2000, true)
	a, id := personBoard(t)
	a.JcodeHomes = []string{jc.home}
	execute(t, a, "coordinator", "crab")
	r := execute(t, a, "ask", id, "--to", "jhf", "the colours?", "--as", "rabbit")
	if _, ok := r["receipt"]; ok || len(jc.messages()) != 0 {
		t.Fatalf("a question to a person was delivered: receipt %v, messages %q", r["receipt"], jc.messages())
	}
	if f := taskFile(t, a, id); strings.Contains(f, "question 1 delivered") || strings.Contains(f, "question 1 not delivered") {
		t.Fatalf("History:\n%s", f)
	}
}

// zkkkmf check 2: the answer goes to the agent who asked, though it does
// not hold the task, live; on seid-lang's shape the coordinator wrote it
// (orangutan), which before sent it nowhere. With the asker not live it
// is filed, not delivered, kept for the asker's next session, and the
// reply says so in words that do not say delivered (crab 13:10Z: the
// answerer was told it went live when it had not).
func TestAnswerReachesAsker(t *testing.T) {
	t.Parallel()
	jc := newFakeJcode(t)
	orangutan := jc.session(t, "orangutan", 2000, true)
	agy := jc.session(t, "antigravity", 2000, true)
	a := app(t)
	a.JcodeHomes = []string{jc.home}
	execute(t, a, "init")
	execute(t, a, "coordinator", "orangutan")
	id := execute(t, a, "new", "Fix three reds", "--goal", "g", "--purpose", "p", "--principle", "q", "--accept", "a")["task"].(Reply)["id"].(string)
	execute(t, a, "ask", id, "--to", "orangutan", "are j78tjm and j9kwpt clear for me?", "--as", "antigravity")
	r := execute(t, a, "answer", id, "Yes, both are clear,\none at a time.", "--as", "orangutan")
	if r["receipt"] != "pending, delivered to antigravity ("+agy+")" {
		t.Fatalf("answer receipt: %v", r["receipt"])
	}
	msgs := jc.messages()
	if len(msgs) != 2 {
		t.Fatalf("daemon got %d messages: %q", len(msgs), msgs)
	}
	if s, _, _ := strings.Cut(msgs[0], "\x00"); s != orangutan {
		t.Fatalf("the question went to %s", s)
	}
	sid, msg, _ := strings.Cut(msgs[1], "\x00")
	board := realPath(t, a.Cwd)
	for _, want := range []string{
		"hug: orangutan answered on " + id + " (Fix three reds), the question antigravity asked on board " + filepath.Base(board) + " (" + board + "), to you, who asked:\n",
		"> are j78tjm and j9kwpt clear for me?\n",
		"  Yes, both are clear,\n  one at a time.\n",
		"Act on it: hug task show " + id + "\n",
		"[hug " + id + " answer 1 ",
	} {
		if sid != agy || !strings.Contains(msg, want) {
			t.Fatalf("message to %s lacks %q:\n%s", sid, want, msg)
		}
	}
	if f := taskFile(t, a, id); !strings.Contains(f, " answer 1 delivered to antigravity ("+agy+")") {
		t.Fatalf("History:\n%s", f)
	}
	// The asker's session is gone: filed, not delivered, for its next
	// session; nobody else is told (orangutan wrote it).
	jc.mu.Lock()
	jc.live[agy] = false
	jc.mu.Unlock()
	execute(t, a, "ask", id, "--to", "orangutan", "and the tc ceiling?", "--as", "antigravity")
	before := len(jc.messages())
	code, out := runText(a, "answer", id, "lower it in the same commit", "--as", "orangutan")
	want := "receipt: filed, not delivered: antigravity's jcode session " + agy + " is not live in a jcode daemon; it reaches antigravity's next session\n"
	if code != 0 || !strings.Contains(out, want) || !strings.Contains(out, "fix: hug task show "+id+"\n") || strings.Contains(out, "delivered to") {
		t.Fatalf("answer to a gone asker: exit %d, want %q and a fix:\n%s", code, want, out)
	}
	if got := jc.messages(); len(got) != before {
		t.Fatalf("the answer went to someone else: %q", got[before:])
	}
	if f := taskFile(t, a, id); !strings.Contains(f, " answer 2 not delivered to antigravity: antigravity's jcode session "+agy+" is not live in a jcode daemon\n") {
		t.Fatalf("History:\n%s", f)
	}
	if items, _ := harness.Pending(jc.home, "antigravity"); len(items) != 1 || items[0].Kind != "answer" || items[0].N != 2 {
		t.Fatalf("antigravity's next session keeps %+v", items)
	}
}

// zkkkmf check 2, PiG: the asker runs in pig; the answer reaches its pig
// run through hug's PiG extension though it does not hold the task.
func TestAnswerReachesPigAsker(t *testing.T) {
	t.Parallel()
	pig := newFakePig(t, "piglet", true)
	a := app(t)
	a.JcodeHomes = []string{}
	a.PigAgentDirs = []string{pig.dir}
	execute(t, a, "init")
	execute(t, a, "coordinator", "orangutan")
	id := execute(t, a, "new", "Fix three reds", "--goal", "g", "--purpose", "p", "--principle", "q", "--accept", "a")["task"].(Reply)["id"].(string)
	execute(t, a, "ask", id, "--to", "orangutan", "clear for me?", "--as", "piglet")
	r := execute(t, a, "answer", id, "yes", "--as", "orangutan")
	if want := "pending, delivered to piglet (pig-piglet-1) through hug's PiG extension, pid " + itoaTest(int64(pig.pid)); r["receipt"] != want {
		t.Fatalf("receipt:\n got %v\nwant %s", r["receipt"], want)
	}
	msgs := pig.messages()
	if len(msgs) != 1 || !strings.Contains(msgs[0], "hug: orangutan answered on "+id) || !strings.Contains(msgs[0], ", to you, who asked:\n") || !strings.Contains(msgs[0], "  yes\n") {
		t.Fatalf("the pig session got %q", msgs)
	}
}
