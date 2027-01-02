package task

import (
	"strconv"
	"strings"
)

// After a release (yf39ya check 3, Jørgen 2026-11-18: "things that have
// shipped have a validation failure, so they show up in lint"): a shipped
// task whose every open check is a person's (the agxqax reading: "Jørgen
// confirms on his board after release") is asked of that person, one check
// at a time, through the public Ask, so it shows in their ASKED instead of
// as shipped-not-done. Their tick answers it (qsqhpe); AfterAnswer then asks
// the next such check or, when every check and child holds, closes the
// task. A text answer closes nothing: it may say the work is broken. The
// ask code itself is not touched (q2adr8 owns it).

// personCheck is personChecks for the ask step (fxd9xd check 8): a doing
// task, any stage, whose every open check is a person's and no question
// is open on it.
func personCheck(t Task, people []Person) (Question, bool) {
	if t.State != "doing" || len(people) == 0 || HasOpenQuestion(t) {
		return Question{}, false
	}
	return firstPersonCheck(t, people)
}

// personChecks returns, for a doing task (active or waiting) whose every
// open check addresses a person on the board, the first such check and who
// it is for. ok is false when any open check is not a person's, or none is
// open.
func personChecks(t Task, people []Person) (q Question, ok bool) {
	if t.State != "doing" || (t.Stage != "active" && t.Stage != "waiting") {
		return Question{}, false
	}
	return firstPersonCheck(t, people)
}

// firstPersonCheck is the first open check of t and its person, when every
// open check addresses a person on the board.
func firstPersonCheck(t Task, people []Person) (q Question, ok bool) {
	for i, a := range t.Acceptance {
		if a.Settled() {
			continue
		}
		if m := CheckMark(a.Text); m != "" {
			// 0bye3z: the mark decides: an assignee's is own work, so the
			// task is not waiting on another party; any other is asked as named.
			if IsAssignee(t, m) {
				return Question{}, false
			}
			// 8ae6df: a mark that names no person on the board names an
			// agent: the check stays that agent's own, never asked.
			// (A board that names no people cannot tell: the mark stands.)
			who := m
			if p, ok := PersonMatch(people, m); ok {
				who = p.Short
			} else if len(people) > 0 {
				return Question{}, false
			}
			if q.For == "" {
				q = Question{What: strings.TrimSpace(a.Text), For: who, Check: i + 1}
			}
			continue
		}
		w, is := AddressesPerson(people, a.Text, len(t.Acceptance))
		if !is {
			return Question{}, false
		}
		if q.For == "" {
			q = Question{What: strings.TrimSpace(a.Text), For: w.For, Check: i + 1}
		}
	}
	return q, q.For != ""
}

// askAfterRelease asks the person of id's first person check, when every
// open check is a person's (the release's shipped note was just written).
// The asker is the board's coordinator, else the owner.
func (s *Store) askAfterRelease(id string) (Question, bool, error) {
	people, e := People(s.Root)
	if e != nil || len(people) == 0 {
		return Question{}, false, nil
	}
	d, _, e := s.load(id)
	if e != nil {
		return Question{}, false, nil
	}
	q, ok := personChecks(d.Task, people)
	if !ok {
		return Question{}, false, nil
	}
	by, _ := Coordinator(s.Root)
	// 8ae6df: the person is asked with a question written before the
	// release (a note "question for check N: ..."); without one the
	// coordinator is asked to write it, never the person the raw check.
	if w, who := preparedQuestion(d, q.Check); w != "" {
		q.What = w
		if who != "" {
			q.For = who
		}
	} else {
		if by == "" {
			return Question{}, false, nil // shipped-not-done stands and says why
		}
		who := q.For
		raw := q.What
		after := ""
		if releaseOf(d) == "" {
			after = " --after-release" // not shipped yet: the release asks it
		}
		q = Question{For: by, Check: q.Check, What: "check " + strconv.Itoa(q.Check) + " of " + id + " is " + who + "'s, and no question is written for " + who + " yet: " + raw +
			"\nWrite it as steps " + who + " can follow (which command, what to press, what to see), then ask it: hug task ask " + id + " --to " + who + " --check " + strconv.Itoa(q.Check) + after + " \"QUESTION\""}
		by = ""
		if len(d.Task.Assignee) > 0 {
			by = d.Task.Assignee[0]
		}
		if by == "" || strings.EqualFold(by, q.For) {
			by = "hug"
		}
	}
	if by == "" && len(d.Task.Assignee) > 0 {
		by = d.Task.Assignee[0]
	}
	if _, e := s.Ask(id, q, by); e != nil {
		return Question{}, false, nil // refused: shipped-not-done stands and says why
	}
	return q, true, nil
}

