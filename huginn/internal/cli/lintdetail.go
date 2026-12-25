package cli

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/veridit/hug/internal/datadir"
	"github.com/veridit/hug/internal/gitbin"

	"github.com/veridit/hug/huginn/gitbranch"
	"github.com/veridit/hug/huginn/internal/harness"
	"github.com/veridit/hug/huginn/internal/task"
)

// Every check reports every problem at once (fkpyg3): hug task lint is the
// board overview, one compact line per task; hug task lint ID, show, take,
// new and set give one task's findings in detail with ONE combined fix:
// line. The same block everywhere, so an agent fixes a task in one round.

// boardFindings is every finding lint knows: file content (cached),
// attached files and citations, git branch state, waits and people.
func (s *session) boardFindings(ctx context.Context, cwd string) ([]task.Finding, error) {
	fs, e := s.c.Lint(ctx)
	if e != nil {
		return nil, e
	}
	forbid, e := task.ForbidCite(s.r.Dir)
	if e != nil {
		return nil, e
	}
	more, e := s.s.LintFiles(forbid)
	if e != nil {
		return nil, e
	}
	fs = append(fs, more...)
	// Git branch state, not file content: recomputed on every lint (x1t1t1).
	if ts, e := s.s.Tasks(); e == nil {
		fs = append(fs, task.BranchFindings(cwd, gitbranch.DefaultBranch(cwd), ts)...)
		// Waits hug cannot check here (16dxsr): git and the machine, not files.
		fs = append(fs, task.WaitFindings(ts)...)
		// Who a question is for must be someone hug can find (89y0b7).
		people, e := task.People(s.r.Dir)
		if e == nil {
			fs = append(fs, task.PeopleFindings(people, ts)...)
			// A question written as a wait (agxqax).
			fs = append(fs, task.PersonWaitFindings(people, ts)...)
		}
		// Each tag on hug.toml's list (txjkrm): config, not file content.
		if tags, e := task.Tags(s.r.Dir); e == nil {
			fs = append(fs, task.TagFindings(tags, ts)...)
			fs = append(fs, task.UntaggedFinding(tags, ts)...)
		}
		// Who holds a task and whether its owner is gone are board state,
		// not file content: they are steps (take, next --mine and the
		// coordinator's next), not lint (fxd9xd, Jørgen 2026-12-08 21:57Z).
	}
	return fs, nil
}

// workTouched maps each doing task of who to the newest commit that is
// the holder's work on it (task.WorkTouched): on the task branch hug's own
// writes naming it, on main a subject naming it, since the oldest doing
// task was taken. Nil when git cannot read the task branch: then nothing
// is stale, and why is git's reason (its first error line), for take to
// say so (fxd9xd design section 2).
func workTouched(ctx context.Context, board, cwd, who string, ts []task.Task) (last map[string]time.Time, why string) {
	oldest := time.Time{}
	for _, t := range ts {
		if t.State != "doing" || !task.IsAssignee(t, who) {
			continue
		}
		if at, err := time.ParseInLocation("2006-01-02T15:04", strings.TrimSpace(t.Fields["doing_since"]), time.Local); err == nil && (oldest.IsZero() || at.Before(oldest)) {
			oldest = at
		}
	}
	if oldest.IsZero() {
		return map[string]time.Time{}, ""
	}
	since := "--since=" + oldest.Add(-time.Minute).Format(time.RFC3339)
	log := func(dir string, args ...string) ([]string, string) {
		c := exec.CommandContext(ctx, gitbin.Path(), append([]string{"-C", dir, "log", since, "--format=%ct%x09%s%x09%(trailers:key=Model,valueonly,separator=%x2C)"}, args...)...)
		c.Env = append(c.Environ(), "GIT_OPTIONAL_LOCKS=0")
		var stderr bytes.Buffer
		c.Stderr = &stderr
		b, err := c.Output()
		if err != nil {
			why, _, _ := strings.Cut(strings.TrimSpace(stderr.String()), "\n")
			if why = strings.TrimSpace(why); why == "" {
				why = err.Error()
			}
			return nil, why
		}
		return strings.Split(strings.TrimSpace(string(b)), "\n"), ""
	}
	mine, why := log(board, "HEAD")
	if why != "" {
		return nil, why
	}
	if main := gitbranch.DefaultBranch(cwd); main != "" {
		if more, w := log(cwd, main); w == "" {
			mine = append(mine, more...)
		}
	}
	return task.WorkTouched(mine), ""
}

// forTask keeps the findings on t's file or its attached files.
func forTask(fs []task.Finding, t task.Task) []task.Finding {
	dir := task.FolderOf(t) + "/"
	out := []task.Finding{}
	for _, f := range fs {
		if f.Path == t.Path || strings.HasPrefix(f.Path, dir) {
			out = append(out, f)
		}
	}
	return out
}

// readyToHand refuses to hand ref to a person (ask --to, review --by,
// design --for) while its own file has a broken finding (wdkqzx check 5,
// Jørgen 23:51: a person is never handed a broken task). The agent sees
// every broken finding and one fix hug takes. design passes draft: a
// missing Goal or acceptance does not hold a design question back, since
// the answer is often what fills them (crab 00:05). Nothing is written.
func (s *session) readyToHand(cmd, ref, person string, draft bool) error {
	d, e := s.s.Get(ref)
	if e != nil {
		return e
	}
	l := s.taskLint(d.Task)
	if l == nil {
		return nil
	}
	var broken []task.Finding
	// Every broken finding holds the hand-over back. (A shipped task's
	// open check was a shipped-not-done finding the ask settled, gpyqq9;
	// that code left lint with fxd9xd, so there is nothing to settle.)
	for _, f := range l.Findings {
		code := task.FindingCode(f.Problem)
		if f.Severity() != task.Broken || (draft && (code == "missing-goal" || code == "no-acceptance")) {
			continue
		}
		broken = append(broken, f)
	}
	if len(broken) == 0 {
		return nil
	}
	parts := make([]string, len(broken))
	for i, f := range broken {
		parts[i] = "[" + task.FindingCode(f.Problem) + "] " + f.Problem
	}
	return &UsageError{
		Problem: "hug task " + cmd + ": " + d.Task.ID + " is not ready to hand to " + strings.TrimSpace(person) + ": " + plural(len(broken), "broken finding", "broken findings") + ": " + strings.Join(parts, "; "),
		Fix:     task.CombinedFix(d.Task.ID, broken),
	}
}

