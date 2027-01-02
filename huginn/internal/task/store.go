package task

import (
	"encoding/json"
	"fmt"
	"github.com/veridit/hug/internal/cond"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/veridit/hug/huginn/internal/id"
	"github.com/veridit/hug/internal/sharefile"
)

type Result struct {
	Task     Task     `json:"task"`
	Changed  bool     `json:"changed"`
	Next     string   `json:"next"`
	Warnings []string `json:"warnings,omitempty"`
	// Said is one line the command says before next: (resume: what the
	// task was waiting on, 4tycwd), not a warning.
	Said string `json:"said,omitempty"`
	// Lifted says age lifted this pick, and by how much (yh3hpt).
	Lifted string `json:"lifted,omitempty"`
	// Guide: what to do now, at this state change (see Guide).
	Guide   []string `json:"guide,omitempty"`
	Renamed []string `json:"renamed,omitempty"`
	Renames []Rename `json:"renames,omitempty"`
	// Answered: this write answered the question the task asked (qsqhpe:
	// the person asked ticked the check it is about), so it goes to the
	// coordinator as an answer does (gmzd87).
	Answered bool `json:"answered,omitempty"`
	// Withdrawn: the questions this write withdrew unanswered, one line each
	// (4yzn3b): resume, set --state and drop leave asked.
	Withdrawn []string `json:"withdrawn,omitempty"`
	// Outcome: this write was the asker's first after an answer, so it is
	// that answer's outcome, which goes to the coordinator too (41hhgn
	// check 11).
	Outcome bool `json:"outcome,omitempty"`
}
type NewOptions struct {
	Title, Goal, Type, Priority string
	// Purpose, Principle and Details become their own sections after Goal
	// (the task description pattern; docs/task-vocabulary-test.md).
	Purpose, Principle, Details string
	Acceptance, Deps, Labels    []string
	Top                         bool
	After                       string
	// Parent, when set, makes the new task that epic's child in the same
	// write (d3br33): one commit, never a task and then a set.
	Parent string
	// Pattern holds the task to the whole description pattern: Purpose and
	// Principle are required too (hug task new, MCP task_new; fkpyg3).
	Pattern bool
	// By is the person who makes the task (zgvvbz): set only for a
	// person, never an agent. It writes the "new task 1 by NAME" line
	// that makes the task an item for the board's coordinator, unless By
	// is the coordinator.
	By string
}
type Filter struct {
	Type, Priority, Label, Mine string
	State                       string
	// Epic, when set, is an epic id: keep that epic and its children.
	Epic string
	// Release, when set, keeps the tasks that release shipped (75mxf3).
	Release string
	// Me is who asks for next, and Coordinator the board's (hbgybn): an
	// open request that routes to Me comes first, until it is resolved.
	Me, Coordinator string
	// Aging is the aging rule (yh3hpt); nil is off in Next, and the
	// store's Next fills it from hug.toml [next]. Now is the clock it
	// reads, the zero time meaning Now().
	Aging *Aging
	Now   time.Time
	// Defects are the ids (lower case) of tasks a project lists as known
	// defects (8vw5fy): next offers them after the plan, before the rest.
	// A pointer keeps Filter comparable (the TUI compares filters).
	Defects *map[string]bool
}

// Not splits a filter value into the value and whether it is negated: a
// leading ! means every task but those with the value (7zg9mf), as in
// 'hug task ls --state !done'. One mark, !, in the CLI, MCP and the TUI.
func Not(value string) (string, bool) {
	if rest, ok := strings.CutPrefix(value, "!"); ok {
		return rest, true
	}
	return value, false
}

// matchValue is one field's filter rule: "" keeps all, "X" keeps X, "!X"
// keeps all but X. has says whether the task has value.
func matchValue(filter string, has func(string) bool) bool {
	if filter == "" {
		return true
	}
	v, not := Not(filter)
	return has(v) != not
}

// Keeps reports whether f keeps t, the rule of ls, search and board: each
// set field must hold, a !value field must not (7zg9mf). ts is the board,
// for the epic.
func (f Filter) Keeps(t Task, ts []Task) bool {
	eq := func(field string) func(string) bool { return func(v string) bool { return field == v } }
	return matchValue(f.State, eq(t.State)) && matchValue(f.Type, eq(t.Type)) && matchValue(f.Priority, eq(t.Priority)) &&
		matchValue(f.Label, func(v string) bool { return contains(t.Labels, v) }) &&
		(f.Mine == "" || contains(t.Assignee, f.Mine)) && InEpic(t, ts, f.Epic) &&
		(f.Release == "" || contains(t.Releases, f.Release))
}

// InEpic reports whether t is the epic with id epic or one of its children.
func InEpic(t Task, ts []Task, epic string) bool {
	if epic == "" {
		return true
	}
	if strings.EqualFold(t.ID, epic) {
		return true
	}
	if t.Parent == "" {
		return false
	}
	p, e := ResolveDependency(ts, t.Parent)
	return e == nil && strings.EqualFold(p.ID, epic)
}

type MoveOptions struct {
	Before, After string
	Top           bool
}

// Store exposes filesystem operations. Cache integration is supplied via Refresh,
// which must sync and return the current tree, before and after each operation.
type Store struct {
	Root string
	// World is what waits are checked against for this board: the checkout's
	// branches and tags and the machine's load (v7yz67). Each task this
	// Store returns carries it; nil: the date and the load only.
	World    func() cond.State
	DepsMode string
	// Installed is the version of the hug that runs (vX.Y.Z; "dev" or ""
	// cannot tell): a release asks its person checks only once this has it
	// (8ae6df).
	Installed      string
	AcceptanceMode string
	Refresh        func() ([]Task, error)
	// RefreshWritten, when set, is Refresh after this Store wrote the task
	// files at paths itself: it rereads those paths only (44w1ev step 8).
	// Changes made by anything else still go through Invalidate and Refresh.
	RefreshWritten func(paths []string) ([]Task, error)
	// Snapshot keeps the board Refresh returned until this Store writes a
	// task file or Invalidate is called, so one command reads the board
	// once, not once per helper (44w1ev: ls at 10,000 tasks walked the
	// files six times). Set it only for one short-lived command; the TUI,
	// which waits while others write, leaves it off.
	Snapshot bool
	// Actor is who this Store writes as (the CLI's --as, HUG_USER or the
	// agent session; the TUI's user). A write by the asker of an unseen
	// answer marks it read (3jtfw9).
	Actor string
	// Action is the write being made, as the command reads (hug task note
	// ID "..."): an asker's first write after an answer records it as the
	// answer's outcome (41hhgn check 11).
	Action string
	// SessionOf is the session this Store's command runs in, read from the
	// process when a write asks (33yvtg): nil or ok false, none found. Model
	// is the model it runs as. A review answer records both; a holder's
	// write records the session once.
	SessionOf func() (RunSession, bool)
	// AncestorsOf reads the sessions id was forked from; it is asked only
	// when a session is recorded, never when it already is (it lists files).
	AncestorsOf func(id string) []string
	// NoSession keeps a holder's write from recording its session: finding
	// the session costs a walk up the process tree (about 0.17 s), so the
	// CLI asks it only of take, check, done and review (33yvtg).
	NoSession bool
	Model     string
	// waking is set while Wake writes: the wake is hug's, not the
	// reader's, so it marks nothing read or back (z2vmte).
	waking bool
	// quiet is set while hug records a receipt (gmzd87): that write is
	// hug's, not the actor's, so it marks nothing read or in progress.
	quiet bool
	board []Task
	held  bool
}

