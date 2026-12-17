package team

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"

	"github.com/veridit/hug/huginn/piginbox"
)

// MarkerPath is where the extension of member name's pig session leaves the
// restart marker (HUG_TEAM_RESTART).
func (c Config) MarkerPath() string {
	return filepath.Join(c.DataDir, "team", "restart", c.Name+".json")
}

// Run keeps a member working task after task in one terminal (snn616). It
// forks the role's base as a child of this process; when that pig ends and
// the extension has left the restart marker (the member ran hug task done),
// it forks again, fresh at the base's size, and the member takes the next
// task. A pig that ends without the marker is the person quitting: Run stops.
// The handover between two tasks is the first task's notes in hug.
func (c Config) Run(arg string) error {
	c, role, err := c.resolve(arg)
	if err != nil {
		return err
	}
	if c.Board == "" {
		return &Error{Problem: "hug team run serves one task board and " + c.Cwd + " is not in a git checkout", Fix: "hug team run " + role + " --name " + c.Name + " --cwd /path/to/your/git/repo"}
	}
	c.Restart = c.MarkerPath()
	os.Remove(c.Restart) // a marker from an earlier run is not this run's
	for {
		if err := c.Fork(role); err != nil {
			return err
		}
		r, ok := piginbox.TakeRestart(c.Restart)
		if !ok {
			return nil
		}
		fmt.Fprintf(c.Out, "hug team run: %s finished task %s; starting a fresh %s session from the base\n", c.Name, r.Task, role)
		c.Task, c.Next = "", true
	}
}

// childExec runs pig as a child with this terminal and waits, for Run. An
// interrupt that the terminal sends to the whole foreground group reaches pig
// (which handles it); hug waits for pig's own end. pig's exit status is not
// hug's error: whether to start again is the marker's to say.
func childExec(pig string, args []string, dir string, env []string) error {
	cmd := exec.Command(pig, args...)
	cmd.Dir, cmd.Env = dir, env
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, os.Interrupt)
	defer signal.Stop(sig)
	err := cmd.Run()
	var ee *exec.ExitError
	if errors.As(err, &ee) {
		return nil
	}
	return err
}
