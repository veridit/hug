package cli

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/charmbracelet/x/term"

	"github.com/veridit/hug/huginn/internal/editor"
	"github.com/veridit/hug/huginn/internal/task"
)

// hug task edit works on a draft (ayvw9p): a file of the task's text in
// .hug/drafts/NAME/ID.md, with the task file's bytes it came from beside it
// (ID.base). --save merges the draft into the board as the sync merges, so
// what others wrote meanwhile stays; the board's file is never the editor's.

// draftFile is where a name's draft of a task lives.
type draftFile struct{ path, base, who string }

var unsafeName = regexp.MustCompile(`[^A-Za-z0-9._-]+`)

func (s *session) draftFile(name, id string) draftFile {
	name = strings.Trim(unsafeName.ReplaceAllString(name, "_"), ".")
	if name == "" {
		name = "unknown"
	}
	dir := filepath.Join(filepath.Dir(s.r.Dir), "drafts", name)
	return draftFile{filepath.Join(dir, id+".md"), filepath.Join(dir, id+".base"), name}
}

func (df draftFile) remove() {
	os.Remove(df.path)
	os.Remove(df.base)
}

func (df draftFile) write(text string, base []byte) error {
	if err := os.MkdirAll(filepath.Dir(df.path), 0o755); err != nil {
		return err
	}
	// The text first: stopped between the two, the new text stands on the old
	// base, which a save merges; the old text on a new base would take the
	// board's newer text away.
	if err := task.AtomicWrite(df.path, []byte(text)); err != nil {
		return err
	}
	return task.AtomicWrite(df.base, base)
}

// draftRefused is a save that saved nothing: Error is the text of the
// command line, Words the one line for a person in hug tui.
type draftRefused struct {
	op    *OperationError
	Words string
}

func (e *draftRefused) Error() string { return e.op.Error() }
func (e *draftRefused) Unwrap() error { return e.op }

// interactive says a person is at a terminal: plain edit then opens the editor.
func (a *App) interactive() bool {
	if a.Interactive != nil {
		return a.Interactive()
	}
	in, ok := a.In.(*os.File)
	out, ok2 := a.Out.(*os.File)
	return ok && ok2 && term.IsTerminal(in.Fd()) && term.IsTerminal(out.Fd())
}

// runEdit is hug task edit ID [--save | --discard | --open].
func (a *App) runEdit(ctx context.Context, s *session, f flags) (Reply, error) {
	if e := f.count(1); e != nil {
		return nil, e
	}
	if f.has("save") && f.has("discard") || f.has("open") && (f.has("save") || f.has("discard")) {
		return nil, usage("--save, --discard and --open are one each", "hug task help edit")
	}
	d, err := s.s.Get(f.args[0])
	if err != nil {
		return nil, err
	}
	id := d.Task.ID
	df := s.draftFile(a.actor(f), id)
	switch {
	case f.has("discard"):
		_, had := os.Stat(df.path)
		df.remove()
		r := Reply{}
		r["discarded"] = had == nil
		r["next"] = "hug task show " + id
		return r, nil
	case f.has("save"):
		return a.saveDraft(ctx, s, d.Task, df, false)
	}
	note, err := a.openDraft(s, d.Task, df)
	if err != nil {
		return nil, err
	}
	if !f.has("open") && (f.has("json") || !a.interactive()) {
		r := Reply{}
		r["draft"] = df.path
		r["message"] = df.path // the first line, for the one who reads the text
		if note != "" {
			r["note"] = note
			r["message"] = df.path + "\n" + note
		}
		r["next"] = "hug task edit " + id + " --save"
		return r, nil
	}
	if note != "" {
		fmt.Fprintln(a.Err, note)
	}
	ed := editor.CommandFrom(a.getenv)
	c := exec.CommandContext(ctx, ed[0], append(ed[1:], df.path)...)
	c.Env = a.environ()
	c.Stdin = a.In
	c.Stdout = a.Out
	if f.has("json") {
		c.Stdout = a.Err
	}
	c.Stderr = a.Err
	opened, _ := os.ReadFile(df.path)
	if runErr := c.Run(); runErr != nil {
		// A draft the editor wrote before it failed is saved as a good exit's
		// is, and the failure is still said (vj1wrm); else nothing changed.
		now, _ := os.ReadFile(df.path)
		if bytes.Equal(now, opened) {
			return nil, a.editorFailed(id, ed, false, runErr)
		}
		if _, e := a.saveDraft(ctx, s, d.Task, df, true); e != nil {
			return nil, e
		}
		return nil, a.editorFailed(id, ed, true, runErr)
	}
	return a.saveDraft(ctx, s, d.Task, df, true)
}

