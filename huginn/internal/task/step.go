package task

import (
	"os"
	"strconv"
	"strings"

	"github.com/veridit/hug/huginn/internal/land"
)

// The step due now (erv680, Jørgen 2026-11-26: "the system must tell you
// what to do when it is due, whatever the agent or its instructions").
// StepOf derives it from the task's state alone, nothing memorised: one
// step, for one role, with one command. The CLI's next: line, the MCP
// result's next and the board cue (huginn/board, muninn recall) all read
// it, so the three say the same thing. hug names the stage, never a
// project's procedure: how to ship comes from the project (hug.toml
// [board] ship, else its AGENTS.md).

// Step kinds, in the order a task's life meets them.
const (
	StepTake   = "take"   // todo: someone takes it
	StepChecks = "checks" // doing with no acceptance check: the owner writes them
	StepCheck  = "check"  // doing with an open check: the owner works and ticks it
	StepReview = "review" // in review: the reviewer answers
	StepDone   = "done"   // every check holds: the owner closes it, or hands it to the coordinator for review (5yh7hr)
	StepShip   = "ship"   // a reviewer approved: ship it, the project's way
	StepAnswer = "answer" // every check holds, a question is open: its answer comes first
	StepAmend  = "amend"  // every check holds, the latest review answer asked for changes (AMEND or BLOCK): the amend comes first (8f9j4d)
	StepAsk    = "ask"    // every open check is a person's and no question is open to them: ask them (fxd9xd)
	StepNone   = "next"   // done or dropped: the next task
)

// Step is what is due on a task now. For is who it is due for (an
// assignee, the reviewer, the coordinator); "" anyone. Next is the next:
// line, naming exactly one hug command; Cue is the board's line for For,
// ending in Next.
type Step struct {
	Kind string `json:"kind"`
	For  string `json:"for,omitempty"`
	Next string `json:"next"`
	Cue  string `json:"cue,omitempty"`
}

// StepConfig is what a step reads from the project's hug.toml: the
// [board] coordinator (who ships an approved task), the ship line (how)
// and [people] (whose check is a person's, for the ask step, fxd9xd).
type StepConfig struct {
	Coordinator, Ship string
	People            []Person
}

// StepConfigOf reads root's hug.toml [board] coordinator and ship, and
// [people].
func StepConfigOf(root string) StepConfig {
	if root == "" {
		return StepConfig{}
	}
	c, _ := Coordinator(root)
	s, _ := ShipLine(root)
	p, _ := People(root)
	return StepConfig{Coordinator: strings.TrimSpace(c), Ship: s, People: p}
}

// ShipLine is hug.toml [board] ship, or "" when unset (erv680 check 5):
// the project's own way to ship an approved task, in its words, e.g.
//
//	[board]
//	ship = "merge the branch to main"
//
// hug says it as written; it never names a procedure of its own.
func ShipLine(root string) (string, error) {
	b, e := os.ReadFile(configPath(root))
	if os.IsNotExist(e) {
		return "", nil
	}
	if e != nil {
		return "", e
	}
	in := false
	for _, line := range strings.Split(string(b), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if strings.HasPrefix(line, "[") {
			in = strings.TrimSpace(strings.Trim(line, "[]")) == "board"
			continue
		}
		if key, value, ok := strings.Cut(line, "="); in && ok && strings.TrimSpace(key) == "ship" {
			return strings.Join(strings.Fields(scalar(value)), " "), nil
		}
	}
	return "", nil
}

// ShipHow is how the ship step says to ship: the project's ship line, or
// its AGENTS.md.
func ShipHow(line string) string {
	if line = strings.TrimSpace(line); line != "" {
		return "as hug.toml says: " + line
	}
	return "as your AGENTS.md says"
}

// AcceptFix is the command that writes a task's first acceptance check.
func AcceptFix(id string) string { return "hug task set " + id + ` --accept "observable check"` }

// NextFor is the next: line for who: the step's own command when the
// step is who's, or due for anyone; "hug task next" when it waits on
// another role (a review, ship it): the owner does other work meanwhile,
// and never answers its own review. who "" is anyone.
func (s Step) NextFor(who string) string {
	if (s.Kind == StepReview || s.Kind == StepShip) && s.For != "" && strings.TrimSpace(who) != "" && !strings.EqualFold(strings.TrimSpace(who), s.For) {
		return "hug task next"
	}
	return s.Next
}

