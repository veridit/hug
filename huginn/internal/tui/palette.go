package tui

import (
	"slices"
	"sort"
	"strings"

	"github.com/veridit/hug/huginn/internal/task"
)

type command struct {
	name, argument, description string
	// hidden commands still run when typed, but the palette lists them
	// under "filter" instead of at the top level.
	hidden bool
}

// The palette's global tree (05r3pg: the group after the context ones,
// palettetree.go): views under "view", every filter under "filter", then
// the field, then its values (2026-11-16, user). Hidden commands still run
// when typed.
var commands = []command{
	{"view", "view", "Overview, list, board, lint", false},
	{"overview", "", "At a glance", true}, {"list", "", "Ranked task list", true}, {"board", "", "State columns", true},
	{"lint", "", "Tasks with findings", true},
	{"filter", "field", "Narrow the tasks by a field", false},
	{"goto", "id", "Open a task by id", false},
	{"sort", "", "Order rows by fields, then Enter", false},
	{"sort rank", "", "Back to rank order, the order moves change", true},
	// grouping is automatic (0r39a5): typed, it says so; never listed.
	{"grouping", "", "Rows sharing a tag sit under it, by themselves", true},
	{"clear", "", "Back to every task, nothing narrowed", false},
	{"new", "title", "A new task, titled", false},
	{"rebalance", "", "Rekey rank prefixes; order unchanged", false},
	{"help", "", "All keys and commands", false},
	{"todo", "", "Filter todo", true}, {"doing", "", "Filter in progress", true}, {"done", "", "Filter completed", true},
	{"needs", "", "Filter tasks that need a task not yet done", true}, {"depends", "", "Filter tasks that need a task not yet done", true}, {"dropped", "", "Filter dropped", true},
	{"state", "state", "todo, doing, done, needs, dropped", true}, {"type", "type", "feature, bug, chore, spike, docs", true},
	{"priority", "priority", "critical, high, medium, low", true},
	{"tag", "tag", "One of the board's tags", true}, {"epic", "epic", "An epic and its children", true},
	{"assignee", "name", "Who is assigned", true},
}

// paletteFields are the branches under "filter", in display order.
var paletteFields = []string{"state", "type", "priority", "tag", "epic", "assignee"}

// completion is one palette row. branch rows open a further level; field is
// set on filter values so the row can show how many tasks it would leave.
type completion struct {
	value, description string
	branch             bool
	field, fieldValue  string
	// group is the heading the row is under: "CHECK", "TASK", or "" for
	// GLOBAL; key the key that does the same outside the palette.
	group, key string
}

// globalKey is the key that does what a global command does, here.
func (m model) globalKey(name string) string {
	switch name {
	case "view":
		return "v"
	case "filter":
		return "f"
	case "goto":
		return "#"
	case "sort":
		return "s"
	case "clear":
		return "F"
	case "new":
		return "N"
	case "help":
		return "?"
	}
	return ""
}

// filterKey is f and the field's letter in the filter picker.
func filterKey(field string) string {
	for _, f := range filterFields {
		if f.name == field {
			return "f " + f.letter
		}
	}
	return ""
}

func describe(name string) string {
	for _, c := range commands {
		if c.name == name {
			return c.description
		}
	}
	return ""
}

func (m model) values(name string) []string {
	set := map[string]bool{}
	switch name {
	case "state":
		for _, s := range append(append([]string{}, task.StateList...), "needs") {
			set[s] = true
		}
	case "type":
		for _, s := range task.Types {
			set[s] = true
		}
	}
	for _, t := range m.all {
		switch name {
		case "goto":
			set[t.ID] = true
		case "type":
			set[t.Type] = true
			if t.Type == "" {
				set["(none)"] = true
			}
		case "state":
			set[t.State] = true
		case "priority":
			set[t.Priority] = true
			if t.Priority == "" {
				set["(none)"] = true
			}
		case "assignee":
			if len(t.Assignee) == 0 {
				set["(unassigned)"] = true
			}
			for _, owner := range t.Assignee {
				set[owner] = true
			}
		case "tag":
			for _, s := range t.Labels {
				set[s] = true
			}
		case "epic":
			if m.epics[strings.ToLower(t.ID)] {
				set[t.ID+" "+t.Title] = true
			}
		}
	}
	var out []string
	for s := range set {
		if s != "" {
			out = append(out, s)
		}
	}
	sort.Strings(out)
	return out
}

