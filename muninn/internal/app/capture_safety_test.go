package app_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/veridit/hug/muninn/internal/scopetest"
)

func TestCaptureIgnoresOwnerReadView(t *testing.T) {
	f := scopetest.New(t)
	b := f.Bind(t, "alpha").View(true, nil)
	m := fakeCapture(t, f, line("fact", "high", "Quartz owner view remains permanently bound here.", ""))
	if _, err := b.Capture(context.Background(), f.App, captureOpts("owner-view")); err != nil {
		t.Fatal(err)
	}
	for _, foreign := range []string{"Matrix(Beta)", "Matrix(Client)", "Matrix(OtherClient)"} {
		if strings.Contains(m.input, foreign) {
			t.Fatal("owner view widened capture context")
		}
	}
}

func TestCaptureSessionCannotChangeClientBinding(t *testing.T) {
	f := scopetest.New(t)
	m := fakeCapture(t, f, line("fact", "high", "Quartz client policy remains durable for deployments.", ""))
	o := captureOpts("fixed-binding")
	b := f.Bind(t, "client")
	if _, err := b.Capture(context.Background(), f.App, o); err != nil {
		t.Fatal(err)
	}
	b = f.Bind(t, "alpha")
	_, err := b.Capture(context.Background(), f.App, o)
	if err == nil || !strings.Contains(err.Error(), "binding changed") || m.calls.Load() != 1 {
		t.Fatal("session crossed client binding")
	}
	t.Log("CAPTURE binding drift: previously captured client session refused under non-client binding before LLM request")
}

// The lease is held for a minute. A final observer whose deadline is 30 ms
// returns its deadline error with the fixture's lease still in place: it
// neither waited the lease out (that would end in a capture, no error) nor
// took it over. No elapsed time is compared (967881).
func TestCaptureFinalObserverWaitsForLeaseWithinBudget(t *testing.T) {
	f := scopetest.New(t)
	b := f.Bind(t, "alpha")
	m := fakeCapture(t, f, line("fact", "high", "Quartz final preference remains durable for deployments.", ""))
	_, err := f.App.DB.Exec(`INSERT INTO capture_lock(id,token,expires_ns) VALUES(1,'fixture',?)`, time.Now().Add(time.Minute).UnixNano())
	if err != nil {
		t.Fatal(err)
	}
	o := captureOpts("final-lease")
	o.Periodic = true
	r, err := b.Capture(context.Background(), f.App, o)
	if err != nil || !strings.Contains(r.Skipped, "already running") || m.calls.Load() != 0 {
		t.Fatal("periodic lease skip failed")
	}
	o.Periodic = false
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Millisecond)
	defer cancel()
	_, err = b.Capture(ctx, f.App, o)
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("final observer under a 30 ms deadline returned %v, want its deadline error", err)
	}
	var token string
	if err := f.App.DB.QueryRow(`SELECT token FROM capture_lock WHERE id=1`).Scan(&token); err != nil || token != "fixture" {
		t.Fatalf("the lease after the final observer gave up: token %q err %v, want the fixture's", token, err)
	}
	if m.calls.Load() != 0 {
		t.Fatalf("final observer extracted %d times under a lease it did not hold", m.calls.Load())
	}
	f.App.DB.Exec(`DELETE FROM capture_lock`)
	r, err = b.Capture(context.Background(), f.App, o)
	if err != nil || len(r.Actions) != 1 || m.calls.Load() != 1 {
		t.Fatal("final flush after lease failed")
	}
	t.Log("CAPTURE final lease: periodic observer skips busy lease; final observer waits only within deadline and flushes after lease release")
}
