package app_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/veridit/hug/muninn/internal/app"
	"github.com/veridit/hug/muninn/internal/ingest"
	"github.com/veridit/hug/muninn/internal/scopetest"
)

// Another session changes a memory after the apply saved its bytes and before
// the apply moves it. The move works on the changed memory, so the rollback
// must not put the older saved bytes back over the change.
func TestCrabPlacementRollbackKeepsAChangeMadeBeforeTheMove(t *testing.T) {
	f := scopetest.New(t)
	f.Migrate(t)
	p := reviewedPlan(f.Units["OutsideNote"], f.Units["Shared"]) // Shared moves second
	shared := f.Units["Shared"].Key
	before := readFile(t, shared)
	stopped := errors.New("stopped after the second move")
	n := 0
	app.TidyHook = func(stage string) error {
		if stage != "placement-moved" {
			return nil
		}
		if n++; n == 1 {
			if _, ok, _, err := ingest.ReinforceFile(app.NativePath(), shared, "", time.Now()); err != nil || !ok {
				t.Errorf("reinforce in the hook: %v %v", ok, err)
			}
			return nil
		}
		return stopped
	}
	t.Cleanup(func() { app.TidyHook = func(string) error { return nil } })
	_, err := f.App.ApplyTidy(context.Background(), p, "", false)
	if !errors.Is(err, stopped) {
		t.Fatalf("apply: %v (hook ran %d times)", err, n)
	}
	if got := readFile(t, shared); got.Strength != before.Strength+1 {
		t.Fatalf("the other session's change was lost: strength %d, want %d", got.Strength, before.Strength+1)
	}
}
