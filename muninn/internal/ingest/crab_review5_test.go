package ingest

import "testing"

// crab review 5, fr2205 C2: a lookup asks the index and then reads the journal
// after the index's offset. An index pass between the two moves the offset
// past a memory the first answer did not have yet, so neither names it. The
// journal position must be read before the index is asked.
func passBetween(t *testing.T, s FileStore, find func() []string) *FilesIndex {
	t.Helper()
	gen, _, next, err := s.JournalFrom(0)
	if err != nil {
		t.Fatal(err)
	}
	passed := false
	first := func() ([]string, error) { // the answer from before the pass; the pass runs right after it
		if passed {
			return find(), nil
		}
		passed = true
		return nil, nil
	}
	return &FilesIndex{
		SameText: func(_, _, _ string) ([]string, error) { return first() },
		Resolve:  func(string) ([]string, error) { return first() },
		Children: func(string) ([]string, error) { return nil, nil },
		Consumed: func() (string, int64) {
			if passed {
				return gen, next
			}
			return gen, 0
		},
	}
}

func TestCrabRememberDuringAnIndexPassMakesNoSecondMemory(t *testing.T) {
	native, _, s := migrated(t, 2)
	r := Remembering{Content: "synthetic text seen by a pass", Category: "fact", Scope: "global"}
	a, _, _, err := RememberWritten(native, r)
	if err != nil {
		t.Fatal(err)
	}
	r.Files = passBetween(t, s, func() []string { return []string{a.ID} })
	b, reinforced, _, err := RememberWritten(native, r)
	if err != nil {
		t.Fatal(err)
	}
	if !reinforced || b.ID != a.ID {
		t.Errorf("the same text is two active memories: %s and %s", a.ID, b.ID)
	}
}

func TestCrabForgetDuringAnIndexPassFindsTheMemory(t *testing.T) {
	native, _, s := migrated(t, 2)
	a, _, _, err := RememberWritten(native, Remembering{Content: "synthetic text to forget", Category: "fact", Scope: "global"})
	if err != nil {
		t.Fatal(err)
	}
	f, err := ForgetManyChangedWith(native, []string{a.SID}, passBetween(t, s, func() []string { return []string{a.ID} }))
	if err != nil {
		t.Fatal(err)
	}
	if !f.Done[a.SID] {
		t.Errorf("forget %s found nothing: the memory stays active", a.SID)
	}
}

// A twin a sync wrote after the last index pass is in the journal only. The
// forget must retire it too (5sc5rw), or the memory comes back through it.
func TestCrabForgetRetiresATwinTheIndexHasNotReadYet(t *testing.T) {
	native, _, s := migrated(t, 2)
	a, _, _, err := RememberWritten(native, Remembering{Content: "synthetic text with a twin", Category: "fact", Scope: "project:demo"})
	if err != nil {
		t.Fatal(err)
	}
	gen, _, next, err := s.JournalFrom(0)
	if err != nil {
		t.Fatal(err)
	}
	twin := a
	twin.ID, twin.SID, twin.Origin = "mem_00000000000000aa", "", "repo:demo/"+a.ID
	if err := s.WriteJournaled(twin); err != nil {
		t.Fatal(err)
	}
	fi := &FilesIndex{
		Resolve:  func(string) ([]string, error) { return []string{a.ID}, nil },
		Children: func(string) ([]string, error) { return nil, nil }, // the index has not read the twin
		Consumed: func() (string, int64) { return gen, next },
	}
	if _, err := ForgetManyChangedWith(native, []string{a.SID}, fi); err != nil {
		t.Fatal(err)
	}
	got, err := s.Read(twin.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Active {
		t.Errorf("the twin %s is still active after the forget", twin.ID)
	}
}
