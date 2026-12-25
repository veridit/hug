package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// 10485m: hug land cancels the task's superseded CI runs once ci/ID-land is
// pushed, and retries once a land run that GitHub never gave a runner. All
// against the fake gh of land_tcarja_test.go.

func (f *landFix) write(name, s string) {
	f.t.Helper()
	if err := os.WriteFile(filepath.Join(f.fake, name), []byte(s), 0o644); err != nil {
		f.t.Fatal(err)
	}
}

func count(s, sub string) int { return strings.Count(s, sub) }

// viewNoRunner: macos job 9001 cancelled, no step ran (GitHub gave it no runner).
const viewNoRunner = `{"status":"completed","conclusion":"failure","headSha":"@SHA@","jobs":[` +
	`{"databaseId":9000,"name":"lint","status":"completed","conclusion":"success","steps":[{"name":"Run lint","status":"completed","conclusion":"success","number":1}]},` +
	`{"databaseId":9001,"name":"test (macos 3/3)","status":"completed","conclusion":"cancelled","steps":[]}]}`

const notAcquired = `[{"annotation_level":"failure","message":"The job was not acquired by Runner of type hosted even after multiple attempts","title":null}]`

const viewGreen2 = `{"status":"completed","conclusion":"success","headSha":"@SHA@","jobs":[` +
	`{"databaseId":9000,"name":"lint","status":"completed","conclusion":"success","steps":[{"name":"Run lint","status":"completed","conclusion":"success","number":1}]},` +
	`{"databaseId":9001,"name":"test (macos 3/3)","status":"completed","conclusion":"success","steps":[{"name":"Run tests","status":"completed","conclusion":"success","number":1}]}]}`

// Check 2: after ci/ID-land is pushed, the queued and in-progress runs of
// ci/ID are cancelled, one line each; a finished run, and runs of other
// branches, are not touched.
func TestLandCancelsSupersededCIRunsOfTheTask(t *testing.T) {
	t.Parallel()
	f := newLandFix(t, "")
	id, _ := f.task("Feature", "feature.txt", "feature\n")
	f.write("runs-ci_"+id+".json", `[{"databaseId":555,"status":"in_progress"},{"databaseId":556,"status":"queued"},{"databaseId":557,"status":"completed"}]`)
	f.write("runs-ci_"+id+"-land.json", `[{"databaseId":558,"status":"queued"}]`)
	code, out := f.land(id)
	if code != 0 {
		t.Fatalf("land: exit %d\n%s", code, out)
	}
	calls := f.calls()
	for _, run := range []string{"555", "556"} {
		if count(calls, "run cancel "+run+"\n") != 1 {
			t.Errorf("gh run cancel %s not called once:\n%s", run, calls)
		}
		line := "cancelled CI run " + run + " on ci/" + id + " (superseded by the land run)"
		if count(out, line) != 1 {
			t.Errorf("output lacks one line %q:\n%s", line, out)
		}
	}
	for _, run := range []string{"557", "558"} {
		if strings.Contains(calls, "run cancel "+run) {
			t.Errorf("run %s was cancelled; only queued or in-progress runs of ci/%s are:\n%s", run, id, calls)
		}
	}
	// Order: the cancel comes after ci/ID-land is on origin.
	b, _ := os.ReadFile(filepath.Join(f.fake, "cancel-saw"))
	if got := count(string(b), "refs/heads/ci/"+id+"-land"); got != 2 {
		t.Errorf("at each cancel ci/%s-land was on origin %d times in total, want 2 (one per cancel):\n%s", id, got, b)
	}
}

// With nothing queued on ci/ID, the land says nothing about cancelling.
func TestLandWithoutSupersededRunsCancelsNothing(t *testing.T) {
	t.Parallel()
	f := newLandFix(t, "")
	id, _ := f.task("Feature", "feature.txt", "feature\n")
	code, out := f.land(id)
	if code != 0 {
		t.Fatalf("land: exit %d\n%s", code, out)
	}
	if strings.Contains(f.calls(), "run cancel") || strings.Contains(out, "cancelled CI run") {
		t.Fatalf("something was cancelled:\n%s\n%s", f.calls(), out)
	}
}