// openDraft makes the draft of t, or finds the one left behind; note is the
// one line that says so, and that the board moved on when it did.
func (a *App) openDraft(s *session, t task.Task, df draftFile) (note string, err error) {
	s.s.Invalidate()
	cur, err := os.ReadFile(filepath.Join(s.r.Dir, t.Path))
	if err != nil {
		return "", err
	}
	text, e1 := os.ReadFile(df.path)
	base, e2 := os.ReadFile(df.base)
	if e1 != nil || e2 != nil {
		dr, err := task.DraftFrom(t.Path, cur)
		if err != nil {
			return "", err
		}
		return "", df.write(dr.Render(), cur)
	}
	since := "earlier"
	if st, e := os.Stat(df.path); e == nil {
		since = st.ModTime().Format("2006-01-02 15:04")
	}
	note = "you have a draft of " + t.ID + " since " + since + ": opening it"
	if bytes.Equal(base, cur) {
		return note, nil
	}
	// The board moved on: the draft is brought up to its text when nothing collides.
	res, err := a.reconcile(t, df, string(text), base, cur)
	if err != nil {
		return "", err
	}
	switch {
	case res.problems != nil:
		return note + "; the board has changed since, hug task edit " + t.ID + " --save merges it", nil
	case res.kept != nil:
		return note + "; the board changed the same lines: " + strings.Join(res.kept, ", ") + ", both texts are in the draft between >>> lines", nil
	}
	return note + "; brought up to the board's text", nil
}

// reconciled is what merging a draft with the board's file came to: merged
// bytes when nothing collided; kept the parts both changed; problems the
// lines of the draft that cannot be saved (the draft is then left alone).
type reconciled struct {
	merged   []byte
	kept     []string
	problems []task.DraftProblem
	same     bool // the draft says what the task said
}

// reconcile merges the draft text, made from base, with cur, the board's file
// now. It writes the draft again, from cur, when the board moved on: with
// the draft's changes kept, and with both texts between marked lines where
// both changed the same part.
func (a *App) reconcile(t task.Task, df draftFile, text string, base, cur []byte) (*reconciled, error) {
	res := &reconciled{}
	mine, problems := task.ParseDraft(t.ID, text)
	if len(problems) > 0 {
		res.problems = problems
		return res, nil
	}
	was, err := task.DraftFrom(t.Path, base)
	if err != nil {
		return nil, err
	}
	if mine.SameText(was) {
		res.same = true
		if bytes.Equal(base, cur) {
			return res, nil
		}
		return res, df.write(was2(t, cur), cur) // nothing of his: the board's text
	}
	ours, problems, err := task.ApplyDraft(t.Path, base, mine)
	if err != nil {
		return nil, err
	}
	if len(problems) > 0 {
		res.problems = problems
		return res, nil
	}
	merged, kept, err := task.MergeTask(t.Path, base, ours, cur, task.MergeSide{Who: df.who, At: time.Now().UTC().Format("2006-01-02T15:04"), Subject: "hug task edit " + t.ID})
	if err != nil {
		return nil, err
	}
	if len(kept) == 0 {
		res.merged = merged
		if !bytes.Equal(base, cur) { // brought up: the board's text with the draft's changes
			dr, err := task.DraftFrom(t.Path, merged)
			if err != nil {
				return nil, err
			}
			return res, df.write(dr.Render(), cur)
		}
		return res, nil
	}
	board, err := task.DraftFrom(t.Path, cur)
	if err != nil {
		return nil, err
	}
	var fields []string
	for _, k := range kept {
		fields = append(fields, k.Field)
	}
	settled, unknown := task.Settle(board, was, mine, fields)
	if len(unknown) > 0 {
		return nil, &OperationError{Problem: "the draft and the board changed " + strings.Join(unknown, ", ") + ", which a draft cannot show; nothing is saved and the draft stays", Fix: "hug task edit " + t.ID + " --discard"}
	}
	res.kept = fields
	for i, f := range res.kept {
		res.kept[i] = strings.TrimPrefix(f, "## ")
	}
	return res, df.write(settled.Render(), cur)
}

