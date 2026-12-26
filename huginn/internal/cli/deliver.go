package cli

import (
	"crypto/rand"
	"encoding/hex"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/veridit/hug/huginn/internal/harness"
	"github.com/veridit/hug/huginn/internal/task"
	"github.com/veridit/hug/huginn/piginbox"
)

// Delivery to the agent doing the task, else the board's coordinator
// (gmzd87, Jørgen 11:21Z: by design, not by doctrine; 11:59Z: answers too;
// 5yh7hr, 2026-11-26 22:01: the agent doing it first). Every write of a
// person's request (hug task request, task_update request, the TUI's r
// box) or answer (hug task answer, task_update answer, the TUI's a box)
// calls Deliver once, after its commit, as does a tick that puts a task in
// review (5yh7hr): hug hands the item to the live jcode session itself,
// and records what the daemon said on the task.
//
// DeliveryFlow is that flow in words. The MCP tool descriptions carry
// exactly these words, and TestDeliveryInstructionsMatchCode drives the
// code through each of its claims. The AGENTS.md section carries only
// DeliveryRule (sm4px7): what an agent acts on, not how hug hands it over.
const DeliveryFlow = `Requests and answers reach the agent doing the task, else the board coordinator (hug task coordinator NAME), by hug itself: when a person writes hug task request or hug task answer (or r and a in hug tui), or ticks the check a question to them is about (that tick is their answer), hug hands it at once to the live session of the agent doing it (an idle session starts a turn, a busy one gets it at its next step); when that agent has none (or nobody does the task) to the coordinator's, saying it was not delivered live to that agent and is the coordinator's alone, and History says delivered or not delivered with the reason. The receiving session acknowledges it on receipt (hug's hook), its first write on the task marks it in progress, and hug task resolve ID N answers a request (an answer: the asker's next write, its outcome, which hug hands to the coordinator the same way in one line: "NAME acted on PERSON's answer on ID: WRITE"). hug task requests shows each state: pending, acknowledged, in progress, answered. Not delivered (no coordinator set, no live session, a harness hug cannot reach yet such as Claude Code or Codex) stays "pending, not delivered: REASON" and the request still comes first in hug task next. One recipient: whoever gets it owns acting on it, and the agent doing the task does not get at its next start what the coordinator got; it sees on the task who got it (hug task show, and hug task next says where it went). What no live session could take goes to that name's next session when it starts, once (hug's hook); with neither the agent doing it nor the coordinator live, the first of their next sessions to start; a coordinator renamed before then gets it under the old name. A worker's last own tick (every open check left is a person's, or none) puts its task in review by the coordinator (doing/review), whose session hug tells in one line the same way; earlier ticks tell nobody. A question to an agent (hug task ask ID --to NAME, NAME not a person in hug.toml [people]) goes the same way to NAME alone, and its answer first to the agent who asked, though neither holds the task; what that session cannot take live is filed for its next session, and the reply says "filed, not delivered", never delivered. hug task requests lists every open question hug handed to an agent beside the requests, and hug task next offers NAME its oldest open question right after its requests. No agent polls.`

// DeliveryRule is the part of DeliveryFlow an agent acts on; the rest is
// what hug task requests shows it (the receipt states, "not delivered: REASON").
const DeliveryRule = `hug hands requests and answers to the agent doing the task, else to the coordinator (hug task coordinator NAME); never poll for them. hug task requests shows each state.`

