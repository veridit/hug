package cli

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/veridit/hug/huginn/internal/task"
)

// f8gk0k check 1: the reverse edge is visible from the blocker. hug task
// show of a task that another depends on prints a dependent line.
func TestShowListsDependents(t *testing.T) {
	t.Parallel()
	a := app(t)
	blocker := execute(t, a, "new", "API", "--goal", "G", "--purpose", "P", "--principle", "Q", "--accept", "C")["task"].(Reply)["id"].(string)
	waiting := execute(t, a, "new", "Form", "--goal", "G", "--purpose", "P", "--principle", "Q", "--accept", "C")["task"].(Reply)["id"].(string)
	execute(t, a, "dep", waiting, "--add", blocker)

	ds := execute(t, a, "show", blocker)["task"].(Reply)["dependent_details"].([]task.DependencyDetail)
	if len(ds) != 1 || ds[0].ID != waiting || ds[0].Title != "Form" {
		t.Fatalf("dependent_details of the blocker: %+v", ds)
	}

	out := &bytes.Buffer{}
	a.Out = out
	if code := a.Run(context.Background(), []string{"show", blocker}); code != 0 {
		t.Fatalf("show: %d", code)
	}
	if want := "dependent: " + waiting + "  Form  [todo]  "; !strings.Contains(out.String(), want) {
		t.Fatalf("no %q in:\n%s", want, out)
	}
	if strings.Contains(out.String(), "dependency: ") {
		t.Fatalf("the blocker has no dependency line:\n%s", out)
	}

	// The waiting task shows its dependency, no dependent line.
	out.Reset()
	if code := a.Run(context.Background(), []string{"show", waiting}); code != 0 {
		t.Fatalf("show: %d", code)
	}
	if strings.Contains(out.String(), "dependent: ") || !strings.Contains(out.String(), "dependency: "+blocker) {
		t.Fatalf("waiting task:\n%s", out)
	}
	// An unrelated task has an empty list, not a missing key.
	other := execute(t, a, "new", "Solo", "--goal", "G", "--purpose", "P", "--principle", "Q", "--accept", "C")["task"].(Reply)["id"].(string)
	if ds := execute(t, a, "show", other)["task"].(Reply)["dependent_details"].([]task.DependencyDetail); len(ds) != 0 {
		t.Fatalf("solo: %+v", ds)
	}
}
