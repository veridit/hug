package cli

import (
	"context"
	"fmt"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/veridit/hug/huginn/internal/task"
	"github.com/veridit/hug/internal/gitbin"
)

// Siblings of a bug's fix (d4tcja): the author gives a WORD, hug runs
// git grep -n -I -F on the branch's tip itself (a fixed string, never a
// pattern; no command from a note is run) and says which hits the branch
// did not change. No claim of the author's is in the line.

const (
	siblingsLimit = 10 * time.Second
	siblingsNamed = 5
)

// siblingsLine is the History line for words searched on branch in repo.
func (a *App) siblingsLine(ctx context.Context, repo, branch string, words []string) (string, error) {
	tip := ""
	for _, ref := range []string{"refs/heads/" + branch, "refs/remotes/origin/" + branch} {
		if out, e := codeGit(ctx, repo, "rev-parse", "--verify", "--quiet", ref+"^{commit}"); e == nil && out != "" {
			tip = out
			break
		}
	}
	if tip == "" {
		return "", fmt.Errorf("branch %s is not in this repository, so its siblings cannot be searched", branch)
	}
	changed, known, err := a.changedLines(ctx, repo, tip)
	if err != nil {
		return "", err
	}
	parts := make([]string, 0, len(words))
	for _, w := range words {
		w = strings.TrimSpace(w)
		if w == "" {
			return "", fmt.Errorf("a siblings word is empty")
		}
		hits, err := gitGrepHits(ctx, repo, tip, w)
		if err != nil {
			return "", err
		}
		parts = append(parts, siblingsPart(w, tip[:7], hits, changed, known))
	}
	return strings.Join(parts, " | "), nil
}

type grepHit struct {
	File string
	Line int
}

var grepLine = regexp.MustCompile(`^(.*?):(\d+):`)

// gitGrepHits is every line of tip holding word, in git's order.
func gitGrepHits(ctx context.Context, repo, tip, word string) ([]grepHit, error) {
	ctx, cancel := context.WithTimeout(ctx, siblingsLimit)
	defer cancel()
	out, err := exec.CommandContext(ctx, gitbin.Path(), "-C", repo, "grep", "-n", "-I", "-F", "-e", word, tip, "--").Output()
	if err != nil {
		if ee, ok := err.(*exec.ExitError); ok && ee.ExitCode() == 1 {
			return nil, nil // no hit
		}
		if ctx.Err() != nil {
			return nil, fmt.Errorf("the search for %q took more than %s", word, siblingsLimit)
		}
		return nil, fmt.Errorf("git grep for %q failed: %v", word, err)
	}
	var hits []grepHit
	for _, l := range strings.Split(strings.TrimRight(string(out), "\n"), "\n") {
		m := grepLine.FindStringSubmatch(strings.TrimPrefix(l, tip+":"))
		if m == nil {
			continue
		}
		n, _ := strconv.Atoi(m[2])
		hits = append(hits, grepHit{m[1], n})
	}
	return hits, nil
}

// lineRange is lines From..To of the new side of a hunk.
type lineRange struct{ From, To int }

var hunkHead = regexp.MustCompile(`^@@ -\S+ \+(\d+)(?:,(\d+))? @@`)

// changedLines maps each file the branch changed (against the merge base
// with the main line) to the lines it added or changed; a file with only
// deleted lines is in the map with no range. known is false when hug could not
// read the changes: no main line, no merge base, or the tip is already on main
// (the merge base is the tip, so there is nothing to compare).
func (a *App) changedLines(ctx context.Context, repo, tip string) (changed map[string][]lineRange, known bool, err error) {
	changed = map[string][]lineRange{}
	ref, _, _ := mainLine(ctx, repo)
	if ref == "" {
		return changed, false, nil
	}
	base, e := codeGit(ctx, repo, "merge-base", ref, tip)
	if e != nil || base == "" || base == tip {
		return changed, false, nil
	}
	out, err := codeGit(ctx, repo, "diff", "-U0", "--no-color", "--no-renames", "--no-ext-diff", base, tip)
	if err != nil {
		return nil, false, fmt.Errorf("git diff of the branch failed: %v", err)
	}
	file := ""
	for _, l := range strings.Split(out, "\n") {
		switch {
		case strings.HasPrefix(l, "+++ b/"):
			file = strings.TrimPrefix(l, "+++ b/")
			if _, ok := changed[file]; !ok {
				changed[file] = nil
			}
		case strings.HasPrefix(l, "+++ /dev/null"):
			file = ""
		case strings.HasPrefix(l, "@@") && file != "":
			if m := hunkHead.FindStringSubmatch(l); m != nil {
				from, _ := strconv.Atoi(m[1])
				n := 1
				if m[2] != "" {
					n, _ = strconv.Atoi(m[2])
				}
				if n > 0 {
					changed[file] = append(changed[file], lineRange{from, from + n - 1})
				}
			}
		}
	}
	return changed, true, nil
}

// hitClass orders the named hits: code files, then tests, then text files.
func hitClass(file string) int {
	switch {
	case strings.HasSuffix(file, "_test.go") || strings.Contains(file, "/testdata/") || strings.Contains(file, "_test."):
		return 1
	}
	switch strings.ToLower(filepath.Ext(file)) {
	case ".md", ".txt", ".rst", ".adoc", ".html", ".csv", ".tsv", "":
		return 2
	}
	return 0
}

