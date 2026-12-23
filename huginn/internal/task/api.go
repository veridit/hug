package task

import "strings"

// TypeInfo is the short, agent-readable description used by `hug task types`.
type TypeInfo struct {
	Value       string `json:"value"`
	Description string `json:"description"`
}

var TypeDescriptions = []TypeInfo{
	{"feature", "Add a new user-visible capability."},
	{"bug", "Correct behavior that does not match expectations."},
	{"chore", "Maintain tooling, dependencies, or project infrastructure."},
	{"spike", "Investigate a question and record evidence."},
	{"docs", "Write or improve documentation."},
}

// NextHint returns the concrete follow-up command for this task's state.
func NextHint(t Task) string { return hint(t) }

// NextAt is NextHint on the board at root, for who: the ship step names
// the project's own way (hug.toml [board] ship, erv680), and a step due
// for another role is not who's (Step.NextFor).
func NextAt(t Task, root, who string) string { return StepAt(t, root).NextFor(who) }

// Get resolves human input once and reads the authoritative document.
func (s *Store) Get(ref string) (*Document, error) { d, _, e := s.load(ref); return d, e }

// Next syncs through Refresh before applying the rank-ordered filters.
func (s *Store) Next(f Filter) (Result, error) {
	ts, e := s.Tasks()
	if e != nil {
		return Result{}, e
	}
	if f.Aging == nil {
		a, ae := ReadAging(s.Root)
		if ae != nil {
			return Result{}, ae
		}
		f.Aging = &a
	}
	var handed func(Task) bool
	if f.Mine != "" {
		handed = s.handedOff(f.Mine)
	}
	r, e := nextWith(ts, f, handed)
	if e == nil && r.Task.ID != "" && r.Next == hint(r.Task) {
		r.Next = StepAt(r.Task, s.Root).NextFor(f.Me)
	}
	// A request on my task that another session received (anrxa8: one
	// recipient) is said, as information: nothing in next: acts on it.
	var went []string
	for _, t := range ts {
		for _, q := range WentElsewhere(t, f.Me, f.Coordinator) {
			went = append(went, WentLine(t.ID, q))
		}
	}
	if len(went) > 0 {
		if ne, ok := e.(*Error); ok && ne.Kind == "nothing-matches" {
			ne.Went = went
		} else if e == nil && r.Said == "" {
			r.Said = strings.Join(went, "\n")
		}
	}
	return r, e
}
