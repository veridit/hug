package land

import (
	"context"
	"fmt"
	"github.com/veridit/hug/internal/shellquote"
	"path/filepath"
	"sort"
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
func (e Env) worktrees(ctx context.Context) ([]worktree, error) {
	out, err := e.git(ctx, e.Dir, "worktree", "list", "--porcelain")
	if err != nil {
		return nil, err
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
	return all, nil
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
				lines = append(lines, kept(Remote+"/"+n, fmt.Sprintf("its tip %s is not on %s/main: it has newer commits", short(sha), Remote), fetchLog(n)))
				continue
			}
			// A ci/ branch holds commits as they were before a rebase: judged
			// by content, never by name (5mvq44).
			if what := e.notOnMain(ctx, sha, main); what != "" {
				lines = append(lines, kept(Remote+"/"+n, fmt.Sprintf("its commit %s is not on %s/main", what, Remote), fetchLog(n)))
				continue
			}
		}
		if _, err := e.git(ctx, e.Dir, "push", "--quiet", Remote, "--force-with-lease=refs/heads/"+n+":"+sha, "--delete", n); err != nil {
			lines = append(lines, kept(Remote+"/"+n, "could not delete it: "+oneLine(err.Error()), fetchLog(n)))
			continue
		}
		lines = append(lines, "removed "+Remote+"/"+n)
	}
	// A batch branch goes when every commit on it is on main; otherwise it
	// may be a land that runs now: nothing is said, so no fix: line can
	// delete it.
	for _, n := range extras {
		sha := tips[n]
		if !onMain(sha) && !isAncestor(e, ctx, sha, gate) && e.notOnMain(ctx, sha, main) != "" {
			continue
		}
		if _, err := e.git(ctx, e.Dir, "push", "--quiet", Remote, "--force-with-lease=refs/heads/"+n+":"+sha, "--delete", n); err == nil {
			lines = append(lines, "removed "+Remote+"/"+n)
		}
	}
	lines = append(lines, e.localFailFirst(ctx, c, main, gate)...)
	wts, wtErr := e.worktrees(ctx)
	keptWt := false
	if wtErr != nil { // fail closed: with no list, nothing local is removed
		keptWt = true
		lines = append(lines, kept("worktrees of "+c.ID, "cannot list them: "+oneLine(wtErr.Error()), "git worktree list"))
	}
	for _, w := range wts {
		if w.Branch != c.Branch {
			continue
		}
		fix := "git -C " + w.Path + " status   (inspect it; remove it yourself when nothing works in it any more)"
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
			lines = append(lines, kept("branch "+c.Branch, "could not delete it: "+oneLine(err.Error()), "git log --oneline "+Remote+"/main.."+c.Branch))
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
// not have, "" when every one is there. A commit is there only when its record
// (git diff-tree --raw --no-abbrev: paths, modes, both blob ids) is byte for
// byte the record of a commit on main since the fork: a patch id ignores
// whitespace, so git cherry can call "a b" and "ab" one change. A rebase onto
// an unrelated main keeps the record; a rewrite does not, and stays kept. A
// merge has no patch, so a merge main lacks is kept too, and a comparison that
// fails is "not proved": it never reads as landed.
func (e Env) notOnMain(ctx context.Context, sha, main string) string {
	cannot := func(err error) string {
		return short(sha) + " (cannot compare it with main: " + oneLine(err.Error()) + ")"
	}
	label := func(c string) string {
		subject, _ := e.git(ctx, e.Dir, "log", "-1", "--format=%s", c)
		return strings.TrimSpace(short(c) + " " + subject)
	}
	merges, err := e.git(ctx, e.Dir, "rev-list", "--merges", main+".."+sha)
	if err != nil {
		return cannot(err)
	}
	if first, _, _ := strings.Cut(merges, "\n"); first != "" {
		return label(first) + " (a merge: main may not hold its content)"
	}
	side, err := e.git(ctx, e.Dir, "rev-list", "--no-merges", "--reverse", main+".."+sha)
	if err != nil {
		return cannot(err)
	}
	if side == "" {
		return ""
	}
	base, err := e.git(ctx, e.Dir, "merge-base", main, sha)
	if err != nil {
		return cannot(err)
	}
	// -z: every record ends in the NUL after its last path, so nothing that
	// trims the output (e.git does) can reach a path's own bytes; only the
	// separators between records are dropped, never a byte of a path.
	records := func(rev ...string) ([]string, error) {
		args := append([]string{"log", "-z", "--no-merges", "--root", "--raw", "--no-abbrev", "--no-renames", "--format=%x02%H%x03"}, rev...)
		out, err := e.git(ctx, e.Dir, args...)
		if err != nil {
			return nil, err
		}
		var recs []string
		for _, chunk := range strings.Split(out, "\x02")[1:] {
			_, rest, ok := strings.Cut(chunk, "\x03")
			if !ok {
				return nil, fmt.Errorf("unexpected output of git log")
			}
			recs = append(recs, strings.TrimLeft(rest, "\x00\n"))
		}
		return recs, nil
	}
	onMain, err := records(base + ".." + main)
	if err != nil {
		return cannot(err)
	}
	have := map[string]bool{}
	for _, r := range onMain {
		have[r] = true
	}
	for _, c := range strings.Split(side, "\n") {
		one, err := records("-1", c)
		if err != nil || len(one) != 1 {
			return cannot(fmt.Errorf("cannot read the change of %s", short(c)))
		}
		r := one[0]
		if r == "" || !have[r] { // an empty change proves nothing
			return label(c)
		}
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
	inspect := "git log --oneline " + Remote + "/main.." + n
	wts, err := e.worktrees(ctx)
	if err != nil { // fail closed: with no list, no ref is removed
		return []string{kept("branch "+n, "cannot list the worktrees: "+oneLine(err.Error()), "git worktree list")}
	}
	for _, w := range wts {
		if w.Branch == n {
			return []string{kept("branch "+n, "checked out in "+w.Path, "git -C "+w.Path+" status")}
		}
	}
	if !isAncestor(e, ctx, sha, main) && !isAncestor(e, ctx, sha, gate) {
		if what := e.notOnMain(ctx, sha, main); what != "" {
			return []string{kept("branch "+n, fmt.Sprintf("its commit %s is not on %s/main", what, Remote), inspect)}
		}
	}
	if _, err := e.git(ctx, e.Dir, "update-ref", "-d", "refs/heads/"+n, sha); err != nil {
		return []string{kept("branch "+n, "could not delete it: "+oneLine(err.Error()), inspect)}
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
	wts, _ := e.worktrees(ctx)
	for _, w := range wts {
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
	return lines, shellquote.Join(shellquote.Current(), cmds...)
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

// fetchLog is the line that shows what a kept remote branch has beyond main
// (ycsy7f: joined for the shell it is pasted into).
func fetchLog(branch string) string {
	return shellquote.Join(shellquote.Current(), "git fetch "+Remote+" "+branch, "git log --oneline "+Remote+"/main..FETCH_HEAD")
}
