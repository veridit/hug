//go:build !race

package app_test

import (
	"context"
	"fmt"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/veridit/hug/muninn/internal/app"
	"github.com/veridit/hug/muninn/internal/ingest"
	"github.com/veridit/hug/muninn/internal/scopetest"
	"github.com/veridit/hug/muninn/internal/store"
)

// Eight candidates captured beside 20,000 units: the capture adds its
// eight memories and leaves the index alone (no eager reindex, which would
// grow with the store), and audits one run. Judged by what the capture did
// (5tnm5e), not by a wall-clock budget: it held "under 10 s" (0.5 s on
// the runners), which a busy runner can miss with nothing wrong. Its time
// is logged. Race-instrumented modernc SQLite makes the seed slow, so the
// test runs without -race; functional capture tests run with it.
func TestCaptureEightCandidatesOnTwentyThousandUnits(t *testing.T) {
	f := scopetest.New(t)
	source, _, _, err := f.App.DB.Source("jcode", f.Root+"/alpha/.jcode/memory/bulk.json")
	if err != nil {
		t.Fatal(err)
	}
	// One transaction for the seed (ce3dmq): 20000 autocommits took 116 s
	// of the windows runner's 162 s for this package (run 44155839304),
	// the timed capture 0.47 s. The pool has one connection, so BEGIN and
	// the upserts share it, as in store.migrateShortIDs.
	if _, err := f.App.DB.Exec(`BEGIN IMMEDIATE`); err != nil {
		t.Fatal(err)
	}
	for n := 0; n < 20000; n++ {
		_, err := f.App.DB.UpsertUnit(store.Unit{SourceID: source, Key: fmt.Sprintf("bulk-%d", n), ContentHash: fmt.Sprintf("bulk-hash-%d", n), Kind: "memory", Body: fmt.Sprintf("Synthetic quartz deployment catalog record %d.", n), Scope: "jcode@alpha", Active: true})
		if err != nil {
			t.Fatal(err)
		}
	}
	if _, err := f.App.DB.Exec(`COMMIT`); err != nil {
		t.Fatal(err)
	}
	var proposals []string
	for n := 0; n < 8; n++ {
		proposals = append(proposals, line("decision", "high", fmt.Sprintf("Quartz batch candidate %d requires its own synthetic checklist.", n), ""))
	}
	fakeCapture(t, f, strings.Join(proposals, "\n"))
	before, _ := ingest.LoadNative(app.NativePath())
	var unitsBefore int
	if err := f.App.DB.QueryRow(`SELECT count(*) FROM units`).Scan(&unitsBefore); err != nil {
		t.Fatal(err)
	}
	o := captureOpts("twenty-thousand")
	o.Trigger = "session_end"
	var stmts atomic.Int64
	store.StmtTrace = func(string) { stmts.Add(1) }
	start := time.Now()
	r, err := f.Bind(t, "alpha").Capture(context.Background(), f.App, o)
	elapsed := time.Since(start)
	store.StmtTrace = nil
	if err != nil || len(r.Actions) != 8 || r.Processed != 1 {
		t.Fatalf("report=%+v err=%v", r, err)
	}
	after, err := ingest.LoadNative(app.NativePath())
	if err != nil || len(after) != len(before)+8 {
		t.Fatalf("native count=%d err=%v", len(after), err)
	}
	var unitsAfter int
	if err := f.App.DB.QueryRow(`SELECT count(*) FROM units`).Scan(&unitsAfter); err != nil {
		t.Fatal(err)
	}
	if unitsAfter != unitsBefore || r.ReindexMS != 0 {
		t.Fatal("capture performed an eager reindex")
	}
	runs, err := f.App.AuditRuns(o.Session, time.Time{})
	if err != nil || len(runs) != 1 {
		t.Fatal(err)
	}
	if runs[0].CaptureTimings != r.CaptureTimings {
		t.Fatal("audit timing breakdown differs from report")
	}
	// The slowdown guard (4qczxw): work counted, never time. Today's capture
	// of 8 candidates beside 20,000 units issues 301 statements (go test -v
	// run, main 0511ae788, this test's log line "stmts="); the bound is about
	// 2x that. A capture that touches each unit with a statement issues at
	// least 20,000. The count was positive-controlled: zero means the trace
	// is not wired and the bound proves nothing.
	const maxStmts = 600
	if got := stmts.Load(); got == 0 {
		t.Fatal("StmtTrace saw no statements: the counter is not wired to the store")
	} else if got > maxStmts {
		t.Fatalf("capture issued %d store statements for 20000 units, bound %d: it does work per unit", got, maxStmts)
	}
	t.Logf("CAPTURE 20k: stmts=%d", stmts.Load())
	t.Logf("CAPTURE 20k: units=%d proposals=8 processed=1 native_added=8 elapsed=%s extract_ms=%d plan_ms=%d apply_ms=%d reindex_ms=%d", unitsBefore, elapsed, r.ExtractMS, r.PlanMS, r.ApplyMS, r.ReindexMS)
}
