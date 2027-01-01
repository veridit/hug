package tui

import (
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
	"github.com/veridit/hug/huginn/internal/task"
)

var dates = regexp.MustCompile(`\d{4}-\d{2}-\d{2}`)

// f8gk0k check 2: a blocker's page lists the tasks waiting on it under
// Dependencies, as id stops that h/l and Enter reach; a task with neither
// says so.
func TestPageListsDependents(t *testing.T) {
	t.Parallel()
	s := &task.Store{Root: t.TempDir()}
	mk := func(title string, deps ...string) task.Task {
		r, err := s.New(task.NewOptions{Title: title, Goal: "G", Purpose: "P", Principle: "Q", Acceptance: []string{"C"}, Deps: deps})
		if err != nil {
			t.Fatal(err)
		}
		return r.Task
	}
	blocker := mk("Blocker")
	waiting := mk("Waiting", blocker.ID)
	solo := mk("Solo")
	open := func(id string) model {
		m := newModel(s, Options{User: "tester"})
		m.width, m.height = 100, 30
		m.resize()
		m.setView("list")
		tk, err := task.Resolve(m.all, id)
		if err != nil {
			t.Fatal(err)
		}
		m.openTask(tk)
		return m
	}
	shot := func(m model) string {
		v := ansi.Strip(m.View())
		for _, x := range []task.Task{blocker, waiting, solo} {
			v = strings.ReplaceAll(v, x.ID, "######")
		}
		return dates.ReplaceAllString(v, "####-##-##") + "\n"
	}

	m := open(blocker.ID)
	tk, _ := m.selected()
	text := ansi.Strip(m.detailText(tk))
	if !strings.Contains(text, "needed by "+waiting.ID+" Waiting [todo]") || strings.Contains(text, "no dependencies") {
		t.Fatalf("blocker page:\n%s", text)
	}
	golden(t, filepath.Join("testdata", "f8gk0k", "blocker-100x30.txt"), "TestPageListsDependents", shot(m))

	// The waiting task has its dependency, and no dependents block.
	wt := ansi.Strip(open(waiting.ID).detailText(waiting))
	if strings.Contains(wt, "needed by") || strings.Contains(wt, "needs no task") {
		t.Fatalf("waiting page:\n%s", wt)
	}

	m = open(solo.ID)
	st := ansi.Strip(m.detailText(solo))
	if !strings.Contains(st, "needs no task and is needed by none") {
		t.Fatalf("solo page:\n%s", st)
	}
	golden(t, filepath.Join("testdata", "f8gk0k", "solo-100x30.txt"), "TestPageListsDependents", shot(m))

	// h/l reach the dependent's id; Enter opens it.
	m = open(blocker.ID)
	for i := 0; i < 20; i++ {
		if s, ok := m.markedStop(blocker); ok && s.where == stopDependents {
			break
		}
		m = press(m, "l")
	}
	if s, ok := m.markedStop(blocker); !ok || s.where != stopDependents || s.target.ID != waiting.ID {
		t.Fatalf("l never marked the dependent: %+v %v", s, ok)
	}
	m = press(m, "enter")
	if got, _ := m.selected(); got.ID != waiting.ID {
		t.Fatalf("Enter opened %s, want %s", got.ID, waiting.ID)
	}
}
