package task

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// zgvvbz: a task a person made is an item for the coordinator, pending
// until the coordinator's own first write; what hug's hook or anyone
// else writes does not triage it.
func newTaskBoard(t *testing.T) *Store {
	t.Helper()
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "hug.toml"), []byte("[board]\ncoordinator = \"crab\"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	return &Store{Root: root}
}

func TestNewTaskItemAndTriage(t *testing.T) {
	t.Parallel()
	s := newTaskBoard(t)
	mk := func(title, by string) Task {
		r, err := s.New(NewOptions{By: by, Title: title, Goal: "g", Acceptance: []string{"c"}})
		if err != nil {
			t.Fatal(err)
		}
		return r.Task
	}
	byAgent := mk("agent", "")
	byCoord := mk("coordinator", "crab")
	if byAgent.NewTask != nil || byCoord.NewTask != nil {
		t.Fatalf("an agent's or the coordinator's task is an item: %+v %+v", byAgent.NewTask, byCoord.NewTask)
	}
	person := mk("person", "jhf")
	if n := person.NewTask; n == nil || n.By != "jhf" || n.Receipt.State != ReceiptPending {
		t.Fatalf("a person's task: %+v, want by jhf, pending", person.NewTask)
	}

	// hug's hook: a session read it. Not a triage.
	if _, err := s.Acknowledge(person.ID, Item{Kind: "new task", N: 1}, "crab"); err != nil {
		t.Fatal(err)
	}
	// Someone else's write is not a triage either.
	s.Actor = "otter"
	if _, err := s.Note(person.ID, "looking"); err != nil {
		t.Fatal(err)
	}
	ts, _ := s.Tasks()
	got, _ := Resolve(ts, person.ID)
	if got.NewTask == nil || !got.NewTask.Open() {
		t.Fatalf("a hook ack or otter's note triaged it: %+v", got.NewTask)
	}
	if n := NewTaskFor(got, "crab", "crab"); n == nil {
		t.Fatal("crab is not told of a pending new task")
	}
	if n := NewTaskFor(got, "otter", "crab"); n != nil {
		t.Fatal("otter, not the coordinator, is told of it")
	}
	// crab is next's first answer, with a request elsewhere not older.
	res, err := Next(ts, Filter{Me: "crab", Coordinator: "crab"})
	if err != nil || res.Task.ID != person.ID {
		t.Fatalf("crab's next is %v (%v), want %s", res.Task.ID, err, person.ID)
	}

	s.Actor = "crab"
	if _, err := s.Note(person.ID, "triaged"); err != nil {
		t.Fatal(err)
	}
	ts, _ = s.Tasks()
	got, _ = Resolve(ts, person.ID)
	if got.NewTask == nil || got.NewTask.Open() || got.NewTask.Receipt.State != ReceiptAcknowledged || got.NewTask.Receipt.By != "crab" {
		t.Fatalf("after crab's note: %+v, want acknowledged by crab", got.NewTask)
	}
	if NewTaskFor(got, "crab", "crab") != nil {
		t.Fatal("an acknowledged new task is still crab's")
	}
	if res, _ := Next(ts, Filter{Me: "crab", Coordinator: "crab"}); strings.Contains(res.Next, "triage the new task") {
		t.Fatalf("crab's next still says triage: %s", res.Next)
	}
}
