package cli

import (
	"os"
	"path/filepath"

	"context"
	"fmt"
	"strings"
	"time"

	"github.com/veridit/hug/huginn/gitbranch"

	"github.com/veridit/hug/huginn/internal/harness"
	"github.com/veridit/hug/huginn/internal/land"
	"github.com/veridit/hug/huginn/internal/task"
)

// landWait is how long hug land waits between looks at CI, a lock held by
// another land and a failed push.
const landWait = 30 * time.Second

// runLand is hug land ID [ID...] (tcarja): each task lands in turn, blocking,
// one progress line per step. Every outcome is a note on the task and a
// message to the caller; the first stop ends the command.
func (a *App) runLand(ctx context.Context, f flags) (Reply, error) {
	caller := a.actor(f)
	model := a.takerModel(f)
	if len(f.args) == 0 {
		return nil, usage("land needs a task id and your model: hug land ID [ID ...] --model MODEL", "hug land ID [ID ...] --model "+modelOr(model))
	}
	if model == "" {
		return nil, usage("land commits as a model: the Model: trailer needs one", "hug land "+strings.Join(f.args, " ")+" --model MODEL")
	}
	if !strings.Contains(model, "/") {
		if eff := strings.TrimSpace(a.getenv("HUG_EFFORT")); eff != "" {
			model += "/" + eff
		}
	}
	// One batch: every task is read from the board first, so a task that is
	// not landable stops all of them before anything is replayed.
	var reqs []land.Request
	var pretest string
	for _, ref := range f.args {
		id, branch, review, notes, pt, err := a.landTask(ctx, ref)
		if err != nil {
			return nil, err
		}
		reqs = append(reqs, land.Request{ID: id, Branch: branch, Review: review, Notes: notes})
		pretest = pt
	}
	generated, regenerate, err := a.landRegen(ctx)
	if err != nil {
		return nil, err
	}
	idList := make([]string, len(reqs))
	for i, r := range reqs {
		idList[i] = r.ID
	}
	label := strings.Join(idList, " ")
	env := land.Env{Dir: a.Cwd, Now: a.LandNow, GH: a.GH, Model: model, Pretest: pretest, Generated: generated, Regenerate: regenerate, AllowSkip: f.has("allow-skip"), Pid: osPid(), Running: harness.PIDRunning, OS: a.LandOS,
		CacheDir: a.landCacheDir(), MacCommand: a.LandMacCommand, ShardsCommand: a.LandShardsCommand, Idle: a.LandIdle,
		Review: func(id string) (string, bool) {
			_, _, review, _, _, err := a.landTask(ctx, id)
			return review, err == nil
		},
		Record: func(id, line string) {
			if e := a.landRecord(ctx, id, caller, line); e != nil {
				fmt.Fprintf(a.Err, "hug land: could not write the step note on %s: %v\nfix: hug task note %s %s\n", id, e, id, shellQuote(line))
			}
		},
		Out: func(line string) {
			if len(reqs) == 1 {
				fmt.Fprintf(a.Out, "land %s: %s\n", reqs[0].ID, line)
			} else {
				fmt.Fprintf(a.Out, "land %s: %s\n", label, line)
			}
		},
		Wait: func() {
			if a.LandWait != nil {
				a.LandWait()
				return
			}
			time.Sleep(landWait)
		}}
	dones, lerr := land.LandBatch(ctx, env, reqs)
	var lines []string
	refusedText := ""
	var firstErr error
	refusedID := ""
	releases := a.repoReleases(ctx)
	for i, r := range reqs {
		id := r.ID
		var text, fix string
		if lerr != nil {
			fix = "hug task show " + id
			problem := lerr.Error()
			if fl, ok := lerr.(*land.Failure); ok {
				fix = fl.Fix
				if fl.Task != "" && fl.Task != id {
					problem = "the batch " + label + " stopped at " + fl.Task + ": " + fl.Problem
				}
			}
			text = "not landed: " + problem + "\nfix: " + fix
			if firstErr == nil || isTask(lerr, id) {
				firstErr = &OperationError{Problem: fmt.Sprintf("%s not landed: %s", id, problem), Fix: fix}
			}
		} else {
			d := dones[i]
			text = fmt.Sprintf("on main %s (CI RUN %s %d/%d)", d.SHA, d.Run, d.Jobs, d.Jobs)
			if d.Local != "" {
				text = fmt.Sprintf("on main %s (CI RUN %s, %d jobs green on GitHub); macOS tests ran %s, not on GitHub", d.SHA, d.Run, d.Jobs, d.Local)
			}
		}
		if e := a.landRecord(ctx, id, caller, text); e != nil {
			fmt.Fprintf(a.Err, "hug land: could not write the note on %s: %v\nfix: hug task note %s %s\n", id, e, id, shellQuote(text))
		}
		if lerr == nil {
			if after, e := a.landAfter(ctx, id, releases); e != nil {
				fmt.Fprintf(a.Err, "hug land: could not move %s after the land: %v\nfix: hug task show %s\n", id, e, id)
			} else if after != "" {
				text += "\n" + after
			}
		}
		if lerr == nil {
			// The task is on main and its note is written: remove what it
			// left (qv0wy1). It never fails the land.
			c := land.Clean{ID: id, Branch: r.Branch, LandRef: land.LandRef(reqs)}
			c.Approved, _ = land.ApprovedSHA(r.Review)
			if cl := a.cleanEnv().Cleanup(ctx, c); len(cl) > 0 {
				text += "\n" + strings.Join(cl, "\n")
			}
		}
		if lerr != nil {
			// yyz3es: a refused batch tells its sender once, below.
			if refusedID == "" || isTask(lerr, id) {
				refusedID = id
			}
			refusedText = text
		} else if a.Msg != nil && caller != "" {
			if e := a.Msg(caller, id, "hug land "+id+": "+text); e != nil {
				fmt.Fprintf(a.Err, "hug land: could not message %s: %v\nfix: hug msg who\n", caller, e)
			}
		}
		lines = append(lines, id+": "+text)
	}
	if lerr == nil {
		a.landCarried(ctx)
	}
	if refusedText != "" && a.Msg != nil && caller != "" {
		// The batch's reason and fix, once; a stop at one task is that task's.
		if e := a.Msg(caller, refusedID, "hug land "+label+": "+refusedBatchText(lerr)); e != nil {
			fmt.Fprintf(a.Err, "hug land: could not message %s: %v\nfix: hug msg who\n", caller, e)
		}
	}
	if firstErr != nil {
		return nil, firstErr
	}
	return Reply{"message": strings.Join(lines, "\n"), "landed": lines, "next": "hug task ls"}, nil
}