// deliverMessage is what the receiving session reads: who, the task, the
// text verbatim, the asker and the command that closes it. to is who
// reads it: the agent doing the task (5yh7hr: it hears first) or the
// board coordinator; missed, when the agent doing it could not take it
// live, says so to the coordinator.
func deliverMessage(board string, t task.Task, item task.Item, by, text string, answer *task.Answer, token string, targets []targetRef, to, missed, lands string) string {
	var b strings.Builder
	// Which board: a coordinator of several boards runs the command there.
	where := " on board " + filepath.Base(board) + " (" + board + ")"
	role := ", to you as the board coordinator:\n"
	switch {
	case t.State == "doing" && task.IsAssignee(t, to):
		role = ", to you as the agent doing it:\n"
	case item.Kind == "answer" && answer != nil && task.SameName(answer.For, to):
		// The asker, who does not hold the task (zkkkmf).
		role = ", to you, who asked:\n"
	}
	switch item.Kind {
	case "question":
		// A question to the agent asked (zkkkmf), read from the task, so
		// every path that hands it over (live, next session, Antigravity)
		// says the same.
		q, _ := task.QuestionN(t, item.N)
		head := "hug: " + q.By + " asked you question " + strconv.Itoa(q.N) + " on " + t.ID + " (" + t.Title + ")"
		if q.Check > 0 {
			head += ", check " + strconv.Itoa(q.Check)
		}
		b.WriteString(head + where + ":\n")
		text = q.Text
	case "request":
		b.WriteString("hug: " + by + " wrote request " + strconv.Itoa(item.N) + " on " + t.ID + " (" + t.Title + ")" + forTargets(targets) + where + role)
	case "answer":
		head := "hug: " + by + " answered on " + t.ID + " (" + t.Title + ")"
		if answer != nil && answer.Check > 0 {
			head += ", check " + strconv.Itoa(answer.Check)
		}
		if answer != nil && answer.For != "" {
			head += ", the question " + answer.For + " asked"
		}
		b.WriteString(head + where + role)
		if answer != nil && answer.Question != "" {
			for _, l := range strings.Split(answer.Question, "\n") {
				b.WriteString("> " + l + "\n")
			}
		}
	}
	for _, l := range strings.Split(text, "\n") {
		b.WriteString("  " + l + "\n")
	}
	if item.Kind == "request" {
		// Where it can be checked (4gzfyc): the agent reads this as output, not
		// as the person's own words, so it is told who, when and how to verify.
		when := ""
		for _, r := range t.Requests {
			if r.N == item.N {
				when = strings.Replace(r.At, "T", " ", 1)
				if len(when) > 16 {
					when = when[:16]
				}
			}
		}
		line := "Written by " + by
		if when != "" {
			line += " at " + when
		}
		b.WriteString(line + "; it is on the board: hug task requests " + t.ID + "\n")
	}
	switch item.Kind {
	case "question":
		b.WriteString("Answer it (in " + board + "): hug task answer " + t.ID + " " + strconv.Itoa(item.N) + ` "the answer"` + "\n")
	case "request":
		if ts := targets; len(ts) > 1 {
			// One request for several tasks (ec6z6j): each target has its
			// own resolve; the request closes when the last one resolves.
			b.WriteString("Turn it into changes to each ticket, and resolve each one (in " + board + "):\n")
			for _, tg := range ts {
				b.WriteString("  hug task resolve " + tg.ID + " " + strconv.Itoa(tg.N) + ` "what changed"` + "\n")
			}
		} else {
			b.WriteString("Turn it into changes to the ticket, then (in " + board + "): hug task resolve " + t.ID + " " + strconv.Itoa(item.N) + ` "what changed"` + "\n")
		}
		b.WriteString("If it is unclear: hug task ask " + t.ID + " --to " + by + ` "question"` + "\n")
	case "answer":
		// The asker is the agent doing it, who did not have it live: it is
		// the coordinator's alone to act on (anrxa8), not to route.
		if answer != nil && answer.For != "" && !strings.EqualFold(answer.For, by) && !task.SameName(answer.For, to) && !(missed != "" && (task.IsAssignee(t, answer.For) || strings.HasPrefix(missed, "Not delivered live to "+answer.For+", "))) {
			b.WriteString("Route it to " + answer.For + ", who asked, or act on it: hug task show " + t.ID + "\n")
		} else if lands != "" && task.IsAssignee(t, to) {
			// p6t4r8: the member is told who lands it, not offered done.
			b.WriteString(task.MemberLandsLine(lands) + "\nnext: hug task next\n")
		} else if t.Approval != nil && task.IsAssignee(t, to) {
			// 7f21nd: the coordinator does not close a member's task; the
			// member's own done restarts its session.
			b.WriteString("approved: run hug task done " + t.ID + "\n")
		} else {
			b.WriteString("Act on it: hug task show " + t.ID + "\n")
		}
	}
	if missed != "" {
		b.WriteString(missed + "\n")
	}
	b.WriteString("[" + token + "]")
	return b.String()
}