// StepAt is StepOf with root's hug.toml, read only when the step needs it
// (an approved task, or a doing task whose every check holds: review or
// done, 5yh7hr): every write's next: goes through here.
func StepAt(t Task, root string) Step {
	var c StepConfig
	if t.State == "doing" && len(t.Acceptance) > 0 {
		c = StepConfigOf(root)
	} else if t.Approval != nil {
		c = StepConfigOf(root)
	}
	return StepOf(t, c)
}

// allSettled: every acceptance check of t is ticked or struck.
func allSettled(t Task) bool {
	for _, a := range t.Acceptance {
		if !a.Settled() {
			return false
		}
	}
	return true
}

// StepOf is the step due on t now (see Step).
func StepOf(t Task, c StepConfig) Step {
	owner := ""
	if len(t.Assignee) > 0 {
		owner = t.Assignee[0]
	}
	title := oneLineShort(t.Title, 60)
	switch t.State {
	case "todo":
		return Step{Kind: StepTake, Next: "hug task take " + t.ID}
	case "doing":
	default:
		return Step{Kind: StepNone, Next: "hug task next"}
	}
	// A task taken with no acceptance check (erv680 check 1): its checks
	// are its work items (Jørgen 2026-11-26: one list), so they come
	// first; done would have nothing to hold.
	if len(t.Acceptance) == 0 {
		next := AcceptFix(t.ID)
		return Step{Kind: StepChecks, For: owner, Next: next,
			Cue: t.ID + " (" + title + ") has no acceptance checks: write them first, one observable check each, they are its work items. " + next}
	}
	// In review the reviewer's answer is due, whatever is open: the owner
	// asked for it (6w0gve).
	if ownHolds(t, "review") {
		by := strings.TrimSpace(t.Fields["review_by"])
		next := "hug task answer " + t.ID + ` "looks right"`
		who := owner
		if who == "" {
			who = "its owner"
		}
		return Step{Kind: StepReview, For: by, Next: next,
			Cue: who + " asks you to review " + t.ID + " (" + title + "): read it, then answer looks right, or what to change: " + next}
	}
	// Approved and not on main (stage landing, ywbp42): the coordinator lands
	// it, and done would refuse (8svjjp). The decision is task.Stage's
	// (Landing is set), not a second rule: an "APPROVE SHA" answer is no
	// Approval here, and still lands. Before the ask step: a check that is
	// a person's waits for the release, so it cannot hold the land back; a
	// check of the owner's own still comes first.
	if t.Stage == "landing" || t.Landing != "" {
		_, personsOnly := firstPersonCheck(t, c.People)
		if allSettled(t) || personsOnly {
			who := c.Coordinator
			if who == "" {
				who = owner
			}
			next := "hug land " + t.ID + " --model MODEL"
			return Step{Kind: StepShip, For: who, Next: next,
				Cue: t.ID + " (" + title + ") is approved and not on main yet: " + next}
		}
	}
	// Every open check a person's (a [people] name, personChecks) and no
	// question open to them (fxd9xd check 8; hya1st and 32ym01 sat 13
	// days that way): ask them. An open check of the owner's own comes
	// first (crab's ruling Q3).
	if q, ok := personCheck(t, c.People); ok {
		next := PersonWait{For: q.For, What: q.What, Check: q.Check}.AskCommand(t.ID)
		return Step{Kind: StepAsk, For: owner, Next: next,
			Cue: "check " + itoa(q.Check) + " of " + t.ID + " (" + title + ") is " + q.For + "'s and nobody asked: " + next}
	}
	for n, a := range t.Acceptance {
		if !a.Settled() {
			return Step{Kind: StepCheck, For: owner, Next: "hug task check " + t.ID + " " + itoa(n+1)}
		}
	}
	// Every check holds but a question is open (72n8m4): done would
	// refuse, so the next thing is other work while the answer comes.
	if HasOpenQuestion(t) {
		return Step{Kind: StepAnswer, Next: "hug task next"}
	}
	// The latest review answer asked for changes (8f9j4d): every check holds
	// and still the task is not done. The owner changes what it asks, then
	// asks for review again.
	if a := t.Amend; a != nil {
		next := "hug task review " + t.ID + " --by " + a.By
		return Step{Kind: StepAmend, For: owner, Next: next,
			Cue: a.By + " answered " + a.Verdict() + " on " + t.ID + " (" + title + "): change what it asks, then ask for review again: " + next}
	}
	// A reviewer approved (erv680 check 5): the stage is ship it, the
	// project's way, by the coordinator (else the owner). Once it has
	// shipped the task closes; a project whose ship closes nothing closes
	// it by hand.
	if a := t.Approval; a != nil && (t.Stage == "" || t.Stage == "active") {
		who := c.Coordinator
		if who == "" {
			who = owner
		}
		next := "ship it, " + ShipHow(c.Ship) + "; once it has shipped: hug task done " + t.ID
		return Step{Kind: StepShip, For: who, Next: next,
			Cue: a.By + " approved " + t.ID + " (" + title + "): " + next}
	}
	// Every check holds and no reviewer approved (5yh7hr): on a board with
	// a coordinator who is not the owner, the task goes to review, not to
	// done. The owner's last tick does that by itself (StartReview); this
	// is the step when no tick did (a review that asked for changes, a
	// check struck last): hand it to the coordinator.
	if c.Coordinator != "" && owner != "" && t.Approval == nil && !IsAssignee(t, c.Coordinator) {
		next := "hug task review " + t.ID + " --by " + c.Coordinator
		return Step{Kind: StepDone, For: owner, Next: next,
			Cue: "every check of " + t.ID + " holds (" + title + "). Hand it to " + c.Coordinator + " for review: " + next}
	}
	next := "hug task done " + t.ID
	return Step{Kind: StepDone, For: owner, Next: next,
		Cue: "every check of " + t.ID + " holds (" + title + "). Close it: " + next}
}