// preparedQuestion is the question written for check n before the release:
// the note "question for check N[ to WHO]: TEXT", its later lines indented.
// The newest such note wins; "" for none. who is the person it names, "" when
// the note names none.
func preparedQuestion(d *Document, n int) (text, who string) {
	for _, b := range preparedBlocks(d.SectionText("Notes")) {
		if b.check == n && b.text != "" {
			text, who = b.text, b.who
		}
	}
	return text, who
}

type preparedBlock struct {
	check      int
	who, text  string
	start, end int // the lines of the note, end exclusive
}

var preparedHead = lazy(`^question for check (\d+)(?: to (\S+))?:(.*)$`)

func preparedBlocks(notes string) []preparedBlock {
	lines := strings.Split(notes, "\n")
	var out []preparedBlock
	for i := 0; i < len(lines); i++ {
		m := preparedHead().FindStringSubmatch(strings.TrimSpace(lines[i]))
		if m == nil {
			continue
		}
		n, _ := strconv.Atoi(m[1])
		text := []string{strings.TrimSpace(m[3])}
		j := i + 1
		for j < len(lines) && (strings.TrimSpace(lines[j]) == "" || strings.HasPrefix(lines[j], " ")) {
			text = append(text, strings.TrimSpace(lines[j]))
			j++
		}
		out = append(out, preparedBlock{check: n, who: m[2], text: strings.TrimSpace(strings.Join(text, "\n")), start: i, end: j})
		i = j - 1
	}
	return out
}

// AskAfterRelease writes the question for check q.Check to be asked of q.For
// when the release that ships the task is installed (8ae6df): a note, no
// stage moves. It goes through ask's checks; a second one for the same check
// replaces the first.
func (s *Store) AskAfterRelease(ref string, q Question) (Result, error) {
	d, _, e := s.load(ref)
	if e != nil {
		return Result{}, e
	}
	id := d.Task.ID
	if q.Check == 0 {
		return Result{}, usageErr(id, "--after-release needs the check the question is about: --check N", "hug task ask "+id+" --to NAME --check N --after-release "+shq(oneLineFix(q.What)))
	}
	what, who, check, _, e := s.askable(d, q)
	if e != nil {
		return Result{}, e
	}
	lines := strings.Split(d.SectionText("Notes"), "\n")
	var kept []string
	cut := map[int]bool{}
	for _, b := range preparedBlocks(d.SectionText("Notes")) {
		if b.check == q.Check {
			for i := b.start; i < b.end; i++ {
				cut[i] = true
			}
		}
	}
	for i, l := range lines {
		if !cut[i] {
			kept = append(kept, l)
		}
	}
	if len(cut) > 0 {
		d.SetSection("Notes", strings.Join(kept, "\n"))
	}
	text := strings.ReplaceAll(what, "\n", "\n  ")
	d.Note("question for check " + check + " to " + who + ": " + text)
	r, e := s.finish(d, true)
	if e != nil {
		return r, e
	}
	r.Said = "asked after the release that ships it: " + who + " gets check " + check + " with this text once the release is installed"
	return r, nil
}

// installed reports whether the hug that runs has the release tag: its
// version is at least tag. A version that is not vX.Y.Z (a dev build, none)
// cannot tell, and counts as installed.
func (s *Store) installed(tag string) bool {
	have, ok1 := versionNumbers(s.Installed)
	want, ok2 := versionNumbers(tag)
	if !ok1 || !ok2 {
		return true
	}
	for i := range want {
		if have[i] != want[i] {
			return have[i] > want[i]
		}
	}
	return true
}

