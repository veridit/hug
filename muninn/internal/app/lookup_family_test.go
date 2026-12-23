package app_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/veridit/hug/muninn/internal/app"
	"github.com/veridit/hug/muninn/internal/scopetest"
	"github.com/veridit/hug/muninn/internal/store"
)

func TestLookupErrorKeepsTheSentinel(t *testing.T) {
	err := app.LookupError("y2tx", store.ErrNotFound)
	if err.Error() != "no visible memory" || !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("got %q, Is=%v", err, errors.Is(err, store.ErrNotFound))
	}
}

func breakAliases(t *testing.T, f *scopetest.Fixture) {
	t.Helper()
	if _, err := f.App.DB.Exec(`ALTER TABLE unit_aliases RENAME TO unit_aliases_gone`); err != nil {
		t.Fatal(err)
	}
}

// Only not-found may be listed as "no visible memory a, b"; a broken store
// is returned as it is, naming the ref it failed on.
func TestForgetManyNamesStoreErrorNotHidden(t *testing.T) {
	f := scopetest.New(t)
	b := f.Bind(t, "client")
	breakAliases(t, f)
	_, err := b.ForgetMany(context.Background(), f.App, []string{"jcode:a", "jcode:b"})
	if err == nil || strings.Contains(err.Error(), "no visible memory") || !strings.Contains(err.Error(), "unit_aliases") || !strings.Contains(err.Error(), "jcode:a") {
		t.Fatalf("got: %v", err)
	}
	t.Logf("wrapped error: %v", err)
}

func TestRescopeNamesStoreError(t *testing.T) {
	f := scopetest.New(t)
	b := f.Bind(t, "client")
	breakAliases(t, f)
	for name, cross := range map[string]bool{"plain": false, "cross": true} {
		_, err := b.Rescope(context.Background(), f.App, "jcode:nothing", "client:acme", cross)
		if err == nil || strings.Contains(err.Error(), "no visible memory") || !strings.Contains(err.Error(), "unit_aliases") {
			t.Fatalf("rescope %s: %v", name, err)
		}
		_, err = b.RescopeBatch(context.Background(), f.App, []app.RescopeItem{{Ref: "jcode:nothing", Target: "client:acme"}}, cross, true)
		if err == nil || strings.Contains(err.Error(), "no visible memory") || !strings.Contains(err.Error(), "unit_aliases") {
			t.Fatalf("batch %s: %v", name, err)
		}
	}
}

// A memory this view cannot see reads as absent in rescope, whatever the
// target; only a visible one hears about --cross-client.
func TestRescopeHiddenDoesNotMentionTheCrossing(t *testing.T) {
	f := scopetest.New(t)
	b := f.Bind(t, "client")
	hidden, visible := f.Units["OutsideNote"], f.Units["ClientNote"]
	ctx := context.Background()
	_, absent := b.Rescope(ctx, f.App, "zzzzzz", "client:other", false)
	_, got := b.Rescope(ctx, f.App, hidden.SID, "client:other", false)
	if absent == nil || got == nil || got.Error() != absent.Error() || got.Error() != "no visible memory" {
		t.Fatalf("rescope: hidden says %v, absent says %v", got, absent)
	}
	_, got = b.Rescope(ctx, f.App, visible.SID, "client:other", false)
	if got == nil || !strings.Contains(got.Error(), "--cross-client") {
		t.Fatalf("a visible memory must get the hint: %v", got)
	}
	items := func(ref string) []app.RescopeItem { return []app.RescopeItem{{Ref: ref, Target: "client:other"}} }
	_, gotB := b.RescopeBatch(ctx, f.App, items(hidden.SID), false, true)
	_, absentB := b.RescopeBatch(ctx, f.App, items("zzzzzz"), false, true)
	if gotB == nil || absentB == nil || strings.Contains(gotB.Error(), "cross-client") || strings.ReplaceAll(gotB.Error(), hidden.SID, "X") != strings.ReplaceAll(absentB.Error(), "zzzzzz", "X") {
		t.Fatalf("batch: hidden says %v, absent says %v", gotB, absentB)
	}
	_, gotB = b.RescopeBatch(ctx, f.App, items(visible.SID), false, true)
	if gotB == nil || !strings.Contains(gotB.Error(), "--cross-client") {
		t.Fatalf("batch: a visible memory must get the hint: %v", gotB)
	}
}
