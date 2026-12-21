package task

import (
	"strings"
	"testing"
)

// p40av1: a dependency that is landed on main and open only on a person's
// check is met for take and next, and shown as met-but-open.
func depPair(landed bool, checks ...Acceptance) []Task {
	a := Task{ID: "aaaaaa", Path: "aaaaaa.md", Title: "A", State: "doing", Stage: "active", Assignee: []string{"cat"}, Landed: landed, Acceptance: checks}
	b := Task{ID: "bbbbbb", Path: "bbbbbb.md", Title: "B", State: "todo", Goal: "G", Acceptance: []Acceptance{{Text: "c"}}, Dependencies: []Dependency{{Ref: "aaaaaa", Line: 1}}}
	return []Task{a, b}
}

func TestDependencyWaitingOnlyOnPersonIsMet(t *testing.T) {
	own := Acceptance{Text: "code", Checked: true}
	person := Acceptance{Text: "@jhf: confirm after release"}
	ts := depPair(true, own, person)
	if got := Blocked(ts[1], ts); len(got) != 0 {
		t.Fatalf("Blocked = %v, want none", got)
	}
	if Waiting(ts[1], ts) {
		t.Fatal("Waiting = true, want false")
	}
	ds := DependencyDetails(ts[1], ts)
	if len(ds) != 1 || ds[0].Blocking || ds[0].WaitsOn != "jhf" {
		t.Fatalf("details = %+v, want not blocking, WaitsOn jhf", ds)
	}
	if st := Stage(ts[1], ts); st != "ready" {
		t.Fatalf("Stage = %q, want ready", st)
	}
	if !strings.Contains(DependencyStatus(ds[0]), "doing, waits on jhf") {
		t.Fatalf("status = %q", DependencyStatus(ds[0]))
	}
}

// Each guard has its mutant: not landed, an own check open, an epic,
// a person check on the assignee, an unmarked open check.
func TestDependencyWaitingStaysBlockedWhen(t *testing.T) {
	own := Acceptance{Text: "code", Checked: true}
	person := Acceptance{Text: "@jhf: confirm after release"}
	for name, ts := range map[string][]Task{
		"not landed":       depPair(false, own, person),
		"own check open":   depPair(true, Acceptance{Text: "code"}, person),
		"assignee's check": depPair(true, own, Acceptance{Text: "@cat: confirm"}),
		"no open check":    depPair(true, own),
	} {
		if got := Blocked(ts[1], ts); len(got) != 1 {
			t.Errorf("%s: Blocked = %v, want the dependency", name, got)
		}
		if ds := DependencyDetails(ts[1], ts); !ds[0].Blocking || ds[0].WaitsOn != "" {
			t.Errorf("%s: details = %+v", name, ds[0])
		}
	}
	ts := depPair(true, own, person)
	ts = append(ts, Task{ID: "cccccc", Path: "cccccc.md", State: "todo", Parent: "aaaaaa"})
	if got := Blocked(ts[1], ts); len(got) != 1 {
		t.Errorf("epic: Blocked = %v, want the epic", got)
	}
}

func TestParseReadsLanded(t *testing.T) {
	for note, want := range map[string]bool{
		"landed abc1234 on main 2026-12-01: subject": true,
		"shipped in v1.2.3 (abc1234)":                true,
		"a landed thing":                             false,
		"":                                           false,
	} {
		doc := "---\nid: aaaaaa\nstate: doing\n---\n# T\n\n## Goal\n\nG\n\n## Notes\n\n" + note + "\n"
		if got := Parse("aaaaaa.md", []byte(doc)).Task.Landed; got != want {
			t.Errorf("note %q: Landed = %v, want %v", note, got, want)
		}
	}
}