func versionNumbers(v string) (n [3]int, ok bool) {
	parts := strings.Split(strings.TrimPrefix(v, "v"), ".")
	if !strings.HasPrefix(v, "v") || len(parts) != 3 {
		return n, false
	}
	for i, p := range parts {
		x, e := strconv.Atoi(p)
		if e != nil {
			return n, false
		}
		n[i] = x
	}
	return n, true
}

// waitsForInstall is the note written when a release finds a person's check
// and the installed hug is older than the release; AskOwed reads it.
var waitsForInstall = lazy(`(?m)^after (v\S+): check (\d+) waits for the installed version`)

// AskOwed asks the person checks a release left waiting for the installed
// version (8ae6df), now that this hug has it. Once per release: the note it
// writes ends the wait. It returns the ids asked.
func (s *Store) AskOwed() ([]string, error) {
	ts, e := s.Tasks()
	if e != nil {
		return nil, e
	}
	var asked []string
	for _, t := range ts {
		if t.State != "doing" || t.Stage != "active" {
			continue
		}
		d, _, e := s.load(t.ID)
		if e != nil {
			continue
		}
		m := waitsForInstall().FindAllStringSubmatch(d.SectionText("Notes"), -1)
		if len(m) == 0 {
			continue
		}
		tag := m[len(m)-1][1]
		if hasNote(d, "after "+tag+": asked ") || !s.installed(tag) {
			continue
		}
		q, ok, e := s.askAfterRelease(t.ID)
		if e != nil {
			return asked, e
		}
		if !ok {
			continue
		}
		d, _, e = s.load(t.ID)
		if e != nil {
			continue
		}
		d.Note("after " + tag + ": asked " + q.For + " about check " + strconv.Itoa(q.Check))
		if _, e := s.finish(d, true); e != nil {
			return asked, e
		}
		asked = append(asked, t.ID)
	}
	return asked, nil
}

// releaseOf is the release a task's newest shipped note names ("" none).
func releaseOf(d *Document) string {
	m := shippedLine().FindAllStringSubmatch(d.SectionText("Notes"), -1)
	if len(m) == 0 {
		return ""
	}
	return m[len(m)-1][1]
}

// AfterAnswer runs after a write that answered a task's question by
// ticking check n (Result.Answered from CheckWith; the CLI check, MCP check
// and the TUI's Space all call it). On a shipped task it asks the next
// person check, or closes the task when every check and child holds and
// done goes through. who is the person who ticked. It reports what it did
// ("" for nothing).
func (s *Store) AfterAnswer(id string, n int, who string) (string, error) {
	d, ts, e := s.load(id)
	if e != nil {
		return "", nil
	}
	tag := releaseOf(d)
	if tag == "" || d.Task.State != "doing" {
		return "", nil
	}
	for _, a := range d.Task.Acceptance {
		if !a.Settled() {
			if q, ok, e := s.askAfterRelease(id); e != nil || !ok {
				return "", e
			} else {
				return "asked " + q.For + " about check " + strconv.Itoa(q.Check), nil
			}
		}
	}
	if len(OpenChildren(d.Task, ts)) > 0 || len(Blocked(d.Task, ts)) > 0 || len(Unmet(d.Task, ts, true)) > 0 {
		return "", nil
	}
	if _, e := s.transitionWhy(id, "done", ""); e != nil {
		return "", nil // refused: lint says why
	}
	if e := s.releaseDone(id, tag, AnswerDoneLine(who, n, tag)); e != nil {
		return "", e
	}
	return "done", nil
}

// AnswerDoneLine is the History reason when a person's tick closes a
// shipped task (crab 19:59).
func AnswerDoneLine(who string, n int, tag string) string {
	return "done after " + who + " ticked check " + strconv.Itoa(n) + " (release " + tag + ")"
}

