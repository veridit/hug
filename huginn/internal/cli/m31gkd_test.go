package cli

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

// heldEdit is the fake editor of m31gkd: it reads the file when it opens,
// announces it, waits for a line on stdin, and saves its copy with the
// change over whatever the file holds by then.
func heldEdit(path, from, to string) int {
	b, err := os.ReadFile(path)
	if err != nil {
		os.Stderr.WriteString(err.Error() + "\n")
		return 1
	}
	if !strings.Contains(string(b), from) {
		os.Stderr.WriteString("fake editor: " + from + " not in the file\n")
		return 1
	}
	os.Stdout.WriteString("opened\n")
	in := bufio.NewReader(os.Stdin)
	for {
		line, err := in.ReadString('\n')
		if err != nil {
			os.Stderr.WriteString(err.Error() + "\n")
			return 1
		}
		if err := os.WriteFile(path, []byte(strings.Replace(string(b), from, to, 1)), 0o644); err != nil {
			os.Stderr.WriteString(err.Error() + "\n")
			return 1
		}
		if strings.TrimSpace(line) != "midway" { // "midway": saved, still open
			return 0
		}
		os.Stdout.WriteString("saved\n")
	}
}

// openSignal closes opened at the first write: the editor said "opened".
type openSignal struct {
	once   sync.Once
	opened chan struct{}
	saved  chan struct{} // one per midway save
}

func (o *openSignal) Write(p []byte) (int, error) {
	first := false
	o.once.Do(func() { first = true; close(o.opened) })
	if !first {
		o.saved <- struct{}{}
	}
	return len(p), nil
}

// heldEditor is one hug task edit whose editor stays open until save.
type heldEditor struct {
	save  *io.PipeWriter
	saved chan struct{}
	reply chan heldResult
}

type heldResult struct {
	r Reply
	e error
}

// openHeld starts hug task edit ID in an editor that replaces from with to
// when it saves, and returns once the editor has opened the file. The
// other writers use a, as others on the board do meanwhile.
func openHeld(t *testing.T, a *App, id, from, to string) *heldEditor {
	t.Helper()
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	b := appIn(a.Cwd)
	for k, v := range a.Env {
		b.Env[k] = v
	}
	b.Agents = a.Agents
	b.Env["VISUAL"], b.Env[editFrom], b.Env[editTo], b.Env[editHold] = exe, from, to, "1"
	pr, pw := io.Pipe()
	sig := &openSignal{opened: make(chan struct{}), saved: make(chan struct{}, 8)}
	b.In, b.Out, b.Err = pr, sig, &bytes.Buffer{}
	h := &heldEditor{save: pw, saved: sig.saved, reply: make(chan heldResult, 1)}
	go func() {
		r, e := b.Execute(context.Background(), []string{"edit", id, "--open"})
		h.reply <- heldResult{r, e}
	}()
	select {
	case <-sig.opened:
	case res := <-h.reply:
		t.Fatalf("the editor did not open: %v %v", res.r, res.e)
	}
	t.Cleanup(func() { pw.Close() })
	return h
}

// midway is the editor saving its copy and staying open: it returns when the
// copy is written.
func (h *heldEditor) midway(t *testing.T) {
	t.Helper()
	if _, err := io.WriteString(h.save, "midway\n"); err != nil {
		t.Fatal(err)
	}
	<-h.saved
}

// close saves and closes the editor and returns hug task edit's answer.
func (h *heldEditor) close(t *testing.T) (Reply, error) {
	t.Helper()
	if _, err := io.WriteString(h.save, "save\n"); err != nil {
		t.Fatal(err)
	}
	h.save.Close() // the copy of stdin ends with it, or Wait would wait for it
	res := <-h.reply
	return res.r, res.e
}

func shownTask(t *testing.T, a *App, id string) string {
	t.Helper()
	code, out := runText(a, "show", id)
	if code != 0 {
		t.Fatalf("show %s: %d\n%s", id, code, out)
	}
	return out
}

