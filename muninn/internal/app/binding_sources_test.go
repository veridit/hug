package app_test

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/veridit/hug/muninn/internal/app"
	"github.com/veridit/hug/muninn/internal/scopetest"
	"github.com/veridit/hug/muninn/internal/store"
)

// bkeg94: a hook on a store with one file per memory has 30,000 native sources.
// The binding must not carry one entry, or one id in its SQL, for each of them.
func TestBindingDoesNotListEveryNativeSource(t *testing.T) {
	f := scopetest.New(t)
	before := f.App.Bound("", f.ClientCwd)
	w0, _ := before.SQL("scope", "source_id")
	for i := 0; i < 300; i++ {
		if _, _, _, err := f.App.DB.Source("native", filepath.Join(f.Root, "mem", fmt.Sprintf("m%03d.md", i))); err != nil {
			t.Fatal(err)
		}
	}
	after := f.App.Bound("", f.ClientCwd)
	w1, _ := after.SQL("scope", "source_id")
	if len(w1) > len(w0)+40 {
		t.Fatalf("300 native sources grew the SQL from %d to %d bytes: %.120s", len(w0), len(w1), w1)
	}
}

// A source registered after Bound stays invisible (fail closed) until Refresh,
// for a native and for a non-native source alike; a native source that was
// there at Bound is visible without being listed.
func TestBindingSourceAddedBetweenBoundAndRefresh(t *testing.T) {
	f := scopetest.New(t)
	b := f.App.Bound("", f.ClientCwd)
	mk := func(kind, name string) store.Unit {
		p := filepath.Join(f.Root, name)
		if err := os.WriteFile(p, []byte("{}"), 0600); err != nil {
			t.Fatal(err)
		}
		src, _, _, err := f.App.DB.Source(kind, p)
		if err != nil {
			t.Fatal(err)
		}
		id, err := f.App.DB.UpsertUnit(store.Unit{SourceID: src, Key: "k_" + name, Origin: "o_" + name, Scope: "client:acme", Body: "late " + name, ContentHash: "h_" + name, Kind: "memory", Active: true})
		if err != nil {
			t.Fatal(err)
		}
		u, err := f.App.DB.GetUnit(id)
		if err != nil {
			t.Fatal(err)
		}
		return u
	}
	native := mk("native", "late-native.md")
	other := mk("jcode", "late-jcode.json")
	for name, u := range map[string]store.Unit{"native": native, "jcode": other} {
		if _, ok := b.Present(u); ok {
			t.Errorf("%s source added after Bound was shown before Refresh", name)
		}
	}
	// The SQL form of the same policy agrees.
	inSQL := func(b app.Binding, u store.Unit) bool {
		where, args := b.SQL("scope", "source_id")
		var n int
		if err := f.App.DB.QueryRow("SELECT COUNT(*) FROM units WHERE id=? AND "+where, append([]any{u.ID}, args...)...).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n > 0
	}
	if inSQL(b, native) || inSQL(b, other) {
		t.Error("SQL shows a source added after Bound")
	}
	b = b.Refresh(f.App)
	if !inSQL(b, native) {
		t.Error("SQL hides a native source after Refresh")
	}
	if _, ok := b.Present(native); !ok {
		t.Error("native source is not shown after Refresh")
	}
	// A jcode file with no client marker above it has no provenance: a client
	// binding never shows it, before or after Refresh.
	if _, ok := b.Present(other); ok {
		t.Error("unmarked jcode source is shown to a client binding after Refresh")
	}
	// A native source that was there at Bound is shown by the same snapshot.
	again := f.App.Bound("", f.ClientCwd)
	if _, ok := again.Present(native); !ok {
		t.Error("native source known at Bound is not shown")
	}
}