// After a release, the open check that is not a person's (yf39ya check 8,
// x8zzzn c3 and ynh84t c4 on 2026-11-20: crab's own checks, open after the
// release, left as shipped-not-done): the release step hands it to the
// task's owner as active work, with a note naming the release, the check
// and the owner. The task stays doing/active; lint reads the note and asks
// nothing (doing-idle still asks if nobody works it). The owner's tick of
// the check runs the step again (AfterTick): the next person check is
// asked, or the task closes when every check holds.

// handedOnLine is the note handOn writes: "handed on after v0.7.87: check 3
// open, crab's active work".
var handedOnLine = lazy(`(?m)^handed on after (\S+): check (\d+) open, `)

// HandedOnNote is that note.
func HandedOnNote(tag string, n int, owner string) string {
	return "handed on after " + tag + ": check " + strconv.Itoa(n) + " open, " + owner + "'s active work"
}

// handedOn reports whether notes hand the task on after tag.
func handedOn(notes, tag string) bool {
	for _, m := range handedOnLine().FindAllStringSubmatch(notes, -1) {
		if m[1] == tag {
			return true
		}
	}
	return false
}

// newestShipped is the release the newest shipped note in notes names.
func newestShipped(notes string) string {
	m := shippedLine().FindAllStringSubmatch(notes, -1)
	if len(m) == 0 {
		return ""
	}
	return m[len(m)-1][1]
}

// handOn hands id, shipped in tag, to its owner (the assignee, else the
// board's coordinator): a doing/active task with an open check that is
// not a person's. It returns the check and the owner, n 0 for nothing
// done. Once per tag.
func (s *Store) handOn(id, tag string) (n int, owner string, err error) {
	d, _, e := s.load(id)
	if e != nil || d.Task.State != "doing" || d.Task.Stage != "active" || handedOn(d.SectionText("Notes"), tag) {
		return 0, "", nil
	}
	people, _ := People(s.Root)
	for i, a := range d.Task.Acceptance {
		if a.Settled() {
			continue
		}
		if _, is := AddressesPerson(people, a.Text, len(d.Task.Acceptance)); !is {
			n = i + 1
			break
		}
	}
	if n == 0 {
		return 0, "", nil
	}
	if len(d.Task.Assignee) > 0 {
		owner = strings.Join(d.Task.Assignee, ", ")
	} else if owner, _ = Coordinator(s.Root); owner == "" {
		return 0, "", nil
	}
	d.Note(HandedOnNote(tag, n, owner))
	if _, e := s.finish(d, true); e != nil {
		return 0, "", e
	}
	return n, owner, nil
}

// afterShipped is the release step for id, shipped in tag, run when the
// release names it, and again when what held it back goes (a dependency
// done, yf39ya check 9): close it when every check holds, else ask the
// person when every open check is theirs, else hand the open check to its
// owner. It reports what it did ("" nothing) and the fix that undoes it.
func (s *Store) afterShipped(id, tag string) (did, fix string, err error) {
	closed, e := s.closeShipped(id, tag)
	if e != nil {
		return "", "", e
	}
	if closed {
		return "done (every check holds)", "hug task set " + id + " --state todo", nil
	}
	if !s.installed(tag) {
		if people, _ := People(s.Root); len(people) > 0 {
			if d, _, e := s.load(id); e == nil {
				if q, ok := personChecks(d.Task, people); ok {
					if !hasNote(d, "after "+tag+": check ") {
						d.Note("after " + tag + ": check " + strconv.Itoa(q.Check) + " waits for the installed version")
						if _, e := s.finish(d, true); e != nil {
							return "", "", e
						}
					}
					return "check " + strconv.Itoa(q.Check) + " is asked once hug " + tag + " is installed", "", nil
				}
			}
		}
	}
	if q, ok, e := s.askAfterRelease(id); e != nil {
		return "", "", e
	} else if ok {
		return "asked " + q.For + " about check " + strconv.Itoa(q.Check), "hug task resume " + id, nil
	}
	n, owner, e := s.handOn(id, tag)
	if e != nil || n == 0 {
		return "", "", e
	}
	return "handed on: check " + strconv.Itoa(n) + " open, " + owner + "'s active work", "hug task check " + id + " " + strconv.Itoa(n), nil
}

