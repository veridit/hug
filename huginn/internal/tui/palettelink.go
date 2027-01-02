package tui

import (
	"slices"
	"sort"
	"strings"
	"sync"

	"github.com/charmbracelet/x/ansi"

	"github.com/veridit/hug/huginn/internal/task"
)

// link and unlink (e8x1vv, jhf 2026-12-19 on 6841af): the words a person
// looks for, over the commands that exist: set --parent and dep
// --add/--remove. No new store path and no new key.

// linkKind is the kind a typed word names: needs and needed-by are the words
// of kmrp2g; dependency and dependent, typed before, still mean the same.
func linkKind(w string) string {
	switch w {
	case "needs", "dependency":
		return "dependency"
	case "needed-by", "dependent":
		return "dependent"
	}
	return w
}

// linkKinds are link's choices: the word typed, what it does.
var linkKinds = []struct{ name, desc string }{
	{"parent", "as child of (parent)"},
	{"needs", "as a task it needs"},
	{"needed-by", "as a task that needs it"},
}

// oldWord is the word typed before kmrp2g for each new one: its prefix is
// still completed, to the new word.
var oldWord = map[string]string{"needs": "dependency", "needed-by": "dependent"}

func (m model) taskTitle(id string) string {
	for _, v := range m.all {
		if v.ID == id {
			return oneLine(v.Title)
		}
	}
	return ""
}

func notClosed(v task.Task) bool { return v.State != "done" && v.State != "dropped" }

// dependsOn says whether t lists id as a dependency.
func dependsOn(t task.Task, id string) bool {
	for _, d := range t.Dependencies {
		if strings.EqualFold(d.Ref, id) {
			return true
		}
	}
	return false
}

// linkTargets are the ids kind can name for t: a parent must be a task
// without a parent, and none at all when t has children (hug keeps two
// levels, as task.parentFor allows).
func (m model) linkTargets(kind string, t task.Task) []string {
	var ids []string
	for _, v := range m.all {
		if v.ID == t.ID || !notClosed(v) {
			continue
		}
		switch kind {
		case "parent":
			if v.Parent == "" && !strings.EqualFold(t.Parent, v.ID) {
				ids = append(ids, v.ID)
			}
		case "dependency":
			if !dependsOn(t, v.ID) {
				ids = append(ids, v.ID)
			}
		case "dependent":
			if !dependsOn(v, t.ID) {
				ids = append(ids, v.ID)
			}
		}
	}
	if kind == "parent" && len(task.Children(t, m.all)) > 0 {
		return nil
	}
	return ids
}

func linkSub(m model, t task.Task, rest string) []completion {
	kind, typed, hasID := strings.Cut(rest, " ")
	if !hasID {
		var out []completion
		for _, k := range linkKinds {
			if (strings.HasPrefix(k.name, kind) || kind != "" && linkKind(k.name) != k.name && strings.HasPrefix(oldWord[k.name], kind)) && (k.name != "parent" || len(task.Children(t, m.all)) == 0) {
				out = append(out, completion{value: "link " + k.name + " ", description: k.desc, branch: true})
			}
		}
		return out
	}
	return m.taskRows("link "+kind+" ", strings.TrimLeft(typed, " "), m.linkTargets(linkKind(kind), t), m.taskTitle)
}

func linkArgs(m model, t task.Task, rest string) []string {
	kind, id, _ := strings.Cut(strings.TrimSpace(rest), " ")
	id = strings.TrimSpace(id)
	if id == "" {
		return nil
	}
	switch linkKind(kind) {
	case "parent":
		return []string{"set", t.ID, "--parent", id}
	case "dependency":
		return []string{"dep", t.ID, "--add", id}
	case "dependent":
		return []string{"dep", id, "--add", t.ID}
	}
	return nil
}

