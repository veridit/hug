package cli

import (
	"context"
	"fmt"
	"os"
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

// Defect is one task's rows in a project's known-defect lists (8vw5fy).
type Defect struct {
	Task        string   `json:"task,omitempty"`
	Missing     string   `json:"missing,omitempty"`
	Title       string   `json:"title,omitempty"`
	State       string   `json:"state,omitempty"`
	Assignee    []string `json:"assignee,omitempty"`
	Rows        int      `json:"rows"`
	Where       []string `json:"where"`
	Unowned     string   `json:"unowned,omitempty"` // why nobody owns it: "", or the reason
	Fix         string   `json:"fix,omitempty"`
	IdleDays    *int     `json:"idle_days,omitempty"`
	IdleUnknown bool     `json:"idle_unknown,omitempty"`
}

// runDefects is hug task defects [--check]: the rows of the project's
// known-defect lists (hug.toml [defects]) by task, who owns each, and how
// long since anything moved. It only reads: no poke, no write.
func (a *App) runDefects(ctx context.Context, s *session, f flags) (Reply, error) {
	if len(f.args) > 0 {
		return nil, f.wrongCount("defects takes no arguments, only --check")
	}
	globs, e := task.DefectListGlobs(s.r.Dir)
	if e != nil {
		return nil, e
	}
	if len(globs) == 0 {
		return Reply{"defects": []Defect{}, "rows": 0, "unowned": 0,
			"defects_text": "no [defects] in hug.toml: hug reads no list of known defects\n",
			"next":         "add to hug.toml on the board:  [defects]  lists = [\"path/to/known-red*.tsv\"]  (a row is a line naming its task id; # comments)"}, nil
	}
	cwd := a.Cwd
	if cwd == "" {
		cwd = "."
	}
	out, e := gitIn(ctx, cwd, "rev-parse", "--show-toplevel")
	if e != nil {
		return nil, &OperationError{Problem: "hug task defects reads the project's list files from a Git checkout", Fix: joinFix("cd /path/to/your/git/repo", "hug task defects")}
	}
	top := filepath.Clean(strings.TrimSpace(out))
	files, noFile, e := defectFiles(ctx, top, globs)
	if e != nil {
		return nil, e
	}
	rows, e := task.ReadRows(top, files)
	if e != nil {
		return nil, e
	}
	tasks, e := s.s.Tasks()
	if e != nil {
		return nil, e
	}
	byID := map[string]task.Task{}
	for _, t := range tasks {
		byID[t.ID] = t
	}
	linked := task.LinkRows(rows, tasks)
	group := map[string]*Defect{}
	var order []string
	var defects []Defect
	for _, l := range linked {
		where := l.Row.File + ":" + strconv.Itoa(l.Row.Line)
		key := l.Task
		if key == "" {
			key = "missing:" + l.Missing
		}
		if l.Task == "" && l.Missing == "" { // names no task: one defect per row
			defects = append(defects, Defect{Rows: 1, Where: []string{where}, Unowned: "names no task",
				Fix: "write the task's id on the line " + where + ", or file one: hug task new \"TITLE\" --goal \"...\" --purpose \"...\" --principle \"...\" --accept \"the row is gone\""})
			continue
		}
		d := group[key]
		if d == nil {
			d = &Defect{Task: l.Task, Missing: l.Missing}
			if t, ok := byID[l.Task]; ok {
				d.Title, d.State, d.Assignee = t.Title, t.State, t.Assignee
			}
			group[key] = d
			order = append(order, key)
		}
		d.Rows++
		d.Where = append(d.Where, where)
	}
	listed := map[string]bool{}
	for _, d := range group {
		if d.Task != "" {
			listed[d.Task] = true
		}
	}
	moved, historyOK := a.defectMoves(ctx, top, files, tasks, listed)
	now := task.Now()
	for _, k := range order {
		d := group[k]
		switch {
		case d.Task == "":
			d.Unowned = "missing"
			d.Fix = "hug task new \"TITLE\" --goal \"...\" --purpose \"...\" --principle \"...\" --accept \"the row is gone\"  (then write its id on " + d.Where[0] + "), or remove the rows"
		case d.State == "dropped" || d.State == "done":
			d.Unowned = d.State
			d.Fix = "hug task set " + d.Task + " --state todo  (reopens it), or remove the rows from " + d.Where[0]
		case len(d.Assignee) == 0:
			d.Unowned = "no assignee"
			d.Fix = "hug task set " + d.Task + " --assignee NAME"
		}
		if t := moved[d.Task]; d.Task != "" && !t.IsZero() {
			n := int(now.Sub(t).Hours() / 24)
			if n < 0 {
				n = 0
			}
			d.IdleDays = &n
		} else if d.Task != "" && !historyOK {
			d.IdleUnknown = true
		}
		defects = append(defects, *d)
	}
	sort.SliceStable(defects, func(i, j int) bool {
		ui, uj := defects[i].Unowned != "", defects[j].Unowned != ""
		if ui != uj {
			return ui
		}
		di, dj := -1, -1
		if defects[i].IdleDays != nil {
			di = *defects[i].IdleDays
		}
		if defects[j].IdleDays != nil {
			dj = *defects[j].IdleDays
		}
		return di > dj
	})
	unowned, total := 0, 0
	var text strings.Builder
	for _, d := range defects {
		total += d.Rows
		if d.Unowned != "" {
			unowned++
		}
		text.WriteString(defectLine(d))
	}
	if len(defects) == 0 && len(noFile) < len(globs) {
		text.WriteString("no rows in " + strings.Join(globs, ", ") + ": nothing is listed as a known defect\n")
	}
	for _, g := range noFile {
		fix := "correct or remove it in hug.toml [defects] (lists = [...]); a list that is gone for good is removed there"
		text.WriteString("pattern " + strconv.Quote(g) + " matches no file\n  fix: " + fix + "\n")
	}
	r := Reply{"defects": defects, "patterns_without_file": noFile, "rows": total, "unowned": unowned, "defects_text": text.String(), "next": "hug task next"}
	if len(noFile) > 0 && unowned == 0 {
		r["next"] = "correct or remove the pattern " + strconv.Quote(noFile[0]) + " in hug.toml [defects]"
	}
	if unowned > 0 {
		for _, d := range defects {
			if d.Unowned != "" {
				r["next"] = d.Fix
				break
			}
		}
	}
	if f.has("check") && (unowned > 0 || len(noFile) > 0) {
		r["fix"] = r["next"]
		r["exit_code"] = 1
	}
	return r, nil
}

func defectLine(d Defect) string {
	name := d.Task
	if name == "" {
		name = d.Missing
	}
	rows := strconv.Itoa(d.Rows) + " rows"
	if d.Rows == 1 {
		rows = "1 row"
	}
	var b strings.Builder
	if name == "" { // a row that names no task
		fmt.Fprintf(&b, "%s  %s\n", d.Where[0], d.Unowned)
		fmt.Fprintf(&b, "  fix: %s\n", d.Fix)
		return b.String()
	}
	line := name + "  " + rows
	switch {
	case d.Unowned == "missing":
		line += "  missing"
	default:
		line += "  " + d.State
		if len(d.Assignee) > 0 {
			line += "  " + strings.Join(d.Assignee, ",")
		} else if d.State != "dropped" && d.State != "done" {
			line += "  no assignee"
		}
	}
	if d.IdleDays != nil {
		line += "  idle " + strconv.Itoa(*d.IdleDays) + "d"
	}
	if d.IdleUnknown {
		line += "  idle unknown"
	}
	if d.Title != "" {
		line += "  " + d.Title
	}
	b.WriteString(line + "\n")
	if d.Unowned != "" {
		fmt.Fprintf(&b, "  fix: %s\n", d.Fix)
	}
	return b.String()
}

// defectGitTrace sees the arguments of every git command hug task defects
// starts (a test counts them).
var defectGitTrace func(args []string)

func defectGit(ctx context.Context, top string, args ...string) (string, error) {
	if defectGitTrace != nil {
		defectGitTrace(args)
	}
	if defectGitFail != nil {
		if e := defectGitFail(args); e != nil {
			return "", e
		}
	}
	c := exec.CommandContext(ctx, gitbin.Path(), append([]string{"-C", top}, args...)...)
	var stderr strings.Builder
	c.Stderr = &stderr
	b, e := c.Output()
	if e != nil {
		return "", fmt.Errorf("git %s: %s", args[0], strings.TrimSpace(stderr.String()+" "+e.Error()))
	}
	return string(b), nil
}

// defectGitFail is a test seam: a git command it returns an error for fails.
var defectGitFail func(args []string) error

// defectFiles are the list files: the tracked and the untracked-but-not-
// ignored files git knows that a pattern matches, one git call; git's own
// glob (** for any folders) does the matching. Ignored folders (other
// checkouts, build output) and the board's .hug are not looked into.
func defectFiles(ctx context.Context, top string, globs []string) (files, noFile []string, err error) {
	seen := map[string]bool{}
	for _, g := range globs {
		out, e := defectGit(ctx, top, "ls-files", "-z", "--cached", "--others", "--exclude-standard", "--", ":(glob)"+g)
		if e != nil {
			pattern := strconv.Quote(g) // prose in a message, not a command
			return nil, nil, &OperationError{Problem: "hug task defects could not list the files of pattern " + pattern + ": " + e.Error(),
				Fix: "run  git -C " + top + " ls-files -- ':(glob)" + g + "'  and fix what it says, or correct the pattern in hug.toml [defects]"}
		}
		found := false
		for _, f := range strings.Split(out, "\x00") {
			// A tracked list deleted in the tree but not yet committed is still
			// in the index: gone, not a failure.
			if f == "" || ownFolder(f) {
				continue
			}
			if _, e := os.Stat(filepath.Join(top, f)); e != nil {
				continue
			}
			found = true
			if !seen[f] {
				seen[f] = true
				files = append(files, f)
			}
		}
		if !found {
			noFile = append(noFile, g)
		}
	}
	sort.Strings(files)
	return files, noFile, nil
}

// ownFolder says whether the listed file f is hug's own (.hug, the board).
// hug leaves it out itself: git compares an exclude pathspec only after the
// folders all patterns share, so ":(exclude).hug" beside
// "compiler/test/known-red/*.tsv" left out every file (6v5d64).
func ownFolder(f string) bool { return strings.HasPrefix(f, ".hug/") }

// defectMoves is, per listed task, when its defect last moved: the later of
// a commit naming it (by id or by alias, as a whole word) on any branch (not
// the board's: its commits name every task a note touched) and a commit in
// which a row of it left a list file; before any, the first commit that
// listed it. A note is not moving. Two git logs for all the tasks.
func (a *App) defectMoves(ctx context.Context, top string, files []string, tasks []task.Task, listed map[string]bool) (out map[string]time.Time, ok bool) {
	out = map[string]time.Time{}
	ok = true
	if len(listed) == 0 {
		return out, ok
	}
	refs := []string{"--exclude=hug/*", "--branches", "--exclude=*/hug/*", "--remotes"}
	// Row history: one git call for all the lists.
	first := map[string]time.Time{}
	if len(files) > 0 {
		args := append([]string{"log"}, refs...)
		args = append(args, "-p", "-U0", "--no-color", "--format=HUGTS %ct", "-n", "500", "--")
		args = append(args, files...)
		var ts time.Time
		lk := task.NewLinker(tasks)
		minus, plus := map[string]int{}, map[string]int{}
		flush := func() {
			for id := range minus {
				if minus[id] > plus[id] && ts.After(out[id]) {
					out[id] = ts
				}
			}
			for id := range plus {
				if plus[id] > minus[id] && (first[id].IsZero() || ts.Before(first[id])) {
					first[id] = ts
				}
			}
			minus, plus = map[string]int{}, map[string]int{}
		}
		hist, he := defectGit(ctx, top, args...)
		ok = ok && he == nil
		for _, l := range strings.Split(hist, "\n") {
			switch {
			case strings.HasPrefix(l, "HUGTS "):
				flush()
				n, _ := strconv.ParseInt(l[len("HUGTS "):], 10, 64)
				ts = time.Unix(n, 0)
			case strings.HasPrefix(l, "---") || strings.HasPrefix(l, "+++"):
			case strings.HasPrefix(l, "-") || strings.HasPrefix(l, "+"):
				if k := lk.Link(task.Row{Text: l[1:]}); k.Task != "" && listed[k.Task] {
					if l[0] == '-' {
						minus[k.Task]++
					} else {
						plus[k.Task]++
					}
				}
			}
		}
		flush()
	}
	// Commits naming a listed task, by id or alias: one git log.
	names := map[string]string{} // lower-case id or alias -> task id
	var alts, grepNames []string
	for _, t := range tasks {
		if !listed[t.ID] {
			continue
		}
		for _, n := range append([]string{t.ID}, t.Aliases...) {
			if _, dup := names[strings.ToLower(n)]; !dup {
				names[strings.ToLower(n)] = t.ID
				alts = append(alts, regexp.QuoteMeta(n))
				grepNames = append(grepNames, n)
			}
		}
	}
	word := "(^|[^A-Za-z0-9])(" + strings.Join(alts, "|") + ")([^A-Za-z0-9]|$)"
	args := append([]string{"log"}, refs...)
	// Fixed strings, one --grep each (git ORs them): a regular expression with
	// the names as alternatives took 4.5 s on 52,000 commits, this 0.2 s; the
	// whole-word test is made here on what git returns.
	args = append(args, "-F", "-i")
	for _, n := range grepNames {
		args = append(args, "--grep="+n)
	}
	args = append(args, "--format=HUGTS %ct%n%B%nHUGEND")
	re := regexp.MustCompile("(?i)" + word)
	var ts time.Time
	named, ne := defectGit(ctx, top, args...)
	ok = ok && ne == nil
	for _, l := range strings.Split(named, "\n") {
		switch {
		case strings.HasPrefix(l, "HUGTS "):
			n, _ := strconv.ParseInt(l[len("HUGTS "):], 10, 64)
			ts = time.Unix(n, 0)
		case l == "HUGEND":
		default:
			for _, m := range re.FindAllStringSubmatch(l, -1) {
				if id, ok := names[strings.ToLower(m[2])]; ok && ts.After(out[id]) {
					out[id] = ts
				}
			}
		}
	}
	for id, at := range first {
		if at.After(out[id]) {
			out[id] = at
		}
	}
	return out, ok
}

// defectTasks is best effort, for next and plan: a list that cannot be read
// is no list there (hug task defects says why).
func (a *App) defectTasks(ctx context.Context, s *session, tasks []task.Task) map[string][]string {
	m, _, _ := a.defectTasksStrict(ctx, s, tasks)
	return m
}

// defectTasksStrict is, per task a listed row names, where its rows are
// ("file:line"), and the folder they were read in. No [defects] is no work
// at all (nil, nil); with one it is one rev-parse and one ls-files over the
// tracked lists, no history. Any git or file failure is returned: done is a
// gate, and a list that cannot be read is not "no rows".
func (a *App) defectTasksStrict(ctx context.Context, s *session, tasks []task.Task) (map[string][]string, string, error) {
	globs, e := task.DefectListGlobs(s.r.Dir)
	if e != nil {
		return nil, "", e
	}
	if len(globs) == 0 {
		return nil, "", nil
	}
	cwd := a.Cwd
	if cwd == "" {
		cwd = "."
	}
	fail := func(e error) (map[string][]string, string, error) {
		return nil, "", &OperationError{Problem: "hug cannot read the known-defect lists to check done: " + e.Error(),
			Fix: "hug task defects  (shows what is wrong; correct it or the [defects] table in hug.toml, then run done again)"}
	}
	out, e := defectGit(ctx, cwd, "rev-parse", "--show-toplevel")
	if e != nil {
		return fail(e)
	}
	top := filepath.Clean(strings.TrimSpace(out))
	// Tracked lists only, one git call for all patterns: --others walks the
	// whole tree (50 ms on Seid under load) and next runs often.
	args := []string{"ls-files", "-z", "--cached", "--"}
	for _, g := range globs {
		args = append(args, ":(glob)"+g)
	}
	listing, e := defectGit(ctx, top, args...)
	if e != nil {
		return fail(e)
	}
	var files []string
	for _, f := range strings.Split(listing, "\x00") {
		// Deleted in the tree but not yet committed: gone, not a failure.
		if f == "" || ownFolder(f) {
			continue
		}
		if _, e := os.Stat(filepath.Join(top, f)); e == nil {
			files = append(files, f)
		}
	}
	sort.Strings(files)
	rows, e := task.ReadRows(top, files)
	if e != nil {
		return fail(e)
	}
	found := map[string][]string{}
	for _, l := range task.LinkRows(rows, tasks) {
		if l.Task != "" {
			found[l.Task] = append(found[l.Task], l.Row.File+":"+strconv.Itoa(l.Row.Line))
		}
	}
	return found, top, nil
}

// refuseDoneWhileRowsStand refuses done on a task a row of a project list
// names, or an epic one of whose tasks has a row (8vw5fy): done would close
// over a known defect, which then stands as "done, unowned". An unreadable
// list refuses too. The refusal names the folder and branch the rows were
// read in: the checkout may be an old one.
func (a *App) refuseDoneWhileRowsStand(ctx context.Context, s *session, ref string) error {
	ts, e := s.s.Tasks()
	if e != nil {
		return nil
	}
	t, e := task.Resolve(ts, ref)
	if e != nil {
		return nil
	}
	listed, top, e := a.defectTasksStrict(ctx, s, ts)
	if e != nil {
		return e
	}
	var where []string
	for _, w := range listed[t.ID] {
		where = append(where, w)
	}
	for _, k := range task.Children(t, ts) {
		for _, w := range listed[k.ID] {
			where = append(where, w+" ("+k.ID+")")
		}
	}
	if len(where) == 0 {
		return nil
	}
	branch, _ := defectGit(ctx, top, "rev-parse", "--abbrev-ref", "HEAD")
	branch = strings.TrimSpace(branch)
	who := t.ID + " has"
	if len(task.Children(t, ts)) > 0 && len(listed[t.ID]) == 0 {
		who = t.ID + " is an epic and its tasks have"
	}
	return &OperationError{Problem: who + " " + strconv.Itoa(len(where)) + " row(s) in the known-defect lists: " + strings.Join(where, ", ") +
		" (read in " + top + ", branch " + branch + "; in another checkout the rows may already be gone)",
		Fix: "hug task defects  (fix the defect and remove its rows, then hug task done " + t.ID + ")"}
}