// AfterTick runs after a tick of check n on id by who (the CLI and MCP
// check, the TUI's Space). answered: the tick answered a question asked of
// who (qsqhpe). On a shipped doing task, after an answer or on a task the
// release handed on (yf39ya check 8: the owner's tick ends the work it was
// handed), it asks the next person check or closes the task when every
// check and child holds (AfterAnswer). It reports what it did.
func (s *Store) AfterTick(id string, n int, who string, answered bool) (string, error) {
	if !answered {
		d, _, e := s.load(id)
		if e != nil {
			return "", nil
		}
		notes := d.SectionText("Notes")
		if tag := newestShipped(notes); tag == "" || !handedOn(notes, tag) {
			return "", nil
		}
	}
	return s.AfterAnswer(id, n, who)
}

// LandWaitOn is what a landed task waits on when only a person's checks
// are open and the repository releases (z31v58): the wait the release's
// shipped note ends (afterShipped asks the person then).
const LandWaitOn = "the next release"

// AfterLand is the step after hug land put id's work on main (z31v58): the
// task leaves IN PROGRESS when nobody has work left on it. Only a doing/
// active task is moved, by what its open checks are:
//   - only a person's: it waits on LandWaitOn when the repository releases
//     (releases: it has a v* tag, as deduce reads them), else the person is
//     asked at once, since no release will come to ask them;
//   - one that is the owner's own: it stays active, and the line names it;
//   - none: left alone, done is the owner's step.
//
// It returns the line to print ("" nothing to say).
func (s *Store) AfterLand(id string, releases bool) (string, error) {
	d, _, e := s.load(id)
	if e != nil || d.Task.State != "doing" || d.Task.Stage != "active" {
		return "", nil
	}
	people, _ := People(s.Root)
	for i, a := range d.Task.Acceptance {
		if a.Settled() || isPersonCheck(d.Task, people, i, a.Text) {
			continue
		}
		return "check " + strconv.Itoa(i+1) + " is open and stays " + ownerOf(d.Task) + "'s active work", nil
	}
	q, ok := firstPersonCheck(d.Task, people)
	if !ok {
		return "", nil // nothing open, or no person on the board to ask
	}
	if !releases {
		if q, ok, e := s.askAfterRelease(id); e != nil {
			return "", e
		} else if ok {
			return "asked " + q.For + " about check " + strconv.Itoa(q.Check) + " (no release to wait for)", nil
		}
		return "", nil
	}
	if _, e := s.WaitUntil(id, LandWaitOn, "", ""); e != nil {
		return "", e
	}
	return "waiting on " + LandWaitOn + ": " + q.For + "'s check " + strconv.Itoa(q.Check) + " is asked then", nil
}

// isPersonCheck: check i (0-based) of t, with this text, is a person's
// (firstPersonCheck's reading, one check at a time).
func isPersonCheck(t Task, people []Person, i int, text string) bool {
	if m := CheckMark(text); m != "" {
		if _, is := PersonMatch(people, m); !is && len(people) > 0 {
			return false
		}
		return !IsAssignee(t, m)
	}
	_, is := AddressesPerson(people, text, len(t.Acceptance))
	return is
}

// AgentProgress is Progress without the checks for a person (isPersonCheck):
// they cost the agent nothing, so a projection of what the agent's work costs
// leaves them out of both numbers (29zwey).
func (t Task) AgentProgress(people []Person) (done, total int) {
	for i, a := range t.Acceptance {
		if a.Struck || isPersonCheck(t, people, i, a.Text) {
			continue
		}
		total++
		if a.Checked {
			done++
		}
	}
	return done, total
}

func ownerOf(t Task) string {
	if len(t.Assignee) > 0 {
		return strings.Join(t.Assignee, ", ")
	}
	return "the owner"
}
