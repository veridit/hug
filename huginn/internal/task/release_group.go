package task

// ReleaseGroup is a release and the tasks it shipped (75mxf3).
type ReleaseGroup struct {
	Tag     string
	Members []Task
}

// ReleaseGroups groups ts by release, newest tag first.
func ReleaseGroups(ts []Task) []ReleaseGroup { return nil }

// ReleaseAsked is t's open questions counted under tag: all of them under
// its newest release, none under an older one.
func ReleaseAsked(t Task, tag string) []AskedQuestion { return nil }