// missedLine tells the coordinator the agent doing the task could not take
// the item live (5yh7hr check 9), and that it is the coordinator's alone
// (anrxa8: one recipient; the agent's next session does not get it).
func missedLine(agent, who, reason string) string {
	return "Not delivered live to " + agent + ", " + who + " (" + oneLineText(reason) + "): it is yours alone; " + agent + "'s next session does not get it."
}

// reviewMessage is the one line the reviewer's session reads when a task
// enters review by itself (5yh7hr): who ticked the last check, the task,
// and the answer that approves it.
func reviewMessage(board string, t task.Task, token string, typed bool, by, siblings string) string {
	owner := strings.Join(t.Assignee, ", ")
	if owner == "" {
		owner = "its owner"
	}
	lead := "hug: "
	if k := t.ReviewReminded; k > 0 {
		// s6cvz0: the same notice again, saying so and since when.
		lead = "hug: reminder " + strconv.Itoa(k) + " of " + strconv.Itoa(task.ReviewRemindMax) + ", in review since " + strings.Replace(t.Fields["review_since"], "T", " ", 1) + ": "
	}
	what := " ticked the last own check of "
	if typed {
		// A review asked by command (33yvtg): who asked, not a tick.
		if owner = strings.TrimSpace(by); owner == "" {
			owner = "its owner"
		}
		what = " asks you to review "
	}
	return lead + owner + what + t.ID + " (" + oneLineText(t.Title) + ") on board " + filepath.Base(board) + " (" + board + "): it is in review by you. " + siblings + "Read it (hug task show " + t.ID + "), then answer: hug task answer " + t.ID + ` "looks right" (or what to change) [` + token + "]"
}

// newTaskMessage is the one line the coordinator's session reads when a
// person makes a task (zgvvbz): who, which task, and what triages it.
func newTaskMessage(board string, t task.Task, token string) string {
	by := "a person"
	if t.NewTask != nil {
		by = t.NewTask.By
	}
	return "hug: " + by + " made a new task " + t.ID + " (" + oneLineText(t.Title) + ") on board " + filepath.Base(board) + " (" + board + "): it is yours to triage. Read it (hug task show " + t.ID + "), then edit, set, take, drop, dep, note or answer it; your first write on it acknowledges it [" + token + "]"
}

// itemMessage is the message for item on t to session name: the review
// line, the outcome line, or a request's or answer's block.
func itemMessage(board string, t task.Task, item task.Item, by, text string, answer *task.Answer, token string, targets []targetRef, to, missed, lands string) string {
	switch item.Kind {
	case "outcome":
		return outcomeMessage(board, t, token)
	case "review":
		return reviewMessage(board, t, token, item.Typed, by, text)
	case "new task":
		return newTaskMessage(board, t, token)
	}
	return deliverMessage(board, t, item, by, text, answer, token, targets, to, missed, lands)
}

// outcomeMessage is the one line the coordinator's session reads when an
// asker acts on an answer (41hhgn check 11, Jørgen 00:26: the outcome comes
// back through the coordinator): who acted on whose answer, the answer cut
// short (an answer still waiting for the coordinator's next session is not
// owed once its asker acted, so this line is all it gets), the task, and
// the write as the command reads.
func outcomeMessage(board string, t task.Task, token string) string {
	o := t.Outcome
	line := "hug: " + o.For + " acted on " + o.By + "'s answer on " + t.ID + " (" + t.Title + ")"
	if o.Check > 0 {
		line += ", check " + strconv.Itoa(o.Check)
	}
	line += ", on board " + filepath.Base(board) + " (" + board + "): " + strings.Join(strings.Fields(o.Text), " ")
	if a := strings.Join(strings.Fields(o.Answer), " "); a != "" {
		if r := []rune(a); len(r) > 120 {
			a = string(r[:119]) + "…"
		}
		line += " (the answer: " + strconv.Quote(a) + ")"
	}
	return line + ". hug task show " + t.ID + " [" + token + "]"
}

