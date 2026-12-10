package cli

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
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
	a.JcodeHomes = []string{jc.at(t, a)}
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
	<-acked // antigravity's session took the answer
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
	code, text := runText(a, "ask", id, "--to", "wolf", "--check", "1", "and j78tjm?", "--as", "antigravity")
	want := "receipt: filed, not delivered: no jcode session named wolf on this machine; it reaches wolf's next session\n"
	if code != 0 || !strings.Contains(text, want) || !strings.Contains(text, "fix: hug task show "+id+"\n") {
		t.Fatalf("ask of wolf: exit %d, want %q and a fix:\n%s", code, want, text)
	}
	if got := jc.messages(); len(got) != before+1 || !strings.Contains(got[before], " outcome 1 ") {
		// The one message is antigravity's outcome of answer 1 (its ask
		// is its first write after reading it), to the coordinator.
		t.Fatalf("a question nobody could take went to someone: %q", got[before:])
	}
	<-acked // crab's session took the outcome
	if f = taskFile(t, a, id); !strings.Contains(f, " question 2 not delivered to wolf: no jcode session named wolf on this machine\n") {
		t.Fatalf("History:\n%s", f)
	}
	if items, _ := harness.Pending(jc.home, "wolf"); len(items) != 1 || items[0].Kind != "question" || items[0].N != 2 {
		t.Fatalf("wolf's next session keeps %+v", items)
	}
	if items, _ := harness.Pending(jc.home, "crab"); len(items) != 0 {
		t.Fatalf("the coordinator's next session keeps %+v", items)
	}
	if _, out = runText(a, "requests"); !strings.Contains(out, id+" question 2 by antigravity to wolf, ") || !strings.Contains(out, ", check 1: Fix three reds\n") || !strings.Contains(out, "  receipt: pending, not delivered: no jcode session named wolf on this machine\n") {
		t.Fatalf("requests for wolf's question:\n%s", out)
	}
	// A question to wolf is not orangutan's.
	a.Env["HUG_USER"] = "orangutan"
	if n, _ := a.Execute(context.Background(), []string{"next", "--mine"}); n != nil && n["task"] != nil && n["task"].(Reply)["id"] == id {
		t.Fatalf("next --mine offers orangutan wolf's question: %v", n)
	}
	a.Env["HUG_USER"] = "tester"
	// --all lists the answered one too, with its answer and no fix.
	_, out = runText(a, "requests", "--all")
	q1, _, _ := strings.Cut(out[strings.Index(out, id+" question 1 "):], id+" question 2 ")
	for _, want := range []string{"  receipt: answered (went to orangutan)\n", "  answered by orangutan, "} {
		if !strings.Contains(q1, want) || strings.Contains(q1, "fix:") {
			t.Fatalf("requests --all, question 1 lacks %q or has a fix:\n%s", want, q1)
		}
	}
	// wolf's next session gets question 2, with its check; not question 3,
	// answered before wolf came (an answered question is owed to nobody).
	execute(t, a, "ask", id, "--to", "wolf", "and the ceiling?", "--as", "antigravity")
	execute(t, a, "answer", id, "3", "never mind", "--as", "orangutan")
	<-acked // antigravity's session took that answer
	n := len(jc.messages())
	wolf := jc.session(t, "wolf", 3000, true)
	got, err := DeliverPending(context.Background(), jc.home, wolf, func(string) string { return "" })
	if err != nil || len(got) != 1 || got[0] != id+" question 2" {
		t.Fatalf("wolf's next session got %v (err %v)", got, err)
	}
	<-acked
	msgs = jc.messages()
	if len(msgs) != n+1 || !strings.HasPrefix(msgs[n], wolf+"\x00hug: antigravity asked you question 2 on "+id+" (Fix three reds), check 1 on board ") {
		t.Fatalf("wolf's session got %q", msgs[n:])
	}
}

