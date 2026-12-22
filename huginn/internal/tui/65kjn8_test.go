package tui

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/x/ansi"
	"github.com/veridit/hug/huginn/internal/task"
)

// ageModel is the files board at a fixed clock with ages for 000001's two
// files: README 3 minutes old, results 5 days old (and changed 2 days ago).
func ageModel(t *testing.T) (model, time.Time) {
	t.Helper()
	at := time.Date(2026, 12, 22, 9, 0, 0, 0, time.Local)
	old := now
	now = func() time.Time { return at }
	t.Cleanup(func() { now = old })
	m, _ := filesModel(t)
	m = openTask(t, m, "000001")
	sel, _ := m.selected()
	folder := task.FolderOf(sel)
	ages := map[string]fileAge{
		folder + "/bench/README.md":   {added: at.Add(-3 * time.Minute).Unix(), changed: at.Add(-3 * time.Minute).Unix()},
		folder + "/bench/results.tsv": {added: at.Add(-5 * 24 * time.Hour).Unix(), changed: at.Add(-2 * 24 * time.Hour).Unix()},
	}
	m.ages.known.Store(&ages)
	return m, at
}

// 65kjn8 checks 1 and 3: each FILES row shows, after its size, the age of
// the file ("3 min", "5 d"), from the age log, not from mtime.
func TestFilesRowShowsAge(t *testing.T) {
	m, _ := ageModel(t)
	sel, _ := m.selected()
	text := ansi.Strip(m.detailText(sel))
	for _, want := range []string{"⎘ bench/README.md  32 B  3 min", "⎘ bench/results.tsv  12 B  5 d"} {
		if !strings.Contains(text, want) {
			t.Errorf("missing %q in:\n%s", want, text)
		}
	}
	// A time still to come is no age either.
	future := map[string]fileAge{task.FolderOf(sel) + "/bench/README.md": {added: now().Add(time.Hour).Unix()}}
	m.ages.known.Store(&future)
	if text = ansi.Strip(m.detailText(sel)); !strings.Contains(text, "⎘ bench/README.md  32 B\n") {
		t.Errorf("a file added in the future shows an age:\n%s", text)
	}
	// A file git has no time for shows no age, not a made-up one.
	none := map[string]fileAge{}
	m.ages.known.Store(&none)
	text = ansi.Strip(m.detailText(sel))
	if !strings.Contains(text, "⎘ bench/README.md  32 B\n") {
		t.Errorf("a file with no known age shows one:\n%s", text)
	}
}

// 65kjn8 check 3: the FILES section of the 100-column detail page, golden.
func TestFilesAgeGolden(t *testing.T) {
	m, _ := ageModel(t)
	m.width, m.height = 100, 40
	m.resize()
	sel, _ := m.selected()
	goldenFile(t, filepath.Join("testdata", "detail", "files-age-000001-100.txt"), ansi.Strip(m.detailText(sel)))
}

// 65kjn8 check 3: the file's view (Space) names when it was added, and
// when it changed if that is later.
func TestFileViewShowsTimestamp(t *testing.T) {
	m, _ := ageModel(t)
	for m.detailPane != focusFiles {
		m = press(m, "l")
	}
	m = press(m, "j") // results.tsv
	m = press(m, " ")
	text := ansi.Strip(m.View())
	for _, want := range []string{"added 2026-12-17 09:00 · 5 d", "changed 2026-12-20 09:00"} {
		if !strings.Contains(text, want) {
			t.Errorf("file view lacks %q:\n%s", want, text)
		}
	}
	m = press(m, "esc", "k", " ")
	if text := ansi.Strip(m.View()); strings.Contains(text, "changed ") {
		t.Errorf("a file never changed after it was added says it changed:\n%s", text)
	}
}

