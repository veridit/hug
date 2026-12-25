package task

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// 8vw5fy: a project keeps lists of known defects (known-red, waived rows).
// hug.toml names the list files:
//
//	[defects]
//	lists = ["compiler/test/**/*known-red*.tsv"]
//
// A row is a line that is not empty and not a # comment. Its task is the
// first board id, or old alias such as TASK-1939, written on the line. hug
// reads the lists itself; it knows no project's paths and runs no tests.

// DefectListGlobs reads hug.toml [defects] lists: patterns relative to the
// repository's top folder, "**" for any number of folders. None: off.
func DefectListGlobs(root string) ([]string, error) {
	b, e := os.ReadFile(configPath(root))
	if os.IsNotExist(e) {
		return nil, nil
	}
	if e != nil {
		return nil, e
	}
	in := false
	for _, line := range strings.Split(string(b), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if strings.HasPrefix(line, "[") {
			in = strings.TrimSpace(strings.Trim(line, "[]")) == "defects"
			continue
		}
		if !in {
			continue
		}
		if key, value, ok := strings.Cut(line, "="); ok && strings.TrimSpace(key) == "lists" {
			return tomlStrings(value), nil
		}
	}
	return nil, nil
}

// Row is one row of a list file.
type Row struct {
	File string // relative to the top folder, with slashes
	Line int
	Text string
}

// ReadRows are the rows of the list files, in file and line order.
func ReadRows(top string, files []string) ([]Row, error) {
	var rows []Row
	for _, f := range files {
		b, e := os.ReadFile(filepath.Join(top, filepath.FromSlash(f)))
		if e != nil {
			return nil, e
		}
		for i, l := range strings.Split(string(b), "\n") {
			l = strings.TrimRight(l, "\r")
			if t := strings.TrimSpace(l); t == "" || strings.HasPrefix(t, "#") {
				continue
			}
			rows = append(rows, Row{File: f, Line: i + 1, Text: l})
		}
	}
	return rows, nil
}

// Linked is a row with the task it names: Task is a board task's id, or
// Missing is an id-shaped word (or an alias-shaped one) that no task has;
// both empty: the row names no task.
type Linked struct {
	Row     Row
	Task    string
	Missing string
}

var (
	rowWord    = regexp.MustCompile(`[A-Za-z0-9][A-Za-z0-9_-]*`)
	idShaped   = regexp.MustCompile(`^[0-9a-z]{6}$`)
	aliasShape = regexp.MustCompile(`^[A-Za-z]+-[0-9]+$`)
)

// LinkRows finds each row's task. A board id anywhere on the line comes
// before any alias (Seid's 206 rows read "TASK-2057 b6ezs6": the alias
// belongs to another task); an alias only when no id is there. With neither,
// the first word shaped like an id (six of 0-9a-z with a digit in it) is the
// missing task, else the first shaped like an alias (TASK-12).
func LinkRows(rows []Row, tasks []Task) []Linked {
	lk := NewLinker(tasks)
	out := make([]Linked, 0, len(rows))
	for _, r := range rows {
		out = append(out, lk.Link(r))
	}
	return out
}

// Linker links rows to the tasks of one board: built once, so linking the
// many lines of a list's history does not rebuild the board's index.
type Linker struct{ ids, aliases map[string]string }

// NewLinker indexes the tasks' ids and aliases.
func NewLinker(tasks []Task) *Linker {
	lk := &Linker{ids: map[string]string{}, aliases: map[string]string{}}
	for _, t := range tasks {
		lk.ids[strings.ToLower(t.ID)] = t.ID
	}
	for _, t := range tasks {
		for _, a := range t.Aliases {
			if _, taken := lk.aliases[strings.ToLower(a)]; !taken {
				lk.aliases[strings.ToLower(a)] = t.ID
			}
		}
	}
	return lk
}

// Link is LinkRows for one row.
func (lk *Linker) Link(r Row) Linked {
	l := Linked{Row: r}
	words := rowWord.FindAllString(r.Text, -1)
	for _, w := range words {
		if id, ok := lk.ids[strings.ToLower(w)]; ok {
			l.Task = id
			break
		}
	}
	if l.Task == "" {
		for _, w := range words {
			if id, ok := lk.aliases[strings.ToLower(w)]; ok {
				l.Task = id
				break
			}
		}
	}
	if l.Task == "" {
		for _, w := range words {
			if idShaped.MatchString(w) && strings.ContainsAny(w, "0123456789") {
				l.Missing = w
				break
			}
		}
	}
	if l.Task == "" && l.Missing == "" {
		for _, w := range words {
			if aliasShape.MatchString(w) {
				l.Missing = w
				break
			}
		}
	}
	return l
}