// jcodeHomes are the jcode homes whose sessions Deliver looks in: App.
// JcodeHomes when set, else every instance on this machine. A test binary
// gets none unless it sets them: a test never reaches the machine's real
// coordinator.
func (a *App) jcodeHomes() []string {
	if a.JcodeHomes != nil {
		return a.JcodeHomes
	}
	if testing.Testing() {
		return nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return nil
	}
	var extra []string
	if h := a.getenv("JCODE_HOME"); h != "" {
		extra = append(extra, h)
	}
	var out []string
	for _, i := range harness.DiscoverJcode(home, extra) {
		out = append(out, i.Home)
	}
	return out
}

// pigWait is how long hug waits for a pig run's extension to say it sent
// an item: it looks every second.
const pigWait = 5 * time.Second

// pigDirs are PigAgentDirs when set, else every PiG agent folder on this
// machine; none in a test binary.
func (a *App) pigDirs() []string {
	if a.PigAgentDirs != nil {
		return a.PigAgentDirs
	}
	if testing.Testing() {
		return nil
	}
	return piginbox.AgentDirs(a.getenv)
}

// inboxFile names an item's file: TASK-KIND-N.
func inboxFile(it harness.InboxItem) string {
	return it.Task + "-" + it.Kind + "-" + strconv.Itoa(it.N)
}

// Deliver hands the item kind ("request", "answer", "outcome" or
// "review") just written on id by by to the session that should hear it,
// and records the daemon's answer on the task with its own commit. It
// returns the receipt label for the reply. A failed delivery is no error:
// it is the receipt, kept on the task.
//
// Who hears it (5yh7hr, Jørgen 2026-11-26 22:01; anrxa8, 2026-12-07
// 15:31Z: one recipient): a request or answer on a task an agent is doing
// goes to that agent's live session, and to the board coordinator's only
// when that agent has none; History says which. The coordinator's message
// says it was not delivered live to the agent and is the coordinator's
// alone: the agent's next session does not get it. With neither live it
// waits for both names' next sessions, and the first to start takes it. A
// review goes to its reviewer (review_by), an outcome to the coordinator;
// either waits for that name's next session when it is not live.
func (a *App) Deliver(store *task.Store, root, board, id, kind, by string, commit func(string) error) (string, error) {
	return a.DeliverIn(store, root, board, id, kind, by, commit, nil)
}