// Check 3: a land run whose only non-green job was cancelled with 'not
// acquired by Runner' and no steps run is said so and the failed jobs rerun;
// the rerun's look is the verdict.
func TestLandRerunsOnceWhenGitHubGaveNoRunner(t *testing.T) {
	t.Parallel()
	f := newLandFix(t, "")
	id, _ := f.task("Feature", "feature.txt", "feature\n")
	f.setView(viewNoRunner)
	f.write("view-rerun.json", viewGreen2)
	f.write("annotations-9001.json", notAcquired)
	code, out := f.land(id)
	if code != 0 {
		t.Fatalf("land: exit %d\n%s", code, out)
	}
	if !strings.Contains(out, "not acquired by Runner") || !strings.Contains(out, "test (macos 3/3)") || !strings.Contains(out, "(1 of 3)") {
		t.Errorf("output does not say GitHub gave the job no runner, rerun 1 of 3:\n%s", out)
	}
	if n := count(f.calls(), "run rerun 701 --failed\n"); n != 1 {
		t.Errorf("gh run rerun 701 --failed called %d times, want 1:\n%s", n, f.calls())
	}
	if !strings.Contains(out, "CI run 701: 2/2 jobs success") {
		t.Errorf("the rerun's green verdict is not reported:\n%s", out)
	}
}

// crab 11:45: up to 3 reruns, one line each. Three runner-less looks then a
// green one lands.
func TestLandRerunsUpToThreeTimes(t *testing.T) {
	t.Parallel()
	f := newLandFix(t, "")
	id, _ := f.task("Feature", "feature.txt", "feature\n")
	f.setView(viewNoRunner)
	f.write("view-rerun-1.json", viewNoRunner)
	f.write("view-rerun-2.json", viewNoRunner)
	f.write("view-rerun-3.json", viewGreen2)
	f.write("annotations-9001.json", notAcquired)
	code, out := f.land(id)
	if code != 0 {
		t.Fatalf("land: exit %d\n%s", code, out)
	}
	if n := count(f.calls(), "run rerun 701 --failed\n"); n != 3 {
		t.Errorf("rerun called %d times, want 3:\n%s", n, f.calls())
	}
	for _, k := range []string{"(1 of 3)", "(2 of 3)", "(3 of 3)"} {
		if count(out, k) != 1 {
			t.Errorf("want one line with %s:\n%s", k, out)
		}
	}
}

// A fourth runner-less look stops, naming GitHub capacity; three reruns only.
func TestLandNoRunnerAfterThreeRerunsStopsNamingCapacity(t *testing.T) {
	t.Parallel()
	f := newLandFix(t, "")
	id, _ := f.task("Feature", "feature.txt", "feature\n")
	before := f.mainSHA()
	f.setView(viewNoRunner)
	f.write("view-rerun.json", viewNoRunner)
	f.write("annotations-9001.json", notAcquired)
	code, out := f.land(id)
	if code == 0 {
		t.Fatalf("land passed on four runner-less runs:\n%s", out)
	}
	if !strings.Contains(out, "GitHub capacity") || !strings.Contains(out, "fix: ") {
		t.Errorf("no GitHub capacity or fix line:\n%s", out)
	}
	if n := count(f.calls(), "run rerun"); n != 3 {
		t.Errorf("rerun called %d times, want exactly 3:\n%s", n, f.calls())
	}
	if f.mainSHA() != before {
		t.Error("main moved")
	}
}

// Only that cause is retried: a cancelled job that ran steps, a cancelled
// job with another annotation, and a mix with a failed job are all red, no rerun.
func TestLandOtherRedRunsAreNeverRerun(t *testing.T) {
	t.Parallel()
	cases := map[string]struct{ view, ann string }{
		"steps ran":         {strings.Replace(viewNoRunner, `"conclusion":"cancelled","steps":[]`, `"conclusion":"cancelled","steps":[{"name":"Run tests","status":"completed","conclusion":"cancelled","number":1}]`, 1), notAcquired},
		"other annotation":  {viewNoRunner, `[{"annotation_level":"failure","message":"The operation was canceled."}]`},
		"no annotation":     {viewNoRunner, `[]`},
		"also a failed job": {strings.Replace(viewNoRunner, `"databaseId":9000,"name":"lint","status":"completed","conclusion":"success","steps":[{"name":"Run lint","status":"completed","conclusion":"success","number":1}]`, `"databaseId":9000,"name":"lint","status":"completed","conclusion":"failure","steps":[]`, 1), notAcquired},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			f := newLandFix(t, "")
			id, _ := f.task("Feature", "feature.txt", "feature\n")
			before := f.mainSHA()
			f.setView(c.view)
			f.write("view-rerun.json", viewGreen2)
			f.write("annotations-9001.json", c.ann)
			f.write("annotations-9000.json", c.ann)
			code, out := f.land(id)
			if code == 0 || !strings.Contains(out, "is red") {
				t.Fatalf("want a red stop, exit %d\n%s", code, out)
			}
			if strings.Contains(f.calls(), "rerun") {
				t.Errorf("gh was asked to rerun:\n%s", f.calls())
			}
			if f.mainSHA() != before {
				t.Error("main moved")
			}
		})
	}
}

