package task

import (
	"fmt"
	"sort"
	"strings"

	"github.com/veridit/hug/internal/sharefile"
)

// Groups are tags now (0r39a5, Jørgen 2026-12-02 19:32Z): a task belongs
// to at most one epic (structure) and has any number of tags (area). hug
// upgrade turns each group: line into a tag and removes the line. A board
// still in layout 2 has its groups as folders; its layout step tags them
// as it moves the files (Layout3Fields), so this step sees none there.

// GroupPlan is what MigrateGroups did or would do.
type GroupPlan struct {
	Changed []string       // task paths written (or to write)
	Lines   []string       // one per task with a group: "ID: group G -> tag G" (an empty group: is only counted)
	Groups  map[string]int // group -> tasks it tagged
	Tagged  int            // tasks that got a tag (some had it already)
}

// Summary is the upgrade's part line: "3 tasks: groups become tags
// (later 2, ops 1)", with the tasks whose group: was empty after.
func (p GroupPlan) Summary() string {
	named := 0
	var parts []string
	for _, g := range sortedKeys(p.Groups) {
		named += p.Groups[g]
		parts = append(parts, fmt.Sprintf("%s %d", g, p.Groups[g]))
	}
	var out []string
	if named > 0 {
		out = append(out, fmt.Sprintf("%d tasks: groups become tags (%s)", named, strings.Join(parts, ", ")))
	}
	if empty := len(p.Changed) - named; empty > 0 {
		out = append(out, fmt.Sprintf("%d tasks: an empty group: line removed", empty))
	}
	return strings.Join(out, "; ")
}

// MigrateGroups makes every layout-3 task's group: a tag and removes the
// line; dryRun writes nothing. A second run finds no group: line.
func (s *Store) MigrateGroups(dryRun bool) (GroupPlan, error) {
	p := GroupPlan{Groups: map[string]int{}}
	ts, e := s.Tasks()
	if e != nil {
		return p, e
	}
	sort.SliceStable(ts, func(i, j int) bool { return ts[i].Path < ts[j].Path })
	for _, t := range ts {
		if _, layout3 := IDPath(t.Path); !layout3 {
			continue
		}
		path, e := s.diskPath(t.Path)
		if e != nil {
			return p, e
		}
		raw, e := sharefile.ReadFile(path)
		if e != nil {
			return p, e
		}
		d := Parse(t.Path, raw)
		if _, ok := d.fields["group"]; !ok {
			continue
		}
		if d.frontEnd < 0 || !d.frontmatterValid {
			return p, &Error{Kind: "broken-file", ID: t.ID, Value: t.Path, Fix: "hug task lint " + t.ID}
		}
		g := strings.TrimSpace(d.Task.Group)
		if e = d.RemoveField("group"); e != nil {
			return p, e
		}
		line := ""
		if g != "" {
			p.Groups[g]++
			line = t.ID + ": group " + g + " -> tag " + g
			if !contains(d.Task.Labels, g) {
				p.Tagged++
				if e = d.SetField("labels", append(append([]string{}, d.Task.Labels...), g)); e != nil {
					return p, e
				}
			}
		}
		p.Changed = append(p.Changed, t.Path)
		if line != "" {
			p.Lines = append(p.Lines, line)
		}
		if dryRun {
			continue
		}
		s.Invalidate()
		if e = AtomicWrite(path, d.Bytes()); e != nil {
			return p, e
		}
	}
	return p, nil
}
