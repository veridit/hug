package run

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/veridit/hug/muninn/internal/app"
	"github.com/veridit/hug/muninn/internal/ingest"
)

// jpt1cq step 1: one remember parses the native store once. memories.json
// is the whole store (26.9 MB on Jørgen's machine): each full parse
// allocated ~220 MB, and a remember did three (the duplicate check, the
// write, the readback; or for a repeat, the check, the batch and its
// merge-save), so a hug mcp that remembered once held ~270 MB of heap. When
// no other writer touched the file in between, the write and the readback
// use what the duplicate check read.
func TestRememberReadsStoreOnce(t *testing.T) {
	memHome(t)
	rememberN(t, 3)
	if _, _, code := runCLI(t, "", "index"); code != 0 {
		t.Fatal("index failed")
	}
	const text = "jpt1cq: a fact remembered once, then again"
	for _, c := range []struct{ what, want string }{{"a new memory", "remembered "}, {"the same text again (reinforce)", "reinforced "}} {
		before := ingest.Loads.Load()
		out, errOut, code := runCLI(t, "", "remember", "--place", "global", text)
		if code != 0 || !strings.Contains(out, c.want) {
			t.Fatalf("remember %s: exit %d, want %q\n%s%s", c.what, code, c.want, out, errOut)
		}
		if n := ingest.Loads.Load() - before; n != 1 {
			t.Errorf("remember %s parsed the store %d times, want 1", c.what, n)
		}
	}
}

// jpt1cq step 1: what the duplicate check read is reused only while no
// other writer touched the file. A writer between the check and the write
// makes the write read the file again, and its memory is kept, for a new
// memory and for a repeat (reinforce) alike.
func TestRememberAfterAnotherWriterKeepsItsWrite(t *testing.T) {
	memHome(t)
	rememberN(t, 2)
	real := app.MatchesRead
	t.Cleanup(func() { app.MatchesRead = real })
	n := 0
	app.MatchesRead = func() {
		n++
		if _, _, err := ingest.Remember(app.NativePath(), fmt.Sprintf("jpt1cq: written by another writer, number %d", n), "fact", "global", nil); err != nil {
			t.Fatal(err)
		}
	}
	const text = "jpt1cq: remembered while another writer wrote"
	for _, c := range []struct{ what, want string }{{"a new memory", "remembered "}, {"the same text again (reinforce)", "reinforced "}} {
		out, errOut, code := runCLI(t, "", "remember", "--place", "global", text)
		if code != 0 || !strings.Contains(out, c.want) {
			t.Fatalf("remember %s: exit %d, want %q\n%s%s", c.what, code, c.want, out, errOut)
		}
	}
	mems, err := ingest.LoadNative(app.NativePath())
	if err != nil {
		t.Fatal(err)
	}
	active := map[string]bool{}
	for _, m := range mems {
		if m.Active {
			active[m.Content] = true
		}
	}
	for _, want := range []string{text, "jpt1cq: written by another writer, number 1", "jpt1cq: written by another writer, number 2"} {
		if !active[want] {
			t.Errorf("the store lost %q (another writer's memory, or the remembered one)", want)
		}
	}
}

// A writer that edits the very memory a repeat reinforces, between the
// duplicate check and the reinforcement: its edit is kept (the batch starts
// from the file as it is now, not from what the check read).
func TestReinforceKeepsAnotherWritersEditOfIt(t *testing.T) {
	memHome(t)
	const text = "jpt1cq: a memory another writer tags while it is reinforced"
	if out, errOut, code := runCLI(t, "", "remember", "--place", "global", text); code != 0 {
		t.Fatalf("remember: %d %s%s", code, out, errOut)
	}
	real := app.MatchesRead
	t.Cleanup(func() { app.MatchesRead = real })
	app.MatchesRead = func() {
		if err := ingest.UpdateNative(app.NativePath(), func(mems []ingest.NativeMemory) ([]ingest.NativeMemory, bool, error) {
			for i := range mems {
				if mems[i].Content == text {
					mems[i].Tags = append(mems[i].Tags, "tagged-meanwhile")
				}
			}
			return mems, true, nil
		}); err != nil {
			t.Fatal(err)
		}
	}
	if out, errOut, code := runCLI(t, "", "remember", "--place", "global", text); code != 0 || !strings.Contains(out, "reinforced ") {
		t.Fatalf("remember again: %d %s%s", code, out, errOut)
	}
	mems, err := ingest.LoadNative(app.NativePath())
	if err != nil {
		t.Fatal(err)
	}
	for _, m := range mems {
		if m.Content == text {
			if !slices.Contains(m.Tags, "tagged-meanwhile") {
				t.Fatalf("the reinforcement wrote over another writer's edit of the same memory: tags %v", m.Tags)
			}
			return
		}
	}
	t.Fatal("the reinforced memory is gone")
}
