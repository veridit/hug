package tui

import (
	"strings"

	"github.com/veridit/hug/huginn/internal/task"
)

// r6ksdf (Jørgen, 1 January): since ysct15 the palette's rows match any part of
// an id, but Enter ran the letters typed ("not-found: 7e6z"). Where the last
// word of the line names a task (link, unlink, goto, dep, set parent, the epic
// filter), Enter now runs the row the list marks, and the confirm line names
// the whole id. Free text (a note, a goal, a wait, a check) has no such word
// and is never replaced.

// idWordAt is the part of an id typed at the end of value, and the words
// before it, when value is a command whose last word names a task; "" when it
// is not, or when nothing is typed there yet.
func idWordAt(value string) (head, part string) {
	value = unfilter(strings.TrimLeft(value, " "))
	words := strings.Fields(value)
	if len(words) < 2 || strings.HasSuffix(value, " ") {
		return "", ""
	}
	need := 0 // words the command has before the id
	switch words[0] {
	case "goto", "unlink", "epic":
		need = 1
	case "link", "dep":
		need = 2 // the kind (parent, dependency, dependent), or add/remove
	case "set":
		if words[1] != "parent" {
			return "", ""
		}
		need = 2
	default:
		return "", ""
	}
	// A link or dep names the task by id or by words of its title (2vjb3c):
	// everything after the kind is what is typed.
	if len(words) != need+1 && !(len(words) > need && (words[0] == "link" || words[0] == "dep")) {
		return "", ""
	}
	return strings.Join(words[:need], " ") + " ", strings.Join(words[need:], " ")
}

// enterOnMarkedRow makes the typed line the marked row's when the line ends
// in a part of an id. It reports true when Enter must stop there: no row
// matches, and the message says so.
func (m *model) enterOnMarkedRow() bool {
	head, part := idWordAt(m.input.Value())
	if part == "" {
		return false
	}
	all := m.completions()
	ofHead := func(c completion) bool {
		v := strings.ToLower(unfilter(c.value))
		return strings.HasPrefix(v, strings.ToLower(head)) && len(v) > len(head)
	}
	var first *completion
	for i := range all {
		if ofHead(all[i]) {
			first = &all[i]
			break
		}
	}
	if first == nil {
		if _, err := task.Resolve(m.all, part); err == nil || part == "none" {
			return false // a whole id, a slug, an alias or a prefix: as typed, as before
		}
		what := "open task"
		if head == "goto " {
			what = "task"
		}
		m.message = "no " + what + " matches " + part
		return true
	}
	marked := *first
	if i := m.completion; i > 0 && i < len(all) && ofHead(all[i]) {
		marked = all[i]
	}
	m.input.SetValue(marked.value)
	m.input.CursorEnd()
	m.completion = 0
	return false
}