// unlinkTargets are the links t has, as "kind id" in the order of unlink's
// help: its parent, what it depends on, what depends on it.
func (m model) unlinkTargets(t task.Task) []string {
	var out []string
	if t.Parent != "" {
		out = append(out, "parent "+t.Parent)
	}
	for _, d := range t.Dependencies {
		out = append(out, "needs "+d.Ref)
	}
	for _, v := range m.all {
		if v.ID != t.ID && dependsOn(v, t.ID) {
			out = append(out, "needed-by "+v.ID)
		}
	}
	// The focused link first (ggy459), the others in the order above.
	if f := m.focusedLink(t); f != "" {
		if i := slices.Index(out, f); i > 0 {
			out = append([]string{f}, slices.Delete(out, i, i+1)...)
		}
	}
	return out
}

func unlinkSub(m model, t task.Task, rest string) []completion {
	idOf := func(v string) string { _, id, _ := strings.Cut(v, " "); return id }
	return m.idRows("unlink ", rest, m.unlinkTargets(t), idOf, func(v string) string { return m.taskTitle(idOf(v)) })
}

func unlinkArgs(m model, t task.Task, rest string) []string {
	kind, id, _ := strings.Cut(strings.TrimSpace(rest), " ")
	id = strings.TrimSpace(id)
	if id == "" {
		return nil
	}
	switch linkKind(kind) {
	case "parent":
		return []string{"set", t.ID, "--parent", "none"}
	case "dependency":
		return []string{"dep", t.ID, "--remove", id}
	case "dependent":
		return []string{"dep", id, "--remove", t.ID}
	}
	return nil
}

var linkItems = []ctxItem{
	{name: "link", verb: "set", desc: "Link it: as child of, a task it needs, a task that needs it", arg: "how", avail: always, sub: linkSub, args: linkArgs},
	{name: "unlink", verb: "set", desc: "Unlink its parent or a task it needs", arg: "which",
		avail: func(m model, t task.Task) bool { return len(m.unlinkTargets(t)) > 0 }, sub: unlinkSub, args: unlinkArgs},
}

// taskRows are the rows of a step that names a task (2vjb3c): the ids that
// hold what is typed (idRows: prefix first, then inside), then the tasks whose
// title words the board's / search finds, in its order. A "/" first is the
// search alone. ids are the tasks the step may name.
func (m model) taskRows(prefix, typed string, ids []string, _ func(string) string) []completion {
	titles := make(map[string]string, len(m.all))
	for _, v := range m.all {
		titles[v.ID] = oneLine(v.Title)
	}
	desc := func(id string) string { return titles[id] }
	var rows []completion
	words := strings.TrimSpace(strings.TrimPrefix(typed, "/"))
	if !strings.HasPrefix(typed, "/") {
		rows = m.idRows(prefix, typed, ids, nil, desc)
	}
	if words == "" {
		return rows
	}
	have := make(map[string]bool, len(rows))
	for _, r := range rows {
		have[strings.TrimPrefix(r.value, prefix)] = true
	}
	allowed := make(map[string]bool, len(ids))
	for _, id := range ids {
		allowed[id] = true
	}
	for _, id := range m.titleHits(words) {
		if allowed[id] && !have[id] {
			rows = append(rows, completion{value: prefix + id, description: desc(id)})
		}
	}
	return rows
}

// titleHits are the ids of the tasks the board's / search finds for words,
// in its order: the index's ranking first, then the substring matches in
// board order (applyFilter).
func (m model) titleHits(words string) []string {
	var out []string
	seen := map[string]bool{}
	byPath := make(map[string]string, len(m.all))
	for _, v := range m.all {
		byPath[v.Path] = v.ID
	}
	for _, p := range m.rankedPaths(words) {
		if id, ok := byPath[p]; ok && !seen[id] {
			seen[id] = true
			out = append(out, id)
		}
	}
	for _, v := range m.all {
		if !seen[v.ID] && searchMatches(v, words) {
			seen[v.ID] = true
			out = append(out, v.ID)
		}
	}
	// The title that holds the typed text as it stands first, then the titles
	// that hold all its words, then the search's own order (2vjb3c).
	titles := make(map[string]string, len(m.all))
	for _, v := range m.all {
		titles[v.ID] = strings.ToLower(v.Title)
	}
	phrase := strings.ToLower(strings.Join(strings.Fields(words), " "))
	tier := func(id string) int {
		t := strings.Join(strings.Fields(titles[id]), " ")
		if strings.Contains(t, phrase) {
			return 0
		}
		for _, w := range strings.Fields(phrase) {
			if !strings.Contains(t, w) {
				return 2
			}
		}
		return 1
	}
	sort.SliceStable(out, func(i, j int) bool { return tier(out[i]) < tier(out[j]) })
	return out
}