func editBoard(t *testing.T) (*App, string) {
	t.Helper()
	a := boardApp(t)
	id := execute(t, a, "new", "T", "--goal", "Goal as written.", "--purpose", "P", "--principle", "Q", "--details", "D", "--accept", "First", "--accept", "Second")["task"].(Reply)["id"].(string)
	execute(t, a, "ask", id, "--to", "jhf", "which rows?", "--as", "nautilus")
	return a, id
}

// m31gkd check 1: a note, a tick and an answer written while the editor is
// open are still there after it saves, and so is the edit.
func TestEditKeepsWhatOthersWroteMeanwhile(t *testing.T) {
	t.Parallel()
	a, id := editBoard(t)
	h := openHeld(t, a, id, "Goal as written.", "Goal as edited.")
	execute(t, a, "note", id, "note written while the editor was open")
	execute(t, a, "check", id, "1", "tick written while the editor was open")
	execute(t, a, "answer", id, "the IN PROGRESS rows", "--as", "jhf")
	r, e := h.close(t)
	if e != nil {
		t.Fatalf("edit: %v", e)
	}
	if r["edit_kept"] != nil {
		t.Fatalf("nothing collided, but the reply says %v", r["edit_kept"])
	}
	out := shownTask(t, a, id)
	for _, want := range []string{"Goal as edited.", "note written while the editor was open", "tick written while the editor was open", "the IN PROGRESS rows"} {
		if !strings.Contains(out, want) {
			t.Fatalf("%q is gone after the editor saved:\n%s", want, out)
		}
	}
	if strings.Contains(out, "Goal as written.") {
		t.Fatalf("the edit is gone:\n%s", out)
	}
}

// m31gkd check 3, as drafts have it (ayvw9p): the same lines changed on both
// sides save nothing: the committed text stays, the draft keeps both texts
// between marked lines, the reply names the part and the command.
func TestEditCollisionKeepsCommittedAndBothTextsInTheDraft(t *testing.T) {
	t.Parallel()
	a, id := editBoard(t)
	h := openHeld(t, a, id, "Goal as written.", "Goal from the editor.")
	execute(t, a, "set", id, "--goal", "Goal from the board.")
	execute(t, a, "note", id, "note written while the editor was open")
	_, e := h.close(t)
	if e == nil {
		t.Fatal("a collision was saved")
	}
	msg := e.Error()
	if !strings.HasPrefix(msg, "nothing saved: you and the board changed the same lines (Goal)") {
		t.Fatalf("the reply does not say first that nothing is saved and where: %q", msg)
	}
	var oe *OperationError
	if !errors.As(e, &oe) || oe.Fix != "hug task edit "+id {
		t.Fatalf("the reply has no fix that opens the draft: %#v", e)
	}
	out := shownTask(t, a, id)
	if !strings.Contains(out, "Goal from the board.") || !strings.Contains(out, "note written while the editor was open") || strings.Contains(out, "from the editor") {
		t.Fatalf("the committed text is not what stays:\n%s", out)
	}
	draft, err := os.ReadFile(filepath.Join(a.Cwd, ".hug", "drafts", "tester", id+".md"))
	if err != nil {
		t.Fatalf("the draft did not stay: %v", err)
	}
	for _, want := range []string{"Goal from the board.", "Goal from the editor."} {
		if !strings.Contains(string(draft), want) {
			t.Fatalf("%q is not in the draft:\n%s", want, draft)
		}
	}
}

// m31gkd check 4, as drafts have it: what a draft cannot hold (a budget line)
// is refused with its line, and what others wrote meanwhile is still there.
func TestRefusedDraftSavesNothingAndKeepsWhatOthersWrote(t *testing.T) {
	t.Parallel()
	a, one, _ := costBoard(t)
	execute(t, a, "take", one, "--estimate", "80", "--budget", "90")
	h := openHeld(t, a, one, "## Title", "budget: 100000.00\n## Title")
	execute(t, a, "note", one, "note written while the editor was open")
	_, e := h.close(t)
	if e == nil || !strings.Contains(e.Error(), "budget: 100000.00") {
		t.Fatalf("the budget line was not refused with its text: %v", e)
	}
	out := shownTask(t, a, one)
	if !strings.Contains(out, "note written while the editor was open") || strings.Contains(out, "100000") {
		t.Fatalf("the board is not as the others left it:\n%s", out)
	}
}

