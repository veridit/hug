package task

import (
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"sort"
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

// GlobMatch reports whether the slash path p matches pattern: path.Match
// per folder, and a folder "**" for any number of folders (also none).
func GlobMatch(pattern, p string) bool {
	return globParts(strings.Split(pattern, "/"), strings.Split(p, "/"))
}

func globParts(pat, p []string) bool {
	for len(pat) > 0 {
		if pat[0] == "**" {
			for i := 0; i <= len(p); i++ {
				if globParts(pat[1:], p[i:]) {
					return true
				}
			}
			return false
		}
		if len(p) == 0 {
			return false
		}
		if ok, err := path.Match(pat[0], p[0]); err != nil || !ok {
			return false
		}
		pat, p = pat[1:], p[1:]
	}
	return len(p) == 0
}

// Row is one row of a list file.
type Row struct {
	File string // relative to the top folder, with slashes
	Line int
	Text string
}

// ListFiles are the files under top that a pattern matches, sorted; the
// repository's .git and the board's .hug are not looked into.
func ListFiles(top string, globs []string) ([]string, error) {
	var out []string
	e := filepath.WalkDir(top, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		rel, _ := filepath.Rel(top, p)
		rel = filepath.ToSlash(rel)
		if d.IsDir() {
			if rel == ".git" || rel == ".hug" {
				return filepath.SkipDir
			}
			return nil
		}
		for _, g := range globs {
			if GlobMatch(g, rel) {
				out = append(out, rel)
				break
			}
		}
		return nil
	})
	sort.Strings(out)
	return out, e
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

// LinkRows finds each row's task: the first word that is a task's id or
// alias. With none, the first word shaped like an id (six of 0-9a-z with a
// digit in it) or an alias (TASK-12) is the missing task.
func LinkRows(rows []Row, tasks []Task) []Linked {
	byName := map[string]string{}
	for _, t := range tasks {
		byName[strings.ToLower(t.ID)] = t.ID
	}
	for _, t := range tasks {
		for _, a := range t.Aliases {
			if _, taken := byName[strings.ToLower(a)]; !taken {
				byName[strings.ToLower(a)] = t.ID
			}
		}
	}
	var out []Linked
	for _, r := range rows {
		l := Linked{Row: r}
		words := rowWord.FindAllString(r.Text, -1)
		for _, w := range words {
			if id, ok := byName[strings.ToLower(w)]; ok {
				l.Task = id
				break
			}
		}
		if l.Task == "" {
			for _, w := range words {
				if (idShaped.MatchString(w) && strings.ContainsAny(w, "0123456789")) || aliasShape.MatchString(w) {
					l.Missing = w
					break
				}
			}
		}
		out = append(out, l)
	}
	return out
}
