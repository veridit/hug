package task

import (
	"bufio"
	"os"
	"sort"
	"strconv"
	"strings"
)

// Tags (txjkrm): each board lists its tags in hug.toml, top level,
//
//	tags = ["compiler", "parser", "performance"]
//
// optionally with the merges it has decided, a variant and the listed tag
// it means:
//
//	[tag_merges]
//	perf = "performance"
//
// Tags carry no meaning to hug: display, filter, group only. The list is
// the truth; a task's tag not on it is an unlisted-tag finding. A board
// with no list is not judged. The task field is still labels; check 5's
// hug upgrade renames it.

// TagList is a board's tags and its stated merges (variant -> listed tag).
type TagList struct {
	List   []string
	Merges map[string]string
}

// Tags reads hug.toml's top-level tags = [...] (it may span lines) and
// [tag_merges]. No file or no key: an empty TagList.
func Tags(root string) (TagList, error) {
	var out TagList
	f, e := os.Open(configPath(root))
	if os.IsNotExist(e) {
		return out, nil
	}
	if e != nil {
		return out, e
	}
	defer f.Close()
	scan := bufio.NewScanner(f)
	section, value, open := "", "", false
	for scan.Scan() {
		line := strings.TrimSpace(scan.Text())
		if open {
			value += " " + line
			if strings.Contains(line, "]") {
				out.List, open = tomlStrings(value), false
			}
			continue
		}
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if strings.HasPrefix(line, "[") {
			section = strings.TrimSpace(strings.Trim(line, "[]"))
			continue
		}
		key, v, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		key = strings.TrimSpace(key)
		switch {
		case section == "" && key == "tags":
			v = strings.TrimSpace(v)
			if strings.HasPrefix(v, "[") && !strings.Contains(v, "]") {
				value, open = v, true
				continue
			}
			out.List = tomlStrings(v)
		case section == "tag_merges":
			if out.Merges == nil {
				out.Merges = map[string]string{}
			}
			out.Merges[scalar(key)] = scalar(v)
		}
	}
	return out, scan.Err()
}

// tagKey is a tag as variants compare: case, - and _ do not count.
func tagKey(s string) string {
	return strings.Map(func(r rune) rune {
		if r == '-' || r == '_' {
			return -1
		}
		return r
	}, strings.ToLower(strings.TrimSpace(s)))
}

// TagFindings flags each open task's tag that is not on the list. A
// variant of a listed tag (the same word ignoring case, - and _, or a
// merge [tag_merges] states) has one fix: replace it with the listed tag.
// Any other has two: add it to the list, or remove it from the task.
func TagFindings(list TagList, ts []Task) []Finding {
	if len(list.List) == 0 {
		return nil
	}
	listed := map[string]bool{}
	byKey := map[string]string{}
	for _, t := range list.List {
		listed[t] = true
		if _, ok := byKey[tagKey(t)]; !ok {
			byKey[tagKey(t)] = t
		}
	}
	var out []Finding
	for _, t := range ts {
		if t.State == "done" || t.State == "dropped" {
			continue
		}
		for _, l := range t.Labels {
			if listed[l] || IsSystemTag(l) {
				continue
			}
			want, ok := list.Merges[l]
			if !ok || !listed[want] {
				want, ok = byKey[tagKey(l)]
			}
			if ok {
				fix := "hug task set " + t.ID + " --tag " + l + "=" + want
				out = append(out, Finding{Path: t.Path, Line: 1, Code: "unlisted-tag",
					Problem: "unlisted tag: " + l + " is a variant of " + want + ", which hug.toml tags lists",
					Fix:     fix, Fixes: []string{fix}})
				continue
			}
			if strings.TrimSpace(l) == "" {
				// An empty tag is dropped by --tag = (h7c6jz); there is no
				// name to add to the list.
				fix := "hug task set " + t.ID + " --tag ="
				out = append(out, Finding{Path: t.Path, Line: 1, Code: "unlisted-tag",
					Problem: "unlisted tag: an empty tag is on the task",
					Fix:     fix, Fixes: []string{fix}})
				continue
			}
			add, drop := "hug task tags add "+l, "hug task set "+t.ID+" --tag "+l+"="
			out = append(out, Finding{Path: t.Path, Line: 1, Code: "unlisted-tag",
				Problem: "unlisted tag: " + l + " is not in hug.toml tags",
				Fix:     add, Fixes: []string{add, drop}})
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Path < out[j].Path })
	return out
}

// NameShown is how many tags the new-task line names before "N more".
const NameShown = 8

// openTagCounts counts the listed tags on open tasks.
func openTagCounts(ts []Task) map[string]int {
	counts := map[string]int{}
	for _, t := range ts {
		if t.State == "done" || t.State == "dropped" {
			continue
		}
		for _, l := range t.Labels {
			counts[l]++
		}
	}
	return counts
}