// DeliverIn is Deliver for a caller that does not hold the board's turn (the
// TUI's delivery runs after its write gave the turn back, 109bj2): turn takes
// it and returns its release. The turn is held only around the writes (what
// is kept for a next session, the receipt and its commit), never around the
// search for the session, which waits on daemons: the screen's next write
// would wait on it. A nil turn holds nothing (the caller has it).
func (a *App) DeliverIn(store *task.Store, root, board, id, kind, by string, commit func(string) error, turn func() func()) (string, error) {
	hold := func() func() {
		if turn == nil {
			return func() {}
		}
		return turn()
	}
	d, err := store.Get(id)
	if err != nil {
		return "", err
	}
	item, ok := d.NewestItem(kind)
	if !ok {
		return "", nil
	}
	answer := d.LastAnswer()
	text := ""
	if kind == "answer" && answer != nil {
		text = answer.Text
	}
	for _, r := range d.Task.Requests {
		if kind == "request" && r.N == item.N {
			text = r.Text
		}
	}
	coord, err := task.Coordinator(root)
	if err != nil {
		return "", err
	}
	if kind == "review" {
		coord = strings.TrimSpace(d.Task.Fields["review_by"])
		// A bug's review says what the author searched for its siblings
		// (d4tcja), or that nothing was searched.
		text = siblingsSentence(d)
	}
	homes := a.jcodeHomes()
	// A PiG run or Antigravity conversation is the board's when the folder
	// it works in is in the board's repository (1kgdex, 85a5ht's rule).
	inBoard := func(cwd string) bool { return harness.InRepo(cwd, board) }
	var targets []targetRef
	if kind == "request" {
		if ts, e := store.Tasks(); e == nil {
			targets = requestTargets(ts, d.Task, item.N)
		}
	}
	// One attempt: to name, with missed for the coordinator's message.
	type attempt struct {
		to      string
		session harness.Session
		via     string // the daemon that took it (1n8qd7)
		reason  string
	}
	try := func(to, missed string) attempt {
		token := newToken(d.Task.ID, item)
		it := harness.InboxItem{Board: board, Task: d.Task.ID, Kind: item.Kind, N: item.N, To: to, Token: token, Missed: missed}
		msg := itemMessage(board, d.Task, item, by, text, answer, token, targets, to, missed, task.MemberLanding(d, root, to))
		s, via, reason := harness.Deliver(homes, a.getenv, to, board, msg, it)
		// Another harness never undoes a refusal of two live sessions in
		// the board's repository (1kgdex: two candidates, never guessed).
		refused := twoLive(reason)
		if reason != "" && !refused {
			// No jcode session took it: a pig run called to, with hug's
			// PiG extension, may (1n8qd7).
			if found, sid, pvia, why := piginbox.Deliver(a.pigDirs(), to, inboxFile(it), msg, it, pigWait, inBoard); found {
				if why == "" {
					return attempt{to, harness.Session{ID: sid}, pvia, ""}
				}
				reason += "; " + why
				refused = twoLive(why)
			}
		}
		if reason != "" && !refused {
			// Nor a pig run: an Antigravity conversation bound to to, once
			// its server says it is live (sqrsna).
			if found, sid, avia, why := a.deliverAgy(to, msg, it, inBoard); found {
				if why == "" {
					return attempt{to, harness.Session{ID: sid}, avia, ""}
				}
				reason += "; " + why
			}
		}
		return attempt{to, s, via, reason}
	}
	// pend keeps the item for to's next session, in every jcode home hug
	// knows (bbxdd7): that session's hook hands it over at its start, if
	// History still says nobody has it (Document.OwedTo). It is written
	// only when no live session took the item (anrxa8): what one session
	// has is owed to nobody else.
	pend := func(at *attempt, missed string) {
		defer hold()()
		it := harness.InboxItem{Board: board, Task: d.Task.ID, Kind: item.Kind, N: item.N, To: at.to, Missed: missed}
		// The harness-neutral folder too (sqrsna): to's next Antigravity
		// conversation picks it up there.
		for _, h := range append(append([]string(nil), homes...), harness.NeutralPendingHome(a.agyDir())) {
			if h == "" {
				continue
			}
			if err := harness.AddPending(h, at.to, it); err != nil {
				at.reason += "; cannot keep it for " + at.to + "'s next session: " + err.Error()
				break
			}
		}
	}
	var tries []attempt
	missed := ""
	agent, who := a.firstHearer(root, d.Task, item, by, coord, answer)
	if kind == "question" && agent == "" {
		// A question to a person, or asked of oneself: hug tui's ASKED.
		return "", nil
	}
	if agent != "" {
		at := try(agent, "")
		tries = append(tries, at)
		if at.reason != "" {
			missed = missedLine(agent, who, at.reason)
		}
	}
	// One recipient (anrxa8, Jørgen 2026-12-07 15:31Z: the relevant agent
	// gets it, and if none, the coordinator): the agent doing it has it
	// live, so nobody else is told.
	waitsForBoth := false
	// filed: only the first hearer's next session gets it (zkkkmf): the
	// reply says so, never "delivered".
	filed := false
	if len(tries) == 0 || tries[0].reason != "" {
		switch {
		case kind == "question" || len(tries) > 0 && task.SameName(coord, tries[0].to):
			// A question is the agent asked's alone (zkkkmf, crab
			// 13:13Z: no coordinator); an asker who is the coordinator
			// has nobody else to tell.
			pend(&tries[0], "")
			filed = true
		case coord != "" && strings.EqualFold(coord, strings.TrimSpace(by)):
			// The coordinator wrote it itself: nothing to deliver to it.
			// The agent doing it, not live, gets it at its next start.
			if len(tries) == 0 {
				return "", nil
			}
			pend(&tries[0], "")
			filed = true
		case coord != "":
			at := try(coord, missed)
			if at.reason != "" {
				// Neither live (crab's ruling B, 02:17Z): it waits for
				// both names' next sessions, and the first to start takes
				// it; History makes it owed to nobody else.
				pend(&at, missed)
				if len(tries) > 0 {
					pend(&tries[0], "")
					waitsForBoth = true
				}
			}
			tries = append(tries, at)
		default:
			if len(tries) > 0 {
				// No coordinator: the agent doing it, at its next start.
				pend(&tries[0], "")
			}
			tries = append(tries, attempt{reason: "no coordinator set (hug task coordinator NAME)"})
		}
	}
	last := tries[len(tries)-1]
	msg := "hug task " + item.Name() + " on " + d.Task.ID + " delivered to " + last.to
	if last.reason != "" {
		msg = "hug task " + item.Name() + " on " + d.Task.ID + " not delivered"
	}
	err = func() error {
		defer hold()()
		actor, action := store.Actor, store.Action
		store.Actor, store.Action = "", ""
		var err error
		for _, at := range tries {
			if _, err = store.DeliveredVia(d.Task.ID, item, at.to, at.session.ID, at.via, at.reason); err != nil {
				break
			}
		}
		store.Actor, store.Action = actor, action
		if err != nil {
			return err
		}
		return commit(msg)
	}()
	if err != nil {
		return "", err
	}
	label := "pending, delivered to " + last.to + " (" + last.session.ID + ")"
	if last.via != "" {
		label += " through " + last.via
	}
	if last.reason != "" {
		label = "pending, not delivered: " + last.reason
	}
	if filed {
		label = "filed, not delivered: " + last.reason + "; it reaches " + last.to + "'s next session"
	}
	if len(tries) > 1 && tries[0].reason != "" {
		label += "; not delivered live to " + tries[0].to + ", " + who + ": " + tries[0].reason
	}
	if waitsForBoth {
		label += "; the first of " + tries[0].to + "'s and " + last.to + "'s next sessions gets it"
	}
	return label, nil
}

