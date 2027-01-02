package team

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"time"

	"github.com/veridit/hug/internal/flock"
	"github.com/veridit/hug/internal/shellquote"
)

// zrym8c: hug team run in a terminal starts its member inside hug's own tmux
// server (tmux -L hug, hug's own config, never the user's) and attaches this
// window to it. Closing the window stops nobody; hug team run NAME opens the
// member again; Ctrl+Q (a setting) brings the window back to the shell. The
// member's run is today's Run, in a pane of that server.

// HostLabel is the -L label of hug's own tmux server; HUG_TEAM_HOST_LABEL
// (tests) names another.
const HostLabel = "hug"

// DetachKey is the tmux key name that leaves the member running and returns
// to the shell; HUG_TEAM_DETACH_KEY sets another.
const DetachKey = "C-q"

var plainRe = regexp.MustCompile(`^[A-Za-z0-9_./+-]+$`)

var keyRe = regexp.MustCompile(`^[A-Za-z0-9_-]+$`)

// hostable says whether hug team run hosts the member in hug's own tmux
// server: tmux is on PATH, this is not Windows, stdin and stdout are a
// terminal, and the run is in no tmux pane at all (tmuxEnv is $TMUX). A run
// in another server's pane stays there (crab starts members with tmux -L
// team); a run in hug's own pane (hugSocket is its label) is the hosted run
// itself. Both run as today.
func hostable(goos string, tmuxOnPath, terminal bool, tmuxEnv, hugSocket string) bool {
	return goos != "windows" && tmuxOnPath && terminal && tmuxEnv == ""
}

// hostConf is the config file of hug's server. It starts by dropping every
// root binding so that a changed key leaves no old one behind when the file
// is sourced into a running server.
func hostConf(key, tmuxBin, label string) string {
	// A run that fails while the window is on it leaves a dead pane (remain-on-exit
	// failed keeps its last screen), and the window would stay on "Pane is dead"
	// until a key: this hook detaches the session's clients, and attach then
	// shows the screen and returns the status. run-shell with the full path of
	// tmux is the form that works in 3.6b; detach-client -s "#{session_name}"
	// without it does not.
	died := ""
	if plainRe.MatchString(tmuxBin) && plainRe.MatchString(label) { // no quoting to get wrong
		died = "set-hook -g pane-died 'run-shell \"" + tmuxBin + " -L " + label + " detach-client -s #{session_name}\"'\n" +
			// The run may die after hug team run looked and before its client is
			// there: pane-died then found no client. A client that attaches to a
			// dead pane is let go of the same way (wavzj5).
			"set-hook -g client-attached[1] 'if-shell -F \"#{pane_dead}\" \"run-shell \\\"" + tmuxBin + " -L " + label + " detach-client -s #{session_name}\\\"\"'\n"
	}
	return "# hug team run's tmux server (zrym8c); hug writes this file again on every start.\n" +
		"unbind-key -a -T root\n" +
		"set -g status off\nset -g prefix None\nset -g mouse off\nset -g escape-time 0\n" +
		"set -g extended-keys always\nset -g extended-keys-format csi-u\n" +
		"set -g terminal-features '*:extkeys:RGB:focus:clipboard'\nset -g window-size latest\n" +
		"set -g remain-on-exit on\nset -g default-shell /bin/sh\n" +
		"bind -n " + key + " detach-client\n" + died
}

func (c Config) hostLabel() string {
	if c.HostLabel != "" {
		return c.HostLabel
	}
	return HostLabel
}

func (c Config) detachKey() string {
	if c.DetachKey != "" {
		return c.DetachKey
	}
	return DetachKey
}

func socketIsHugs(socket, label string) bool { return socket != "" && filepath.Base(socket) == label }

// hostDisabled is the tests' seam: a test of Main that fakes a terminal must not
// start a tmux server. The host tests start the test binary as hug, and there it is false.
var hostDisabled bool

