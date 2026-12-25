package cli

import (
	"strings"
	"testing"
	"time"
)

// 1tym83 check 1: hug land with no id, and with no model, names --model
// and fixes with the caller's own model, or MODEL when it has none; never
// a fixed one.
func TestLandUsageNamesModel(t *testing.T) {
	t.Parallel()
	a := app(t)
	code, out := runText(a, "land")
	want := "fix: hug land ID [ID ...] --model test-model\n"
	if code != 2 || !strings.Contains(out, "--model") || !strings.HasSuffix(out, want) {
		t.Fatalf("no id: exit %d, want 2 naming --model and ending %q:\n%s", code, want, out)
	}
	a.Env["HUG_MODEL"] = ""
	code, out = runText(a, "land")
	if want = "fix: hug land ID [ID ...] --model MODEL\n"; code != 2 || !strings.HasSuffix(out, want) {
		t.Fatalf("no id, no model: exit %d, want ending %q:\n%s", code, want, out)
	}
	code, out = runText(a, "land", "k7m2qx", "p3rt9a")
	if want = "fix: hug land k7m2qx p3rt9a --model MODEL\n"; code != 2 || !strings.HasSuffix(out, want) || strings.Contains(out, "sonnet") {
		t.Fatalf("ids, no model: exit %d, want ending %q and no fixed model:\n%s", code, want, out)
	}
	if _, h := runText(a, "help", "land"); !strings.Contains(strings.SplitN(h, "\n", 3)[0]+strings.SplitN(h, "\n", 3)[1], "--model") {
		t.Fatalf("hug task help land: the usage line lacks --model:\n%s", h)
	}
}

// 1tym83 check 2: a wait of many looks says the run once, its status once,
// and 'still STATUS after Nm' once per ten minutes.
func TestLandCIWaitSaysOnlyChanges(t *testing.T) {
	t.Parallel()
	f := newLandFix(t, "")
	id, _ := f.task("Feature", "feature.txt", "feature\n")
	now := time.Date(2026, 12, 21, 10, 0, 0, 0, time.UTC)
	f.a.LandNow = func() time.Time { return now }
	f.onWait = func(int) { now = now.Add(30 * time.Second) }
	f.pending(701, 45) // 45 looks at a running run: 22m30s
	code, out := f.land(id)
	if code != 0 {
		t.Fatalf("land: exit %d\n%s", code, out)
	}
	if f.waits < 45 {
		t.Fatalf("the land waited %d times, want at least 45 (the test must wait through the run)", f.waits)
	}
	if n := strings.Count(out, "is in_progress"); n != 1 {
		t.Errorf("status in_progress said %d times, want once:\n%s", n, out)
	}
	if n := strings.Count(out, "waiting"); n > 3 {
		t.Errorf("%d lines say waiting, want no per-poll line:\n%s", n, out)
	}
	for _, want := range []string{"still in_progress after 10m", "still in_progress after 20m"} {
		if n := strings.Count(out, want); n != 1 {
			t.Errorf("%q said %d times, want once:\n%s", want, n, out)
		}
	}
	if n := strings.Count(out, "still in_progress"); n != 2 {
		t.Errorf("%d still lines in 22m30s, want 2:\n%s", n, out)
	}
}