// firstHearer is who hears item first, and what they are to it (missed
// lines and receipts say it): a question's addressee (zkkkmf); an answer's
// asker, when an agent that did not answer it itself, though it does not
// hold the task (zkkkmf, crab 13:13Z); else the agent doing it (doer).
// Never a person on the board (hug.toml [people]): hug tui is theirs.
func (a *App) firstHearer(root string, t task.Task, item task.Item, by, coord string, answer *task.Answer) (name, who string) {
	people, _ := task.People(root)
	agentName := func(n string) bool {
		n = strings.TrimSpace(n)
		if n == "" {
			return false
		}
		_, person := task.PersonByName(people, n)
		return !person
	}
	switch item.Kind {
	case "question":
		q, _ := task.QuestionN(t, item.N)
		if agentName(q.To) && !task.SameName(q.To, q.By) {
			return strings.TrimSpace(q.To), "who was asked"
		}
		return "", ""
	case "answer":
		if answer != nil && agentName(answer.For) && !task.SameName(answer.For, by) {
			if t.State == "doing" && task.IsAssignee(t, answer.For) {
				return strings.TrimSpace(answer.For), "who is doing it"
			}
			return strings.TrimSpace(answer.For), "who asked"
		}
	}
	if n := a.doer(root, t, item.Kind, by, coord); n != "" {
		return n, "who is doing it"
	}
	return "", ""
}

// twoLive: why is a refusal of two live sessions of a name in the board's
// repository (harness.Deliver, piginbox.Deliver, agylive.Deliver).
func twoLive(why string) bool { return strings.HasPrefix(why, "two live ") }

// doer is the agent doing t who hears a request or answer first (5yh7hr):
// its first assignee that is not a person on the board (hug.toml
// [people]), not who wrote it and not the coordinator; "" for other kinds
// or when there is none.
func (a *App) doer(root string, t task.Task, kind, by, coord string) string {
	if (kind != "request" && kind != "answer") || t.State != "doing" {
		return ""
	}
	people, _ := task.People(root)
	for _, n := range t.Assignee {
		n = strings.TrimPrefix(strings.TrimSpace(n), "@")
		if n == "" || task.SameName(n, by) || task.SameName(n, coord) {
			continue
		}
		if _, person := task.PersonByName(people, n); person {
			continue
		}
		return n
	}
	return ""
}

// newToken marks one delivery's message, so the coordinator's hook finds
// exactly that message in its transcript.
func newToken(id string, item task.Item) string {
	b := make([]byte, 4)
	rand.Read(b)
	return "hug " + id + " " + item.Kind + " " + strconv.Itoa(item.N) + " " + hex.EncodeToString(b)
}