// hostRun is the hosted half of hug team run. done says this process has
// handled the run (attached, and code is its exit status); not done, the
// caller runs the member in this window as before.
func (c Config) hostRun(role string, errOut io.Writer) (code int, done bool) {
	if hostDisabled {
		return 0, false
	}
	label := c.hostLabel()
	tmuxBin, lookErr := exec.LookPath("tmux")
	// A member that already runs in hug's server is opened, not started twice.
	name := c.Name
	if rc, _, err := c.resolve(role); err == nil && rc.Name != "" {
		name = rc.Name
	}
	// A running member is found by the name given, whether or not the roster
	// knows it: the argument may be the name of a member hug picked.
	for _, n := range []string{name, role} {
		if n == "" || !nameRe.MatchString(n) || lookErr != nil {
			continue
		}
		// Opening a member is asked of a person: with no terminal it is today's answer.
		// Not this run itself: a takeover keeps the pid and its live file (5fmygc).
		if mine, _ := c.liveOf(n); mine != nil && mine.Pid != os.Getpid() && mine.Pane != "" && socketIsHugs(mine.Socket, label) && pidAlive(mine.Pid) && isTerminal() {
			fmt.Fprintf(c.Out, "hug team run: %s is running; opening it (%s brings you back, and it keeps running)\n", n, keyWords(c.detachKey()))
			code, _ = c.attach(tmuxBin, label, mine.Pane, n)
			return code, true
		}
	}
	// A member that runs elsewhere is not started a second time (skc0rw).
	if code, refused := c.refuseTwin(role, errOut); refused {
		return code, true
	}
	// What Run refuses before it starts anything is said by Run in this window,
	// in full: no server and no environment file are made for it.
	if _, _, err := c.resolve(role); err != nil {
		return 0, false
	}
	if c.Pig == "" {
		return 0, false
	}
	if fi, err := os.Stat(c.Cwd); err != nil || !fi.IsDir() {
		return 0, false
	}
	if !hostable(runtime.GOOS, lookErr == nil, isTerminal(), os.Getenv("TMUX"), label) {
		switch {
		case runtime.GOOS == "windows" || !isTerminal():
		case os.Getenv("TMUX") != "":
			// in a tmux pane: its own window, as today; the pane's owner keeps it
		case lookErr != nil:
			fmt.Fprintln(c.Out, "hug team run: tmux is not installed, so the member runs in this window and ends with it (brew install tmux, or apt install tmux, lets it survive a closed window)")
		}
		return 0, false
	}
	key := c.detachKey()
	if !keyRe.MatchString(key) {
		fmt.Fprintf(errOut, "hug team run: HUG_TEAM_DETACH_KEY=%q is not a tmux key name\nfix: HUG_TEAM_DETACH_KEY=C-q hug team run %s\n", key, role)
		return 2, true
	}
	session, envFile, err := c.startHosted(tmuxBin, label, key, role)
	if err != nil {
		fmt.Fprintf(c.Out, "hug team run: could not start hug's tmux server (%v), so the member runs in this window and ends with it\n", err)
		return 0, false
	}
	code, gone := c.attach(tmuxBin, label, session, name)
	if gone {
		os.Remove(envFile) // the run read it and removed it, or it never will: keys must not stay
	} // a run still alive may not have read it yet (a loaded Mac): it and the next start's sweep own the file
	return code, true
}

func (c Config) tmuxCmd(bin, label string, args ...string) *exec.Cmd {
	return exec.Command(bin, append([]string{"-L", label}, args...)...)
}