func siblingsPart(word, tip string, hits []grepHit, changed map[string][]lineRange, known bool) string {
	shown := word
	if strings.ContainsAny(word, " \t\"") {
		shown = strconv.Quote(word)
	}
	head := "siblings of " + shown + " at " + tip + ": "
	if len(hits) == 0 {
		return head + "0 hits"
	}
	files := map[string]bool{}
	var untouched []grepHit
	for _, h := range hits {
		files[h.File] = true
		touched := false
		for _, r := range changed[h.File] {
			if h.Line >= r.From && h.Line <= r.To {
				touched = true
				break
			}
		}
		if !touched {
			untouched = append(untouched, h)
		}
	}
	names := make([]string, 0, len(files))
	for f := range files {
		names = append(names, f)
	}
	sort.Strings(names)
	inDiff := 0
	for _, f := range names {
		if _, ok := changed[f]; ok {
			inDiff++
		}
	}
	line := head + strconv.Itoa(len(hits)) + " hits in " + strconv.Itoa(len(files)) + " files, "
	label := "not changed: "
	if known {
		line += strconv.Itoa(inDiff) + " of the files changed here"
		if len(untouched) == 0 {
			return line + "; every hit is on a line the branch changed"
		}
	} else {
		// Never "0 changed": hug did not read the changes.
		line += "hug could not read what the branch changed"
		label = "hits: "
	}
	// Name one hit per file first, then the rest; code files before tests
	// before text files, each in git's order (d4tcja), so five names reach
	// five files and a changelog does not take them all.
	seen := map[string]bool{}
	var firsts, rest []grepHit
	for _, h := range untouched {
		if seen[h.File] {
			rest = append(rest, h)
			continue
		}
		seen[h.File] = true
		firsts = append(firsts, h)
	}
	byClass := func(hs []grepHit) {
		sort.SliceStable(hs, func(i, j int) bool { return hitClass(hs[i].File) < hitClass(hs[j].File) })
	}
	byClass(firsts)
	byClass(rest)
	untouched = append(firsts, rest...)
	var named []string
	for i, h := range untouched {
		if i == siblingsNamed {
			break
		}
		named = append(named, h.File+":"+strconv.Itoa(h.Line))
	}
	line += "; " + label + strings.Join(named, ", ")
	if more := len(untouched) - siblingsNamed; more > 0 {
		line += " (+" + strconv.Itoa(more) + " more)"
	}
	return line
}

// reviewSiblings is the siblings part of hug task review ID (d4tcja): with
// --siblings WORD... it searches and records the line; with --siblings none
// --why TEXT it records the reason; on a bug with no line yet it asks once
// (a person never is asked) and then lets the review through.
func (a *App) reviewSiblings(ctx context.Context, s *session, f flags) (bool, error) {
	id, by := f.args[0], strings.TrimSpace(f.get("by"))
	d, e := s.s.Get(id)
	if e != nil {
		return false, e
	}
	words := f.values["siblings"]
	if len(words) == 0 {
		if f.has("why") {
			return false, usage("--why goes with --siblings none", "hug task review "+id+" --by "+by+" --siblings none --why TEXT")
		}
		if d.Task.Type != "bug" || a.newTaskPerson(s.r.Dir, f) != "" {
			return false, nil
		}
		if line, asked := d.Siblings(); line != "" || asked {
			return false, nil
		}
		if _, e = s.s.AskSiblings(id); e != nil {
			return false, e
		}
		if e = s.commit("hug task review: siblings asked " + id); e != nil {
			return false, e
		}
		return false, usage("hug task review "+id+": a bug is fixed as a family: name a word of the fault and hug searches the branch for it, to show the reviewer where its siblings are; asked once: the same command again goes through without",
			"hug task review "+id+" --by "+by+" --siblings WORD")
	}
	for _, w := range words {
		if strings.ContainsAny(w, "\r\n") {
			return false, usage("hug task review "+id+": a siblings word has a line break: git grep reads that as two words; give one word per --siblings", "hug task review "+id+" --by "+by+" --siblings WORD")
		}
	}
	var line string
	if len(words) == 1 && strings.EqualFold(strings.TrimSpace(words[0]), "none") {
		why := strings.Join(strings.Fields(f.get("why")), " ") // one line in History
		if why == "" {
			return false, usage("--siblings none needs the reason there are none: --why TEXT", "hug task review "+id+" --by "+by+` --siblings none --why "TEXT"`)
		}
		line = "siblings: none, " + why
	} else {
		branch := d.Task.Branch
		if main := mainBranchName(a.Cwd); branch == "" || branch == main {
			branch = id
		}
		var err error
		if line, err = a.siblingsLine(ctx, s.r.Root, branch, words); err != nil {
			return false, usage("hug task review "+id+": "+err.Error(), "hug task review "+id+" --by "+by+` --siblings none --why "TEXT"`)
		}
	}
	if _, e = s.s.AddSiblings(id, line); e != nil {
		return false, e
	}
	return true, s.commit("hug task review: siblings " + id)
}

// siblingsSentence is what a bug's review message says about its siblings,
// ending in a space: the line when one was given, "not searched" for a bug
// without one, nothing for another type.
func siblingsSentence(d *task.Document) string {
	if line, _ := d.Siblings(); line != "" {
		return line + ". " // given, whatever the type
	}
	if d.Task.Type != "bug" {
		return ""
	}
	return "siblings: not searched. "
}

// siblingsHint is the line a tick's reply adds when it sent a bug to review
// with no siblings line: how to give the word.
func siblingsHint(s *session, id, by string) string {
	d, e := s.s.Get(id)
	if e != nil || d.Task.Type != "bug" {
		return ""
	}
	if line, _ := d.Siblings(); line != "" {
		return ""
	}
	return "siblings not searched: hug task review " + id + " --by " + by + " --siblings WORD (or --siblings none --why TEXT)"
}
