package cli

import (
	"bufio"
	"bytes"
	"context"
	"io"
	"io/fs"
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

// editKeptFiles are the files an edit that collided saved beside its task.
func editKeptFiles(t *testing.T, a *App) []string {
	t.Helper()
	var found []string
	filepath.WalkDir(filepath.Join(a.Cwd, ".hug", "tasks"), func(p string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() && strings.HasPrefix(d.Name(), "edit-kept-") {
			found = append(found, p)
		}
		return nil
	})
	return found
}

// m31gkd check 3: the same lines changed on both sides: the committed text
// stays, the edit is kept in a named file, the reply names both.
func TestEditCollisionKeepsCommittedAndSavesEdit(t *testing.T) {
	t.Parallel()
	a, id := editBoard(t)
	h := openHeld(t, a, id, "Goal as written.", "Goal from the editor.")
	execute(t, a, "set", id, "--goal", "Goal from the board.")
	execute(t, a, "note", id, "note written while the editor was open")
	r, e := h.close(t)
	if e != nil {
		t.Fatalf("edit: %v", e)
	}
	out := shownTask(t, a, id)
	if !strings.Contains(out, "Goal from the board.") || !strings.Contains(out, "note written while the editor was open") {
		t.Fatalf("the committed text is not kept:\n%s", out)
	}
	files := editKeptFiles(t, a)
	if len(files) != 1 {
		t.Fatalf("want one edit-kept file beside the task, got %v", files)
	}
	saved, err := os.ReadFile(files[0])
	if err != nil || !strings.Contains(string(saved), "Goal from the editor.") {
		t.Fatalf("the edit is not in %s: %v\n%s", files[0], err, saved)
	}
	kept, _ := r["edit_kept"].(Reply)
	msg, _ := kept["message"].(string)
	fix, _ := kept["fix"].(string)
	// The first 80 columns carry what matters: a line is cut at the screen's edge.
	if head := []rune(msg); len(head) < 80 || !strings.HasPrefix(msg, "your edit is kept in "+filepath.Base(files[0])+": Goal was changed meanwhile") || len([]rune("your edit is kept in "+filepath.Base(files[0])+": Goal was changed meanwhile")) > 80 || !strings.HasPrefix(fix, "hug task ") {
		t.Fatalf("the reply does not name both and a fix: %v", r)
	}
}

// m31gkd check 4: an edit hug refuses puts back the task as it is committed
// now, with what others wrote meanwhile, not as it was opened.
func TestRefusedEditPutsBackTheCommittedTask(t *testing.T) {
	t.Parallel()
	a, one, _ := costBoard(t)
	execute(t, a, "take", one, "--estimate", "80", "--budget", "90")
	h := openHeld(t, a, one, `budget: "90.00"`, `budget: "100000.00"`)
	execute(t, a, "note", one, "note written while the editor was open")
	_, e := h.close(t)
	if e == nil {
		t.Fatal("the edit of the holder's own budget was not refused")
	}
	out := shownTask(t, a, one)
	if !strings.Contains(out, "note written while the editor was open") {
		t.Fatalf("the refusal wrote back the task as it was opened:\n%s", out)
	}
	if strings.Contains(out, "100000") {
		t.Fatalf("the refused budget is in the task:\n%s", out)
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

// m31gkd check 2 (this side): hug tui's e calls afterEdit inside the board
// turn with the file as the editor opened it, then commits: the same steps
// here, the editor's save being a write of the opened bytes with the change.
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
	path := filepath.Join(s.r.Dir, d.Task.Path)
	original, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	a.beforeEdit(s, d.Task)
	execute(t, a, "note", id, "note written while the editor was open")
	execute(t, a, "check", id, "1", "tick written while the editor was open")
	execute(t, a, "answer", id, "the IN PROGRESS rows", "--as", "jhf")
	edited := strings.Replace(string(original), "Goal as written.", "Goal as edited.", 1)
	if edited == string(original) {
		t.Fatal("the edit changed nothing")
	}
	if err := os.WriteFile(path, []byte(edited), 0o644); err != nil {
		t.Fatal(err)
	}
	release := s.turn()
	e := a.afterEdit(ctx, s, d.Task, original)
	if e == nil {
		e = s.commit("hug task edit " + id)
	}
	release()
	if e != nil {
		t.Fatalf("afterEdit: %v", e)
	}
	out := shownTask(t, a, id)
	for _, want := range []string{"Goal as edited.", "note written while the editor was open", "tick written while the editor was open", "the IN PROGRESS rows"} {
		if !strings.Contains(out, want) {
			t.Fatalf("%q is gone after the editor saved:\n%s", want, out)
		}
	}
}

// A file that holds what was never committed when the editor opens it (written
// by hand, or by an older hug) keeps that too: it is the editor's side, not
// something others deleted. The writer meanwhile commits only the committed
// file (git, not hug: hug's own commit would commit the hand-written text too,
// and the test would pass with a wrong base).
func TestEditOfAFileWithUncommittedTextKeepsItAndWhatOthersWrote(t *testing.T) {
	t.Parallel()
	a, id := editBoard(t)
	rawEdit(t, a, id, "## Purpose\nP", "## Purpose\nP written by hand")
	h := openHeld(t, a, id, "Goal as written.", "Goal as edited.")
	dir := filepath.Join(a.Cwd, ".hug", "tasks")
	var rel string
	filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() && d.Name() == id+".md" {
			rel, _ = filepath.Rel(dir, p)
		}
		return nil
	})
	if rel == "" {
		t.Fatal("task file not found")
	}
	dirty, err := os.ReadFile(filepath.Join(dir, rel))
	if err != nil {
		t.Fatal(err)
	}
	committed := git(t, dir, "show", "HEAD:"+filepath.ToSlash(rel))
	if strings.Contains(committed, "written by hand") {
		t.Fatal("the hand-written text is committed already")
	}
	other := strings.Replace(committed, "## Details\nD", "## Details\nD written by others", 1)
	if other == committed {
		t.Fatal("the others' change changed nothing")
	}
	os.WriteFile(filepath.Join(dir, rel), []byte(other+"\n"), 0o644)
	git(t, dir, "commit", "-q", "-am", "others", "--no-verify")
	os.WriteFile(filepath.Join(dir, rel), dirty, 0o644) // the editor still holds its copy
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