// viewReal is the shape of run 50914853441 (crab's AMEND): two macOS shards
// cancelled with no step, the other shards green, and test-shards, which
// needs the shards and runs always(), failed with 12 steps because the lost
// shards' artifacts are missing.
const viewReal = `{"status":"completed","conclusion":"failure","headSha":"@SHA@","jobs":[` +
	`{"databaseId":157168742000,"name":"secrets","status":"completed","conclusion":"success","steps":[{"name":"Set up job","status":"completed","conclusion":"success","number":1}]},` +
	`{"databaseId":157168742563,"name":"test (macos 1/3)","status":"completed","conclusion":"cancelled","steps":[]},` +
	`{"databaseId":157168742631,"name":"test (macos 3/3)","status":"completed","conclusion":"cancelled","steps":[]},` +
	`{"databaseId":157168742700,"name":"test (macos 2/3)","status":"completed","conclusion":"success","steps":[{"name":"Run tests","status":"completed","conclusion":"success","number":1}]},` +
	`{"databaseId":157182412630,"name":"test-shards","status":"completed","conclusion":"failure","steps":[{"name":"Set up job","status":"completed","conclusion":"success","number":1},{"name":"Each unit ran in exactly one shard","status":"completed","conclusion":"failure","number":9}]},` +
	`{"databaseId":157182412700,"name":"bench","status":"completed","conclusion":"success","steps":[{"name":"Benchmarks","status":"completed","conclusion":"success","number":1}]}]}`

func (f *landFix) realAnnotations() {
	f.write("annotations-157168742563.json", notAcquired)
	f.write("annotations-157168742631.json", notAcquired)
}

// AMEND: the real red has test-shards=failure downstream of the lost shards;
// the needs graph of the workflow explains it, so the land reruns.
func TestLandRerunsWhenOnlyDownstreamOfLostJobsFailed(t *testing.T) {
	t.Parallel()
	f := newLandFix(t, "")
	id, _ := f.task("Feature", "feature.txt", "feature\n")
	f.setView(viewReal)
	f.write("view-rerun.json", viewGreen2)
	f.realAnnotations()
	code, out := f.land(id)
	if code != 0 {
		t.Fatalf("land: exit %d\n%s", code, out)
	}
	if n := count(f.calls(), "run rerun 701 --failed\n"); n != 1 {
		t.Errorf("gh run rerun 701 --failed called %d times, want 1:\n%s", n, f.calls())
	}
	if !strings.Contains(out, "test (macos 1/3), test (macos 3/3)") || !strings.Contains(out, "test-shards") {
		t.Errorf("output names neither the lost jobs nor the job downstream of them:\n%s", out)
	}
}

// A failure that is not downstream of a lost job is a defect: bench needs
// only secrets, so its failure beside the lost shards is red, no rerun.
func TestLandFailureOutsideTheNeedsGraphOfLostJobsIsRed(t *testing.T) {
	t.Parallel()
	f := newLandFix(t, "")
	id, _ := f.task("Feature", "feature.txt", "feature\n")
	before := f.mainSHA()
	f.setView(strings.Replace(viewReal, `"name":"bench","status":"completed","conclusion":"success"`, `"name":"bench","status":"completed","conclusion":"failure"`, 1))
	f.write("view-rerun.json", viewGreen2)
	f.realAnnotations()
	code, out := f.land(id)
	if code == 0 || !strings.Contains(out, "is red") || !strings.Contains(out, "bench=failure") {
		t.Fatalf("want a red stop naming bench, exit %d\n%s", code, out)
	}
	if strings.Contains(f.calls(), "rerun") {
		t.Errorf("gh was asked to rerun:\n%s", f.calls())
	}
	if f.mainSHA() != before {
		t.Error("main moved")
	}
}

// The same graph with no lost job at all (test-shards red alone) is a defect.
func TestLandDownstreamFailureWithoutLostJobIsRed(t *testing.T) {
	t.Parallel()
	f := newLandFix(t, "")
	id, _ := f.task("Feature", "feature.txt", "feature\n")
	f.setView(strings.NewReplacer(
		`"name":"test (macos 1/3)","status":"completed","conclusion":"cancelled","steps":[]`, `"name":"test (macos 1/3)","status":"completed","conclusion":"success","steps":[{"name":"Run tests","status":"completed","conclusion":"success","number":1}]`,
		`"name":"test (macos 3/3)","status":"completed","conclusion":"cancelled","steps":[]`, `"name":"test (macos 3/3)","status":"completed","conclusion":"success","steps":[{"name":"Run tests","status":"completed","conclusion":"success","number":1}]`).Replace(viewReal))
	f.realAnnotations()
	code, out := f.land(id)
	if code == 0 || !strings.Contains(out, "test-shards=failure") {
		t.Fatalf("want a red stop naming test-shards, exit %d\n%s", code, out)
	}
	if strings.Contains(f.calls(), "rerun") {
		t.Errorf("gh was asked to rerun:\n%s", f.calls())
	}
}
