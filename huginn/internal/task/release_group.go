package task

import (
	"sort"
	"strconv"
	"strings"
)

// A release is an automatic group (75mxf3, Jørgen 2026-12-08): the tasks a
// tag shipped, read from facts hug's deduce already writes, never stored
// as a ticket of its own. A task is in every release its done_release or a
// "shipped in" note names; its open questions show only under the newest.

// releasesOf is every release tag a task's done_release and Notes name,
// oldest first: done_release when no note names it, then each shipped
// note's tag once.
func releasesOf(doneRelease, notes string) []string {
	var out []string
	add := func(tag string) {
		for _, t := range out {
			if t == tag {
				return
			}
		}
		out = append(out, tag)
	}
	var noted []string
	for _, m := range shippedLine().FindAllStringSubmatch(notes, -1) {
		noted = append(noted, m[1])
	}
	if doneRelease != "" {
		add(doneRelease)
	}
	for _, tag := range noted {
		add(tag)
	}
	return out
}

// NewestRelease is the highest release tag that shipped t ("" none): not the
// last one written, since a backfill can note an older tag after a newer one.
func NewestRelease(t Task) string {
	newest := ""
	for _, tag := range t.Releases {
		if newest == "" || tagAfter(tag, newest) {
			newest = tag
		}
	}
	return newest
}

// ReleaseGroup is a release and the tasks it shipped.
type ReleaseGroup struct {
	Tag     string
	Members []Task
}

// ReleaseGroups groups ts by release, newest tag first, members in the
// order of ts.
func ReleaseGroups(ts []Task) []ReleaseGroup {
	var out []ReleaseGroup
	at := map[string]int{}
	for _, t := range ts {
		for _, tag := range t.Releases {
			i, ok := at[tag]
			if !ok {
				i = len(out)
				at[tag] = i
				out = append(out, ReleaseGroup{Tag: tag})
			}
			out[i].Members = append(out[i].Members, t)
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return tagAfter(out[i].Tag, out[j].Tag) })
	return out
}

// ReleaseGroup returns the group of tag, ok false when no task is in it.
func ReleaseGroupOf(ts []Task, tag string) (ReleaseGroup, bool) {
	for _, g := range ReleaseGroups(ts) {
		if g.Tag == tag {
			return g, true
		}
	}
	return ReleaseGroup{}, false
}

// ReleaseAsked is t's open questions counted under tag: all of them under
// its newest release, none under an older one, so a question is shown once.
func ReleaseAsked(t Task, tag string) []AskedQuestion {
	if tag == "" || NewestRelease(t) != tag {
		return nil
	}
	return OpenQuestions(t)
}

// TagAfter says release tag a is newer than b.
func TagAfter(a, b string) bool { return tagAfter(a, b) }

// tagAfter says tag a is a newer release than b: numeric parts compared
// in order (v0.10.0 after v0.9.0), then as text.
func tagAfter(a, b string) bool {
	pa, pb := tagParts(a), tagParts(b)
	for i := 0; i < len(pa) && i < len(pb); i++ {
		if pa[i] != pb[i] {
			return pa[i] > pb[i]
		}
	}
	if len(pa) != len(pb) {
		return len(pa) > len(pb)
	}
	return a > b
}

func tagParts(tag string) []int {
	var out []int
	for _, f := range strings.FieldsFunc(tag, func(r rune) bool { return r < '0' || r > '9' }) {
		n, _ := strconv.Atoi(f)
		out = append(out, n)
	}
	return out
}

// releaseTitle is a hand-made release ticket's title ("Release v0.7.80"),
// the trial 75mxf3 started with before a release became an automatic group.
var releaseTitle = lazy(`^Release v\d`)

// releaseTicketAsk refuses a question on a ticket titled "Release vX" that
// names another ticket of the board: that question is asked on the shipped
// ticket, where its check is and where one question is enough (Jørgen
// 2026-11-25, answered twice). Other questions on it stay allowed.
func releaseTicketAsk(t Task, ts []Task, what, who string) error {
	if !releaseTitle().MatchString(t.Title) {
		return nil
	}
	known := map[string]bool{}
	for _, o := range ts {
		known[strings.ToLower(o.ID)] = true
	}
	for _, w := range strings.FieldsFunc(what, func(r rune) bool { return !(r >= '0' && r <= '9' || r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z') }) {
		if id := strings.ToLower(w); id != strings.ToLower(t.ID) && known[id] && idWord().MatchString(id) {
			if who == "" {
				who = "NAME"
			}
			return &Error{Kind: "ask-on-release-ticket", ID: t.ID, Value: "the question names " + id + ": ask it on that ticket, once, where its check is", Fix: "hug task ask " + id + " --to " + who + " " + strconv.Quote(what)}
		}
	}
	return nil
}