// m31gkd check 5: while an editor is open no other write waits for it.
func TestOtherWritesDoNotWaitForAnOpenEditor(t *testing.T) {
	t.Parallel()
	a, id := editBoard(t)
	h := openHeld(t, a, id, "Goal as written.", "Goal as edited.")
	// These return only if the editor holds no turn: the editor is still open,
	// and it closes after them, so a write that waited would never end.
	execute(t, a, "note", id, "first")
	execute(t, a, "note", id, "second")
	other := execute(t, a, "new", "Other", "--goal", "G", "--purpose", "P", "--principle", "Q", "--accept", "C")["task"].(Reply)["id"].(string)
	if _, e := h.close(t); e != nil {
		t.Fatalf("edit: %v", e)
	}
	if out := shownTask(t, a, other); !strings.Contains(out, "Other") {
		t.Fatalf("the write made while the editor was open is gone:\n%s", out)
	}
}

// m31gkd check 2 (this side), as drafts have it (ayvw9p): hug tui's e opens the
// draft (Options.OpenDraft), and when the editor closes saves it inside the
// board turn (Options.AfterEdit) and commits: the same steps here.
func TestTUIEditorCloseKeepsWhatOthersWroteMeanwhile(t *testing.T) {
	t.Parallel()
	a, id := editBoard(t)
	ctx := context.Background()
	s, err := a.openBoard(ctx, true)
	if err != nil {
		t.Fatal(err)
	}
	defer s.c.Close()
	d, err := s.s.Get(id)
	if err != nil {
		t.Fatal(err)
	}
	df := s.draftFile("tui", id)
	if _, err := a.openDraft(s, d.Task, df); err != nil {
		t.Fatal(err)
	}
	execute(t, a, "note", id, "note written while the editor was open")
	execute(t, a, "check", id, "1", "tick written while the editor was open")
	execute(t, a, "answer", id, "the IN PROGRESS rows", "--as", "jhf")
	changeDraft(t, df.path, "Goal as written.", "Goal as edited.")
	release := s.turn()
	_, e := a.saveDraftNow(ctx, s, d.Task, df)
	if e == nil {
		e = s.commit("hug task edit " + id)
	}
	release()
	if e != nil {
		t.Fatalf("save: %v", e)
	}
	out := shownTask(t, a, id)
	for _, want := range []string{"Goal as edited.", "note written while the editor was open", "tick written while the editor was open", "the IN PROGRESS rows"} {
		if !strings.Contains(out, want) {
			t.Fatalf("%q is gone after the editor saved:\n%s", want, out)
		}
	}
}

// A file that holds what was never committed when the draft is made (written
// by hand, or by an older hug) is the board's side: the draft starts from it,
// so the save keeps that and what others write meanwhile.
func TestEditOfAFileWithUncommittedTextKeepsItAndWhatOthersWrote(t *testing.T) {
	t.Parallel()
	a, id := editBoard(t)
	rawEdit(t, a, id, "## Purpose\nP", "## Purpose\nP written by hand")
	h := openHeld(t, a, id, "Goal as written.", "Goal as edited.")
	execute(t, a, "set", id, "--details", "D written by others")
	if _, e := h.close(t); e != nil {
		t.Fatalf("edit: %v", e)
	}
	out := shownTask(t, a, id)
	for _, want := range []string{"Goal as edited.", "P written by hand", "D written by others"} {
		if !strings.Contains(out, want) {
			t.Fatalf("%q is gone:\n%s", want, out)
		}
	}
}
