package ingest

import (
	"testing"
	"time"
)

// crab review 6, fr2205 C3: a capture event is applied once. When the text
// already is another active memory, CreateFile reinforces that one, and the
// same event again (a retry after a kill, or after a failed checkpoint) must
// change nothing: its receipt is on the file.
func TestCrabTheSameReceiptReinforcesOnce(t *testing.T) {
	native, _, s := migrated(t, 2)
	a, _, _, err := RememberWritten(native, Remembering{Content: "synthetic captured text", Category: "fact", Scope: "global"})
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	m := NativeMemory{ID: "cap_00000000000000aa", Origin: "capture:x#1", Content: a.Content, Category: a.Category, Scope: a.Scope, Active: true, Strength: 1, Created: now, Updated: now, CaptureEvents: []string{"r1"}}
	for i := 0; i < 2; i++ {
		if _, created, _, err := CreateFile(native, m, "r1", nil); err != nil || created {
			t.Fatalf("pass %d: created %v, err %v", i+1, created, err)
		}
	}
	got, err := s.Read(a.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Strength != 2 || len(got.CaptureEvents) != 1 {
		t.Errorf("CreateFile: one event applied twice: strength %d, want 2, receipts %v", got.Strength, got.CaptureEvents)
	}
	for i := 0; i < 2; i++ {
		if _, _, _, err := ReinforceFile(native, a.ID, "r2", now); err != nil {
			t.Fatal(err)
		}
	}
	if got, _ = s.Read(a.ID); got.Strength != 3 {
		t.Errorf("ReinforceFile: one event applied twice: strength %d, want 3, receipts %v", got.Strength, got.CaptureEvents)
	}
}
