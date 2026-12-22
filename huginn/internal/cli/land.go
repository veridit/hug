package cli

import (
	"os"

	"context"
	"fmt"
	"github.com/veridit/hug/huginn/gitbranch"
	"strings"
	"time"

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
	var lines []string
	for _, ref := range f.args {
		id, branch, review, notes, pretest, err := a.landTask(ctx, ref)
		if err != nil {
			return nil, err
		}
		env := land.Env{Dir: a.Cwd, Now: a.LandNow, GH: a.GH, Model: model, Pretest: pretest, AllowSkip: f.has("allow-skip"), Pid: osPid(), Running: harness.PIDRunning, OS: a.LandOS,
			Record: func(line string) {
				if e := a.landRecord(ctx, id, caller, line); e != nil {
					fmt.Fprintf(a.Err, "hug land: could not write the step note on %s: %v\nfix: hug task note %s %q\n", id, e, id, line)
				}
			},
			Out: func(line string) { fmt.Fprintf(a.Out, "land %s: %s\n", id, line) },
			Wait: func() {
				if a.LandWait != nil {
					a.LandWait()
					return
				}
				time.Sleep(landWait)
			}}
		done, lerr := land.Land(ctx, env, land.Request{ID: id, Branch: branch, Review: review, Notes: notes})
		var text, fix string
		if lerr != nil {
			text = "not landed: " + lerr.Error()
			fix = "hug task show " + id
			if fl, ok := lerr.(*land.Failure); ok {
				fix = fl.Fix
			}
			text += "\nfix: " + fix
		} else {
			text = fmt.Sprintf("on main %s (CI RUN %s %d/%d)", done.SHA, done.Run, done.Jobs, done.Jobs)
		}
		if e := a.landRecord(ctx, id, caller, text); e != nil {
			fmt.Fprintf(a.Err, "hug land: could not write the note on %s: %v\nfix: hug task note %s %q\n", id, e, id, text)
		}
		if a.Msg != nil && caller != "" {
			if e := a.Msg(caller, id, "hug land "+id+": "+text); e != nil {
				fmt.Fprintf(a.Err, "hug land: could not message %s: %v\nfix: hug msg who\n", caller, e)
			}
		}
		if lerr != nil {
			msg := lerr.Error()
			return nil, &OperationError{Problem: fmt.Sprintf("%s not landed: %s", id, msg), Fix: fix}
		}
		lines = append(lines, id+": "+text)
	}
	return Reply{"message": strings.Join(lines, "\n"), "landed": lines, "next": "hug task ls"}, nil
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

// modelOr is the caller's own model, or MODEL when hug does not know it.
func modelOr(m string) string {
	if m == "" {
		return "MODEL"
	}
	return m
}

func osPid() int { return os.Getpid() }

func mainBranchName(dir string) string { return gitbranch.DefaultBranch(dir) }
