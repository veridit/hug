package app_test

import (
	"context"
	"errors"
	"strconv"
	"strings"
	"testing"

	"github.com/veridit/hug/muninn/internal/app"
	"github.com/veridit/hug/muninn/internal/scopetest"
)

// A lookup that fails for a reason other than not-found or hidden says that
// reason. Dropping the table unit_aliases breaks only the key lookup; the
// error must name it, not read as "no visible memory".
func TestLookupNamesDatabaseError(t *testing.T) {
	f := scopetest.New(t)
	b := f.Bind(t, "client")
	if _, err := f.App.DB.Exec(`ALTER TABLE unit_aliases RENAME TO unit_aliases_gone`); err != nil {
		t.Fatal(err)
	}
	_, err := b.Resolve(f.App, "jcode:nothing")
	if err == nil || strings.Contains(err.Error(), "no visible memory") || !strings.Contains(err.Error(), "unit_aliases") || !strings.Contains(err.Error(), "\nfix: ") {
		t.Fatalf("a database error must be named with a fix line, got: %v", err)
	}
	t.Logf("wrapped error: %v", err)
}

// A busy store says so and tells the user to run the same command again.
// A read cannot be made busy by a held write lock (WAL: checked, see the
// task note), so the words are tested at the function every lookup uses.
func TestLookupBusyWords(t *testing.T) {
	busy := errors.New("database is locked (5) (SQLITE_BUSY)")
	err := app.LookupError("y2tx", busy)
	if err == nil || !strings.Contains(err.Error(), "busy") || !strings.Contains(err.Error(), "\nfix: run the same command again") || strings.Contains(err.Error(), "no visible memory") {
		t.Fatalf("busy words: %v", err)
	}
	if !errors.Is(err, busy) {
		t.Fatalf("the cause must stay wrapped: %v", err)
	}
}

// Hidden and absent read the same, for every way of naming a memory, also
// when the prefix is shared by two hidden memories (an "ambiguous" answer
// there would show that they exist).
func TestHiddenAndAbsentGiveTheSameWords(t *testing.T) {
	f := scopetest.New(t)
	b := f.Bind(t, "client")
	h1, h2 := f.Units["OutsideNote"], f.Units["OtherClientNote"]
	if _, err := f.App.DB.Exec(`UPDATE units SET sid=? WHERE id=?`, h1.SID[:4]+"aa", h1.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := f.App.DB.Exec(`UPDATE units SET sid=? WHERE id=?`, h1.SID[:4]+"bb", h2.ID); err != nil {
		t.Fatal(err)
	}
	absent := []string{"zzzzzz", "zzzz", "#99999999"}
	hidden := []string{h1.SID[:4] + "aa", h1.SID[:4], "#" + strconv.FormatInt(h1.ID, 10), "#" + strconv.FormatInt(h2.ID, 10)}
	for i, ref := range hidden {
		want := absent[min(i, len(absent)-1)]
		_, wantErr := b.Resolve(f.App, want)
		_, gotErr := b.Resolve(f.App, ref)
		if wantErr == nil || gotErr == nil || gotErr.Error() != wantErr.Error() || gotErr.Error() != "no visible memory" {
			t.Fatalf("resolve %s: hidden says %v, absent %s says %v", ref, gotErr, want, wantErr)
		}
		_, wantErr = b.Forget(context.Background(), f.App, want)
		_, gotErr = b.Forget(context.Background(), f.App, ref)
		if wantErr == nil || gotErr == nil || gotErr.Error() != wantErr.Error() {
			t.Fatalf("forget %s: hidden says %v, absent %s says %v", ref, gotErr, want, wantErr)
		}
	}
}

// A 4-character prefix shared by a visible and a hidden memory resolves to
// the visible one: the visibility filter comes before the ambiguity check.
func TestSharedPrefixResolvesToTheVisibleMemory(t *testing.T) {
	f := scopetest.New(t)
	b := f.Bind(t, "client")
	vis, hid := f.Units["ClientNote"], f.Units["OutsideNote"]
	if _, err := f.App.DB.Exec(`UPDATE units SET sid=? WHERE id=?`, vis.SID[:4]+"zz", hid.ID); err != nil {
		t.Fatal(err)
	}
	if vis.SID[:4]+"zz" == vis.SID {
		t.Skip("fixture sid collides with the chosen hidden sid")
	}
	got, err := b.Resolve(f.App, vis.SID[:4])
	if err != nil || got.SID != vis.SID {
		t.Fatalf("prefix %s: got %q err %v, want %s", vis.SID[:4], got.SID, err, vis.SID)
	}
	out, err := b.Forget(context.Background(), f.App, vis.SID[:4])
	if err != nil || out.ID != vis.SID {
		t.Fatalf("forget by prefix: %+v %v", out, err)
	}
	if strings.Contains(out.ID, "zz") {
		t.Fatal("answered with the hidden memory")
	}
}

// A prefix shared by two memories the view can see is named ambiguous, with
// a fix; the sentinel is what tells it from not-found.
func TestAmbiguousAmongVisibleIsNamed(t *testing.T) {
	f := scopetest.New(t)
	b := f.Bind(t, "client")
	a, c := f.Units["ClientNote"], f.Units["ClientHarness"]
	if _, err := f.App.DB.Exec(`UPDATE units SET sid=? WHERE id=?`, a.SID[:4]+"aa", a.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := f.App.DB.Exec(`UPDATE units SET sid=? WHERE id=?`, a.SID[:4]+"bb", c.ID); err != nil {
		t.Fatal(err)
	}
	_, err := b.Resolve(f.App, a.SID[:4])
	if err == nil || !strings.Contains(err.Error(), "ambiguous memory id") || !strings.Contains(err.Error(), "\nfix: hug mem search WORDS, then give more characters") || strings.Contains(err.Error(), "failed") {
		t.Fatalf("got: %v", err)
	}
	if got, err := b.Resolve(f.App, a.SID[:4]+"aa"); err != nil || got.ID != a.ID {
		t.Fatalf("the full sid must still resolve: %+v %v", got, err)
	}
}
