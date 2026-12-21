package run

import (
	"bytes"
	"context"
	"encoding/json"
	"os/exec"
	"strings"
	"testing"

	"github.com/veridit/hug/huginn/internal/cli"
	"github.com/veridit/hug/huginn/internal/team"
)

// pg9hn8: the classifier reads hug's own rows, so the fields it relies on are
// pinned here on a real board: a task waiting on a CI run says stage
// "waiting" and a wait whose text names the run and that is not met.
func TestTeamDoingRowsCarryTheFieldsTheClassifierReads(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("HUG_HOME", home+"/hug")
	for _, k := range []string{"GIT_AUTHOR_NAME", "GIT_COMMITTER_NAME"} {
		t.Setenv(k, "T")
	}
	for _, k := range []string{"GIT_AUTHOR_EMAIL", "GIT_COMMITTER_EMAIL"} {
		t.Setenv(k, "t@example.invalid")
	}
	dir := t.TempDir()
	for _, g := range [][]string{{"init", "-q"}, {"-c", "user.name=T", "-c", "user.email=t@example.invalid", "commit", "-q", "--allow-empty", "-m", "init"}} {
		if o, err := exec.Command("git", append([]string{"-C", dir}, g...)...).CombinedOutput(); err != nil {
			t.Fatalf("git %v: %s %v", g, o, err)
		}
	}
	var out bytes.Buffer
	do := func(args ...string) string {
		out.Reset()
		a := &cli.App{Cwd: dir, Out: &out, Err: &out, Env: map[string]string{"HUG_USER": "wren", "HUG_MODEL": "m"}}
		if code := a.Run(context.Background(), args); code != 0 {
			t.Fatalf("hug task %v: exit %d\n%s", args, code, out.String())
		}
		return out.String()
	}
	do("init")
	o := do("new", "Wait", "--goal", "g", "--purpose", "p", "--principle", "q", "--accept", "a", "--json")
	i := strings.Index(o, `"id":"`)
	if i < 0 {
		t.Fatalf("no id in %s", o)
	}
	id := o[i+6 : i+12]
	do("take", id, "--as", "wren", "--model", "m")
	row := func() (r struct {
		ID    string `json:"id"`
		Stage string `json:"stage"`
		Waits []struct {
			Text string `json:"text"`
			Met  bool   `json:"met"`
		} `json:"waits"`
	}) {
		rows, err := team.DoingRows("wren", dir)
		if err != nil {
			t.Fatal(err)
		}
		if err := json.Unmarshal([]byte(strings.TrimSpace(string(rows))), &r); err != nil {
			t.Fatalf("rows %q: %v", rows, err)
		}
		return r
	}
	if r := row(); r.ID != id || r.Stage != "active" {
		t.Fatalf("row %+v; want %s active", r, id)
	}
	do("wait", id, "--ci", "777", "--as", "wren")
	if r := row(); r.Stage != "waiting" || len(r.Waits) != 1 || r.Waits[0].Text != "ci run 777 finished" || r.Waits[0].Met {
		t.Fatalf("row %+v; want waiting, one unmet wait \"ci run 777 finished\"", r)
	}
}