// zkkkmf check 1: with questions to one agent on two tasks, hug task next
// offers the oldest first, whatever the tasks' order.
func TestNextOffersOldestQuestion(t *testing.T) {
	t.Parallel()
	a := app(t)
	a.JcodeHomes = []string{}
	execute(t, a, "init")
	older := execute(t, a, "new", "Older", "--goal", "g", "--purpose", "p", "--principle", "q", "--accept", "a")["task"].(Reply)["id"].(string)
	newer := execute(t, a, "new", "Newer", "--goal", "g", "--purpose", "p", "--principle", "q", "--accept", "a", "--top")["task"].(Reply)["id"].(string)
	execute(t, a, "ask", newer, "--to", "owl", "newer?", "--as", "kiwi")
	execute(t, a, "ask", older, "--to", "owl", "older?", "--as", "kiwi")
	// The older task's question was asked long ago (by hand: the minute
	// stamps of one test are the same).
	m, _ := globID(filepath.Join(a.Cwd, TaskDir), older)
	b, _ := os.ReadFile(m[0])
	stamped := regexp.MustCompile(`- \S+ question 1 by`).ReplaceAllString(string(b), "- 2000-01-01T00:00 question 1 by")
	if stamped == string(b) {
		t.Fatalf("no question head in:\n%s", b)
	}
	if err := os.WriteFile(m[0], []byte(stamped), 0o644); err != nil {
		t.Fatal(err)
	}
	r := execute(t, a, "next", "--as", "owl")
	if r["task"].(Reply)["id"] != older || r["next"] != "hug task show "+older+", answer question 1 by kiwi: hug task answer "+older+` 1 "the answer"` {
		t.Fatalf("next for owl: %v %v (want %s first; %s is on top)", r["task"].(Reply)["id"], r["next"], older, newer)
	}
}

