package land

import (
	"context"
	"fmt"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

// Clean names what a task leaves behind once its work is on main (qv0wy1).
type Clean struct {
	// ID is the task; Branch its code branch (the id when none was recorded).
	ID, Branch string
	// Approved is the SHA of the approved tip, "" when the task has no
	// approval: the tip of the branch then stands in for it.
	Approved string
	// LandRef is the ci/...-land branch of the land that took the task to
	// main, "" when the task landed by hand.
	LandRef string
}

// Own says the branch is the task's: its name holds the task's id as a whole
// token (split at / - _ .). The branch recorded at take is whatever the
// taker's folder was on, develop or an ops/ branch among them, and its tip is
// on main: only a branch named for the task may be removed.
func (c Clean) Own() bool {
	for _, tok := range strings.FieldsFunc(c.Branch, func(r rune) bool { return r == '/' || r == '-' || r == '_' || r == '.' }) {
		if tok == c.ID && c.ID != "" {
			return true
		}
	}
	return false
}

// LandRef is the ci/ branch a land of rs pushes its replay to.
func LandRef(rs []Request) string { return "ci/" + ids(rs, "-") + "-land" }

// remoteNames are the branches on origin a task leaves, exact names only:
// the code branch first (its tip must be on main), then the CI branches.
func (c Clean) remoteNames() []string {
	if !c.Own() {
		// The recorded branch is not the task's (develop, staging): left
		// alone, and so are the ci/ names derived from it. The land's own
		// ci/...-land is hug's.
		if c.LandRef != "" {
			return []string{c.LandRef}
		}
		return nil
	}
	names := []string{c.Branch, "ci/" + c.Branch, "ci/" + c.Branch + "-failfirst"}
	// The land of this task alone leaves ci/ID-land; hug task done knows no
	// LandRef, and an earlier land left its branch behind (5mvq44).
	if land := "ci/" + c.ID + "-land"; c.LandRef != land {
		names = append(names, land)
	}
	if c.LandRef != "" {
		names = append(names, c.LandRef)
	}
	return names
}

// kept is the line for something left alone: what, why, and a command that goes on.
func kept(what, why, fix string) string {
	return fmt.Sprintf("kept %s: %s\nfix: %s", what, why, fix)
}

type worktree struct{ Path, Head, Branch string }

// worktrees lists the repository's worktrees that have a branch checked out.
func (e Env) worktrees(ctx context.Context) []worktree {
	out, err := e.git(ctx, e.Dir, "worktree", "list", "--porcelain")
	if err != nil {
		return nil
	}
	var all []worktree
	var cur worktree
	flush := func() {
		if cur.Path != "" {
			all = append(all, cur)
		}
		cur = worktree{}
	}
	for _, line := range strings.Split(out, "\n") {
		k, v, _ := strings.Cut(line, " ")
		switch k {
		case "":
			flush()
		case "worktree":
			flush()
			cur.Path = v
		case "HEAD":
			cur.Head = v
		case "branch":
			cur.Branch = strings.TrimPrefix(v, "refs/heads/")
		}
	}
	flush()
	return all
}

// inWt: path is a member's worktree, under .hug/wt/.
func inWt(path string) bool {
	return strings.Contains(filepath.ToSlash(path), "/.hug/wt/")
}

// Cleanup removes what task c left behind, only what is safe: it never loses
// work. It returns one entry per thing it removed ("removed ...") or kept
// ("kept ...: why" and a "fix:" line). A failure is an entry too; the caller
// never fails on it. Nothing at all when there is no origin/main to compare
// with.
func (e Env) Cleanup(ctx context.Context, c Clean) []string {
	if c.Branch == "" || c.Branch == "main" || strings.HasPrefix(c.Branch, "-") {
		return nil
	}
	if !c.Own() && c.LandRef == "" {
		return nil // nothing of this task's to remove: no word with origin
	}
	// One look at origin names the tips of main and of the task's branches;
	// one fetch makes their commits local. No origin: nothing to do.
	look := append([]string{"main"}, c.remoteNames()...)
	if c.Own() {
		// The same look finds batch lands and fail-first branches that hold
		// the task's id in a longer name (5mvq44).
		look = append(look, "ci/*-land", "ci/*-failfirst")
	}
	tips, err := e.remoteTips(ctx, look)
	if err != nil {
		if ctx.Err() != nil {
			return []string{"cleanup skipped: origin did not answer\nfix: hug task done " + c.ID + " again"}
		}
		return nil
	}
	main, remote := tips["main"], map[string]string{}
	if main == "" {
		return nil
	}
	args := []string{"fetch", "--quiet", Remote, "main"}
	exact := map[string]bool{}
	for _, n := range c.remoteNames() {
		exact[n] = true
		if sha := tips[n]; sha != "" {
			remote[n] = sha
			args = append(args, "refs/heads/"+n)
		}
	}
	var extras []string // ci/ branches of a batch, sorted for a stable order
	for n, sha := range tips {
		if c.Own() && sha != "" && !exact[n] && n != "main" && strings.HasPrefix(n, "ci/") && hasToken(n, c.ID) {
			extras = append(extras, n)
		}
	}
	sort.Strings(extras)
	for _, n := range extras {
		args = append(args, "refs/heads/"+n)
	}
	if _, err := e.git(ctx, e.Dir, args...); err != nil {
		if ctx.Err() != nil {
			return []string{"cleanup skipped: origin did not answer\nfix: hug task done " + c.ID + " again"}
		}
		return nil
	}
	onMain := func(sha string) bool {
		_, err := e.git(ctx, e.Dir, "merge-base", "--is-ancestor", sha, main)
		return err == nil
	}
	local, _ := e.git(ctx, e.Dir, "rev-parse", "--verify", "-q", "refs/heads/"+c.Branch+"^{commit}")
	if !c.Own() { // only this land's own ci/ branch: no tip of the task to judge by
		var lines []string
		for _, n := range c.remoteNames() {
			if sha, ok := remote[n]; ok && onMain(sha) {
				if _, err := e.git(ctx, e.Dir, "push", "--quiet", Remote, "--force-with-lease=refs/heads/"+n+":"+sha, "--delete", n); err == nil {
					lines = append(lines, "removed "+Remote+"/"+n)
				}
			}
		}
		return lines
	}
	gate := ""
	for _, s := range []string{c.Approved, local, remote[c.Branch]} {
		if s == "" {
			continue
		}
		if full, err := e.git(ctx, e.Dir, "rev-parse", "--verify", "-q", s+"^{commit}"); err == nil {
			gate = full
			break
		}
	}
	if gate == "" {
		return nil
	}
	if !onMain(gate) {
		return []string{kept("everything of "+c.ID, fmt.Sprintf("its tip %s is not on %s/main", short(gate), Remote), "hug land "+c.ID)}
	}
	var lines []string
	for _, n := range c.remoteNames() {
		sha, ok := remote[n]
		if !ok {
			continue
		}
		ci := strings.HasPrefix(n, "ci/")
		if !onMain(sha) && !(ci && isAncestor(e, ctx, sha, gate)) {
			if !ci {
				lines = append(lines, kept(Remote+"/"+n, fmt.Sprintf("its tip %s is not on %s/main: it has newer commits", short(sha), Remote), fmt.Sprintf("git push %s --delete %s   (once its commits are landed or not needed)", Remote, n)))
				continue
			}
			// A ci/ branch holds commits as they were before a rebase: judged
			// by content, never by name (5mvq44).
			if what := e.notOnMain(ctx, sha, main, gate); what != "" {
				lines = append(lines, kept(Remote+"/"+n, fmt.Sprintf("its commit %s is not on %s/main", what, Remote), fmt.Sprintf("git push %s --delete %s   (once its commits are landed or not needed)", Remote, n)))
				continue
			}
		}
		if _, err := e.git(ctx, e.Dir, "push", "--quiet", Remote, "--force-with-lease=refs/heads/"+n+":"+sha, "--delete", n); err != nil {
			lines = append(lines, kept(Remote+"/"+n, "could not delete it: "+oneLine(err.Error()), fmt.Sprintf("git push %s --delete %s", Remote, n)))
			continue
		}
		lines = append(lines, "removed "+Remote+"/"+n)
	}
	// A batch branch goes when every commit on it is on main; otherwise it
	// may be a land that runs now: nothing is said, so no fix: line can
	// delete it.
	for _, n := range extras {
		sha := tips[n]
		if !onMain(sha) && !isAncestor(e, ctx, sha, gate) && e.notOnMain(ctx, sha, main, gate) != "" {
			continue
		}
		if _, err := e.git(ctx, e.Dir, "push", "--quiet", Remote, "--force-with-lease=refs/heads/"+n+":"+sha, "--delete", n); err == nil {
			lines = append(lines, "removed "+Remote+"/"+n)
		}
	}
	lines = append(lines, e.localFailFirst(ctx, c, main, gate)...)
	keptWt := false
	for _, w := range e.worktrees(ctx) {
		if w.Branch != c.Branch {
			continue
		}
		fix := "git worktree remove " + w.Path + "   (when nothing works in it any more)"
		if !inWt(w.Path) {
			keptWt = true
			lines = append(lines, kept(w.Path, "branch "+c.Branch+" is checked out outside .hug/wt/", "git -C "+w.Path+" checkout --detach"))
			continue
		}
		if who := e.busy(w.Path); who != "" {
			keptWt = true
			lines = append(lines, kept(w.Path, "in use by "+who+"", fix))
			continue
		}
		st, err := e.git(ctx, w.Path, "status", "--porcelain")
		if err != nil {
			keptWt = true
			lines = append(lines, kept(w.Path, "cannot read its status: "+oneLine(err.Error()), "git -C "+w.Path+" status"))
			continue
		}
		if st != "" {
			keptWt = true
			dirty, untracked := 0, 0
			for _, l := range strings.Split(st, "\n") {
				if strings.HasPrefix(l, "??") {
					untracked++
				} else {
					dirty++
				}
			}
			var parts []string
			if dirty > 0 {
				parts = append(parts, fmt.Sprintf("dirty: %d changed files", dirty))
			}
			if untracked > 0 {
				parts = append(parts, fmt.Sprintf("untracked: %d files", untracked))
			}
			lines = append(lines, kept(w.Path, strings.Join(parts, ", "), "git -C "+w.Path+" status   (commit and push what matters, then hug task done "+c.ID+")"))
			continue
		}
		if !onMain(w.Head) {
			keptWt = true
			lines = append(lines, kept(w.Path, fmt.Sprintf("its HEAD %s is not on main (commits not landed)", short(w.Head)), "git -C "+w.Path+" log --oneline "+Remote+"/main..HEAD"))
			continue
		}
		if _, err := e.git(ctx, e.Dir, "worktree", "remove", w.Path); err != nil {
			keptWt = true
			lines = append(lines, kept(w.Path, "could not remove it: "+oneLine(err.Error()), fix))
			continue
		}
		lines = append(lines, "removed worktree "+w.Path)
	}
	if local != "" && !keptWt {
		if !onMain(local) {
			lines = append(lines, kept("branch "+c.Branch, fmt.Sprintf("its tip %s is not on %s/main", short(local), Remote), "git log --oneline "+Remote+"/main.."+c.Branch))
		} else if _, err := e.git(ctx, e.Dir, "update-ref", "-d", "refs/heads/"+c.Branch, local); err != nil {
			lines = append(lines, kept("branch "+c.Branch, "could not delete it: "+oneLine(err.Error()), "git branch -d "+c.Branch))
		} else {
			lines = append(lines, "removed branch "+c.Branch)
		}
	}
	if ctx.Err() != nil {
		lines = append(lines, "cleanup skipped: origin did not answer\nfix: hug task done "+c.ID+" again")
	}
	return lines
}

// notOnMain names the first commit of sha (as "SHA subject") that main does
// not have in any form, "" when every one is there. A commit is there when
// git cherry finds its patch on main, or when a commit on main since the
// fork has its subject and its author date and it is not newer than gate,
// the approved tip (a patch changed by a rebase).
func (e Env) notOnMain(ctx context.Context, sha, main, gate string) string {
	out, err := e.git(ctx, e.Dir, "cherry", main, sha)
	if err != nil {
		return short(sha) + " (cannot compare it with main: " + oneLine(err.Error()) + ")"
	}
	var missing []string
	for _, l := range strings.Split(out, "\n") {
		if c, ok := strings.CutPrefix(l, "+ "); ok {
			missing = append(missing, strings.TrimSpace(c))
		}
	}
	if len(missing) == 0 {
		return ""
	}
	have := map[string]bool{}
	if base, err := e.git(ctx, e.Dir, "merge-base", main, sha); err == nil {
		if log, err := e.git(ctx, e.Dir, "log", "--format=%at%x09%s", base+".."+main); err == nil {
			for _, l := range strings.Split(log, "\n") {
				have[l] = true
			}
		}
	}
	gt, _ := e.git(ctx, e.Dir, "log", "-1", "--format=%ct", gate)
	gateAt, _ := strconv.ParseInt(gt, 10, 64)
	for _, m := range missing {
		info, err := e.git(ctx, e.Dir, "log", "-1", "--format=%at%x09%s", m)
		if err != nil {
			return short(m)
		}
		at, subject, _ := strings.Cut(info, "\t")
		if n, err := strconv.ParseInt(at, 10, 64); err == nil && have[info] && n <= gateAt {
			continue
		}
		return short(m) + " " + subject
	}
	return ""
}

// localFailFirst judges the local ci/BRANCH-failfirst by content, as the one
// on origin: removed with the value it was judged at, never while a worktree
// has it checked out.
func (e Env) localFailFirst(ctx context.Context, c Clean, main, gate string) []string {
	n := "ci/" + c.Branch + "-failfirst"
	sha, err := e.git(ctx, e.Dir, "rev-parse", "--verify", "-q", "refs/heads/"+n+"^{commit}")
	if err != nil || sha == "" {
		return nil
	}
	for _, w := range e.worktrees(ctx) {
		if w.Branch == n {
			return []string{kept("branch "+n, "checked out in "+w.Path, "git worktree remove "+w.Path+"   (when nothing works in it any more)")}
		}
	}
	if !isAncestor(e, ctx, sha, main) && !isAncestor(e, ctx, sha, gate) {
		if what := e.notOnMain(ctx, sha, main, gate); what != "" {
			return []string{kept("branch "+n, fmt.Sprintf("its commit %s is not on %s/main", what, Remote), "git branch -D "+n+"   (once its commits are landed or not needed)")}
		}
	}
	if _, err := e.git(ctx, e.Dir, "update-ref", "-d", "refs/heads/"+n, sha); err != nil {
		return []string{kept("branch "+n, "could not delete it: "+oneLine(err.Error()), "git branch -D "+n)}
	}
	return []string{"removed branch " + n}
}

// hasToken: the id is a whole token of the branch name, split as Own does.
func hasToken(name, id string) bool {
	for _, tok := range strings.FieldsFunc(name, func(r rune) bool { return r == '/' || r == '-' || r == '_' || r == '.' }) {
		if tok == id && id != "" {
			return true
		}
	}
	return false
}

func isAncestor(e Env, ctx context.Context, sha, of string) bool {
	_, err := e.git(ctx, e.Dir, "merge-base", "--is-ancestor", sha, of)
	return err == nil
}

// busy says who works in dir ("" nobody); nil Busy: nobody.
func (e Env) busy(dir string) string {
	if e.Busy == nil {
		return ""
	}
	return e.Busy(dir)
}

// Leftovers lists what a task has on this machine and on origin, for hug task
// drop: the lines, and the command that removes them all. The command never
// forces: a worktree with changes or a branch with unmerged commits stays
// until the person says so.
func (e Env) Leftovers(ctx context.Context, c Clean) (lines []string, remove string) {
	if !c.Own() {
		return nil, ""
	}
	var cmds []string
	for _, w := range e.worktrees(ctx) {
		if w.Branch == c.Branch && inWt(w.Path) {
			lines = append(lines, "worktree "+w.Path)
			cmds = append(cmds, "git worktree remove "+w.Path)
		}
	}
	if _, err := e.git(ctx, e.Dir, "rev-parse", "--verify", "-q", "refs/heads/"+c.Branch); err == nil {
		lines = append(lines, "branch "+c.Branch)
		cmds = append(cmds, "git branch -d "+c.Branch)
	}
	var rm []string
	tips, _ := e.remoteTips(ctx, c.remoteNames())
	for _, n := range c.remoteNames() {
		if tips[n] != "" {
			lines = append(lines, Remote+"/"+n)
			rm = append(rm, n)
		}
	}
	if len(rm) > 0 {
		cmds = append(cmds, "git push "+Remote+" --delete "+strings.Join(rm, " "))
	}
	return lines, strings.Join(cmds, " && ")
}

// remoteTips asks origin, in one call, for the tips of the exact branches
// names; a branch that is not there is absent from the map.
func (e Env) remoteTips(ctx context.Context, names []string) (map[string]string, error) {
	args := []string{"ls-remote", "--heads", Remote}
	for _, n := range names {
		args = append(args, "refs/heads/"+n)
	}
	out, err := e.git(ctx, e.Dir, args...)
	if err != nil {
		return nil, err
	}
	tips := map[string]string{}
	for _, l := range strings.Split(out, "\n") {
		if sha, ref, ok := strings.Cut(l, "\t"); ok {
			tips[strings.TrimPrefix(ref, "refs/heads/")] = sha
		}
	}
	return tips, nil
}