// Approval is a reviewer's answer that approves the task (erv680): the
// newest review answer, when it says so, with nothing since that sends the
// task back (a new review, back to todo).
type Approval struct {
	By   string `json:"by"`
	At   string `json:"at"`
	Text string `json:"text"`
}

// Amend is the newest review answer when it asks for changes (8f9j4d): its
// first word is AMEND or BLOCK, case aside. It stands until a new review
// request or a later review answer; a give-back does not end it.
type Amend struct {
	By   string `json:"by"`
	At   string `json:"at"`
	Text string `json:"text"`
}

// Verdict is the answer's first word, upper case: AMEND or BLOCK.
func (a Amend) Verdict() string { return verdictWord(a.Text) }

// verdictWord is the first word of a review answer, upper case, without
// the punctuation that ends it ("AMEND:", "block,").
func verdictWord(text string) string {
	f := strings.Fields(text)
	if len(f) == 0 {
		return ""
	}
	return strings.ToUpper(strings.TrimRight(f[0], ",.:;!-"))
}

// asksChanges reports whether a review answer starts with AMEND or BLOCK.
func asksChanges(text string) bool {
	v := verdictWord(text)
	return v == "AMEND" || v == "BLOCK"
}

// approvalWords are the clauses of a review answer that approve it
// ("looks right", the answer hug task review's help names). An answer
// approves only when every clause is one of them: anything more ("looks
// right, but rename X", "ok. one thing: ...") is what to change, so a
// change request never reads as ship it.
var approvalWords = map[string]bool{"looks right": true, "looks good": true, "approved": true, "approve": true, "lgtm": true, "ok": true, "okay": true, "yes": true, "ship it": true}

var clauseBreak = lazy(`[,.;:!\n]+`)

// Approves reports whether a review answer approves: it has a clause, and
// every clause, case and spaces aside, is one of approvalWords.
func Approves(text string) bool {
	seen := false
	for _, c := range clauseBreak().Split(text, -1) {
		c = strings.Join(strings.Fields(strings.ToLower(c)), " ")
		if c == "" {
			continue
		}
		if !approvalWords[c] {
			return false
		}
		seen = true
	}
	return seen
}

// moveLine is a History move: "- STAMP FROM -> TO ...".
var moveLine = lazy(`^- \S+ [a-z]+(?:/[a-z]+)? -> ([a-z]+)(?:/([a-z]+))?\b`)

// readApproval is the approval History holds now, or nil.
func readApproval(history []string) *Approval {
	a, _ := readVerdict(history)
	return a
}

// readAmend is the request for changes History holds now, or nil.
func readAmend(history []string) *Amend {
	_, m := readVerdict(history)
	return m
}

// readVerdict reads the newest review answer: an approval, a request for
// changes (8f9j4d), or neither; a new review or the task given back ends
// either.
func readVerdict(history []string) (*Approval, *Amend) {
	a, m, _, _ := readVerdictSHA(history)
	return a, m
}

