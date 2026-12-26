package tui

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
	"github.com/veridit/hug/huginn/internal/editor"
	"github.com/veridit/hug/huginn/internal/task"
)

// Task files in the TUI (zgr01t): a task's folder (<group>/<id>/, see
// task.FolderOf) shows as ⎘N on its row, as a Files section inside the task,
// and opens in the editor: Enter on one file, E for the whole folder. What
// the editor changes is committed when it closes, as after e.

// fileMark is the row mark for a task with files: ⎘ and the count.
const fileMark = "⎘"

// taskFiles lists the regular files in t's folder, slash separated and
// sorted; symlinks are left out (lint reports them).
func taskFiles(root string, t task.Task) []string {
	dir := filepath.Join(root, filepath.FromSlash(task.FolderOf(t)))
	var out []string
	filepath.WalkDir(dir, func(p string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() || !d.Type().IsRegular() {
			return nil
		}
		rel, err := filepath.Rel(dir, p)
		if err == nil {
			out = append(out, filepath.ToSlash(rel))
		}
		return nil
	})
	sort.Strings(out)
	return out
}

// filesOf is t's file names as of the last refresh.
func (m model) filesOf(t task.Task) []string { return m.files[t.Path] }

// fileText is t's ⎘N, or "" for a task without files.
func (m model) fileText(t task.Task) string {
	if n := len(m.filesOf(t)); n > 0 {
		return fmt.Sprintf("%s%d", fileMark, n)
	}
	return ""
}

// filesColsOf is the files column's text width: the widest ⎘N among the
// tasks' files, 0 when none has any. One width per load, so a title never
// moves with the rows on screen (szmfs9).
func filesColsOf(files map[string][]string) int {
	w := 0
	for _, names := range files {
		if n := len(names); n > 0 {
			w = max(w, ansi.StringWidth(fmt.Sprintf("%s%d", fileMark, n)))
		}
	}
	return w
}

// filesWidth is the files column's cell, with the space after it; 0 when
// no task has files. The cell stands right of the progress, before the type
// (szmfs9).
func (m model) filesWidth() int {
	if m.filesCols == 0 {
		return 0
	}
	return m.filesCols + 1
}

// fileMark is fileText as the Files heading shows it: ⎘N in the row's
// colour, "" without files (apqx10).
func (m model) fileMark(t task.Task) string {
	if c := m.fileText(t); c != "" {
		return m.styles.dim.Render(c)
	}
	return ""
}

// filesLines are the Files section's rows: name and size, > on the one
// Enter opens when the section is focused.
func (m model) filesLines(t task.Task) []string {
	var out []string
	for i, name := range m.filesOf(t) {
		pointer := gutterHold
		if m.detailPane == focusFiles && i == m.file {
			pointer = ">"
		}
		meta := ""
		if info, err := os.Stat(filepath.Join(m.store.Root, filepath.FromSlash(task.FolderOf(t)), filepath.FromSlash(name))); err == nil {
			meta = "  " + humanBytes(info.Size())
		}
		if a, ok := m.fileAgeOf(t, name); ok {
			if age := friendlyAge(now().Sub(time.Unix(a.added, 0))); age != "" {
				meta += "  " + age
			}
		}
		line := m.hangRow(pointer+" "+fileMark+" ", oneLine(name)+m.styles.dim.Render(meta))
		if pointer == ">" {
			line = m.focusRow(m.hangRow(pointer+" "+fileMark+" ", oneLine(name)+meta))
		}
		out = append(out, line)
	}
	return out
}

func humanBytes(n int64) string {
	switch {
	case n < 1024:
		return fmt.Sprintf("%d B", n)
	case n < 1024*1024:
		return fmt.Sprintf("%.1f KiB", float64(n)/1024)
	}
	return fmt.Sprintf("%.1f MiB", float64(n)/(1024*1024))
}

// insideFolder resolves name in t's folder to an absolute path that is a
// regular file (or, for "", the folder itself) and does not leave the store
// through a symlink.
func (m model) insideFolder(t task.Task, name string) (string, error) {
	taskFile, err := m.editorPath(t)
	if err != nil {
		return "", err
	}
	dir := filepath.Join(filepath.Dir(taskFile), t.ID)
	path := dir
	if name != "" {
		path = filepath.Join(dir, filepath.FromSlash(name))
	}
	rel, err := filepath.Rel(dir, path)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("file %s escapes the task folder", name)
	}
	actual, err := filepath.EvalSymlinks(path)
	if err != nil {
		return "", err
	}
	if actual != path {
		return "", fmt.Errorf("symlinked task files cannot be edited")
	}
	return path, nil
}

// openFile opens the file marked > in the Files section in the editor.
func (m *model) openFile() tea.Cmd {
	t, ok := m.selected()
	if !ok {
		return nil
	}
	files := m.filesOf(t)
	if len(files) == 0 {
		m.message = "this task has no files: hug task attach " + t.ID + " FILE"
		return nil
	}
	name := files[min(m.file, len(files)-1)]
	return m.editFiles(t, name, "hug task edit "+t.ID+" file "+name)
}

// openFolder opens t's whole files folder in the editor (E).
func (m *model) openFolder() tea.Cmd {
	t, ok := m.selected()
	if !ok {
		return nil
	}
	if len(m.filesOf(t)) == 0 {
		m.message = "this task has no files: hug task attach " + t.ID + " FILE"
		return nil
	}
	return m.editFiles(t, "", "hug task edit "+t.ID+" files")
}

