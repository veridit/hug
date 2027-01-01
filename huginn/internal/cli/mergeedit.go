package cli

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/veridit/hug/huginn/internal/task"
)

// editKept is what afterEdit returns when the editor and another writer
// changed the same lines (m31gkd): the committed text stays, the edit is
// saved in File in the task's folder, and the edit is otherwise done. The
// caller commits and says so; it is not a refusal.
type editKept struct {
	OperationError
	File string
}

func (e *editKept) Error() string { return e.Problem + "\nfix: " + e.Fix }

// openedFile is the last commit's file of a task when an editor opened it.
type openedFile struct {
	b  []byte
	ok bool
}

// beforeEdit notes the last commit's file of t, as the editor opens it: the
// base afterEdit merges what others commit meanwhile over.
func (a *App) beforeEdit(s *session, t task.Task) {
	b, ok, err := s.r.ShowHead(filepath.ToSlash(t.Path))
	if err == nil {
		s.openedHead.Store(t.Path, openedFile{b, ok})
	}
}

// afterEdit is everything that follows an editor closing on a task file,
// shared by hug task edit and the TUI's e (finch's zknz8h round-3 review: the
// TUI started the editor itself and skipped both): before is the task as it
// was, original its bytes. The caller holds the board turn from here to the
// commit, never while the editor ran.
//
// What others committed meanwhile is not wiped (m31gkd): with the file as it
// was opened for base, the editor's file for ours and the last commit's for
// theirs, task.MergeTask (the sync's merge) keeps a note and an edited Goal
// both. Lines changed on both sides keep the committed text and save the
// edit beside it (*editKept). The guard may put the committed file back and
// refuse; else the holders of before and after are recorded (zknz8h).
// The caller commits.
func (a *App) afterEdit(ctx context.Context, s *session, before task.Task, original []byte) error {
	s.s.Invalidate() // the editor changed the file
	// The file as edited, read by its path: an edited id must not
	// slip past the guard (finch's re-review of 8b476285, M2).
	path := filepath.Join(s.r.Dir, before.Path)
	edited, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	// The file as it stands committed: what the guard refuses puts back, and
	// what others wrote meanwhile is in it.
	committed, ok, err := s.r.ShowHead(filepath.ToSlash(before.Path))
	if err != nil {
		return err
	}
	// The base is the committed file as it was when the editor opened, not
	// the bytes it opened: those may hold what was never committed (a file
	// written by hand, an older hug's), which is the editor's side.
	base := original
	if v, found := s.openedHead.Load(before.Path); found {
		s.openedHead.Delete(before.Path)
		if o := v.(openedFile); o.ok {
			base = o.b
		}
	}
	if !ok || committed == nil {
		committed = original
	}
	var kept *editKept
	meanwhile := !bytes.Equal(committed, base)
	if meanwhile {
		merged, collided, err := a.mergeMeanwhile(before, base, edited, committed)
		if err != nil {
			return err
		}
		if merged == nil { // put the committed file back, keep the edit
			if kept, err = a.keepEdit(s, before, edited, committed, collided); err != nil {
				return err
			}
		} else if !bytes.Equal(merged, edited) {
			if err := os.WriteFile(path, merged, 0o644); err != nil {
				return err
			}
		}
		s.s.Invalidate()
		if edited, err = os.ReadFile(path); err != nil {
			return err
		}
	}
	// The task the edit is judged against: as the editor opened it, or, when
	// others committed meanwhile, as it is committed now.
	guarded := before
	if d := task.Parse(before.Path, committed); meanwhile && d != nil {
		guarded = d.Task
	}
	after := task.Parse(before.Path, edited)
	if after == nil {
		return asError(kept)
	}
	if e := a.editGuard(ctx, s, guarded, after.Task); e != nil {
		back := original
		if meanwhile {
			back = committed
		}
		if err := os.WriteFile(path, back, 0o644); err != nil {
			return err
		}
		s.s.Invalidate()
		return e
	}
	// Whoever the task as it was or as it is has doing is a holder
	// (zknz8h): written in the same commit as the edit.
	if err := s.s.RecordEditHolders(after.Task.ID, guarded); err != nil {
		return err
	}
	return asError(kept)
}

// asError keeps a nil *editKept a nil error.
func asError(k *editKept) error {
	if k == nil {
		return nil
	}
	return k
}

// mergeMeanwhile merges the editor's file with the committed one over the
// file as opened. merged is nil when lines collided (or the editor's file is
// not a task hug can merge); collided then names them.
func (a *App) mergeMeanwhile(before task.Task, original, edited, committed []byte) (merged []byte, collided []string, err error) {
	out, kept, e := task.MergeTask(before.Path, original, edited, committed, task.MergeSide{Who: "the editor", At: time.Now().UTC().Format("2006-01-02T15:04"), Subject: "hug task edit " + before.ID})
	if e != nil {
		return nil, []string{"the edited file, which hug cannot read (" + e.Error() + ")"}, nil
	}
	if len(kept) > 0 {
		for _, k := range kept {
			collided = append(collided, k.Field)
		}
		return nil, collided, nil
	}
	return out, nil, nil
}

// keepEdit puts the committed file back on disk and saves the edit beside
// the task, with a note that names the file.
func (a *App) keepEdit(s *session, before task.Task, edited, committed []byte, collided []string) (*editKept, error) {
	path := filepath.Join(s.r.Dir, before.Path)
	if err := os.WriteFile(path, committed, 0o644); err != nil {
		return nil, err
	}
	s.s.Invalidate()
	name := "edit-kept-" + time.Now().UTC().Format("20060102-150405") + ".md"
	if _, _, err := s.s.Attach(before.ID, name, edited, "the editor's file; what was written meanwhile stays in the task ("+strings.Join(collided, ", ")+")", false); err != nil {
		return nil, err
	}
	return &editKept{
		OperationError: OperationError{
			// What he needs first: a line is cut at the screen's edge.
			Problem: "your edit is kept in " + name + ": " + changedMeanwhile(collided) + "; the committed text of " + before.ID + " stays, the file is in its folder",
			Fix:     "hug task edit " + before.ID,
		},
		File: name,
	}, nil
}

// changedMeanwhile says which parts both sides changed: "Goal was changed
// meanwhile", "Goal, Details were changed meanwhile".
func changedMeanwhile(fields []string) string {
	var names []string
	for _, f := range fields {
		names = append(names, strings.TrimPrefix(f, "## "))
	}
	verb := " was"
	if len(names) > 1 {
		verb = " were"
	}
	return strings.Join(names, ", ") + verb + " changed meanwhile"
}