// titleOf is the title of the task ref names (an id), "" when none.
func (m model) titleOf(ref string) string {
	for _, v := range m.all {
		if strings.EqualFold(v.ID, ref) {
			return oneLine(v.Title)
		}
	}
	return ""
}

// runSentence says a link command in a person's words (2vjb3c): the task he
// picked carries its title, the second part is cut to fit room cells, never
// the ids. ok is false for a command this does not know.
func (m model) runSentence(args []string, room int) (string, bool) {
	with := func(before, id, after string) string {
		title := m.titleOf(id)
		if title == "" {
			return before + id + after
		}
		avail := room - ansi.StringWidth(before+id+" ()"+after)
		if r := []rune(title); len(r) > avail {
			if avail < 2 {
				return before + id + after
			}
			title = string(r[:avail-1]) + "…"
		}
		return before + id + " (" + title + ")" + after
	}
	subject, _ := m.subject()
	switch {
	case len(args) == 4 && args[0] == "dep" && (args[2] == "--add" || args[2] == "--remove"):
		verb := " needs "
		if args[2] == "--remove" {
			verb = " no longer needs "
		}
		if strings.EqualFold(args[1], subject.ID) || subject.ID == "" {
			return with(args[1]+verb, args[3], ""), true
		}
		return with("", args[1], verb+args[3]), true
	case len(args) == 4 && args[0] == "set" && args[2] == "--parent":
		if args[3] == "none" {
			return "take " + args[1] + " out of its epic", true
		}
		return with("put "+args[1]+" in the epic ", args[3], ""), true
	}
	return "", false
}

// searchMemo remembers the index's ranking of the last words asked (2vjb3c):
// the palette builds its rows on every key and every frame, the index is asked
// once per changed text. Model copies share it.
type searchMemo struct {
	mu    sync.Mutex
	words string
	n     int // the board's size the answer was for
	paths []string
	have  bool
	Calls int // how often the index was asked, for the tests
}

func (m model) rankedPaths(words string) []string {
	if m.opts.Search == nil {
		return nil
	}
	c := m.linkMemo
	if c == nil {
		paths, _ := m.opts.Search(words)
		return paths
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.have && c.words == words && c.n == len(m.all) {
		return c.paths
	}
	paths, e := m.opts.Search(words)
	if e != nil {
		paths = nil
	}
	c.words, c.n, c.paths, c.have = words, len(m.all), paths, true
	c.Calls++
	return paths
}

// noChoicesLine is the palette's line when it lists nothing. In the step that
// names a task it says why: the id is a closed task, or no task has it (2vjb3c).
func (m model) noChoicesLine() string {
	tail := "Esc goes up a level; " + m.helpKey() + " shows help"
	head, part := idWordAt(m.input.Value())
	words := strings.Fields(head)
	linking := len(words) == 2 && (words[0] == "link" || words[0] == "dep")
	q := strings.TrimSpace(strings.TrimPrefix(part, "/"))
	if !linking || q == "" {
		return "no choices: " + tail
	}
	lq := strings.ToLower(q)
	for _, v := range m.all {
		if !notClosed(v) && (strings.Contains(strings.ToLower(v.ID), lq) || searchMatches(v, q)) {
			// The title is cut to fit, never the id or the reason.
			reason := " is " + v.State + ": only an open task can be linked. " + tail
			room := m.width - 2 - len([]rune(v.ID+" ()"+reason))
			title := oneLine(v.Title)
			if r := []rune(title); len(r) > room {
				title = string(r[:max(room-1, 0)]) + "…"
			}
			if title == "…" || title == "" {
				return v.ID + reason
			}
			return v.ID + " (" + title + ")" + reason
		}
	}
	return "no open task matches " + q + ". " + tail
}
