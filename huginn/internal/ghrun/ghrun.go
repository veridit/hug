// Package ghrun reads one GitHub Actions run through the gh CLI. hug task
// wait --ci (internal/team) and hug land (internal/cli) both ask it, so a
// run is read one way (tcarja).
package ghrun

import (
	"context"
	"encoding/json"
	"os/exec"
	"strings"
	"time"
)

// Job is one job of a run; Conclusion is "" while it has not finished.
type Job struct {
	DatabaseID int64  `json:"databaseId"`
	Name       string `json:"name"`
	Status     string `json:"status"`
	Conclusion string `json:"conclusion"`
	Steps      []Step `json:"steps"`
}

// Step is one step of a job; a job GitHub never gave a runner has none.
type Step struct {
	Name       string `json:"name"`
	Status     string `json:"status"`
	Conclusion string `json:"conclusion"`
}

// Run is gh run view RUN --json status,conclusion,headSha,updatedAt,jobs.
type Run struct {
	Status     string    `json:"status"`
	Conclusion string    `json:"conclusion"`
	HeadSha    string    `json:"headSha"`
	UpdatedAt  time.Time `json:"updatedAt"`
	Jobs       []Job     `json:"jobs"`
}

// Timeout bounds one gh call (a var for the test of its wording).
var Timeout = 20 * time.Second

func bin(gh string) string {
	if gh == "" {
		return "gh"
	}
	return gh
}

// Output runs gh ARGS in dir and returns stdout; an error is what gh said.
func Output(ctx context.Context, gh, dir string, args ...string) ([]byte, error) {
	return OutputWithin(ctx, gh, dir, Timeout, args...)
}

// OutputWithin is Output with its own limit: a call that moves files (gh run
// download) needs longer than a query (g5rw1v).
func OutputWithin(ctx context.Context, gh, dir string, limit time.Duration, args ...string) ([]byte, error) {
	parent := ctx
	ctx, cancel := context.WithTimeout(ctx, limit)
	defer cancel()
	cmd := exec.CommandContext(ctx, bin(gh), args...)
	cmd.Dir = dir
	out, err := cmd.Output()
	if err != nil {
		what := err.Error()
		if parent.Err() == nil && ctx.Err() == context.DeadlineExceeded {
			// gh was killed at the deadline: a timed-out call, which is a
			// network error to retry (6rb08b), not a bare 'signal: killed'.
			what = "gh " + strings.Join(args, " ") + ": timed out after " + limit.String()
		}
		if ee, ok := err.(*exec.ExitError); ok && strings.TrimSpace(string(ee.Stderr)) != "" {
			what = strings.TrimSpace(string(ee.Stderr))
		}
		return nil, &Error{What: what}
	}
	return out, nil
}

// Error is what gh said when it could not answer.
type Error struct{ What string }

func (e *Error) Error() string { return e.What }

// View reads run: an Error when gh could not say (absent, offline, a wrong
// id), or an answer hug cannot read.
func View(ctx context.Context, gh, dir, run string) (Run, error) {
	out, err := Output(ctx, gh, dir, "run", "view", run, "--json", "status,conclusion,headSha,updatedAt,jobs")
	if err != nil {
		return Run{}, err
	}
	var r Run
	if json.Unmarshal(out, &r) != nil || r.Status == "" {
		return Run{}, &Error{What: "gh run view " + run + " answered nothing hug can read"}
	}
	return r, nil
}

// Finished says whether the run has completed.
func (r Run) Finished() bool { return r.Status == "completed" }

// Failed lists the jobs that did not succeed, as NAME=conclusion.
func (r Run) Failed() []string {
	var bad []string
	for _, j := range r.Jobs {
		if j.Conclusion != "success" {
			c := j.Conclusion
			if c == "" {
				c = "pending"
			}
			bad = append(bad, j.Name+"="+c)
		}
	}
	return bad
}

// Green: finished, concluded success, at least one job, every job success.
func (r Run) Green() bool {
	return r.Finished() && r.Conclusion == "success" && len(r.Jobs) > 0 && len(r.Failed()) == 0
}
