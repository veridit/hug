package run

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/veridit/hug/huginn/internal/cli"
	"github.com/veridit/hug/huginn/internal/team"
	"github.com/veridit/hug/internal/cond"
)

func init() {
	// 9dks0z: hug team run tells the coordinator in-process, as the member.
	team.Tell = func(name, dir, text string) error {
		_, err := msgEnv().SendAsMember(name, dir, "board@coordinator", text)
		return err
	}
}

// teamApp is hug as member name in folder dir, for the commands hug team run
// runs for the member (h31csj).
func teamApp(name, dir string, out *bytes.Buffer) *cli.App {
	return &cli.App{Cwd: dir, Out: out, Err: out, Version: Version, Env: map[string]string{"HUG_USER": name}}
}

func init() {
	// h31csj: the member's tasks waiting on a CI run (hug task wait ID --ci RUN).
	team.CIWaits = func(name, dir string) ([]team.CIWait, error) {
		var out bytes.Buffer
		if code := teamApp(name, dir, &out).Run(context.Background(), []string{"ls", "--state", "doing", "--mine", "--as", name, "--jsonl"}); code != 0 {
			return nil, fmt.Errorf("hug task ls: exit %d: %s", code, strings.TrimSpace(out.String()))
		}
		var waits []team.CIWait
		for _, line := range strings.Split(out.String(), "\n") {
			var t struct {
				ID    string `json:"id"`
				Stage string `json:"stage"`
				Waits []struct {
					Text string `json:"text"`
				} `json:"waits"`
			}
			if json.Unmarshal([]byte(line), &t) != nil || t.ID == "" || t.Stage != "waiting" {
				continue
			}
			for _, w := range t.Waits {
				if c, err := cond.Parse(w.Text); err == nil && c.Kind == cond.CI {
					waits = append(waits, team.CIWait{Task: t.ID, Run: c.Ref})
				}
			}
		}
		return waits, nil
	}
	// The wake ends the wait as hug task resume does, then the member's
	// session hears it from "ci" (harness team: hug speaking, not a person).
	team.CIWake = func(name, dir string, w team.CIWait, text string) error {
		var out bytes.Buffer
		if code := teamApp(name, dir, &out).Run(context.Background(), []string{"resume", w.Task}); code != 0 {
			return fmt.Errorf("hug task resume %s: exit %d: %s", w.Task, code, strings.TrimSpace(out.String()))
		}
		_, err := msgEnv().SendAsMember("ci", dir, name, text)
		return err
	}
}

// TeamMain is hug team (2sc95z): args are those after "team".
func TeamMain(args []string, version string) int {
	return team.Main(args, version, os.Stdout, os.Stderr)
}