// TagAsk is the line a new task without a tag gets (np32aj): the command
// that tags it, NAME a placeholder (hug does not guess a tag), and the
// board's tags, the most used on open tasks first (the list's order breaks
// a tie), at most NameShown and then "N more: hug task tags". Empty when
// the board has no list.
func TagAsk(list TagList, ts []Task, id string) string {
	if len(list.List) == 0 {
		return ""
	}
	counts := openTagCounts(ts)
	names := append([]string(nil), list.List...)
	sort.SliceStable(names, func(i, j int) bool { return counts[names[i]] > counts[names[j]] })
	more := ""
	if len(names) > NameShown {
		more = ", " + strconv.Itoa(len(names)-NameShown) + " more: hug task tags"
		names = names[:NameShown]
	}
	return "hug task set " + id + " --tag NAME   (tags: " + strings.Join(names, ", ") + more + ")"
}

// UntaggedFinding is advice for the board, once, not one finding per task:
// open tasks with no tag when the board lists tags (np32aj). Nil when the
// board has no list or every open task has a tag. A system tag is no tag
// an agent chose.
func UntaggedFinding(list TagList, ts []Task) []Finding {
	if len(list.List) == 0 {
		return nil
	}
	open := 0
	var bare []Task
	for _, t := range ts {
		if t.State == "done" || t.State == "dropped" {
			continue
		}
		open++
		tagged := false
		for _, l := range t.Labels {
			if strings.TrimSpace(l) != "" && !IsSystemTag(l) {
				tagged = true
			}
		}
		if !tagged {
			bare = append(bare, t)
		}
	}
	if len(bare) == 0 {
		return nil
	}
	sort.SliceStable(bare, func(i, j int) bool {
		if bare[i].Rank != bare[j].Rank {
			return bare[i].Rank < bare[j].Rank
		}
		return bare[i].ID < bare[j].ID
	})
	var ids []string
	for i, t := range bare {
		if i == 5 {
			break
		}
		ids = append(ids, t.ID)
	}
	named := strings.Join(ids, ", ")
	if len(bare) > len(ids) {
		named += ", " + strconv.Itoa(len(bare)-len(ids)) + " more"
	}
	fix := "hug task set " + bare[0].ID + " --tag NAME"
	return []Finding{{Path: "board", Line: 1, Code: "untagged",
		Problem: "untagged: " + strconv.Itoa(len(bare)) + " of " + strconv.Itoa(open) + " open tasks have no tag (first by rank: " + named + "), and hug.toml lists tags: one area tag each, plus a workflow tag when needed; hug task tags lists them",
		Fix:     fix, Fixes: []string{fix}}}
}

// WithTag returns hug.toml text with name added to the top-level tags
// list, once; the list is written on one line, every other line kept.
func WithTag(text, name string) string {
	lines := strings.Split(strings.TrimRight(text, "\n"), "\n")
	if text == "" {
		lines = nil
	}
	quote := func(ts []string) string {
		q := make([]string, len(ts))
		for i, t := range ts {
			q[i] = strconv.Quote(t)
		}
		return "tags = [" + strings.Join(q, ", ") + "]"
	}
	for i := 0; i < len(lines); i++ {
		t := strings.TrimSpace(lines[i])
		if strings.HasPrefix(t, "[") {
			break
		}
		key, v, ok := strings.Cut(t, "=")
		if !ok || strings.TrimSpace(key) != "tags" {
			continue
		}
		end := i
		v = strings.TrimSpace(v)
		for strings.HasPrefix(v, "[") && !strings.Contains(v, "]") && end+1 < len(lines) {
			end++
			v += " " + strings.TrimSpace(lines[end])
		}
		ts := tomlStrings(v)
		for _, x := range ts {
			if x == name {
				return text
			}
		}
		lines = append(lines[:i], append([]string{quote(append(ts, name))}, lines[end+1:]...)...)
		return strings.Join(lines, "\n") + "\n"
	}
	// No list yet: after the top-level keys, before the first table.
	at := len(lines)
	for i, l := range lines {
		if strings.HasPrefix(strings.TrimSpace(l), "[") {
			at = i
			break
		}
	}
	for at > 0 && strings.TrimSpace(lines[at-1]) == "" {
		at--
	}
	entry := []string{quote([]string{name})}
	if at < len(lines) && at == 0 {
		entry = append(entry, "")
	}
	lines = append(lines[:at], append(entry, lines[at:]...)...)
	return strings.Join(lines, "\n") + "\n"
}