// refusedBatchText is "not landed: REASON" and one fix line for a refused batch.
func refusedBatchText(err error) string {
	if fl, ok := err.(*land.Failure); ok {
		return "not landed: " + fl.Problem + "\nfix: " + fl.Fix
	}
	return "not landed: " + err.Error()
}

// isTask: err is a failure about task id.
func isTask(err error, id string) bool {
	fl, ok := err.(*land.Failure)
	return ok && fl.Task == id
}

// landTask reads what a land needs of task ref from the board: its id, the
// branch (the one recorded at take, else the id), the newest review answer
// and the board's land.pretest.
func (a *App) landTask(ctx context.Context, ref string) (id, branch, review, notes, pretest string, err error) {
	s, err := a.open(ctx)
	if err != nil {
		return "", "", "", "", "", err
	}
	defer s.c.Close()
	d, err := s.s.Get(ref)
	if err != nil {
		return "", "", "", "", "", err
	}
	id = d.Task.ID
	branch = d.Task.Branch
	if main := mainBranchName(a.Cwd); branch == "" || branch == main {
		branch = id
	}
	if ans := d.LastAnswer(); ans != nil && ans.Stage == "review" {
		review = ans.Text
	}
	notes = d.SectionText("Notes")
	pretest, err = task.LandPretest(s.r.Dir)
	return id, branch, review, notes, pretest, err
}

// landRegen reads the board's [land] generated and regenerate (ta6sha).
func (a *App) landRegen(ctx context.Context) ([]string, string, error) {
	s, err := a.open(ctx)
	if err != nil {
		return nil, "", err
	}
	defer s.c.Close()
	return task.LandRegen(s.r.Dir)
}

// landRecord writes the outcome as a note on id and commits the board.
func (a *App) landRecord(ctx context.Context, id, caller, text string) error {
	s, err := a.open(ctx)
	if err != nil {
		return err
	}
	defer s.c.Close()
	release := s.turn()
	defer release()
	who := "hug land"
	if caller != "" {
		who += " (" + caller + ")"
	}
	if _, err := s.s.Note(id, who+": "+text); err != nil {
		return err
	}
	return s.commit("hug land: " + id)
}

// landCarried is one deduce pass after a land (9xmegg): a task approved at a
// commit the land put on main, whichever branch it names, leaves landing now,
// not at the next background pass. It never fails the land.
func (a *App) landCarried(ctx context.Context) {
	s, err := a.open(ctx)
	if err != nil {
		return
	}
	defer s.c.Close()
	release := s.turn()
	defer release()
	if _, err := s.deduce(ctx, s.r.Root, ""); err != nil {
		fmt.Fprintf(a.Err, "hug land: deduce after the land: %v\nfix: hug task deduce\n", err)
	}
}

// modelOr is the caller's own model, or MODEL when hug does not know it.
func modelOr(m string) string {
	if m == "" {
		return "MODEL"
	}
	return m
}

func osPid() int { return os.Getpid() }

func mainBranchName(dir string) string { return gitbranch.DefaultBranch(dir) }

// repoReleases: the repository has a release tag (v*), the ones deduce reads;
// a repo without one never ships, so a landed task is not left waiting.
func (a *App) repoReleases(ctx context.Context) bool {
	out, e := codeGit(ctx, a.Cwd, "for-each-ref", "--format=%(refname:short)", "refs/tags/v*")
	return e == nil && strings.TrimSpace(out) != ""
}

// landAfter is task.AfterLand for id, committed to the board (z31v58).
func (a *App) landAfter(ctx context.Context, id string, releases bool) (string, error) {
	s, err := a.open(ctx)
	if err != nil {
		return "", err
	}
	defer s.c.Close()
	release := s.turn()
	defer release()
	line, err := s.s.AfterLand(id, releases)
	if err != nil || line == "" {
		return "", err
	}
	return line, s.commit("hug land: " + id + " " + line)
}

// landCacheDir is the folder under which a land makes its replay folder: the
// user's cache folder, which a file sync of the repository does not reach.
// "" when the system has none: the land then uses the git common dir.
func (a *App) landCacheDir() string {
	if a.LandCache != "" {
		return a.LandCache
	}
	if c, err := os.UserCacheDir(); err == nil {
		return filepath.Join(c, "hug")
	}
	return ""
}
