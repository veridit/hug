package run

import (
	"fmt"
	"os"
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

// finch's review of f67b3e62 (E2): a writer between the duplicate check and
// the write saves a same-size edit and the file's mtime ends where it was
// (a coarse file clock does it for real; Chtimes here). The stat is then
// equal, but a save replaces the file: remember must see it is another file,
// read it again, and keep the edit, on every system.
func TestRememberAfterSameSizeSaveWithMtimeBack(t *testing.T) {
	memHome(t)
	const victim = "jpt1cq E2: the other writer changes this text AAAA"
	const edited = "jpt1cq E2: the other writer changes this text BBBB"
	if out, errOut, code := runCLI(t, "", "remember", "--place", "global", victim); code != 0 {
		t.Fatalf("remember: %d %s%s", code, out, errOut)
	}
	real := app.MatchesRead
	t.Cleanup(func() { app.MatchesRead = real })
	app.MatchesRead = func() {
		before, err := os.Stat(app.NativePath())
		if err != nil {
			t.Fatal(err)
		}
		if err := ingest.UpdateNative(app.NativePath(), func(mems []ingest.NativeMemory) ([]ingest.NativeMemory, bool, error) {
			for i := range mems {
				if mems[i].Content == victim {
					mems[i].Content = edited
				}
			}
			return mems, true, nil
		}); err != nil {
			t.Fatal(err)
		}
		after, err := os.Stat(app.NativePath())
		if err != nil || after.Size() != before.Size() {
			t.Fatalf("precondition: a same-size save (%d -> %v, %v)", before.Size(), after, err)
		}
		if err := os.Chtimes(app.NativePath(), before.ModTime(), before.ModTime()); err != nil {
			t.Fatal(err)
		}
	}
	if out, errOut, code := runCLI(t, "", "remember", "--place", "global", "jpt1cq E2: a new memory remembered meanwhile"); code != 0 || !strings.Contains(out, "remembered ") {
		t.Fatalf("remember: %d %s%s", code, out, errOut)
	}
	mems, err := ingest.LoadNative(app.NativePath())
	if err != nil {
		t.Fatal(err)
	}
	for _, m := range mems {
		if m.Content == edited && m.Active {
			return
		}
	}
	t.Fatal("the other writer's same-size edit is gone: the write used what the duplicate check had read")
}

// The readback trusts the file only if it is the very file the save left:
// a writer that, before the readback, retires the new memory in a same-size
// save with the mtime set back has left another file, so remember reads it
// and fails, never reports a memory the store no longer holds as written.
func TestRememberReadbackSeesSameSizeSaveWithMtimeBack(t *testing.T) {
	memHome(t)
	const text = "jpt1cq: a memory another writer retires before the readback"
	real := app.WriteLanded
	t.Cleanup(func() { app.WriteLanded = real })
	app.WriteLanded = func() {
		before, err := os.Stat(app.NativePath())
		if err != nil {
			t.Fatal(err)
		}
		if err := ingest.UpdateNative(app.NativePath(), func(mems []ingest.NativeMemory) ([]ingest.NativeMemory, bool, error) {
			for i := range mems {
				if mems[i].Content == text {
					// retired: "active":false is one byte longer than
					// true, so the text loses one, for a same-size save
					mems[i].Active = false
					mems[i].Content = text[:len(text)-1]
				}
			}
			return mems, true, nil
		}); err != nil {
			t.Fatal(err)
		}
		after, err := os.Stat(app.NativePath())
		if err != nil || after.Size() != before.Size() {
			t.Fatalf("precondition: a same-size save (%d -> %v, %v)", before.Size(), after, err)
		}
		if err := os.Chtimes(app.NativePath(), before.ModTime(), before.ModTime()); err != nil {
			t.Fatal(err)
		}
	}
	out, errOut, code := runCLI(t, "", "remember", "--place", "global", text)
	if code == 0 || strings.Contains(out, "remembered ") {
		t.Fatalf("remember reported a memory the store no longer holds as written: %d %q %q", code, out, errOut)
	}
	if !strings.Contains(errOut, "remember did not hold:") {
		t.Fatalf("no readback error: %q", errOut)
	}
}

// finch's review of bef315bf: a writer that edits memories.json in place
// (the same file, so os.SameFile holds) between the duplicate check and the
// write changes its stat: the write reads the file again and keeps the edit.
func TestRememberAfterInPlaceEditKeepsIt(t *testing.T) {
	memHome(t)
	const victim = "jpt1cq: a memory edited in place AAAA"
	const edited = "jpt1cq: a memory edited in place BBBBBB"
	if out, errOut, code := runCLI(t, "", "remember", "--place", "global", victim); code != 0 {
		t.Fatalf("remember: %d %s%s", code, out, errOut)
	}
	real := app.MatchesRead
	t.Cleanup(func() { app.MatchesRead = real })
	app.MatchesRead = func() {
		b, err := os.ReadFile(app.NativePath())
		if err != nil {
			t.Fatal(err)
		}
		f, err := os.OpenFile(app.NativePath(), os.O_WRONLY|os.O_TRUNC, 0) // in place: the same file
		if err != nil {
			t.Fatal(err)
		}
		if _, err := f.Write([]byte(strings.Replace(string(b), victim, edited, 1))); err != nil {
			t.Fatal(err)
		}
		f.Close()
	}
	if out, errOut, code := runCLI(t, "", "remember", "--place", "global", "jpt1cq: remembered after an in-place edit"); code != 0 || !strings.Contains(out, "remembered ") {
		t.Fatalf("remember: %d %s%s", code, out, errOut)
	}
	mems, err := ingest.LoadNative(app.NativePath())
	if err != nil {
		t.Fatal(err)
	}
	for _, m := range mems {
		if m.Content == edited && m.Active {
			return
		}
	}
	t.Fatal("the in-place edit is gone: the write used what the duplicate check had read")
}
