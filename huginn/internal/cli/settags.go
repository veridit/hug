package cli

import (
	"fmt"
	"strings"

	"github.com/veridit/hug/huginn/internal/task"
)

// setTagMany is hug task set ID ID... --tag SPEC... (hthb2n): the one
// many-task form of set, for the TUI's tag+ and tag- on marked rows. It
// writes all the tasks or none (a refused one is named and nothing is
// written) and commits once.
func (a *App) setTagMany(s *session, f flags) (Reply, error) {
	for _, field := range []string{"state", "type", "priority", "label", "title", "assignee", "parent", "budget", "goal", "purpose", "principle", "details", "accept"} {
		if f.has(field) {
			return nil, usage("set with several ids takes only --tag: --"+field+" changes one task", "hug task set "+f.args[0]+" --"+field+" VALUE")
		}
	}
	if len(f.values["tag"]) == 0 {
		return nil, usage("set with several ids needs --tag NAME, --tag OLD=NEW or --tag OLD=", "hug task set --help")
	}
	ids := make([]string, len(f.args))
	for i, id := range f.args {
		ids[i] = task.BareRef(id)
	}
	res, e := s.s.TagMany(ids, f.values["tag"])
	if e != nil {
		return nil, e
	}
	changed := false
	for _, r := range res.Results {
		changed = changed || r.Changed
	}
	if changed {
		if e = s.commit("hug task set " + strings.Join(ids, " ") + " --tag " + strings.Join(f.values["tag"], " --tag ")); e != nil {
			return nil, e
		}
	}
	var said []string
	var after []task.Task
	for i, spec := range f.values["tag"] {
		said = append(said, tagSaid(spec, res.Per[i], len(ids)))
	}
	for _, r := range res.Results {
		after = append(after, r.Task)
	}
	reply := Reply{"message": strings.Join(said, " · "), "changed": changed, "next": "hug task show " + res.Results[0].Task.ID, "tasks": ids}
	if l := s.tagAdvice(f.values["tag"], after); l != nil {
		reply["lint"] = l
	}
	return reply, nil
}

// tagSaid says what spec did to changed of total tasks (hthb2n, crab's
// ruling 5): "#ui on 3 tasks", "#ui already on 1 of 3".
func tagSaid(spec string, changed, total int) string {
	old, repl, isReplace := strings.Cut(spec, "=")
	old, repl = strings.TrimSpace(old), strings.TrimSpace(repl)
	var did, not string
	switch {
	case isReplace && old == "" && repl == "":
		did, not = "empty tags off %s", "no empty tags on %d of %d"
	case !isReplace:
		did, not = "#"+old+" on %s", "#"+old+" already on %d of %d"
	case repl == "":
		did, not = "#"+old+" off %s", "#"+old+" not on %d of %d"
	default:
		did, not = "#"+old+" → #"+repl+" on %s", "#"+old+" not on %d of %d"
	}
	noun := fmt.Sprintf("%d tasks", changed)
	if changed == 1 {
		noun = "1 task"
	}
	switch {
	case changed == total:
		return fmt.Sprintf(did, noun)
	case changed == 0:
		return fmt.Sprintf(not, total, total)
	}
	return fmt.Sprintf(did, noun) + "; " + fmt.Sprintf(strings.TrimPrefix(not, "#"+old+" "), total-changed, total)
}

// tagAdvice is the unlisted-tag advice for the tags specs added to ts, the
// one lint prints (txjkrm); nil when every one is listed.
func (s *session) tagAdvice(specs []string, ts []task.Task) *TaskLint {
	list, e := task.Tags(s.r.Dir)
	if e != nil {
		return nil
	}
	added := map[string]bool{}
	for _, spec := range specs {
		old, repl, isReplace := strings.Cut(spec, "=")
		if name := strings.TrimSpace(old); !isReplace && name != "" {
			added[name] = true
		} else if r := strings.TrimSpace(repl); isReplace && r != "" {
			added[r] = true
		}
	}
	var out []task.Finding
	idOf := map[string]string{}
	for _, t := range ts {
		idOf[t.Path] = t.ID
	}
	ids := map[string][]string{}
	for _, f := range task.TagFindings(list, ts) {
		for name := range added {
			if strings.HasPrefix(f.Problem, "unlisted tag: "+name+" ") {
				if len(ids[f.Problem]) == 0 {
					out = append(out, f)
				}
				ids[f.Problem] = append(ids[f.Problem], idOf[f.Path])
			}
		}
	}
	if len(out) == 0 {
		return nil
	}
	// A variant's fix is a set on one task; with several, one set for them all.
	for i, f := range out {
		if first := idOf[f.Path]; len(ids[f.Problem]) > 1 && strings.HasPrefix(f.Fix, "hug task set "+first+" ") {
			out[i].Fix = "hug task set " + strings.Join(ids[f.Problem], " ") + strings.TrimPrefix(f.Fix, "hug task set "+first)
			out[i].Fixes = []string{out[i].Fix}
		}
	}
	return &TaskLint{Findings: out, Fix: out[0].Fix}
}
