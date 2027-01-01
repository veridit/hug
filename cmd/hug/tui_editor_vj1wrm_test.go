//go:build darwin || linux

package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
)

// vj1wrm in a real terminal (the pseudo-terminal far end of
// tui_terminal_answer_test.go): the editor keeps the terminal, stdin, stdout
// and its stderr, and a failing one is named with its own last line.

func taskFileOf(t *testing.T, fx tuiFixture) string {
	t.Helper()
	var found string
	filepath.WalkDir(filepath.Join(fx.dir, ".hug"), func(p string, d os.DirEntry, err error) error {
		if err == nil && !d.IsDir() && strings.HasSuffix(p, ".md") && found == "" {
			if b, _ := os.ReadFile(p); strings.Contains(string(b), "Colour answer fixture") {
				found = p
			}
		}
		return nil
	})
	if found == "" {
		t.Fatal("task file not found")
	}
	return found
}

func TestEditorGetsTheTerminalAndItsKeys(t *testing.T) {
	if _, err := exec.LookPath("vi"); err != nil {
		t.Skip("no vi")
	}
	fx := newTUIFixture(t)
	env := append(append([]string(nil), fx.env...), "VISUAL=vi", "EDITOR=vi")
	f := newFarEnd(t)
	f.answer = darkBG
	f.startShell(fx.bin, fx.dir, env, "tui")
	f.waitFor("the board", func(o string) bool { return strings.Contains(ansi.Strip(o), "Colour answer fixture") })
	f.release()
	f.write("\r") // open the task
	f.write("e")
	f.waitFor("the edit question", func(o string) bool { return strings.Contains(ansi.Strip(o), "in vi") })
	f.write("\r")
	// vi on Linux is vim with colours: its text has colour codes inside it
	// (CI run 53095006772), so every wait reads the text without them.
	f.waitFor("vi's screen", func(o string) bool { return strings.Contains(ansi.Strip(o), "## Goal") })
	f.write("Go+ hug-vj1wrm-typed in vi\x1b:wq\r")
	id := strings.TrimSuffix(filepath.Base(taskFileOf(t, fx)), ".md")
	f.waitFor("the bar saying the draft is saved", func(o string) bool { return strings.Contains(ansi.Strip(o), "saved "+id) })
	f.write("q")
	if status := f.ended(); status != "0" {
		t.Fatalf("hug tui ended with status %s; the terminal got:\n%q", status, tail(f.output(), 1500))
	}
	if b, _ := os.ReadFile(taskFileOf(t, fx)); !strings.Contains(string(b), "hug-vj1wrm-typed in vi") {
		t.Errorf("vi's keys did not reach the file:\n%s", b)
	}
}

func TestFailingEditorIsNamedWithItsOwnLine(t *testing.T) {
	fx := newTUIFixture(t)
	dir := t.TempDir()
	script := filepath.Join(dir, "subl")
	os.WriteFile(script, []byte("#!/bin/sh\necho 'Timeout waiting for detached instance to start:' >&2\nexit 1\n"), 0o755)
	env := append(append([]string(nil), fx.env...), "PATH="+dir+string(os.PathListSeparator)+os.Getenv("PATH"), "VISUAL=subl --wait", "EDITOR=")
	f := newFarEnd(t)
	f.answer = darkBG
	f.startShell(fx.bin, fx.dir, env, "tui")
	f.waitFor("the board", func(o string) bool { return strings.Contains(o, "Colour answer fixture") })
	f.release()
	f.write("\r")
	f.write("e")
	f.waitFor("the edit question", func(o string) bool { return strings.Contains(o, "--wait") })
	f.write("\r")
	f.waitFor("the editor's failure, named", func(o string) bool {
		o = ansi.Strip(o)
		return strings.Contains(o, "failed: Timeout waiting for detached instance to start:") && strings.Contains(o, "task file unchanged")
	})
	f.write("q")
	if status := f.ended(); status != "0" {
		t.Fatalf("hug tui ended with status %s", status)
	}
}

// crab's AMEND 1: on a big board hug tui holds thousands of open files, and
// the editor's pty gets a descriptor above 1023. A failing editor must still
// be named there, not crash hug.
func TestFailingEditorOnABoardWithOver1100TaskFiles(t *testing.T) {
	fx := newTUIFixture(t)
	orig := taskFileOf(t, fx)
	body, err := os.ReadFile(orig)
	if err != nil {
		t.Fatal(err)
	}
	id := strings.TrimSuffix(filepath.Base(orig), ".md")
	for i := 0; i < 1150; i++ {
		nid := "z" + strconv.FormatInt(int64(36*36*36*36+i), 36)[1:]
		text := strings.ReplaceAll(string(body), id, nid)
		text = strings.Replace(text, "Colour answer fixture", fmt.Sprintf("Bulk task %04d", i), 1)
		dir := filepath.Join(filepath.Dir(filepath.Dir(orig)), nid[:1])
		os.MkdirAll(dir, 0o755)
		if err := os.WriteFile(filepath.Join(dir, nid+".md"), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	dir := t.TempDir()
	script := filepath.Join(dir, "subl")
	os.WriteFile(script, []byte("#!/bin/sh\necho 'Timeout waiting for detached instance to start:' >&2\nexit 1\n"), 0o755)
	env := append(append([]string(nil), fx.env...), "PATH="+dir+string(os.PathListSeparator)+os.Getenv("PATH"), "VISUAL=subl --wait", "EDITOR=")
	f := newFarEnd(t)
	f.answer = darkBG
	f.startShell(fx.bin, fx.dir, env, "tui")
	f.waitFor("the board", func(o string) bool {
		return strings.Contains(o, "Bulk task") || strings.Contains(o, "Colour answer fixture")
	})
	f.release()
	f.write("\r")
	f.write("e")
	f.waitFor("the edit question", func(o string) bool { return strings.Contains(o, "--wait") })
	f.write("\r")
	f.waitFor("the editor's failure, named (no panic)", func(o string) bool {
		o = ansi.Strip(o)
		return strings.Contains(o, "failed: Timeout waiting for detached instance to start:") || strings.Contains(o, "panic:")
	})
	if strings.Contains(ansi.Strip(f.output()), "panic:") {
		t.Fatalf("hug panicked:\n%q", tail(f.output(), 2000))
	}
	f.write("q")
	if status := f.ended(); status != "0" {
		t.Fatalf("hug tui ended with status %s", status)
	}
}