// readVerdictSHA is readVerdict, and the SHA the newest review answer
// approves with ("APPROVE SHA", land.ApprovedSHA: the parser hug land
// reads), "" when that answer names none or is not an approval; it ends
// where the approval does (kwfnsj).
func readVerdictSHA(history []string) (*Approval, *Amend, string, *Approval) {
	var cur, shaBy *Approval
	var amend *Amend
	var sha string
	for i := 0; i < len(history); i++ {
		line := strings.TrimRight(history[i], "\r\n")
		if m := answeredHead().FindStringSubmatch(line); m != nil {
			// The question's lines ("> ") come first, then the answer's, as
			// scanAnswers reads them.
			var text []string
			for i+1 < len(history) && strings.HasPrefix(history[i+1], "  ") {
				i++
				l := strings.TrimRight(history[i], "\r\n")[2:]
				if len(text) == 0 && (l == ">" || strings.HasPrefix(l, "> ")) {
					continue
				}
				text = append(text, l)
			}
			if m[2] == "review" {
				cur, amend, sha, shaBy = nil, nil, "", nil
				t := strings.Join(text, "\n")
				if Approves(t) {
					cur = &Approval{By: m[4], At: m[1], Text: t}
				} else if asksChanges(t) {
					amend = &Amend{By: m[4], At: m[1], Text: t}
				}
				sha = approvedSHA(t)
				if sha != "" {
					shaBy = &Approval{By: m[4], At: m[1], Text: t}
				}
			}
			continue
		}
		if m := answeredLine().FindStringSubmatch(line); m != nil {
			if m[2] == "review" {
				cur, amend, sha, shaBy = nil, nil, "", nil
				a, e := strconv.Unquote(m[4])
				if e == nil && Approves(a) {
					cur = &Approval{By: m[5], At: m[1], Text: a}
				} else if e == nil && asksChanges(a) {
					amend = &Amend{By: m[5], At: m[1], Text: a}
				}
				if e == nil {
					sha = approvedSHA(a)
					if sha != "" {
						shaBy = &Approval{By: m[5], At: m[1], Text: a}
					}
				}
			}
			continue
		}
		if strings.HasSuffix(line, ParkedReviewLine) {
			cur, sha, shaBy, amend = nil, "", nil, nil
		}
		// A new review, or the task given back, ends the approval.
		if m := moveLine().FindStringSubmatch(line); m != nil && (m[2] == "review" || m[1] == "todo") {
			cur, sha, shaBy = nil, "", nil
			// A give-back does not end an amend (crab's AMEND 2026-12-19):
			// the next mechanic still owes it. Only a new review request or
			// a later review answer does.
			if m[2] == "review" {
				amend = nil
			}
		}
	}
	return cur, amend, sha, shaBy
}

// approvedSHA is the SHA text approves with, "" when it is no approval or
// names none.
func approvedSHA(text string) string {
	sha, _ := land.ApprovedSHA(text)
	return sha
}

// replayedNote is the step line hug land writes when it replays an approved
// tip onto main: "hug land (crab): step: replayed APPROVED as REPLAY onto
// ...". The note that says the work is on main names REPLAY, not APPROVED.
var replayedNote = lazy(`(?m)^hug land(?: \([^)]*\))?: step: replayed ([0-9a-f]{7,40}) as ([0-9a-f]{7,40})\b`)

// landingOf is sha, the SHA the newest review answer approves with, when
// no land note in notes names it: the work is approved and waits for its
// coordinator to land it (kwfnsj). "" when sha is, or a note lands it.
// Board only: no git. A land note names the commit on main, which is the
// replay of the approved tip, so the replayed step line (naming the
// approved tip) links the two; a hand-written "landed SHA" names the tip.
func landingOf(sha, notes string) string {
	if sha == "" {
		return ""
	}
	named := []string{sha}
	for _, m := range replayedNote().FindAllStringSubmatch(notes, -1) {
		if strings.HasPrefix(sha, m[1]) || strings.HasPrefix(m[1], sha) {
			named = append(named, m[2])
		}
	}
	for _, re := range landedNotes {
		for _, m := range re().FindAllStringSubmatch(notes, -1) {
			for _, n := range named {
				if strings.HasPrefix(n, m[1]) || strings.HasPrefix(m[1], n) {
					return ""
				}
			}
		}
	}
	return sha
}