// completions are the palette's rows for what is typed: the context
// groups first (CHECK, TASK), then the global tree (05r3pg).
func (m model) completions() []completion {
	raw := strings.TrimLeft(m.input.Value(), " ")
	var out []completion
	if _, isFilter := cutFilter(raw); !isFilter {
		out = m.contextCompletions(raw)
	}
	out = append(out, m.globalCompletions()...)
	if _, isFilter := cutFilter(raw); !isFilter {
		out = append(out, m.keyRowCompletions(raw)...) // after the task actions (chevj1)
	}
	return out
}

func (m model) globalCompletions() []completion {
	value := strings.TrimLeft(m.input.Value(), " ")
	prefix := ""
	if rest, ok := cutFilter(value); ok {
		prefix, value = "filter ", strings.TrimLeft(rest, " ")
	}
	name, arg, hasArg := strings.Cut(value, " ")
	if prefix != "" && hasArg {
		// "f g " opens group: after filter, a field may be shortened to
		// any prefix that names one field only (2026-11-16, user).
		name = expandField(name)
	}
	var out []completion
	// values lists a field's values that start with arg, as filter rows;
	// arg with ! first lists their ! forms (7zg9mf).
	values := func(field, arg string) {
		base, not := task.Not(arg)
		mark := ""
		if not {
			mark = "!"
		}
		vs := m.values(field)
		if field == "epic" { // "ID title": any part of the id finds it (ysct15)
			for _, c := range m.idRows("", base, vs, func(v string) string { id, _, _ := strings.Cut(v, " "); return id }, nil) {
				out = append(out, completion{value: "filter " + field + " " + mark + c.value, field: field, fieldValue: mark + c.value})
			}
			return
		}
		for _, v := range vs {
			if strings.HasPrefix(strings.ToLower(v), strings.ToLower(base)) {
				out = append(out, completion{value: "filter " + field + " " + mark + v, field: field, fieldValue: mark + v})
			}
		}
	}
	fields := func() {
		for _, f := range paletteFields {
			if strings.HasPrefix(f, name) {
				out = append(out, completion{value: "filter " + f + " ", description: describe(f), branch: true, key: filterKey(f)})
			}
		}
	}
	switch {
	case !hasArg && prefix != "":
		fields()
		// "filter done" finds the value without naming its field.
		if name != "" {
			for _, f := range paletteFields {
				values(f, name)
			}
		}
	case !hasArg:
		for _, c := range commands {
			if !c.hidden && strings.HasPrefix(c.name, name) {
				v := c.name
				if c.argument != "" {
					v += " "
				}
				out = append(out, completion{value: v, description: c.description, branch: c.argument != "" && c.name != "new", key: m.globalKey(c.name)})
			}
		}
		// Typing a field name finds it without spelling out "filter",
		// and a view's without "view" ("bo" is board, 05r3pg).
		if name != "" && !strings.HasPrefix("filter", name) {
			fields()
		}
		if name != "" && !strings.HasPrefix("view", name) {
			for _, v := range views {
				if strings.HasPrefix(v.name, name) {
					out = append(out, completion{value: v.name, description: describe(v.name), key: "v " + v.key})
				}
			}
		}
	case name == "view":
		for _, v := range views {
			if strings.HasPrefix(v.name, strings.TrimLeft(arg, " ")) {
				out = append(out, completion{value: "view " + v.name, description: describe(v.name), key: "v " + v.key})
			}
		}
	default:
		arg = strings.TrimLeft(arg, " ")
		if name != "goto" {
			values(name, arg)
			break
		}
		title := func(id string) string {
			for _, t := range m.all {
				if t.ID == id {
					return t.Title
				}
			}
			return ""
		}
		out = append(out, m.idRows("goto ", arg, m.values(name), nil, title)...)
	}
	return out
}
func (m *model) complete() {
	cs := m.completions()
	if len(cs) == 0 {
		m.message = "no completions; Esc closes palette"
		return
	}
	m.completion = min(m.completion, len(cs)-1)
	m.input.SetValue(cs[m.completion].value)
	m.input.CursorEnd()
	m.completion = 0
}

// cutFilter removes a leading "filter " or its short form "f ".
func cutFilter(value string) (string, bool) {
	for _, p := range []string{"filter ", "f "} {
		if rest, ok := strings.CutPrefix(value, p); ok {
			return rest, true
		}
	}
	return value, false
}