// startHosted writes the config and the starter's environment, makes a
// session of hug's server that runs this member, and returns its name.
func (c Config) startHosted(tmuxBin, label, key, role string) (session, envFile string, err error) {
	dir := filepath.Join(c.DataDir, "team")
	if err := os.MkdirAll(filepath.Join(dir, "env"), 0o700); err != nil {
		return "", "", err
	}
	conf := filepath.Join(dir, "tmux.conf")
	want := hostConf(key, tmuxBin, label)
	if have, _ := os.ReadFile(conf); string(have) != want {
		if err := os.WriteFile(conf, []byte(want), 0o644); err != nil {
			return "", "", err
		}
	}
	// The starter's whole environment goes in a private file the run reads and
	// removes at once: tmux new-session -e drops PATH, only adds (a first
	// starter's variables stay visible to the next), and one command may not
	// pass 16 KB.
	sweepEnvFiles(filepath.Join(dir, "env"))
	var f *os.File
	f, err = os.CreateTemp(filepath.Join(dir, "env"), "e-*")
	if err != nil {
		return "", "", err
	}
	envFile = f.Name()
	_, err = f.WriteString(strings.Join(c.Env, "\x00"))
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		os.Remove(envFile)
		return "", "", err
	}
	self, err := os.Executable()
	if c.hostExe != "" { // a moved run starts the installed hug, not the old binary it is
		self, err = c.hostExe, nil
	}
	if err != nil {
		os.Remove(envFile)
		return "", "", err
	}
	words := []string{self, "team", "run", role}
	for _, fl := range [][2]string{{"--name", c.Name}, {"--task", c.Task}, {"--cwd", c.Cwd}, {"--session", c.Session}, {"--model", c.Model}, {"--thinking", c.Thinking}, {"--pig", c.Pig}, {"--env-file", envFile}} {
		if fl[1] != "" {
			words = append(words, fl[0], fl[1])
		}
	}
	if c.New {
		words = append(words, "--new")
	}
	for i, w := range words {
		words[i] = shellquote.Quote(shellquote.POSIX, w)
	}
	unlock, err := flock.Acquire(filepath.Join(dir, "host.lock")) // two starts at once name two sessions
	if err != nil {
		os.Remove(envFile)
		return "", "", err
	}
	defer unlock()
	// A pane left behind by a run that ended while nobody was attached, a day
	// after its end (kbtgaf); under the lock, so two starts do not sweep at once.
	c.sweepDeadPanes(tmuxBin, label, time.Now())
	session = "run-" + strconv.Itoa(os.Getpid())
	out, err := c.tmuxCmd(tmuxBin, label, "-f", conf, "new-session", "-d", "-s", session, "-c", c.Cwd, strings.Join(words, " ")).CombinedOutput()
	if err != nil {
		os.Remove(envFile)
		return "", "", fmt.Errorf("%v: %s", err, strings.TrimSpace(string(out)))
	}
	// -f counts at the server's first start only: the running one is given the
	// file again, so a changed key takes effect.
	c.tmuxCmd(tmuxBin, label, "source-file", conf).Run()
	return session, envFile, nil
}

// sweepEnvFiles removes environment files older than a minute: a run that
// never read its file (binary gone, server killed) left its keys there.
func sweepEnvFiles(dir string) {
	ents, _ := os.ReadDir(dir)
	for _, e := range ents {
		if fi, err := e.Info(); err == nil && time.Since(fi.ModTime()) > time.Minute {
			os.Remove(filepath.Join(dir, e.Name()))
		}
	}
}