// git runs git in dir with fixed commit dates.
func gitAt(t *testing.T, dir string, when time.Time, args ...string) {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
	stamp := when.Format(time.RFC3339)
	cmd.Env = append(os.Environ(), "GIT_AUTHOR_DATE="+stamp, "GIT_COMMITTER_DATE="+stamp, "GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_NOSYSTEM=1",
		"GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@example.invalid", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@example.invalid")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
}

// 65kjn8 checks 1 and 2: the ages come from the commits on hug/tasks, not
// from mtime. A file detached and attached again has the newer time; a
// replaced file keeps its added time and shows the change; a renamed file
// keeps both.
func TestReadFileAgesFromGit(t *testing.T) {
	root := t.TempDir()
	write := func(rel, text string) {
		p := filepath.Join(root, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	day := func(n int) time.Time { return time.Date(2026, 12, n, 10, 0, 0, 0, time.UTC) }
	gitAt(t, root, day(1), "init", "-q", "-b", "main")
	write("p/abc123.md", "# task\n")
	write("p/abc123/a.txt", "one\n")
	write("p/abc123/b.txt", "bee\n")
	gitAt(t, root, day(1), "add", "-A")
	gitAt(t, root, day(1), "commit", "-q", "-m", "attach")
	write("p/abc123/a.txt", "two\n") // replaced on day 2
	gitAt(t, root, day(2), "commit", "-q", "-am", "replace a")
	gitAt(t, root, day(3), "rm", "-q", "p/abc123/b.txt") // detached on day 3
	gitAt(t, root, day(3), "commit", "-q", "-m", "detach b")
	write("p/abc123/b.txt", "bee again\n") // attached again on day 4
	gitAt(t, root, day(4), "add", "-A")
	gitAt(t, root, day(4), "commit", "-q", "-m", "attach b again")
	gitAt(t, root, day(5), "mv", "p/abc123/a.txt", "p/abc123/c.txt") // renamed on day 5
	gitAt(t, root, day(5), "commit", "-q", "-m", "rename a to c")
	// mtime says now for every file: it must not be what is read.
	for _, f := range []string{"a.txt", "b.txt", "c.txt"} {
		os.Chtimes(filepath.Join(root, "p", "abc123", f), time.Now(), time.Now())
	}
	got := readFileAges(root)
	for name, want := range map[string]fileAge{
		"p/abc123/b.txt": {added: day(4).Unix(), changed: day(4).Unix()},
		"p/abc123/c.txt": {added: day(1).Unix(), changed: day(2).Unix()},
	} {
		if got[name] != want {
			t.Errorf("%s: %+v, want %+v (all: %+v)", name, got[name], want, got)
		}
	}
}

// 65kjn8 check 4: m on a file row asks for the new name, renames the file
// on Enter, commits as hug task file rename, and keeps the focus on it; a
// citation of the old name follows.
func TestMRenamesTheFocusedFile(t *testing.T) {
	m, commits := filesModel(t)
	if _, err := m.store.Note("000001", "see file:bench/results.tsv"); err != nil {
		t.Fatal(err)
	}
	m = openTask(t, m, "000001")
	for m.detailPane != focusFiles {
		m = press(m, "l")
	}
	m = press(m, "j") // bench/results.tsv
	m = press(m, "m")
	if !strings.Contains(ansi.Strip(m.View()), "Rename bench/results.tsv to: bench/results.tsv") {
		t.Fatalf("m asks nothing, or not with the name filled in:\n%s", ansi.Strip(m.View()))
	}
	m = press(m, "ctrl+u", "bench/0-numbers.tsv", "enter")
	sel, _ := m.selected()
	if got := m.filesOf(sel); len(got) != 2 || got[0] != "bench/0-numbers.tsv" || got[1] != "bench/README.md" {
		t.Fatalf("files after rename: %v (message %q)", got, m.message)
	}
	if m.detailPane != focusFiles || m.filesOf(sel)[m.file] != "bench/0-numbers.tsv" {
		t.Fatalf("focus left the renamed file: pane %v file %d", m.detailPane, m.file)
	}
	want := "hug task file rename 000001 bench/results.tsv bench/0-numbers.tsv"
	if len(*commits) != 1 || (*commits)[0] != want {
		t.Fatalf("commits %q, want [%q]", *commits, want)
	}
	raw, err := os.ReadFile(filepath.Join(m.store.Root, filepath.FromSlash(sel.Path)))
	if err != nil || !strings.Contains(string(raw), "see file:bench/0-numbers.tsv") || strings.Contains(string(raw), "see file:bench/results.tsv") {
		t.Fatalf("the note did not follow: %v\n%s", err, raw)
	}
}

// 65kjn8 check 4: an Esc at the prompt, or the old name kept, changes nothing.
func TestMRenameCancelled(t *testing.T) {
	m, commits := filesModel(t)
	m = openTask(t, m, "000001")
	for m.detailPane != focusFiles {
		m = press(m, "l")
	}
	m = press(m, "m")
	if !strings.Contains(ansi.Strip(m.View()), "Rename bench/README.md to: ") {
		t.Fatalf("m asks nothing:\n%s", ansi.Strip(m.View()))
	}
	m = press(m, "esc", "m", "enter")
	if !strings.Contains(m.message, "keeps its name") {
		t.Fatalf("an unchanged name says nothing: %q", m.message)
	}
	sel, _ := m.selected()
	if len(*commits) != 0 || len(m.filesOf(sel)) != 2 || m.filesOf(sel)[0] != "bench/README.md" {
		t.Fatalf("a cancelled rename changed something: commits %q files %v", *commits, m.filesOf(sel))
	}
}

// 65kjn8 check 6: after V the pasted file's row has focus; m there renames
// it, and the attach note that names the old name now names the new one.
func TestPasteFocusesTheNewFileAndMRenamesIt(t *testing.T) {
	old := readClipboard
	readClipboard = func(func(string) string) (clip, error) { return clip{body: []byte("pasted text\n")}, nil }
	t.Cleanup(func() { readClipboard = old })
	m, commits := filesModel(t)
	m = openTask(t, m, "000001")
	m = press(m, "V")
	sel, _ := m.selected()
	files := m.filesOf(sel)
	if len(files) != 3 {
		t.Fatalf("V attached nothing: %v (message %q)", files, m.message)
	}
	var pasted string
	for _, f := range files {
		if strings.HasPrefix(f, "paste-") {
			pasted = f
		}
	}
	if m.detailPane != focusFiles || pasted == "" || files[m.file] != pasted {
		t.Fatalf("after V focus is pane %v file %d of %v, want the pasted file %q", m.detailPane, m.file, files, pasted)
	}
	m = press(m, "m", "ctrl+u", "capture-wording.txt", "enter")
	sel, _ = m.selected()
	raw, err := os.ReadFile(filepath.Join(m.store.Root, filepath.FromSlash(sel.Path)))
	if err != nil || strings.Contains(string(raw), "file:"+pasted) || !strings.Contains(string(raw), "file:capture-wording.txt (") {
		t.Fatalf("the attach note did not follow the rename: %v\n%s", err, raw)
	}
	if files := m.filesOf(sel); files[m.file] != "capture-wording.txt" {
		t.Fatalf("focus after rename: %v at %d", files, m.file)
	}
	if n := len(*commits); n != 2 || !strings.HasPrefix((*commits)[1], "hug task file rename 000001 "+pasted+" capture-wording.txt") {
		t.Fatalf("commits %q", *commits)
	}
}

// 65kjn8: rename is offered in the palette and in the help of a file row.
func TestRenameIsInTheHelpOfAFileRow(t *testing.T) {
	m, _ := filesModel(t)
	m.width, m.height = 140, 40
	m.resize()
	m = openTask(t, m, "000001")
	for m.detailPane != focusFiles {
		m = press(m, "l")
	}
	m = press(m, "?")
	if text := ansi.Strip(m.View()); !strings.Contains(text, "rename the file") {
		t.Fatalf("? on a file row does not name m:\n%s", text)
	}
}

// 65kjn8: rename is one action wherever a file has focus: m in the file
// frame renames the file shown, and the palette's rename does it too, with
// the name typed after it.
func TestRenameInTheFileFrameAndThePalette(t *testing.T) {
	m, commits := filesModel(t)
	m = openTask(t, m, "000001")
	for m.detailPane != focusFiles {
		m = press(m, "l")
	}
	m = press(m, " ", "m", "ctrl+u", "bench/first.md", "enter")
	sel, _ := m.selected()
	if got := m.filesOf(sel); got[0] != "bench/first.md" || !m.glance || !strings.Contains(ansi.Strip(m.View()), "bench/first.md · ") {
		t.Fatalf("m in the file frame: files %v glance %v message %q", got, m.glance, m.message)
	}
	m = press(m, "esc")
	m = press(m, ":", "rename bench/second.md", "enter")
	sel, _ = m.selected()
	if got := m.filesOf(sel); !slices.Equal(got, []string{"bench/results.tsv", "bench/second.md"}) || got[m.file] != "bench/second.md" {
		t.Fatalf("palette rename: files %v message %q", got, m.message)
	}
	if len(*commits) != 2 || (*commits)[1] != "hug task file rename 000001 bench/first.md bench/second.md" {
		t.Fatalf("commits %q", *commits)
	}
}

// m acts on a file: with the focus on the page it asks for nothing.
func TestMOnlyRenamesWithAFileFocused(t *testing.T) {
	m, _ := filesModel(t)
	m = openTask(t, m, "000001")
	if m.detailPane == focusFiles {
		t.Fatal("the page opens on Files")
	}
	m = press(m, "m")
	if m.prompt != "" || m.renameFrom != "" {
		t.Fatalf("m off the Files asked for a name: prompt %q", m.prompt)
	}
}
