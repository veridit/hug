package tui

import (
	"slices"
	"strings"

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
	return m.idRows("link "+kind+" ", strings.TrimLeft(typed, " "), m.linkTargets(linkKind(kind), t), nil, m.taskTitle)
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