// writesTask are the commands an agent runs that write one task and end
// with its lint block (wdkqzx check 4). done and drop close the task and
// get none; request is the person's own words, not the agent's write.
var writesTask = map[string]bool{"new": true, "set": true, "take": true, "check": true, "strike": true, "note": true,
	"detach": true, "dep": true, "wait": true, "ask": true, "resume": true, "review": true, "design": true, "answer": true, "resolve": true}

// TaskLint is one task's findings with the one combined fix, as show,
// take, new, set and MCP return it.
type TaskLint struct {
	Findings []task.Finding `json:"findings"`
	Fix      string         `json:"fix"`
}

// taskLint lints the board and keeps t's findings. A failing lint is no
// reason to fail the command that wrote: it then reports nothing. It lints
// the board this command has read (or just wrote), never a second walk and
// HEAD read (44w1ev: one walk per command; fkpyg3's lint block cost show and
// take one more git process and one more walk of every task file).
func (s *session) taskLint(t task.Task) *TaskLint {
	if _, e := s.s.Tasks(); e != nil {
		return nil
	}
	fs := s.c.LintListed()
	mine := forTask(fs, t)
	// Its tags against hug.toml's list (txjkrm): config, not the cache,
	// so a write that adds a tag hears about it at once.
	if tags, e := task.Tags(s.r.Dir); e == nil {
		mine = append(mine, task.TagFindings(tags, []task.Task{t})...)
	}
	if len(mine) == 0 {
		return nil
	}
	return &TaskLint{Findings: mine, Fix: task.CombinedFix(t.ID, mine)}
}

// withLint puts t's lint block on a reply (show, take, new, set) and
// returns the reply.
func (reply Reply) withLint(s *session, t task.Task) Reply {
	if l := s.taskLint(t); l != nil {
		reply["lint"] = l
	}
	return reply
}

// writeTaskLint prints one task's findings in detail and the one fix.
func writeTaskLint(w io.Writer, l *TaskLint) {
	fmt.Fprintf(w, "lint: %s\n", plural(len(l.Findings), "finding", "findings"))
	for _, f := range l.Findings {
		fmt.Fprintf(w, "  line %d: [%s] %s\n", f.Line, task.FindingCode(f.Problem), f.Problem)
	}
	fmt.Fprintln(w, "fix: "+l.Fix)
}

// writeOverview prints the board overview: totals per code, then one line
// per task with its codes and the command that shows the detail.
func writeOverview(w io.Writer, fs []task.Finding, sum LintSummary) {
	groups := task.ByTask(fs)
	fmt.Fprintf(w, "%s (%d broken) on %s, in %s:\n", plural(sum.Total, "finding", "findings"), sum.Broken, plural(len(groups), "task", "tasks"), plural(len(sum.Codes), "code", "codes"))
	writeCodes(w, sum.Codes)
	shown := groups
	if len(groups) > lintBound {
		shown = groups[:lintShown]
		fmt.Fprintf(w, "first %d tasks:\n", lintShown)
	}
	wid := 0
	for _, g := range shown {
		wid = max(wid, len(label(g)))
	}
	for _, g := range shown {
		fmt.Fprintf(w, "  %-*s  %s  -> %s\n", wid, label(g), strings.Join(g.Codes, ", "), detailCommand(g))
	}
	if len(shown) < len(groups) {
		fmt.Fprintf(w, "%d of %d tasks shown; one kind: hug task lint --code CODE; every one: hug task lint --json\n", len(shown), len(groups))
	}
}

func label(g task.TaskFindings) string {
	if g.ID != "" {
		return g.ID
	}
	return g.Path
}

func detailCommand(g task.TaskFindings) string {
	if g.ID != "" {
		return "hug task lint " + g.ID
	}
	return g.Fix
}

// liveness reads the harness sessions every jcode instance on this machine
// keeps (9ahvgt): JCODE_HOME (or ~/.jcode) and the instances the zsh
// registry names, so a worker a coordinator spawned in another instance is
// seen. Only sessions that worked in this repository count (its main
// checkout and every linked worktree): names repeat across instances. HOME
// from the app's environment (tests) or the process. Live pig runs here
// count too (03jf9f); harness.OwnerLiveness is the one list the recall hook
// reads as well.
func (s *session) liveness(a *App) *task.Liveness {
	home := a.getenv("HOME")
	if home == "" {
		home, _ = os.UserHomeDir()
	}
	jh := a.getenv("JCODE_HOME")
	if jh == "" && home != "" {
		jh = filepath.Join(home, ".jcode")
	}
	now := time.Now()
	l := harness.OwnerLiveness(jh, home, task.RepoRoots(s.r.Root, s.r.Common), a.pigDirs(), now)
	// A member's live file in DATA/team/live counts too (7q13bz).
	return harness.AddTeamLive(l, datadir.Dir(a.getenv), s.r.Common, now)
}