// attach puts this terminal on target (a session or a pane of hug's server)
// and returns what hug team run returns: tmux's status when the client left,
// or the member's own status when its run ended while attached. gone says the
// run is over (its pane is dead or closed), not merely detached from.
func (c Config) attach(tmuxBin, label, target, name string) (code int, gone bool) {
	paneOf := func() (id, dead, status string) {
		out, err := c.tmuxCmd(tmuxBin, label, "list-panes", "-t", target, "-F", "#{pane_id} #{pane_dead} #{pane_dead_status}").Output()
		if err != nil {
			return "", "", ""
		}
		f := strings.Fields(strings.TrimSpace(string(out)))
		for len(f) < 3 {
			f = append(f, "")
		}
		return f[0], f[1], f[2]
	}
	pane, _, _ := paneOf()
	cmd := c.tmuxCmd(tmuxBin, label, "attach-session", "-t", target)
	// A run opened from inside a tmux pane (hug's own included) would be
	// refused as nesting.
	for _, kv := range os.Environ() {
		if !strings.HasPrefix(kv, "TMUX=") {
			cmd.Env = append(cmd.Env, kv)
		}
	}
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	var err error
	if _, dead, _ := paneOf(); dead != "1" { // a run already dead shows nothing to attach to
		err = cmd.Run()
	}
	_, dead, status := paneOf()
	switch {
	case dead == "1":
		// The run ended while attached, with any status: remain-on-exit kept its
		// last screen and the pane-died hook let go of the client. Show the
		// screen and hug's lines as a plain window would, and close the pane.
		fmt.Fprint(c.Out, "\x1b[1A\x1b[2K") // tmux's own "[detached ...]" line
		if out, e := c.tmuxCmd(tmuxBin, label, "capture-pane", "-p", "-J", "-S", "-", "-t", pane).Output(); e == nil {
			fmt.Fprint(c.Out, lastScreen(string(out)))
		}
		c.tmuxCmd(tmuxBin, label, "kill-pane", "-t", pane).Run()
		n, _ := strconv.Atoi(status)
		return n, true
	case pane != "" && dead == "0":
		// Detached, the member goes on: replace tmux's own line by one of hug's.
		fmt.Fprint(c.Out, "\x1b[1A\x1b[2K")
		fmt.Fprintf(c.Out, "hug team run: %s keeps running; hug team run %s opens it again\n", c.memberOfPane(label, pane, name), c.memberOfPane(label, pane, name))
		gone = false
	default:
		gone = true
	}
	if ee, ok := err.(*exec.ExitError); ok {
		return ee.ExitCode(), gone
	}
	if err != nil {
		fmt.Fprintf(c.Out, "hug team run: cannot attach: %v\n", err)
		return 1, gone
	}
	return 0, gone
}

// lastScreen is what a dead pane's capture says, less tmux's own "Pane is
// dead" line and the blank lines around it, and at most the last 200 lines.
func lastScreen(capture string) string {
	var keep []string
	for _, l := range strings.Split(capture, "\n") {
		if !strings.HasPrefix(l, "Pane is dead (") {
			keep = append(keep, strings.TrimRight(l, " "))
		}
	}
	text := strings.Trim(strings.Join(keep, "\n"), "\n")
	if lines := strings.Split(text, "\n"); len(lines) > 200 {
		text = strings.Join(lines[len(lines)-200:], "\n")
	}
	if text == "" {
		return ""
	}
	return text + "\n"
}

// memberOfPane is the name of the member whose run lives in pane of hug's
// server, from its live file; name when no file says.
func (c Config) memberOfPane(label, pane, name string) string {
	for _, l := range c.liveMembers() {
		if l.Pane == pane && socketIsHugs(l.Socket, label) && c.here(l.Board) {
			return l.Name
		}
	}
	if name != "" {
		return name
	}
	return "the member"
}

// applyEnvFile takes --env-file PATH out of args: the file holds the starter's
// environment (startHosted); it is read and removed, and this process's
// environment becomes exactly that, except the pane's own TMUX, TMUX_PANE and
// TERM, which the run records or needs. The rest of args is returned.
func applyEnvFile(args []string) ([]string, error) {
	for i := 0; i+1 < len(args); i++ {
		if args[i] != "--env-file" {
			continue
		}
		path := args[i+1]
		b, err := os.ReadFile(path)
		os.Remove(path)
		if err != nil {
			return nil, err
		}
		keep := map[string]string{}
		for _, k := range []string{"TMUX", "TMUX_PANE", "TERM"} {
			keep[k] = os.Getenv(k)
		}
		os.Clearenv()
		for _, kv := range strings.Split(string(b), "\x00") {
			if k, v, ok := strings.Cut(kv, "="); ok && k != "" {
				os.Setenv(k, v)
			}
		}
		for k, v := range keep {
			if v != "" {
				os.Setenv(k, v)
			}
		}
		return append(append([]string{}, args[:i]...), args[i+2:]...), nil
	}
	return args, nil
}

