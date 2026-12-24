package ingest

import "testing"

// Two writers of one text make one memory: the second CreateFile reinforces
// the first one's file under the text lock and writes no new file.
func TestCreateFileOfTheSameTextReinforcesInsteadOfCopying(t *testing.T) {
	native, _, s := migrated(t, 2)
	mk := func(id string) NativeMemory {
		return NativeMemory{ID: id, Content: "synthetic text created twice", Category: "fact", Scope: "global", Active: true, Strength: 1}
	}
	a, created, _, err := CreateFile(native, mk("cap_aaaaaaaaaaaaaaaa"), "r1", nil)
	if err != nil || !created {
		t.Fatalf("first: created=%v err=%v", created, err)
	}
	b, created, w, err := CreateFile(native, mk("cap_bbbbbbbbbbbbbbbb"), "r2", nil)
	if err != nil || created {
		t.Fatalf("second: created=%v err=%v, want a reinforcement", created, err)
	}
	if b.ID != a.ID || b.Strength != 2 || len(w.Changed) != 1 {
		t.Fatalf("second wrote %+v (changed %d), want %s with strength 2", b, len(w.Changed), a.ID)
	}
	if _, err := s.Read("cap_bbbbbbbbbbbbbbbb"); err == nil {
		t.Fatal("a second memory file was written for the same text")
	}
}