// Tag changes one tag of ref (txjkrm, crab 14:52): NAME adds it, OLD=NEW
// replaces OLD with NEW, OLD= removes OLD. A second run changes nothing.
// The field is labels until hug upgrade renames it (txjkrm check 5).
func (s *Store) Tag(ref, spec string) (Result, error) {
	d, _, e := s.load(ref)
	if e != nil {
		return Result{}, e
	}
	next, changed, e := tagChange(d, spec)
	if e != nil {
		return Result{}, e
	}
	if !changed {
		return s.finish(d, false)
	}
	if e = d.SetField("labels", next); e != nil {
		return Result{}, e
	}
	return s.finish(d, true)
}

// TagsChanged is what TagMany did: one result per ref, in refs' order, and
// for each spec how many of the refs it changed.
type TagsChanged struct {
	Results []Result
	Per     []int
}

// TagMany applies tag specs to every ref, all or none (hthb2n, crab's
// ruling 3): each ref is read and every spec checked before any file is
// written, so one that refuses (an id nobody has, a tag that is not one
// word) leaves the board as it was. The caller commits once.
func (s *Store) TagMany(refs, specs []string) (TagsChanged, error) {
	type plan struct {
		d       *Document
		changed bool
	}
	out := TagsChanged{Per: make([]int, len(specs))}
	plans := make([]plan, 0, len(refs))
	for _, ref := range refs {
		d, _, e := s.load(ref)
		if e != nil {
			return TagsChanged{}, e
		}
		p := plan{d: d}
		for i, spec := range specs {
			next, changed, e := tagChange(d, spec)
			if e != nil {
				return TagsChanged{}, e
			}
			if !changed {
				continue
			}
			// In memory only: the file is written after every ref passed.
			if e = d.SetField("labels", next); e != nil {
				return TagsChanged{}, e
			}
			p.changed = true
			out.Per[i]++
		}
		plans = append(plans, p)
	}
	for _, p := range plans {
		r, e := s.finish(p.d, p.changed)
		if e != nil {
			return out, e
		}
		out.Results = append(out.Results, r)
	}
	return out, nil
}

const tagSeparators = " \t,[]\"="

// CheckTagWord is the one check that a tag is one word, for hug task set
// --tag and hug task new --tag (np32aj): the same message, and a fix that is
// fixPrefix and the name joined with -. An empty name passes.
func CheckTagWord(id, name, fixPrefix string) error {
	if !strings.ContainsAny(name, tagSeparators) {
		return nil
	}
	words := strings.FieldsFunc(name, func(r rune) bool { return strings.ContainsRune(tagSeparators, r) })
	return usageErr(id, "a tag is one word: "+strconv.Quote(name), fixPrefix+strings.Join(words, "-"))
}

// tagChange is the labels d's task has after spec, and whether that is a
// change; it writes nothing.
func tagChange(d *Document, spec string) ([]string, bool, error) {
	old, repl, isReplace := strings.Cut(spec, "=")
	old, repl = strings.TrimSpace(old), strings.TrimSpace(repl)
	if isReplace && old == "" && repl == "" {
		// --tag = drops every empty tag, the one a file written before
		// empty tags were refused may carry (h7c6jz); again changes nothing.
		var keep []string
		for _, l := range d.Task.Labels {
			if strings.TrimSpace(l) != "" {
				keep = append(keep, l)
			}
		}
		if len(keep) == len(d.Task.Labels) {
			return nil, false, nil
		}
		if keep == nil {
			keep = []string{}
		}
		return keep, true, nil
	}
	if old == "" {
		fix := "hug task set " + d.Task.ID + " --tag " + repl
		if repl == "" {
			fix = "hug task set " + d.Task.ID + " --tag NAME"
		}
		return nil, false, usageErr(d.Task.ID, "--tag needs a tag: NAME adds it, OLD=NEW replaces OLD, OLD= removes it", fix)
	}
	for _, name := range []string{old, repl} {
		if e := CheckTagWord(d.Task.ID, name, "hug task set "+d.Task.ID+" --tag "); e != nil {
			return nil, false, e
		}
	}
	labels := append([]string(nil), d.Task.Labels...)
	has := func(x string) bool {
		for _, l := range labels {
			if l == x {
				return true
			}
		}
		return false
	}
	var next []string
	switch {
	case !isReplace:
		if has(old) {
			return nil, false, nil
		}
		next = append(labels, old)
	default:
		if !has(old) {
			return nil, false, nil
		}
		for _, l := range labels {
			switch {
			case l == old && repl != "" && !has(repl):
				next = append(next, repl)
			case l == old:
			default:
				next = append(next, l)
			}
		}
	}
	if next == nil {
		next = []string{}
	}
	return next, true, nil
}
