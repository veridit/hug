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

// Defect is one task's rows in a project's known-defect lists (8vw5fy).
type Defect struct {
	Task     string   `json:"task,omitempty"`
	Missing  string   `json:"missing,omitempty"`
	Title    string   `json:"title,omitempty"`
	State    string   `json:"state,omitempty"`
	Assignee []string `json:"assignee,omitempty"`
	Rows     int      `json:"rows"`
	Where    []string `json:"where"`
	Unowned  string   `json:"unowned,omitempty"` // why nobody owns it: "", or the reason
	Fix      string   `json:"fix,omitempty"`
	IdleDays *int     `json:"idle_days,omitempty"`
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
		return nil, &OperationError{Problem: "hug task defects reads the project's list files from a Git checkout", Fix: "cd /path/to/your/git/repo && hug task defects"}
	}
	top := filepath.Clean(strings.TrimSpace(out))
	files, e := defectFiles(ctx, top, globs)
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
	moved := a.defectMoves(ctx, top, files, tasks, listed)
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
	if len(defects) == 0 {
		text.WriteString("no rows in " + strings.Join(globs, ", ") + ": nothing is listed as a known defect\n")
	}
	r := Reply{"defects": defects, "rows": total, "unowned": unowned, "defects_text": text.String(), "next": "hug task next"}
	if unowned > 0 {
		for _, d := range defects {
			if d.Unowned != "" {
				r["next"] = d.Fix
				break
			}
		}
		if f.has("check") {
			r["fix"] = r["next"]
			r["exit_code"] = 1
		}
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

func defectGit(ctx context.Context, top string, args ...string) string {
	if defectGitTrace != nil {
		defectGitTrace(args)
	}
	b, e := exec.CommandContext(ctx, gitbin.Path(), append([]string{"-C", top}, args...)...).Output()
	if e != nil {
		return ""
	}
	return string(b)
}

// defectFiles are the list files: the tracked and the untracked-but-not-
// ignored files git knows that a pattern matches, one git call; git's own
// glob (** for any folders) does the matching. Ignored folders (other
// checkouts, build output) and the board's .hug are not looked into.
func defectFiles(ctx context.Context, top string, globs []string) ([]string, error) {
	args := []string{"ls-files", "-z", "--cached", "--others", "--exclude-standard", "--"}
	for _, g := range globs {
		args = append(args, ":(glob)"+g)
	}
	args = append(args, ":(exclude).hug", ":(exclude).git")
	var out []string
	seen := map[string]bool{}
	for _, f := range strings.Split(defectGit(ctx, top, args...), "\x00") {
		if f != "" && !seen[f] {
			seen[f] = true
			out = append(out, f)
		}
	}
	sort.Strings(out)
	return out, nil
}

// defectMoves is, per listed task, when its defect last moved: the later of
// a commit naming it (by id or by alias, as a whole word) on any branch (not
// the board's: its commits name every task a note touched) and a commit in
// which a row of it left a list file; before any, the first commit that
// listed it. A note is not moving. Two git logs for all the tasks.
func (a *App) defectMoves(ctx context.Context, top string, files []string, tasks []task.Task, listed map[string]bool) map[string]time.Time {
	out := map[string]time.Time{}
	if len(listed) == 0 {
		return out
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
		for _, l := range strings.Split(defectGit(ctx, top, args...), "\n") {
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
	for _, l := range strings.Split(defectGit(ctx, top, args...), "\n") {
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
	return out
}
