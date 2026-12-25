package task

// Cover values: what the reviews of a task say about its last commit.
const (
	CoverCovered = "covered" // a counting review covers the last commit
	CoverOlder   = "older"   // a counting review exists, but of an older commit
	CoverNone    = "none"    // no counting review at all
)

// NotReviewed is true for a finished task with no counting review of any
// commit (33yvtg): its page and hug task ls say "not reviewed". It reads the
// task only, no git; done is never refused for it. A task with no Sessions
// line was worked before hug recorded reviews and sessions, so hug cannot know
// and says nothing.
func NotReviewed(t Task) bool {
	if t.State != "done" || len(t.Sessions) == 0 {
		return false
	}
	_, ok := Counting(t, "", nil, "")
	return !ok
}

// Coverage says whether a counting review covers tip (Counting, with git's
// answer contains), only an older one does, or none does.
func Coverage(t Task, tip string, contains func(ancestor, descendant string) bool, since string) (string, ReviewRecord) {
	if r, ok := Counting(t, tip, contains, since); ok {
		return CoverCovered, r
	}
	if r, ok := Counting(t, "", nil, ""); ok {
		return CoverOlder, r
	}
	return CoverNone, ReviewRecord{}
}

// AllOwnTicked says every check of t that who does is settled: none is
// open but another party's (a mark, a person's), and t has checks.
func AllOwnTicked(t Task, people []Person, who string) bool {
	return len(t.Acceptance) > 0 && onlyOthersOpen(t, people, who, "")
}