// keyWords names a tmux key as a person types it: C-q is Ctrl+Q.
func keyWords(k string) string {
	for _, m := range [][2]string{{"C-", "Ctrl+"}, {"M-", "Alt+"}, {"S-", "Shift+"}} {
		if rest, ok := strings.CutPrefix(k, m[0]); ok {
			return m[1] + keyWords(strings.ToUpper(rest[:min(1, len(rest))])+rest[min(1, len(rest)):])
		}
	}
	return k
}

// DeadPaneKeep is how long the last screen of a run that ended with nobody
// attached stays in hug's server, to be read (kbtgaf).
const DeadPaneKeep = 24 * time.Hour

// sweepDeadPanes removes the panes of hug's server whose run ended more than
// DeadPaneKeep before now and that no client is attached to. A run that ends
// while a window is on it is removed by that window (attach).
func (c Config) sweepDeadPanes(tmuxBin, label string, now time.Time) {
	out, err := c.tmuxCmd(tmuxBin, label, "list-panes", "-a", "-F", "#{pane_id} #{pane_dead} #{pane_dead_time} #{session_attached}").Output()
	if err != nil {
		return // no server yet
	}
	for _, line := range strings.Split(strings.TrimSpace(string(out)), "\n") {
		f := strings.Fields(line)
		if len(f) != 4 || f[1] != "1" || f[3] != "0" {
			continue
		}
		if at, err := strconv.ParseInt(f[2], 10, 64); err == nil && now.Sub(time.Unix(at, 0)) > DeadPaneKeep {
			c.tmuxCmd(tmuxBin, label, "kill-pane", "-t", f[0]).Run()
		}
	}
}

// movedExit is what Run returns when this run's member went on in hug's own
// window and this window was attached to it: the code is the window's.
type movedExit struct{ code int }

func (e *movedExit) Error() string { return "moved into hug's window" }

// moveHosted starts member c.Name's run in hug's own server on session
// (ak2mas), with the installed hug. In a plain window with a terminal this
// window is attached to it, as hug team run does for a person; in another
// tmux server's pane, or with no terminal, one line says where it runs.
func (c Config) moveHosted(role, session string) error {
	label := c.hostLabel()
	tmuxBin, err := exec.LookPath("tmux")
	if err != nil {
		return fmt.Errorf("tmux is not installed")
	}
	key := c.detachKey()
	if !keyRe.MatchString(key) {
		return fmt.Errorf("HUG_TEAM_DETACH_KEY=%q is not a tmux key name", key)
	}
	c.Session, c.hostExe = session, c.hugPath()
	target, envFile, err := c.startHosted(tmuxBin, label, key, role)
	if err != nil {
		return err
	}
	if attachesAfterMove(os.Getenv("TMUX"), isTerminal()) {
		code, gone := c.attach(tmuxBin, label, target, c.Name)
		if gone {
			os.Remove(envFile)
		}
		return &movedExit{code}
	}
	fmt.Fprintf(c.Out, "hug team run: %s runs on in hug's own window: hug team run %s\n", c.Name, c.Name)
	return nil
}

// attachesAfterMove: this window is attached to the moved run only when it is
// a plain window with a terminal (crab's ruling on ak2mas): the person is not
// left at a prompt. In a pane of another tmux server, or with no terminal,
// one line says where the run is.
func attachesAfterMove(tmuxEnv string, terminal bool) bool { return tmuxEnv == "" && terminal }