// Invalidate drops the kept board: the next Tasks reads the files again.
// Call it after anything other than this Store changed task files (an
// editor, a pull, an import).
func (s *Store) Invalidate() { s.board, s.held = nil, false }

// refreshWritten rereads the board after this Store wrote paths.
func (s *Store) refreshWritten(paths ...string) error {
	if s.Refresh == nil {
		return nil
	}
	if s.RefreshWritten == nil {
		s.Invalidate()
		_, e := s.Tasks()
		return e
	}
	ts, e := s.RefreshWritten(paths)
	if e != nil {
		return e
	}
	if s.Snapshot {
		s.board, s.held = cloneTasks(ts), true
	}
	return nil
}
func (s *Store) Tasks() ([]Task, error) {
	ts, e := s.tasks()
	if s.World != nil {
		for i := range ts {
			ts[i].world = s.World
		}
	}
	return ts, e
}

func (s *Store) tasks() ([]Task, error) {
	if s.Refresh != nil {
		if s.Snapshot && s.held {
			return cloneTasks(s.board), nil
		}
		ts, e := s.Refresh()
		if e != nil || !s.Snapshot {
			return ts, e
		}
		s.board, s.held = cloneTasks(ts), true
		return ts, nil
	}
	var out []Task
	e := filepath.WalkDir(s.Root, func(path string, d os.DirEntry, e error) error {
		if e != nil {
			return e
		}
		if d.IsDir() {
			if strings.HasPrefix(d.Name(), ".") && path != s.Root {
				return filepath.SkipDir
			}
			// A task's files folder holds files, never tasks.
			if rel, _ := filepath.Rel(s.Root, path); path != s.Root && IsTaskFolder(s.Root, filepath.ToSlash(rel)) {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(path, ".md") || d.Type()&os.ModeSymlink != 0 {
			return nil
		}
		b, e := sharefile.ReadFile(path)
		if e != nil {
			return e
		}
		rel, e := filepath.Rel(s.Root, path)
		if e != nil {
			return e
		}
		out = append(out, Parse(filepath.ToSlash(rel), b).Task)
		return nil
	})
	Sort(out)
	return out, e
}

// cloneTasks copies tasks and their slices, so a caller that edits what
// Tasks returned cannot change the board the Store keeps.
func cloneTasks(ts []Task) []Task {
	out := make([]Task, len(ts))
	for i, t := range ts {
		t.Assignee = append([]string(nil), t.Assignee...)
		t.Labels = append([]string(nil), t.Labels...)
		t.Aliases = append([]string(nil), t.Aliases...)
		t.Sections = append([]string(nil), t.Sections...)
		t.Dependencies = append([]Dependency(nil), t.Dependencies...)
		t.Waits = append([]Wait(nil), t.Waits...)
		t.Acceptance = append([]Acceptance(nil), t.Acceptance...)
		out[i] = t
	}
	return out
}
func (s *Store) load(ref string) (*Document, []Task, error) {
	ts, e := s.Tasks()
	if e != nil {
		return nil, nil, e
	}
	t, e := Resolve(ts, ref)
	if e != nil {
		return nil, nil, e
	}
	path, e := s.diskPath(t.Path)
	if e != nil {
		return nil, nil, e
	}
	b, e := sharefile.ReadFile(path)
	if e != nil {
		return nil, nil, e
	}
	return Parse(t.Path, b), ts, nil
}

// hint is the next: line of a write on t: the step due now (StepOf,
// erv680), the same one the board cue says.
func hint(t Task) string { return StepOf(t, StepConfig{}).Next }

// s.hint is hint with the board's hug.toml at root, for the step that
// reads it (ship it, after an approval), as the Store's actor sees it.
func (s *Store) hint(t Task) string { return StepAt(t, s.Root).NextFor(s.Actor) }
func (s *Store) finish(d *Document, changed bool) (Result, error) {
	if changed && Staged(d.Task) {
		// Every write keeps a staged file's stage right: a check, a note,
		// a dependency can change which stage holds (6ephqk).
		ts, e := s.Tasks()
		if e != nil {
			return Result{}, e
		}
		if e = settle(d, ts); e != nil {
			return Result{}, e
		}
	}
	if changed {
		outcome := false
		if !s.waking && !s.quiet {
			outcome = markRead(d, s.Actor, s.Action)
			markBack(d, s.Actor)
			markProgress(d, s.Actor, s.Action)
			if d.Task.NewTask != nil && d.Task.NewTask.Open() {
				// The coordinator's first write to a task a person made
				// triages it (zgvvbz).
				coord, _ := Coordinator(s.Root)
				markTriaged(d, s.Actor, coord)
			}
		}
		if !s.waking && !s.quiet && !s.NoSession && s.SessionOf != nil && d.Task.State == "doing" && IsAssignee(d.Task, s.Actor) {
			if sess, ok := s.SessionOf(); ok && !sessionRecorded(d.Task, sess.ID) {
				markSession(d, s.Actor, s.withAncestors(sess), ok)
			}
		}
		path, e := s.diskPath(d.Task.Path)
		if e != nil {
			return Result{}, e
		}
		s.Invalidate()
		if e := AtomicWrite(path, d.Bytes()); e != nil {
			return Result{}, e
		}
		if e := s.refreshWritten(d.Task.Path); e != nil {
			return Result{}, e
		}
		return Result{Task: d.Task, Changed: changed, Next: NextOf(d, s.Root, s.Actor), Outcome: outcome, Withdrawn: d.Withdrawn}, nil
	}
	return Result{Task: d.Task, Changed: changed, Next: NextOf(d, s.Root, s.Actor), Withdrawn: d.Withdrawn}, nil
}
func safeGroup(g string) error {
	if filepath.IsAbs(g) || g == ".." || strings.HasPrefix(filepath.Clean(g), ".."+string(filepath.Separator)) || strings.Contains(g, "\\") {
		return &Error{Kind: "invalid-group", Value: g, Fix: "hug task mv <id> auth"}
	}
	for _, p := range strings.Split(filepath.ToSlash(g), "/") {
		if strings.HasPrefix(p, ".") && p != "" && p != "." {
			return &Error{Kind: "invalid-group", Value: g, Fix: "hug task mv <id> auth"}
		}
	}
	return nil
}
func (s *Store) New(o NewOptions) (Result, error) {
	// Every check, every problem, one fix (fkpyg3): the same list lint
	// uses, so a task new accepts is lint-clean.
	if e := newProblems(o); e != nil {
		return Result{}, e
	}
	for _, l := range o.Labels {
		if strings.TrimSpace(l) == "" {
			return Result{}, usageErr("", "a tag is not empty: --label needs a name", "hug task new "+shq(o.Title)+" --label NAME")
		}
	}
	if o.Type == "" {
		o.Type = "feature"
	}
	if !contains(Types, o.Type) {
		return Result{}, Invalid("type", o.Type, Types)
	}
	ts, e := s.Tasks()
	if e != nil {
		return Result{}, e
	}
	known := map[string]bool{}
	for _, t := range ts {
		known[t.ID] = true
	}
	i, e := id.New(known)
	if e != nil {
		return Result{}, e
	}
	deps := []string{}
	for _, r := range o.Deps {
		t, e := Resolve(ts, r)
		if e != nil {
			return Result{}, e
		}
		deps = append(deps, t.ID)
	}
	plan, e := rankPlan(ts, Task{ID: i}, MoveOptions{Top: o.Top, After: o.After})
	if e != nil {
		return Result{}, e
	}
	r := ""
	for _, p := range plan {
		if p.Task.ID == i {
			r = p.Rank
		}
	}
	// Layout 3 (w40cmk): the task lives at C/ID.md from the start, its
	// rank in the front matter. Groups are tags now (0r39a5): no group:.
	path := PathFor(i)
	q := func(s string) string { b, _ := json.Marshal(s); return string(b) }
	today := Now().Format("2006-01-02") // the board clock, as done_at (z25pb2)
	body := "---\nid: " + i + "\ntitle: " + q(o.Title) + "\nstate: todo\ntype: " + o.Type + "\npriority: " + q(o.Priority) + "\nassignee: []\nlabels: "
	labels := []string{}
	for _, l := range o.Labels {
		labels = append(labels, q(l))
	}
	body += "[" + strings.Join(labels, ", ") + "]\nrank: " + q(r) + "\ncreated: " + today + "\nupdated: " + today + "\n---\n\n## Goal\n" + o.Goal + "\n" + patternSections(o) + "\n## Depends on\n"
	for _, dep := range deps {
		body += "- " + dep + "\n"
	}
	body += "\n## Acceptance\n"
	for _, a := range o.Acceptance {
		body += "- [ ] " + a + "\n"
	}
	body += "\n## Notes\n"
	d := Parse(path, []byte(body))
	// A task a person made is an item for the coordinator (zgvvbz); one the
	// coordinator made itself has nobody to tell.
	if by := strings.TrimSpace(o.By); by != "" {
		if coord, _ := Coordinator(s.Root); !SameName(by, coord) {
			d.History(stamp() + " new task 1 by " + receiptName(by))
		}
	}
	if o.Parent != "" {
		p, e := parentFor(Task{ID: i}, ts, o.Parent)
		if e != nil {
			return Result{}, e
		}
		if e := d.SetField("parent", p); e != nil {
			return Result{}, e
		}
	}
	if len(d.Findings) > 0 {
		return Result{}, &Error{Kind: "invalid-task-content", ID: i, Value: d.Findings[0].Problem, Fix: "hug task new \"title\" --goal \"outcome\" --accept \"observable check\""}
	}
	created, e := s.finish(d, true)
	if e != nil {
		return created, e
	}
	otherPlan := []rankChange{}
	for _, p := range plan {
		if p.Task.ID != i {
			otherPlan = append(otherPlan, p)
		}
	}
	repaired, e := s.applyRanks(otherPlan, d.Task)
	created.Renamed = repaired.Renamed
	created.Renames = repaired.Renames
	return created, e
}
func (s *Store) Set(ref, field, value string) (Result, error) {
	if field == "state" {
		return s.Transition(ref, value, "")
	}
	d, _, e := s.load(ref)
	if e != nil {
		return Result{}, e
	}
	valid := []string{"title", "type", "priority", "label", "assignee", "parent", "budget"}
	if !contains(valid, field) {
		return Result{}, invalidFor(d.Task.ID, "field", field, valid)
	}
	if field == "type" && !contains(Types, value) {
		return Result{}, invalidFor(d.Task.ID, "type", value, Types)
	}
	before := string(d.Bytes())
	var v any = value
	if field == "parent" {
		ts, e := s.Tasks()
		if e != nil {
			return Result{}, e
		}
		if v, e = parentFor(d.Task, ts, value); e != nil {
			return Result{}, e
		}
	}
	if field == "label" {
		if strings.TrimSpace(value) == "" {
			return Result{}, usageErr(d.Task.ID, "a tag is not empty: --label needs a name", "hug task set "+d.Task.ID+" --label NAME")
		}
		field = "labels"
		v = []string{value}
	}
	if field == "assignee" {
		v = []string{value}
	}
	if field == "budget" && d.Task.State == "doing" && value != d.Task.Budget {
		if e = d.SetField("revised_budget", true); e != nil {
			return Result{}, e
		}
	}
	// A doing task's assignee is a holder, and so is the one it hands to:
	// the old names are recorded before the assignee changes (zknz8h).
	if (field == "budget" || field == "assignee") && d.Task.State == "doing" {
		if e = holdBy(d, d.Task.Assignee...); e != nil {
			return Result{}, e
		}
		if field == "assignee" {
			if e = holdBy(d, value); e != nil {
				return Result{}, e
			}
		}
	}
	if e = d.SetField(field, v); e != nil {
		return Result{}, e
	}
	return s.finish(d, before != string(d.Bytes()))
}
func (s *Store) Check(ref string, n int) (Result, error) { return s.CheckWith(ref, n, "") }

// CheckWith ticks item n and, with evidence, notes "check N: EVIDENCE" in
// the same write (pw0t19: the instructions say "hug task check ID N with
// evidence"; the tick and its evidence were two commands and two commits).
// Evidence on an item already ticked is still noted.
func (s *Store) CheckWith(ref string, n int, evidence string) (Result, error) {
	d, ts, e := s.load(ref)
	if e != nil {
		return Result{}, e
	}
	before := string(d.Bytes())
	if e = d.Check(n); e != nil {
		return Result{}, e
	}
	ticked := before != string(d.Bytes())
	if evidence = strings.TrimSpace(evidence); evidence != "" {
		d.Note(fmt.Sprintf("check %d: %s", n, evidence))
	}
	// The person asked ticking the check the question is about holds it:
	// that tick is their answer (qsqhpe, Jørgen on e3sevr).
	answered := false
	if q, ok := tickAnswers(d.Task, n, s.Actor); ticked && ok {
		if e = answerOn(d, ts, q, "answered by ticking check "+strconv.Itoa(n), strings.TrimSpace(s.Actor)); e != nil {
			return Result{}, e
		}
		answered = true
	}
	r, e := s.finish(d, before != string(d.Bytes()))
	r.Answered = answered
	return r, e
}

// Strike strikes acceptance item n of ref out as not relevant, with the
// reason and who decided, dated today (sfa8w4); undo restores it.
func (s *Store) Strike(ref string, n int, reason, who string, undo bool) (Result, error) {
	d, ts, e := s.load(ref)
	if e != nil {
		return Result{}, e
	}
	before := string(d.Bytes())
	if undo {
		e = d.Unstrike(n)
	} else {
		e = d.Strike(n, reason, who, Now().Format("2006-01-02"))
		// A struck check needs no answer (23hnb9): the open question that asks
		// about it is withdrawn in the same step, and stays in the history.
		// Questions on other checks, or on none, stay open.
		for i := 0; e == nil && i < 100; i++ {
			var q *AskedQuestion
			for _, x := range OpenQuestions(d.Task) {
				if x.Check == n {
					x := x
					q = &x
					break
				}
			}
			if q == nil {
				break
			}
			e = withdrawIn(d, ts, *q, "check "+strconv.Itoa(n)+" struck out by "+strings.TrimSpace(who))
		}
	}
	if e != nil {
		return Result{}, e
	}
	return s.finish(d, before != string(d.Bytes()))
}
func (s *Store) Note(ref, text string) (Result, error) {
	d, _, e := s.load(ref)
	if e != nil {
		return Result{}, e
	}
	d.Note(text)
	return s.finish(d, true)
}

// Take sets ref doing for user. Agents and people take through TakeAs, which
// also records the model; Take keeps the assignee only (the TUI's local
// fallback and tests).
func (s *Store) Take(ref, user string) (Result, error) { return s.transition(ref, "doing", user, "") }

// TakeAs takes ref for an agent or person. model is required (et85h1,
// Jørgen 2026-11-16: agents are ephemeral, models are not): a model name
// such as claude-opus-5-5, or human for a person. name (the agent or
// session, such as poodle) is optional; without it the assignee is the
// model. Both are recorded on the task: assignee and model.
func (s *Store) TakeAs(ref, name, model string) (Result, error) {
	name, model = strings.TrimSpace(name), strings.TrimSpace(model)
	if model == "" {
		return Result{}, &Error{Kind: "no-model", ID: ref, Fix: "hug task take " + ref + " --model MODEL"}
	}
	if name == "" {
		name = model
	}
	return s.TakeAt(ref, name, model, Place{})
}

// Place is where a task is taken: the git branch and worktree folder
// (x1t1t1). Empty fields are not recorded.
type Place struct {
	Branch, Worktree string
	Estimate, Budget string
	// From and Reason hand a doing task over (cahk58): From is the agent
	// that holds it now, Reason is why it moves.
	From, Reason string
}

// TakeAt is TakeAs that also records where the work happens. A take from a
// new place updates branch and worktree; one with no place leaves them.
func (s *Store) TakeAt(ref, name, model string, at Place) (Result, error) {
	name, model = strings.TrimSpace(name), strings.TrimSpace(model)
	if model == "" {
		return Result{}, &Error{Kind: "no-model", ID: ref, Fix: "hug task take " + ref + " --model MODEL"}
	}
	if name == "" {
		name, _ = SplitModel(model) // the model is the assignee; the effort is not part of a name
	}
	return s.transitionFull(ref, "doing", name, model, at, "", "")
}

// TakeWith takes ref for user alongside with, user's active task (byj479):
// both are doing, ref marked doing_with: with. For tasks that ship
// together (one change or release); the TUI calls it per marked task.
func (s *Store) TakeWith(ref, with, user string) (Result, error) {
	return s.transitionFull(ref, "doing", user, "", Place{}, "", with)
}

// TakeAtWith is TakeAt alongside with (TakeWith): the CLI's take --with.
func (s *Store) TakeAtWith(ref, with, name, model string, at Place) (Result, error) {
	name, model = strings.TrimSpace(name), strings.TrimSpace(model)
	if model == "" {
		return Result{}, &Error{Kind: "no-model", ID: ref, Fix: "hug task take " + ref + " --with " + with + " --model MODEL"}
	}
	if name == "" {
		name, _ = SplitModel(model)
	}
	return s.transitionFull(ref, "doing", name, model, at, "", with)
}
func (s *Store) Done(ref string) (Result, error) { return s.Transition(ref, "done", "") }

// reviewDoneRefusal is done's refusal of t for who (7f21nd): t waits in
// doing/review for the coordinator, and who is its assignee and not the
// reviewer. The fix is other work; the reviewer's answer comes to the member.
func reviewDoneRefusal(t Task, who, coordinator string) error {
	by := strings.TrimSpace(t.Fields["review_by"])
	if t.State != "doing" || t.Stage != "review" || !SameName(by, coordinator) || SameName(who, by) || !IsAssignee(t, who) {
		return nil
	}
	return &Error{Kind: "in-review", ID: t.ID,
		Value: t.ID + " is in review by " + by + ": " + by + " closes it after the answer (APPROVE, then done); your answer comes to you as a message, so take other work meanwhile",
		Fix:   "hug task next"}
}
func (s *Store) Drop(ref, reason string) (Result, error) { return s.DropBecause(ref, reason) }
func (s *Store) Transition(ref, status, user string) (Result, error) {
	return s.transition(ref, status, user, "")
}
func (s *Store) transition(ref, status, user, model string) (Result, error) {
	return s.transitionAt(ref, status, user, model, Place{})
}

func (s *Store) transitionAt(ref, status, user, model string, at Place) (Result, error) {
	return s.transitionFull(ref, status, user, model, at, "", "")
}

// transitionWhy is a transition with a reason (drop's dropped_reason).
func (s *Store) transitionWhy(ref, status, reason string) (Result, error) {
	return s.transitionFull(ref, status, "", "", Place{}, reason, "")
}

// modelOr names a missing model in a handover note.
func modelOr(m string) string {
	if m == "" {
		return "no model recorded"
	}
	return m
}

func (s *Store) transitionFull(ref, status, user, model string, at Place, reason, with string) (Result, error) {
	d, ts, e := s.load(ref)
	if e != nil {
		return Result{}, e
	}
	if !contains(StateList, status) {
		return Result{}, invalidFor(d.Task.ID, "state", status, StateList)
	}
	// Only the moves in Transitions (6ephqk check 3). done comes only from
	// doing: take before done (Jørgen 11:37).
	if d.Task.State != status && !allowed(d.Task, status) {
		fix := "hug task show " + d.Task.ID
		if status == "done" && d.Task.State == "todo" {
			fix = "hug task take " + d.Task.ID + " --model MODEL"
		}
		return Result{}, refuse(d.Task, status, fix)
	}
	// A question to a person is work still open (72n8m4, crab 2026-11-20:
	// done on ddpxs8 withdrew jhf's question as a side effect, "doing/asked
	// -> done"). done waits for the answer; withdrawing it is its own act.
	if status == "done" && d.Task.State != "done" {
		if e := openQuestionRefusal(d.Task); e != nil {
			return Result{}, e
		}
		if e := amendRefusal(d.Task); e != nil {
			return Result{}, e
		}
		coord, _ := Coordinator(s.Root)
		if e := reviewDoneRefusal(d.Task, s.Actor, coord); e != nil {
			return Result{}, e
		}
		if e := notLandedRefusal(d, s.Root, s.Actor); e != nil {
			return Result{}, e
		}
	}
	if status == "dropped" && d.Task.State != "dropped" && strings.TrimSpace(reason) == "" {
		return Result{}, usageErr(d.Task.ID, "drop needs a reason", "hug task drop "+d.Task.ID+` "duplicate of OTHER"`)
	}
	if at.Estimate != "" && at.Estimate != d.Task.Estimate && (d.Task.Estimate != "" || d.Task.State != "todo") {
		return Result{}, usageErr(d.Task.ID, "estimate is fixed at first take", "hug task show "+d.Task.ID)
	}
	if at.Budget != "" && at.Budget != d.Task.Budget && (d.Task.Budget != "" || d.Task.State != "todo") {
		return Result{}, usageErr(d.Task.ID, "change a budget with set, not a repeat take", "hug task show "+d.Task.ID)
	}
	if d.Task.State == status && (status != "doing" || user == "" || contains(d.Task.Assignee, user)) && (model == "" || d.Task.ModelLabel() == model) && (at.Branch == "" || d.Task.Branch == at.Branch) && (at.Worktree == "" || d.Task.Worktree == at.Worktree) {
		// Same state: settle it (3nhp67). This is the fix lint gives for
		// stage-disagrees and stray-node-field, so it must make them go:
		// one stage stays, the others' fields go to History.
		if g := settleStage(d.Task); g != "" {
			before := string(d.Bytes())
			if e = applyMove(d, ts, move{state: status, stage: g, why: "settle: one stage, " + g}); e != nil {
				return Result{}, e
			}
			return s.finish(d, before != string(d.Bytes()))
		}
		if Staged(d.Task) && Stage(d.Task, ts) != d.Task.Stage {
			if e = applyMove(d, ts, move{state: status, why: "settle"}); e != nil {
				return Result{}, e
			}
			return s.finish(d, true)
		}
		return s.finish(d, false)
	}
	handover := ""
	oldBranch, oldWorktree := d.Task.Branch, d.Task.Worktree
	if at.From != "" && status == "doing" && user != "" {
		// take --from (cahk58): the holder named must be the holder.
		if d.Task.State != "doing" && d.Task.State != "todo" { // sdcftn: a todo held by an ended member too
			return Result{}, usageErr(d.Task.ID, "--from hands over a doing or todo task, and this one is "+d.Task.State, "hug task take "+d.Task.ID+" --model MODEL")
		}
		if len(d.Task.Assignee) == 0 { // a todo nobody holds: nothing to hand over
			return Result{}, usageErr(d.Task.ID, "--from "+at.From+" names a holder, and nobody holds it", "hug task take "+d.Task.ID+" --model MODEL")
		}
		if !contains(d.Task.Assignee, at.From) {
			holder := strings.Join(d.Task.Assignee, ", ")
			fix := "hug task take " + d.Task.ID + " --from " + d.Task.Assignee[0] + " --reason " + shq(at.Reason) + " --as " + user + " --model " + model
			return Result{}, &Error{Kind: "taken", ID: d.Task.ID, Value: holder, Field: "from", Closest: at.From, Fix: fix}
		}
		handover = "handed over from " + at.From + " (" + modelOr(d.Task.ModelLabel()) + ") to " + user + " (" + modelOr(model) + "): " + strings.TrimSpace(at.Reason)
	} else if status == "doing" && user != "" && len(d.Task.Assignee) > 0 && !contains(d.Task.Assignee, user) {
		return Result{}, &Error{Kind: "taken", ID: d.Task.ID, Value: strings.Join(d.Task.Assignee, ", "), Fix: "hug task take " + d.Task.ID + " --from " + d.Task.Assignee[0] + ` --reason "why" --model MODEL`}
	}
	// One ticket in doing per agent (n2hq8p): a take that would give user a
	// second active ticket is refused. Taking a todo/review task makes it
	// doing/review, not active, so it is allowed (the reviewer's own work
	// goes on).
	who := Taker{Name: user, Model: model}
	with = strings.TrimSpace(with)
	if with != "" {
		// Taken with the taker's active task (byj479): only that one, so
		// the link is what the taker is on now, never guessed.
		a, ok := s.Active(user, d.Task.ID, ts)
		if status != "doing" || user == "" || d.Task.State != "todo" {
			return Result{}, usageErr(d.Task.ID, "--with takes a todo task alongside your active one", "hug task show "+d.Task.ID)
		}
		w, err := Resolve(ts, with)
		if err != nil || !ok || w.ID != a.ID {
			name := with
			if err == nil {
				name = w.ID
			}
			return Result{}, withRefused(d.Task, who, name, a, ok)
		}
		with = w.ID
	} else if status == "doing" && user != "" && d.Task.State != "doing" && d.Task.Stage != "review" {
		if a, ok := s.Active(user, d.Task.ID, ts); ok {
			return Result{}, busy(d.Task, who, a, true)
		}
	}
	var warnings []string
	if status == "doing" || status == "done" {
		policy := s.DepsMode
		if policy == "" {
			policy, e = DepsPolicy(s.Root)
			if e != nil {
				return Result{}, e
			}
		}
		if !contains([]string{"block", "warn"}, policy) {
			return Result{}, Invalid("deps", policy, []string{"block", "warn"})
		}
		blocked := Blocked(d.Task, ts)
		if len(blocked) > 0 {
			if policy != "warn" {
				// The ways out (r5r8c1): work on the first blocker (take it
				// when it is todo), or drop the dependency.
				first := blocked[0]
				way := "hug task show " + first.ID
				if first.State == "todo" {
					way = "hug task take " + first.ID + " --model MODEL"
				}
				fixes := []string{way, "hug task dep " + d.Task.ID + " --remove " + first.ID}
				return Result{}, &Error{Kind: "blocked", ID: d.Task.ID, Dependencies: blocked, Fix: fixes[0], Fixes: fixes}
			}
			warnings = append(warnings, "it needs a task that is not done")
		}
		// A stated condition (16dxsr) holds back starting; one about the
		// board (a task or group closed) also holds back done, as a
		// dependency does. A date, load, branch or tag only says when to
		// begin.
		if unmet := Unmet(d.Task, ts, status == "done"); len(unmet) > 0 {
			if policy != "warn" {
				return Result{}, &Error{Kind: "blocked", ID: d.Task.ID, Field: "waits", Value: unmetProblem(unmet), Waits: unmet, Fix: unmetFixes(d.Task.ID, unmet)[0], Fixes: unmetFixes(d.Task.ID, unmet)}
			}
			warnings = append(warnings, "unmet conditions")
		}
	}
	if status == "done" {
		policy := s.AcceptanceMode
		if policy == "" {
			policy, e = AcceptancePolicy(s.Root)
			if e != nil {
				return Result{}, e
			}
		}
		if !contains([]string{"block", "warn"}, policy) {
			return Result{}, Invalid("acceptance", policy, []string{"block", "warn"})
		}
		unchecked := []Unchecked{}
		for n, a := range d.Task.Acceptance {
			if !a.Settled() {
				unchecked = append(unchecked, Unchecked{Index: n + 1, Text: a.Text, Fix: fmt.Sprintf("hug task check %s %d", d.Task.ID, n+1)})
			}
		}
		if len(unchecked) > 0 && policy != "warn" {
			return Result{}, &Error{Kind: "unchecked-acceptance", ID: d.Task.ID, Value: fmt.Sprintf("tick each open check that holds, or strike one that no longer applies: hug task strike %s %d --reason \"why\"", d.Task.ID, unchecked[0].Index), Unchecked: unchecked, Fix: unchecked[0].Fix}
		}
		if open := OpenChildren(d.Task, ts); len(open) > 0 {
			if policy != "warn" {
				return Result{}, &Error{Kind: "blocked", ID: d.Task.ID, Field: "children", Value: fmt.Sprintf("%d open child tasks", len(open)), Dependencies: open, Fix: "hug task show " + open[0].ID}
			}
			warnings = append(warnings, "open child tasks")
		}
	}
	if d.Task.State != status {
		if with != "" {
			reason = with
		}
		if e = stagedMove(d, ts, status, user, reason); e != nil {
			return Result{}, e
		}
	}
	if status == "doing" && user != "" {
		if e = d.SetField("assignee", []string{user}); e != nil {
			return Result{}, e
		}
	}
	if status == "doing" && model != "" {
		id, effort := SplitModel(model)
		if e = d.SetField("model", id); e != nil {
			return Result{}, e
		}
		if effort != "" || d.Task.Effort != "" {
			if e = d.SetField("effort", effort); e != nil {
				return Result{}, e
			}
		}
	}
	if status == "doing" {
		for _, f := range [][2]string{{"branch", at.Branch}, {"worktree", at.Worktree}, {"estimate", at.Estimate}, {"budget", at.Budget}} {
			if f[1] != "" {
				if e = d.SetField(f[0], f[1]); e != nil {
					return Result{}, e
				}
			}
		}
		// Whoever is the assignee when the task turns doing holds it, taken
		// or set by hand (zknz8h).
		if e = holdBy(d, d.Task.Assignee...); e != nil {
			return Result{}, e
		}
		if user != "" {
			if e = holdBy(d, user); e != nil {
				return Result{}, e
			}
		}
		if handover != "" {
			// The former holder's place is not the taker's (cahk58, crab's
			// review): a branch or worktree the taker does not record is
			// cleared, and the note says whose it was.
			var left []string
			for _, f := range [][3]string{{"branch", at.Branch, oldBranch}, {"worktree", at.Worktree, oldWorktree}} {
				if f[1] == "" && f[2] != "" {
					if e = d.SetField(f[0], ""); e != nil {
						return Result{}, e
					}
					left = append(left, f[0]+" "+f[2])
				}
			}
			if len(left) > 0 {
				handover += "; " + strings.Join(left, " and ") + " " + map[bool]string{true: "were", false: "was"}[len(left) > 1] + " the former holder's"
			}
			d.Note(handover)
		}
	}
	if status == "done" {
		for _, a := range d.Task.Acceptance {
			if !a.Settled() {
				warnings = append(warnings, "unchecked acceptance: "+a.Text)
			}
		}
	}
	from := ""
	if t, e := Resolve(ts, d.Task.ID); e == nil {
		from = t.State
	}
	r, e := s.finish(d, true)
	r.Warnings = warnings
	if e == nil && from != status {
		// Tasks that depend on this one: their depends stage follows it.
		settled, ce := s.cascade(d.Task.ID)
		for _, t := range settled {
			r.Warnings = append(r.Warnings, "stage of "+t)
		}
		if ce != nil {
			return r, ce
		}
	}
	if e == nil && status == "done" {
		// Items elsewhere that wait on this task ("done when task:<id> is
		// done", from promote) are ticked now.
		ticked, te := s.tickWaiting(d.Task.ID)
		for _, t := range ticked {
			r.Warnings = append(r.Warnings, "ticked "+t)
		}
		if te != nil {
			return r, te
		}
	}
	return r, e
}
func Next(tasks []Task, f Filter) (Result, error) { return nextWith(tasks, f, nil) }

// nextWith is Next without the tasks handed says are with the coordinator
// for landing (the store's Next passes it, njk9m4): next --mine does not
// offer them.
func nextWith(tasks []Task, f Filter, handed func(Task) bool) (Result, error) {
	handedOff := func(_ Filter, t Task) bool { return handed != nil && handed(t) }
	if typ, not := Not(f.Type); f.Type != "" && !contains(Types, typ) {
		e := Invalid("type", f.Type, Types)
		if not {
			e.Closest = "!" + e.Closest
		}
		return Result{}, e
	}
	ts := append([]Task(nil), tasks...)
	Sort(ts)
	// The plan (pyb4x1): tasks tagged plan come first, in rank order. Only
	// the order changes; every filter below applies to them as to the rest.
	rank := func(t Task) int {
		switch {
		case Planned(t):
			return 0
		case f.Defects != nil && (*f.Defects)[strings.ToLower(t.ID)]:
			return 1
		}
		return 2
	}
	sort.SliceStable(ts, func(i, j int) bool { return rank(ts[i]) < rank(ts[j]) })
	epics := ChildIndex(tasks)
	// An open request for me comes before everything (hbgybn, crab 00:58):
	// the cue is not its only path. Oldest first.
	var req *Task
	var reqAt string
	var reqN Request
	for i := range ts {
		rs := RequestsFor(ts[i], f.Me, f.Coordinator)
		if len(rs) == 0 {
			continue
		}
		if at := rs[0].At; req == nil || StampBefore(at, reqAt) {
			req, reqAt, reqN = &ts[i], at, rs[0]
		}
	}
	// A task a person made, until the coordinator has acted on it (zgvvbz):
	// a request like any other, oldest first among them.
	var fresh *Task
	var freshN *NewTask
	for i := range ts {
		if n := NewTaskFor(ts[i], f.Me, f.Coordinator); n != nil && (fresh == nil || StampBefore(n.At, freshN.At)) {
			fresh, freshN = &ts[i], n
		}
	}
	if fresh != nil && (req == nil || StampBefore(freshN.At, reqAt)) {
		return Result{Task: *fresh, Next: "hug task show " + fresh.ID + ", triage the new task by " + freshN.By + " (edit, set, take, drop, dep, note or answer it)"}, nil
	}
	if req != nil {
		r := reqN
		return Result{Task: *req, Next: "hug task show " + req.ID + ", act on request " + strconv.Itoa(r.N) + " by " + r.By + ", then: hug task resolve " + req.ID + " " + strconv.Itoa(r.N) + ` "what changed"`}, nil
	}
	// Then an open question to me (zkkkmf, crab 13:13Z): answering it is
	// what the asker waits on. Oldest first.
	var asked *Task
	var askedQ AskedQuestion
	for i := range ts {
		qs := QuestionsTo(ts[i], f.Me)
		if len(qs) == 0 {
			continue
		}
		if asked == nil || StampBefore(qs[0].At, askedQ.At) {
			asked, askedQ = &ts[i], qs[0]
		}
	}
	if asked != nil {
		q := askedQ
		return Result{Task: *asked, Next: "hug task show " + asked.ID + ", answer question " + strconv.Itoa(q.N) + " by " + q.By + ": hug task answer " + asked.ID + " " + strconv.Itoa(q.N) + ` "the answer"`}, nil
	}
	// Age (yh3hpt): of every N tasks taken, one is the longest waiting. It
	// comes before the plan, after what someone asked; --mine is not touched.
	if f.Mine == "" && f.Aging != nil {
		now := f.Now
		if now.IsZero() {
			now = Now()
		}
		eligible := func(t Task) bool {
			return !Waiting(t, tasks) && len(epics[strings.ToLower(t.ID)]) == 0 && InEpic(t, tasks, f.Epic) &&
				len(t.Assignee) == 0 && (Filter{Type: f.Type, Priority: f.Priority, Label: f.Label}).Keeps(t, nil)
		}
		if t, days, ok := Lift(tasks, *f.Aging, now, eligible); ok {
			return Result{Task: t, Next: hint(t), Lifted: LiftedLine(t.ID, days, *f.Aging)}, nil
		}
	}
	if f.Mine != "" {
		// An answer to my question comes first, whatever its state
		// (3jtfw9): reading it is the next thing to do. Newest first.
		var newest *Task
		for i := range ts {
			if AnswerFor(ts[i], f.Mine) && !(ts[i].State == "doing" && handedOff(f, ts[i])) && (newest == nil || StampBefore(newest.Answer.At, ts[i].Answer.At)) {
				newest = &ts[i]
			}
		}
		if newest != nil {
			return Result{Task: *newest, Next: "hug task show " + newest.ID}, nil
		}
		// A task its date woke comes next (z2vmte): the owner asked to be
		// brought back to it.
		for _, t := range ts {
			if t.Woken && t.State == "doing" && contains(t.Assignee, f.Mine) && InEpic(t, tasks, f.Epic) && !handedOff(f, t) {
				return Result{Task: t, Next: hint(t)}, nil
			}
		}
		// Doing first; of two in hand (an AMEND brought an approved one back,
		// njk9m4) the older one, taken first.
		sort.SliceStable(ts, func(i, j int) bool {
			if ts[i].State != "doing" || ts[j].State != "doing" {
				return ts[i].State == "doing" && ts[j].State != "doing"
			}
			return StampBefore(ts[i].TakenAt, ts[j].TakenAt)
		})
	}
	// My doing tasks in stage waiting are not work now (4tycwd, crab
	// 17:57): hug wakes a wait (--until, its condition), resume ends it.
	// With nothing else for me, they are listed, one line each.
	var waits []string
	for _, t := range ts {
		if f.Mine != "" && t.State == "doing" && ownHolds(t, "waiting") {
			if contains(t.Assignee, f.Mine) && InEpic(t, tasks, f.Epic) {
				waits = append(waits, WaitingLine(t))
			}
			continue
		}
		if (t.State != "todo" && !(f.Mine != "" && t.State == "doing")) || Waiting(t, tasks) {
			continue
		}
		// An epic is finished through its children, never picked itself.
		if len(epics[strings.ToLower(t.ID)]) > 0 || !InEpic(t, tasks, f.Epic) {
			continue
		}
		if f.Mine != "" {
			if !contains(t.Assignee, f.Mine) || (t.State == "doing" && handedOff(f, t)) {
				continue
			}
		} else if len(t.Assignee) > 0 {
			continue
		}
		if !(Filter{Type: f.Type, Priority: f.Priority, Label: f.Label}).Keeps(t, nil) {
			continue
		}
		return Result{Task: t, Next: hint(t)}, nil
	}
	if len(waits) > 0 {
		return Result{}, &Error{Kind: "nothing-matches", Value: "nothing for " + f.Mine + " to work on now; waiting:", Waiting: waits, Fix: "hug task ls"}
	}
	return Result{}, &Error{Kind: "nothing-matches", Fix: "hug task ls"}
}

// WaitingLine is a waiting task in one line: "ID waiting on WHAT", and
// for a wait with a date "ID waiting until DATE · on WHAT" (atex3d).
func WaitingLine(t Task) string {
	if until, rest, ok := DatedWait(t.Fields); ok {
		return t.ID + " " + DatedWaitLine(until, rest)
	}
	return t.ID + " waiting on " + strings.Join(strings.Fields(t.Fields["waiting_on"]), " ")
}
func (s *Store) rename(d *Document, group, r, slug string) (Result, error) {
	oldPath := d.Task.Path
	if e := safeGroup(group); e != nil {
		return Result{}, e
	}
	if _, layout3 := IDPath(d.Task.Path); layout3 {
		return s.reorder(d, r)
	}
	if slug == "" || strings.ContainsAny(slug, "/\\.\x00") {
		return Result{}, &Error{Kind: "invalid-slug", Value: slug, Fix: "hug task show " + d.Task.ID}
	}
	path := filepath.ToSlash(filepath.Join(group, BuildName(r, d.Task.ID, slug)))
	if path == d.Task.Path {
		return s.finish(d, false)
	}
	dest, e := s.diskPath(path)
	if e != nil {
		return Result{}, e
	}
	source, e := s.diskPath(d.Task.Path)
	if e != nil {
		return Result{}, e
	}
	available, e := renameDestinationAvailable(source, dest)
	if e != nil {
		return Result{}, e
	}
	if !available {
		return Result{}, &Error{Kind: "path-exists", ID: d.Task.ID, Value: path, Fix: "hug task lint"}
	}
	if e := os.MkdirAll(filepath.Dir(dest), 0755); e != nil {
		return Result{}, e
	}
	s.Invalidate()
	if e := renameFile(source, dest); e != nil {
		return Result{}, e
	}
	// The task's files folder moves with it (group moves only; rank and
	// slug changes keep the same parent folder).
	if oldDir, newDir := filepath.Join(filepath.Dir(source), d.Task.ID), filepath.Join(filepath.Dir(dest), d.Task.ID); oldDir != newDir {
		if st, e := os.Lstat(oldDir); e == nil && st.IsDir() {
			if _, e := os.Lstat(newDir); e == nil {
				return Result{}, &Error{Kind: "path-exists", ID: d.Task.ID, Value: filepath.ToSlash(filepath.Join(group, d.Task.ID)), Fix: "hug task lint"}
			}
			if e := os.Rename(oldDir, newDir); e != nil {
				return Result{}, e
			}
		}
	}
	d.Task.Path = path
	d.Task.Group = filepath.ToSlash(filepath.Dir(path))
	if d.Task.Group == "." {
		d.Task.Group = ""
	}
	d.Task.Rank = r
	d.Task.Slug = slug
	s.Invalidate()
	if e := s.refreshWritten(oldPath, path); e != nil {
		return Result{}, e
	}
	return Result{Task: d.Task, Changed: true, Next: hint(d.Task), Renamed: []string{d.Task.ID}, Renames: []Rename{{ID: d.Task.ID, From: oldPath, To: path}}}, nil
}
func (s *Store) Move(ref string, o MoveOptions) (Result, error) {
	d, ts, e := s.load(ref)
	if e != nil {
		return Result{}, e
	}
	plan, e := rankPlan(ts, d.Task, o)
	if e != nil {
		return Result{}, e
	}
	return s.applyRanks(plan, d.Task)
}
func (s *Store) Reslug(ref, slug string) (Result, error) {
	d, _, e := s.load(ref)
	if e != nil {
		return Result{}, e
	}
	return s.rename(d, d.Task.Group, d.Task.Rank, slug)
}

// DescriptionSections are the sections after Goal in the task description
// pattern, in order (2026-11-16 vocabulary test: named sections +0.49 over
// none; "Relevant details" equals "Details", "Constraints" scores worse).
// Details was "Relevant details" before 8a0ybb; a file with the old name
// reads the same (OldDetails).
var DescriptionSections = []string{"Purpose", "Principle", "Details"}

func patternSections(o NewOptions) string {
	out := ""
	for i, v := range []string{o.Purpose, o.Principle, o.Details} {
		if strings.TrimSpace(v) != "" {
			out += "\n## " + DescriptionSections[i] + "\n" + strings.TrimSpace(v) + "\n"
		}
	}
	return out
}

// RecordEditHolders is the held_by write of hug task edit (zknz8h, finch's
// answer 2, E1): after an edit, the assignees of the task as it was (before)
// and as it is, where that side is doing, go into held_by, so an edit that
// makes or unmakes a holder leaves its name. It rewrites the edited file
// only; the caller commits.
func (s *Store) RecordEditHolders(ref string, before Task) error {
	d, _, e := s.load(ref)
	if e != nil {
		return e
	}
	var names []string
	for _, t := range []Task{before, d.Task} {
		if t.State == "doing" {
			names = append(names, t.Assignee...)
		}
	}
	n := len(d.Task.HeldBy)
	if e := holdBy(d, names...); e != nil {
		return e
	}
	if len(d.Task.HeldBy) == n {
		return nil
	}
	path, e := s.diskPath(d.Task.Path)
	if e != nil {
		return e
	}
	s.Invalidate()
	if e := AtomicWrite(path, d.Bytes()); e != nil {
		return e
	}
	return s.refreshWritten(d.Task.Path)
}

// holdBy records names as having held d's task (held_by), written at every
// take, budgeted or not (zknz8h): they may not change its budget later
// (finch's re-review of 2fc85e49, M3). held_by is never read as "is
// budgeted"; the budget and the estimate say that.
func holdBy(d *Document, names ...string) error {
	held := append([]string(nil), d.Task.HeldBy...)
	for _, n := range names {
		if n != "" && !contains(held, n) {
			held = append(held, n)
		}
	}
	if len(held) == len(d.Task.HeldBy) {
		return nil
	}
	return d.SetField("held_by", held)
}

// onlyUnknown: the one unmet wait is a CI run, which hug cannot read here
// (hug team run checks it, not a read), and no other holds the task. Any
// other condition is a person's wait, known or not: a load on a system with
// no load average, a branch this clone lacks, a date. Its fix stays the read.
func onlyUnknown(unmet []WaitDetail) (WaitDetail, bool) {
	if len(unmet) != 1 || !unmet[0].Unknown {
		return WaitDetail{}, false
	}
	if c, err := cond.Parse(unmet[0].Text); err != nil || c.Kind != cond.CI {
		return WaitDetail{}, false
	}
	return unmet[0], true
}

// unmetFixes are the ways out of waits that hold a task back (tyc8f8). A
// condition hug has read and found not met (a date, a load, a branch) keeps
// the read as its fix: an agent runs the fix line as it stands, and the wait
// is a person's and simply not over. Only a lone CI run, which hug cannot
// read here, gets the line that ends it first, and unmetProblem says what to
// look at before.
func unmetFixes(id string, unmet []WaitDetail) []string {
	show := "hug task show " + id
	if w, ok := onlyUnknown(unmet); ok {
		return []string{"hug task dep " + id + " --remove " + shq("when "+w.Text), show}
	}
	return []string{show}
}

// unmetProblem is WaitSummary, and for a lone CI run hug cannot read says to
// look at the run before the wait is removed.
func unmetProblem(unmet []WaitDetail) string {
	s := WaitSummary(unmet)
	if w, ok := onlyUnknown(unmet); ok {
		if c, err := cond.Parse(w.Text); err == nil && c.Kind == cond.CI {
			s += "; first look at the run: if CI run " + c.Ref + " has finished (gh run view " + c.Ref + "), end the wait"
		}
	}
	return s
}