// editFiles runs the editor on a task file or folder; editorMsg brings the
// task back, re-linted and committed with message.
func (m *model) editFiles(t task.Task, name, message string) tea.Cmd {
	path, err := m.insideFolder(t, name)
	if err != nil {
		m.message = err.Error()
		return nil
	}
	args := editor.Command()
	cmd := exec.Command(args[0], append(args[1:], path)...)
	taskPath := t.Path
	m.editBefore = map[string]bool{}
	for _, f := range m.editFindings(taskPath) {
		m.editBefore[f.Problem] = true
	}
	m.waitCommits() // the editor opens after the commit of the last write (zg8hme)
	m.editing = true
	done := editorMsg{path: taskPath, commit: message}
	m.lastExec, m.lastEdit = cmd, done
	return tea.ExecProcess(cmd, func(e error) tea.Msg { done.err = e; return done })
}

// renamePrompt is the prompt that asks for a file's new name (65kjn8).
const renamePrompt = "rename"

// markedFileName is the file the Files section marks > (or the one the
// file frame shows) and its task.
func (m model) markedFileName() (task.Task, string, bool) {
	t, ok := m.selected()
	if !ok {
		return t, "", false
	}
	if m.glance && m.glanceRepo != "" {
		return t, "", false
	}
	files := m.filesOf(t)
	if len(files) == 0 {
		return t, "", false
	}
	return t, files[max(0, min(m.file, len(files)-1))], true
}

// startRename is m on a file row: it asks for the new name, the old one
// filled in. One action on whatever file has focus, in Files or in the file
// frame; a paste is no special case (65kjn8).
func (m *model) startRename() tea.Cmd {
	t, name, ok := m.markedFileName()
	if !ok {
		m.message = "no file to rename here: hug task attach ID FILE"
		if t.ID != "" && m.glanceRepo != "" {
			m.message = oneLine(m.glanceRepo) + " is the checkout's file, not the task's: only the task's own files are renamed"
		}
		return nil
	}
	m.renameFrom = name
	cmd := m.openInput(renamePrompt, name)
	m.input.Prompt = "Rename " + oneLine(name) + " to: "
	return cmd
}

// renameFile renames the marked file to name, with every reference to it
// (task.RenameFile), commits, and keeps the focus on the file.
func (m *model) renameFile(name string) {
	t, ok := m.selected()
	from := m.renameFrom
	m.renameFrom = ""
	if !ok || from == "" {
		return
	}
	if name == "" || name == from {
		m.message = "not renamed: " + oneLine(from) + " keeps its name"
		return
	}
	defer m.hold()()
	r, err := m.store.RenameFile(t.ID, from, name)
	if err != nil {
		m.message = "not renamed: " + err.Error()
		return
	}
	if m.opts.Commit != nil {
		if e := m.commitNow("hug task file rename " + t.ID + " " + from + " " + name); e != nil {
			m.message = e.Error()
			return
		}
	}
	m.refresh(r.Task.Path)
	m.focusFile(r.Task, name)
	if m.glance {
		m.openGlance()
	}
	m.message = "renamed " + oneLine(from) + " to " + oneLine(name) + ": every reference follows"
}

// focusFile puts the Files focus on t's file name, when t has it.
func (m *model) focusFile(t task.Task, name string) {
	for i, f := range m.filesOf(t) {
		if f == name {
			m.detailPane, m.file = focusFiles, i
			m.syncDetail()
			return
		}
	}
}

// removeFileKey is the confirm that removes the file marked in Files (85shye).
const removeFileKey = "rmfile"

// removeKey is - on a file row: it asks "remove NAME?" and Enter detaches it
// (the CLI's detach, the same store write), Esc keeps it.
func (m *model) removeKey() tea.Cmd {
	t, name, ok := m.markedFileName()
	if !ok {
		m.message = "no file to remove here: hug task attach ID FILE"
		return nil
	}
	m.confirm, m.bulk = removeFileKey, nil
	m.confirmPath, m.pendingValue = t.Path, name
	return nil
}

// detachFile removes the file name of the task at path, notes it in the
// task's history, and puts the focus on the next file; with none left the
// Files section is gone and the focus goes to the checks.
func (m *model) detachFile(path, name string) {
	t, ok := m.taskAt(path)
	if !ok {
		m.message = "task disappeared; refresh and try again"
		return
	}
	at := slices.Index(m.filesOf(t), name)
	defer m.hold()()
	r, err := m.store.Detach(t.ID, name)
	if err != nil {
		m.message = "not removed: " + err.Error()
		return
	}
	if m.opts.Commit != nil {
		if e := m.commitNow("hug task detach " + t.ID + " " + name); e != nil {
			m.message = e.Error()
			return
		}
	}
	m.refresh(r.Task.Path)
	if files := m.filesOf(r.Task); len(files) > 0 {
		m.detailPane, m.file = focusFiles, max(0, min(at, len(files)-1))
	} else {
		m.detailPane, m.acceptance = focusAcceptance, 0
	}
	m.syncDetail()
	m.message = "removed " + oneLine(name) + " (it stays in the task branch history)"
}
