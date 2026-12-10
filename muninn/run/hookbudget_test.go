package run

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"
)

// hookBudget is the time budget every test gives runHook. The tests judge what
// a hook says, never how fast it said it: a cold store open took over 10 s on
// a loaded Windows runner (CI run 48546418988, TestPigHookTellsUnnamedSession,
// 11.7 s; the same open took 0.8 s on the diagnostic run 48549343006), and a
// 10 s budget turned that into a red job with no defect (5kzcvf). A hook that
// really hangs ends at go test's own timeout instead of as a false red.
const hookBudget = 5 * time.Minute

// 5kzcvf: no test passes runHook a wall-clock literal. A budget measured in
// seconds measures the runner.
func TestHookTestsUseNoWallClockBudget(t *testing.T) {
	files, err := filepath.Glob("*_test.go")
	if err != nil || len(files) == 0 {
		t.Fatalf("no test files: %v", err)
	}
	literal := regexp.MustCompile(`runHook\([^)]*time\.(Second|Millisecond|Minute)|"--budget",\s*\([^)]*time\.(Second|Millisecond)`)
	for _, f := range files {
		raw, _ := os.ReadFile(f)
		for i, line := range strings.Split(string(raw), "\n") {
			if literal.MatchString(line) && !strings.Contains(line, "regexp.MustCompile") {
				t.Errorf("%s:%d gives the hook a wall-clock budget: %s\nfix: use hookBudget (hookbudget_test.go)", f, i+1, strings.TrimSpace(line))
			}
		}
	}
}

// 5kzcvf: tests give the hook hookBudget, so the production limit is covered
// without the wall clock, two ways. (1) The budget the harnesses get when they
// pass none is a stated value. (2) A budget that is spent before the hook
// starts makes it end with the deadline error, never run on: the limit is
// applied to the whole hook, as a fact of the context, not of the runner's speed.
func TestHookBudgetIsAppliedWithoutTheClock(t *testing.T) {
	if f := hookCmd().Flag("budget"); f == nil || f.DefValue != (8*time.Second).String() {
		t.Fatalf("hug mem hook --budget default = %v, want 8s", f)
	}
	for _, name := range []string{"pig", "claude"} {
		t.Run(name, func(t *testing.T) {
			memHome(t)
			cwd, _ := os.Getwd()
			r, w, _ := os.Pipe()
			w.WriteString(`{"session_id":"s-budget","prompt":"zebra","cwd":` + strconv.Quote(cwd) + `}`)
			w.Close()
			prev := os.Stdin
			os.Stdin = r
			defer func() { os.Stdin = prev }()
			var err error
			out, _ := captureSurface(t, func() error { err = runHook(name, time.Nanosecond); return err })
			if !errors.Is(err, context.DeadlineExceeded) {
				t.Fatalf("a spent budget: err = %v, want context.DeadlineExceeded (output %q)", err, out)
			}
		})
	}
}
