package team

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"strings"
	"time"
)

// ContinueEnv carries a run's state across the takeover (b5xz4c).
const ContinueEnv = "HUG_TEAM_CONTINUE"

// carry is what the next hug needs to go on where this run stopped: the
// start of the next session and the handover count.
type carry struct {
	Task      string `json:"task,omitempty"`
	Next      bool   `json:"next,omitempty"`
	Handover  bool   `json:"handover,omitempty"`
	Resume    string `json:"resume,omitempty"`
	ResumeMsg string `json:"resume_msg,omitempty"`
	HCTask    string `json:"hc_task,omitempty"`
	HCProg    string `json:"hc_progress,omitempty"`
	HCN       int    `json:"hc_n,omitempty"`
}

// TakeContinue reads and removes HUG_TEAM_CONTINUE: it is for this process
// only, never for the pig it starts.
func TakeContinue() *carry {
	v, ok := os.LookupEnv(ContinueEnv)
	if !ok {
		return nil
	}
	os.Unsetenv(ContinueEnv)
	var k carry
	if json.Unmarshal([]byte(v), &k) != nil {
		return nil
	}
	return &k
}

// apply puts the carried state on c and returns the handover count.
func (k *carry) apply(c *Config) handoverCount {
	c.Task, c.Next, c.Handover, c.Resume, c.ResumeMsg = k.Task, k.Next, k.Handover, k.Resume, k.ResumeMsg
	return handoverCount{task: k.HCTask, progress: k.HCProg, n: k.HCN}
}

var releaseRe = regexp.MustCompile(`^v\d+\.\d+\.\d+$`)

func (c Config) hugPath() string {
	if c.HugPath != "" {
		return c.HugPath
	}
	p, err := exec.LookPath("hug")
	if err != nil {
		return "hug"
	}
	return p
}

// probeHug asks the hug at path for its version: "hug VERSION".
func probeHug(path string, limit time.Duration) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), limit)
	defer cancel()
	out, err := exec.CommandContext(ctx, path, "version").Output()
	if ctx.Err() != nil {
		return "", fmt.Errorf("it did not answer hug version in %s", limit)
	}
	if err != nil {
		return "", err
	}
	f := strings.Fields(string(out))
	if len(f) < 2 || f[0] != "hug" {
		return "", fmt.Errorf("its version output is %q", strings.TrimSpace(string(out)))
	}
	return f[1], nil
}

// takeOver is called between two sessions, never in the middle of a turn
// (b5xz4c): when the installed hug is another version than this run, it
// replaces this process with it, same name, role, model and arguments. It
// returns true when the process was replaced (a Reexec that returns nil).
// Anything that stops it is said once and the run goes on as it is.
func (c *Config) takeOver(role string, hc *handoverCount, told map[string]bool) bool {
	// A hug that is no release (a local build under test) is not replaced.
	if c.Reexec == nil || !releaseRe.MatchString(c.Version) {
		return false
	}
	path := c.hugPath()
	probe := c.Probe
	if probe == nil {
		limit := c.ProbeLimit
		if limit == 0 {
			limit = 10 * time.Second
		}
		probe = func(p string) (string, error) { return probeHug(p, limit) }
	}
	ver, err := probe(path)
	if err == nil && ver == c.Version {
		return false
	}
	stay := func(why, fix string) bool {
		if !told[why] {
			told[why] = true
			fmt.Fprintf(c.Out, "hug team run: %s stays on %s: %s\nfix: %s\n", c.Name, c.Version, why, fix)
		}
		return false
	}
	if err != nil {
		return stay("the installed hug "+path+" cannot be used ("+err.Error()+")", "brew reinstall veridit/tap/hug, or restart this run by hand: hug team run "+role+" --name "+c.Name)
	}
	args := []string{"team", "run", role, "--name", c.Name, "--cwd", c.Cwd}
	if c.Model != "" {
		args = append(args, "--model", c.Model)
	}
	if c.Thinking != "" {
		args = append(args, "--thinking", c.Thinking)
	}
	if c.Pig != "" {
		args = append(args, "--pig", c.Pig)
	}
	k, _ := json.Marshal(carry{Task: c.Task, Next: c.Next, Handover: c.Handover, Resume: c.Resume, ResumeMsg: c.ResumeMsg, HCTask: hc.task, HCProg: hc.progress, HCN: hc.n})
	env := append(append([]string{}, c.Env...), ContinueEnv+"="+string(k))
	fmt.Fprintf(c.Out, "hug team run: %s moves from hug %s to the installed hug %s for its next session\n", c.Name, c.Version, ver)
	if err := c.Reexec(path, args, env); err != nil {
		return stay("could not start hug "+ver+" ("+err.Error()+")", "restart this run by hand: hug team run "+role+" --name "+c.Name)
	}
	return true
}