// savedDraft is what a save did: same when the draft said what the task did
// (it is removed, nothing is written), else the lint findings after it.
type savedDraft struct {
	same bool
	fs   []task.Finding
}

// saveDraftNow merges the draft into the task file and lints, without the
// board turn and without committing: the caller holds the turn and commits
// (hug task edit --save; hug tui's e, which commits itself). Nothing is
// saved when lines collide, a line cannot be saved, or the task would lint
// broken: the draft stays and the error names the line and the command.
func (a *App) saveDraftNow(ctx context.Context, s *session, t task.Task, df draftFile) (*savedDraft, error) {
	s.s.Invalidate()
	text, e1 := os.ReadFile(df.path)
	base, e2 := os.ReadFile(df.base)
	if e1 != nil || e2 != nil {
		return nil, &OperationError{Problem: "there is no draft of " + t.ID + " to save", Fix: "hug task edit " + t.ID}
	}
	path := filepath.Join(s.r.Dir, t.Path)
	cur, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	res, err := a.reconcile(t, df, string(text), base, cur)
	if err != nil {
		return nil, err
	}
	switch {
	case res.problems != nil:
		var lines []string
		for _, p := range res.problems {
			lines = append(lines, p.String())
		}
		return nil, &draftRefused{op: &OperationError{Problem: "nothing saved, the draft stays in " + df.path + ":\n" + strings.Join(lines, "\n"), Fix: res.problems[0].Fix},
			Words: "not saved: " + res.problems[0].String() + "; press e to change the draft"}
	case res.kept != nil:
		return nil, &draftRefused{op: &OperationError{Problem: "nothing saved: you and the board changed the same lines (" + strings.Join(res.kept, ", ") + "); the draft in " + df.path + " now has both texts between >>> lines; keep one, delete the >>> lines", Fix: "hug task edit " + t.ID},
			Words: "not saved: the board changed " + strings.Join(res.kept, ", ") + " too; press e, both texts are in your draft"}
	case res.same:
		df.remove()
		return &savedDraft{same: true}, nil
	}
	before, err := s.boardFindings(ctx, a.Cwd)
	if err != nil {
		return nil, err
	}
	if err := task.AtomicWrite(path, res.merged); err != nil {
		return nil, err
	}
	s.s.Invalidate()
	fs, err := s.boardFindings(ctx, a.Cwd)
	if err != nil {
		return nil, err
	}
	// Counted, not compared by text: a second broken finding of a kind the
	// task already had is a new one.
	known := map[string]int{}
	for _, x := range before {
		known[x.Path+x.Problem]++
	}
	for _, x := range fs {
		if x.Path != t.Path || x.Severity() != task.Broken {
			continue
		}
		if known[x.Path+x.Problem] > 0 {
			known[x.Path+x.Problem]--
			continue
		}
		if err := task.AtomicWrite(path, cur); err != nil {
			return nil, err
		}
		s.s.Invalidate()
		return nil, &draftRefused{op: &OperationError{Problem: fmt.Sprintf("nothing saved, the draft stays in %s: the task would not lint: %s line %d: %s", df.path, t.Path, x.Line, x.Problem), Fix: x.FixLine()},
			Words: "not saved: the task would not lint (" + x.Problem + "); press e to change the draft"}
	}
	df.remove()
	return &savedDraft{fs: fs}, nil
}

// saveDraft is hug task edit --save, and the editor closing: the save under
// the board turn, then the commit.
func (a *App) saveDraft(ctx context.Context, s *session, t task.Task, df draftFile, closed bool) (Reply, error) {
	release := s.turn()
	defer release()
	sv, err := a.saveDraftNow(ctx, s, t, df)
	if err != nil {
		return nil, err
	}
	r := Reply{}
	if sv.same {
		r["message"] = "nothing changed in " + t.ID
		r["next"] = "hug task show " + t.ID
		return r, nil
	}
	if err := s.commit("hug task edit " + t.ID); err != nil {
		return nil, err
	}
	r = lintReply(r, sv.fs, "", "")
	r["saved"] = t.ID
	r["next"] = "hug task show " + t.ID
	for _, x := range sv.fs {
		if x.Path == t.Path {
			r["next"] = x.FixLine()
			break
		}
	}
	return r, nil
}

// was2 is the rendering of the task file raw as a draft.
func was2(t task.Task, raw []byte) string {
	dr, err := task.DraftFrom(t.Path, raw)
	if err != nil {
		return ""
	}
	return dr.Render()
}