// expandField turns a shortened field name into the full one when exactly
// one field starts with it; anything else comes back unchanged. One letter
// is the filter picker's letter (f t is type, f l is tag), as before tag
// and type shared a first letter (txjkrm).
func expandField(name string) string {
	if name == "" {
		return name
	}
	for _, f := range filterFields {
		if f.letter == name {
			return f.name
		}
	}
	found := ""
	for _, f := range paletteFields {
		if f == name {
			return f
		}
		if strings.HasPrefix(f, name) {
			if found != "" {
				return name
			}
			found = f
		}
	}
	if found != "" {
		return found
	}
	return name
}

// unfilter drops the leading "filter", so "filter state todo" runs as
// "state todo", and "f s todo" does too.
func unfilter(value string) string {
	value = strings.TrimSpace(value)
	if rest, ok := cutFilter(value); ok {
		rest = strings.TrimSpace(rest)
		if name, arg, hasArg := strings.Cut(rest, " "); hasArg {
			return expandField(name) + " " + strings.TrimSpace(arg)
		}
		return rest
	}
	return value
}
func (m model) commandReady() bool {
	value := unfilter(m.input.Value())
	if value == "filter" || value == "f" {
		return false
	}
	name, arg, _ := strings.Cut(value, " ")
	for _, c := range commands {
		if c.name == name {
			return c.argument == "" || strings.TrimSpace(arg) != ""
		}
	}
	return false
}
func (m *model) executeCommand() bool {
	value := unfilter(m.input.Value())
	name, arg, _ := strings.Cut(value, " ")
	arg = strings.TrimSpace(arg)
	switch name {
	case "view":
		if _, ok := pickViewName(arg); !ok {
			m.message = "unknown view: " + arg + "; overview, list, board or lint"
			return false
		}
		m.setView(arg)
	case "new":
		m.requestAction("n", arg)
	case "rebalance":
		m.askRun([]string{"rebalance"}, "")
	case "overview", "list", "board", "lint":
		m.setView(name)
	case "todo", "doing", "done", "dropped", "depends", "needs":
		m.filterHere("state", name) // in the view shown (ht3cdx)
	case "group":
		// Groups are tags now (0r39a5).
		m.message = "groups are tags now: : group is gone\nfix: : tag " + strings.TrimPrefix(arg, "!")
		return false
	case "state", "type", "priority", "tag", "assignee", "epic":
		// ': state !done' keeps every task but those (7zg9mf): the value
		// is checked without its !, which the chip then shows.
		base, not := task.Not(arg)
		if name == "epic" {
			// Accept the bare id (or prefix) as well as "ID title".
			if rows := m.idRows("", strings.ToLower(base), m.values("epic"), func(v string) string { id, _, _ := strings.Cut(v, " "); return id }, nil); base != "" && len(rows) > 0 {
				base = rows[0].value
			}
		}
		if !contains(m.values(name), stateLabel(base, name)) {
			m.message = "unknown " + name + ": " + arg
			return false
		}
		if not {
			base = "!" + base
		}
		m.filterHere(name, base) // in the view shown (ht3cdx)
	case "goto":
		t, err := task.Resolve(m.all, arg)
		if err != nil {
			m.message = err.Error()
			return false
		}
		m.openTask(t)
	case "grouping":
		// Automatic (0r39a5, crab 01:00Z): typed, it says so; not listed.
		return m.groupingRefused()
	case "clear":
		m.clearFilters()
	case "help":
		m.help = true
		m.helpViewport.GotoTop()
	default:
		m.message = "unknown command: " + name
		return false
	}
	m.message = ""
	return true
}

// paletteFreeText says whether the palette row being typed takes free text
// (a title, a reason, a note, a request, a check): there ? is text, and help
// is F1. While the palette picks from choices (a command, a field, an id) ?
// opens help (ysct15): no id or palette word has a ? in it.
func (m model) paletteFreeText() bool {
	value := strings.TrimLeft(m.input.Value(), " ")
	name, rest, spaced := strings.Cut(value, " ")
	if !spaced {
		return false
	}
	if _, isFilter := cutFilter(value); isFilter {
		return false
	}
	if name == "new" {
		return true
	}
	it, _, ok := m.contextItem(name)
	if !ok {
		return false
	}
	if name == "set" {
		field, _, _ := strings.Cut(rest, " ")
		vs, _ := m.setValues(field, task.Task{})
		return strings.Contains(rest, " ") && vs == nil && slices.ContainsFunc(setFields, func(f struct{ name, desc string }) bool { return f.name == field })
	}
	return it.arg != "" && it.sub == nil
}