// zkkkmf check 1 (crab 19:39Z, mutant req_sort): hug task requests is one
// list, oldest first across the board: requests and questions mixed by
// when they were written, not by task, nor requests before questions.
func TestRequestsListOldestFirstAcrossTasks(t *testing.T) {
	t.Parallel()
	a := app(t)
	a.JcodeHomes = []string{}
	execute(t, a, "init")
	one := execute(t, a, "new", "One", "--goal", "g", "--purpose", "p", "--principle", "q", "--accept", "a")["task"].(Reply)["id"].(string)
	two := execute(t, a, "new", "Two", "--goal", "g", "--purpose", "p", "--principle", "q", "--accept", "a")["task"].(Reply)["id"].(string)
	for _, id := range []string{one, two} {
		execute(t, a, "request", id, "request on "+id, "--as", "jhf")
		execute(t, a, "ask", id, "--to", "owl", "question on "+id+"?", "--as", "kiwi")
	}
	// The minute stamps of one test are the same: stamp them by hand so
	// that neither task order nor kind order is time order.
	stamp := func(id, item, at string) {
		t.Helper()
		m, _ := globID(filepath.Join(a.Cwd, TaskDir), id)
		b, _ := os.ReadFile(m[0])
		re := regexp.MustCompile(`(?m)^- \S+ ` + item + ` 1 by`)
		stamped := re.ReplaceAllString(string(b), "- "+at+" "+item+" 1 by")
		if stamped == string(b) {
			t.Fatalf("no %s head in:\n%s", item, b)
		}
		if err := os.WriteFile(m[0], []byte(stamped), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	stamp(one, "question", "2000-01-01T01:00")
	stamp(two, "request", "2000-01-01T02:00")
	stamp(one, "request", "2000-01-01T03:00")
	stamp(two, "question", "2000-01-01T04:00")
	want := []string{
		one + " question 1 by kiwi to owl, 2000-01-01 01:00",
		two + " request 1 by jhf, 2000-01-01 02:00",
		one + " request 1 by jhf, 2000-01-01 03:00",
		two + " question 1 by kiwi to owl, 2000-01-01 04:00",
	}
	code, out := runText(a, "requests")
	var heads []string
	for _, l := range strings.Split(out, "\n") {
		if strings.HasPrefix(l, one+" ") || strings.HasPrefix(l, two+" ") {
			head, _, _ := strings.Cut(l, ": ")
			heads = append(heads, head)
		}
	}
	if code != 0 || strings.Join(heads, "\n") != strings.Join(want, "\n") {
		t.Fatalf("requests order (exit %d):\n%s\nwant:\n%s\nout:\n%s", code, strings.Join(heads, "\n"), strings.Join(want, "\n"), out)
	}
	if r := execute(t, a, "requests"); r["next"] != "hug task show "+one+`, then: hug task answer `+one+` 1 "the answer"` {
		t.Fatalf("requests next: %v", r["next"])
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
	rabbit := jc.session(t, "rabbit", 2000, true)
	owl := jc.session(t, "owl", 2000, true)
	a, id := personBoard(t)
	a.JcodeHomes = []string{jc.at(t, a)}
	execute(t, a, "coordinator", "crab")
	r := execute(t, a, "ask", id, "--to", "jhf", "the colours?", "--as", "rabbit")
	if _, ok := r["receipt"]; ok || len(jc.messages()) != 0 {
		t.Fatalf("a question to a person was delivered: receipt %v, messages %q", r["receipt"], jc.messages())
	}
	if f := taskFile(t, a, id); strings.Contains(f, "question 1 delivered") || strings.Contains(f, "question 1 not delivered") {
		t.Fatalf("History:\n%s", f)
	}
	if _, out := runText(a, "requests"); !strings.Contains(out, "no open requests or questions\n") {
		t.Fatalf("requests lists a question to a person:\n%s", out)
	}
	// Nor a question an agent asks itself.
	if r = execute(t, a, "ask", id, "--to", "rabbit", "note to self?", "--as", "rabbit"); r["receipt"] != nil || len(jc.messages()) != 0 {
		t.Fatalf("a question to oneself was delivered: receipt %v, messages %q", r["receipt"], jc.messages())
	}
	// A person's question to an agent is delivered; its answer is not the
	// person's to get live (hug tui is theirs): the agent doing it hears.
	// owl works on this board (a board with [people] knows its agents).
	other := execute(t, a, "new", "Other", "--goal", "g", "--purpose", "p", "--principle", "q", "--accept", "a")["task"].(Reply)["id"].(string)
	execute(t, a, "take", other, "--as", "owl", "--model", "m")
	if r = execute(t, a, "ask", id, "--to", "owl", "which colours?", "--as", "jhf"); r["receipt"] != "pending, delivered to owl ("+owl+")" {
		t.Fatalf("jhf's question to owl: receipt %v", r["receipt"])
	}
	if r = execute(t, a, "answer", id, "3", "blue", "--as", "owl"); r["receipt"] != "pending, delivered to rabbit ("+rabbit+")" {
		t.Fatalf("owl's answer to jhf: receipt %v", r["receipt"])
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
	a.JcodeHomes = []string{jc.at(t, a)}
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
	// An asker who answers its own question is not told it.
	execute(t, a, "ask", id, "--to", "orangutan", "the gate?", "--as", "antigravity")
	jc.mu.Lock()
	jc.live[agy] = true
	jc.mu.Unlock()
	before = len(jc.messages())
	if r = execute(t, a, "answer", id, "found it myself", "--as", "antigravity"); strings.Contains(fmt.Sprint(r["receipt"]), "antigravity") || len(jc.messages()) != before+1 || !strings.HasPrefix(jc.messages()[before], orangutan+"\x00") {
		t.Fatalf("own answer: receipt %v, messages %q", r["receipt"], jc.messages()[before:])
	}
	// The coordinator asked, and is not live: filed for its next session,
	// not tried twice.
	execute(t, a, "ask", id, "--to", "antigravity", "status?", "--as", "orangutan")
	jc.mu.Lock()
	jc.live[orangutan] = false
	jc.mu.Unlock()
	if r = execute(t, a, "answer", id, "green", "--as", "antigravity"); r["receipt"] != "filed, not delivered: orangutan's jcode session "+orangutan+" is not live in a jcode daemon; it reaches orangutan's next session" {
		t.Fatalf("answer to the coordinator who asked: receipt %v", r["receipt"])
	}
	// Another coordinator, live, gets an answer its asker could not take,
	// as its own: "who asked", and act on it, not route it.
	crab := jc.session(t, "crab", 2000, true)
	execute(t, a, "coordinator", "crab")
	jc.mu.Lock()
	jc.live[agy] = false
	jc.mu.Unlock()
	execute(t, a, "ask", id, "--to", "orangutan", "last one?", "--as", "antigravity")
	reason := "antigravity's jcode session " + agy + " is not live in a jcode daemon"
	if r = execute(t, a, "answer", id, "yes", "--as", "orangutan"); r["receipt"] != "pending, delivered to crab ("+crab+"); not delivered live to antigravity, who asked: "+reason {
		t.Fatalf("answer via the coordinator: receipt %v", r["receipt"])
	}
	msgs = jc.messages()
	_, msg, _ = strings.Cut(msgs[len(msgs)-1], "\x00")
	if !strings.Contains(msg, "Not delivered live to antigravity, who asked ("+reason+"): it is yours alone;") || !strings.Contains(msg, "Act on it: hug task show "+id+"\n") {
		t.Fatalf("crab's message:\n%s", msg)
	}
}

// zkkkmf check 2, PiG: the asker runs in pig; the answer reaches its pig
// run through hug's PiG extension though it does not hold the task.
func TestAnswerReachesPigAsker(t *testing.T) {
	t.Parallel()
	a := app(t)
	pig := newFakePig(t, "piglet", a.Cwd, true) // in the board's repository (1kgdex)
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

// zkkkmf: an answer that names no asker (a question asked before hug
// recorded asked_by, by hand) goes as before: to the agent doing the
// task, not to a nameless asker and on to the coordinator.
func TestAnswerWithNoAskerGoesToDoer(t *testing.T) {
	t.Parallel()
	jc := newFakeJcode(t)
	naut := jc.session(t, "nautilus", 2000, true)
	jc.session(t, "crab", 2000, true)
	a := app(t)
	a.JcodeHomes = []string{jc.at(t, a)}
	execute(t, a, "init")
	execute(t, a, "coordinator", "crab")
	id := execute(t, a, "new", "Tags", "--goal", "g", "--purpose", "p", "--principle", "q", "--accept", "a")["task"].(Reply)["id"].(string)
	execute(t, a, "take", id, "--as", "nautilus", "--model", "m")
	execute(t, a, "ask", id, "--to", "jhf", "ok?", "--as", "nautilus")
	m, _ := globID(filepath.Join(a.Cwd, TaskDir), id)
	b, _ := os.ReadFile(m[0])
	old := regexp.MustCompile(`(?m)^asked_by: .*\n`).ReplaceAllString(string(b), "")
	old = regexp.MustCompile(`(?s)## Questions\n.*?\n## `).ReplaceAllString(old, "## ")
	if old == string(b) || strings.Contains(old, "asked_by") || strings.Contains(old, "## Questions") {
		t.Fatalf("could not make an old ask of:\n%s", b)
	}
	if err := os.WriteFile(m[0], []byte(old), 0o644); err != nil {
		t.Fatal(err)
	}
	r := execute(t, a, "answer", id, "yes", "--as", "jhf")
	if r["receipt"] != "pending, delivered to nautilus ("+naut+")" {
		t.Fatalf("receipt %v\n%s", r["receipt"], taskFile(t, a, id))
	}
}
