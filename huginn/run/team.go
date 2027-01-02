package run

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"hash/fnv"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"

	"github.com/veridit/hug/internal/gitbin"

	"github.com/veridit/hug/huginn/agents"
	"github.com/veridit/hug/huginn/gitbranch"
	"github.com/veridit/hug/huginn/internal/cli"
	"github.com/veridit/hug/huginn/internal/team"
	"github.com/veridit/hug/huginn/piginbox"
	"github.com/veridit/hug/internal/cond"
	"github.com/veridit/hug/internal/datadir"
)

func init() {
	// evkbvm: the TEAM page of hug tui messages a member as the person at the
	// terminal, and reads a working member's last word from its session log.
	cli.TeamSend = func(from, dir, to, text string) error {
		_, err := msgEnv().SendAsMember(from, dir, to, text)
		return err
	}
	team.SessionLogOf = func(name string) string {
		a, ok := agents.Load(filepath.Join(datadir.Dir(nil), "agents"), name)
		if !ok {
			return ""
		}
		return a.Transcript
	}
}

func init() {
	// sqmry3: a member's name is never a live name in hug msg who.
	team.WhoNames = func() []string { return msgEnv().LiveNames() }
}

func init() {
	// z5v6fs: a member starts on the extension of this hug.
	team.InstallPigExt = func() (bool, error) {
		if PigExtEnsure == nil {
			return false, nil
		}
		return PigExtEnsure()
	}
}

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
	// t9133j: hug team run ... --task ID puts the member on the task, so
	// hug task next --mine lists it, and returns the title for the brief.
	team.AssignTask = func(name, dir, task string) (string, error) {
		var out bytes.Buffer
		app := teamApp(name, dir, &out)
		if code := app.Run(context.Background(), []string{"set", task, "--assignee", name}); code != 0 {
			return "", fmt.Errorf("hug task set %s --assignee %s: exit %d: %s", task, name, code, strings.TrimSpace(out.String()))
		}
		out.Reset()
		if code := app.Run(context.Background(), []string{"ls", "--jsonl"}); code != 0 {
			return "", fmt.Errorf("hug task ls: exit %d: %s", code, strings.TrimSpace(out.String()))
		}
		for _, line := range strings.Split(out.String(), "\n") {
			var t struct {
				ID, Title string
			}
			if json.Unmarshal([]byte(line), &t) == nil && strings.EqualFold(t.ID, task) {
				return t.Title, nil
			}
		}
		return "", nil
	}
}

func init() {
	team.WakesFire = FireDueWakes // qsv5yk
}

func init() {
	// tm86js: what a task has gained, for the cap on handover restarts: the
	// number of its ticked checks and the head of its branch (named by the
	// task id, as the worktree command makes it). A new tick or a new commit
	// changes the string; nothing else does.
	team.TaskProgress = func(name, dir, id string) (string, error) {
		var out bytes.Buffer
		if code := teamApp(name, dir, &out).Run(context.Background(), []string{"ls", "--jsonl"}); code != 0 {
			return "", fmt.Errorf("hug task ls: exit %d: %s", code, strings.TrimSpace(out.String()))
		}
		ticks := 0
		for _, line := range strings.Split(out.String(), "\n") {
			var t struct {
				ID         string `json:"id"`
				Acceptance []struct {
					Checked bool `json:"checked"`
				} `json:"acceptance"`
			}
			if json.Unmarshal([]byte(line), &t) == nil && strings.EqualFold(t.ID, id) {
				for _, a := range t.Acceptance {
					if a.Checked {
						ticks++
					}
				}
				break
			}
		}
		head, _ := exec.Command(gitbin.Path(), "-C", dir, "rev-parse", "--verify", "-q", "refs/heads/"+id).Output()
		return fmt.Sprintf("ticks=%d head=%s", ticks, strings.TrimSpace(string(head))), nil
	}
}

func init() {
	// s6cvz0: the reviews waiting on the member that are due, sent again.
	team.ReviewResend = func(name, dir string) ([]string, error) {
		return teamApp(name, dir, &bytes.Buffer{}).ResendReviews(context.Background(), name)
	}
	// h31csj: the member's tasks waiting on a CI run (hug task wait ID --ci RUN).
	team.CIWaits = func(name, dir string) ([]team.CIWait, error) {
		// A doing task waits with stage waiting; a task given back while it
		// waited is todo with the condition still in Depends on (tyc8f8): its
		// wait ends the same way, the task stays todo.
		var waits []team.CIWait
		for _, state := range []string{"doing", "todo"} {
			var out bytes.Buffer
			if code := teamApp(name, dir, &out).Run(context.Background(), ciLsArgs(state, name)); code != 0 {
				return nil, fmt.Errorf("hug task ls: exit %d: %s", code, strings.TrimSpace(out.String()))
			}
			for _, line := range strings.Split(out.String(), "\n") {
				var t struct {
					ID    string   `json:"id"`
					Stage string   `json:"stage"`
					Held  []string `json:"held_by"`
					Waits []struct {
						Text string `json:"text"`
					} `json:"waits"`
				}
				if json.Unmarshal([]byte(line), &t) != nil || t.ID == "" || (state == "doing" && t.Stage != "waiting") || (state == "todo" && !heldBy(t.Held, name)) {
					continue
				}
				for _, w := range t.Waits {
					if c, err := cond.Parse(w.Text); err == nil && c.Kind == cond.CI {
						waits = append(waits, team.CIWait{Task: t.ID, Run: c.Ref})
					}
				}
			}
		}
		return waits, nil
	}
	// 1qy8cq: the wake ends only the wait on its own run: that run's line
	// goes from the task, and the task is resumed when it is waiting and no
	// other CI wait stays on it. The wake does not depend on the resume: a
	// task already active is woken as well. The member's own session hears
	// it from "ci" (harness team: hug speaking, not a person), found by
	// the pig this run started, so a second live session of the name is no
	// obstacle.
	team.CIWake = func(name, dir string, w team.CIWait, text string) error {
		app := func(args ...string) (string, error) { return ciBoardApp(name, dir, args...) }
		// The member is told the run ended whatever the board says to ending
		// the wait (the spending guard, another task in doing, a read that
		// failed): the wake is the message, and the board's refusal goes into
		// it (e3x9kp). The watcher does not wake a wait twice.
		refused := func(step string, err error) {
			text += "\nhug could not " + step + " on task " + w.Task + ": " + err.Error() + "\nfix: hug task show " + w.Task
		}
		if _, err := app("dep", w.Task, "--remove", "when ci run "+w.Run+" finished"); err != nil {
			refused("end the wait", err)
			return ciSend(dir, name, text)
		}
		stage, open, err := ciTaskState(name, dir, w.Task)
		if err != nil {
			refused("read the task", err)
			return ciSend(dir, name, text)
		}
		switch {
		case len(open) > 0:
			text += "\nTask " + w.Task + " still waits on CI run " + strings.Join(open, ", ") + ": hug wakes you again when it has finished."
		case stage == "waiting":
			if _, err := app("resume", w.Task); err != nil {
				// The member took another task meanwhile, as it should: the
				// wait is over and it is told what to do.
				if other := busyOn(err.Error()); other != "" {
					text += "\nYou are on " + other + ": finish or park " + other + ", then hug task resume " + w.Task + "."
				} else {
					refused("resume it", err)
				}
			}
		}
		return ciSend(dir, name, text)
	}
}

// ciBoardApp runs hug task args as the member. A test replaces it to make a
// board step fail.
var ciBoardApp = func(name, dir string, args ...string) (string, error) {
	var out bytes.Buffer
	if code := teamApp(name, dir, &out).Run(context.Background(), args); code != 0 {
		return "", fmt.Errorf("hug task %s: exit %d: %s", strings.Join(args, " "), code, strings.TrimSpace(out.String()))
	}
	return out.String(), nil
}

// ciSend tells the member's session text, from "ci" (harness team). A test
// replaces it to read what the member is told.
var ciSend = func(dir, name, text string) error {
	_, err := msgEnv().SendAsMemberSession("ci", dir, name, pigSession(), text)
	return err
}

func init() {
	// ygjs8g: the picker says which task a new member starts on by asking
	// what the member's own first command, hug task next --mine, gives.
	team.Queued = func(name, dir string) (string, string, error) {
		var out bytes.Buffer
		switch code := teamApp(name, dir, &out).Run(context.Background(), []string{"next", "--mine", "--as", name, "--json"}); code {
		case 0:
		case 4: // nothing-matches: nothing is queued
			return "", "", nil
		default:
			return "", "", fmt.Errorf("hug task next --mine: exit %d: %s", code, strings.TrimSpace(out.String()))
		}
		var r struct {
			Task struct {
				ID    string `json:"id"`
				Title string `json:"title"`
			} `json:"task"`
		}
		if err := json.Unmarshal(out.Bytes(), &r); err != nil {
			return "", "", err
		}
		return r.Task.ID, r.Task.Title, nil
	}
}

func init() {
	// 3cxk52: what waits on a foreman, and who else answers to a name.
	team.ForemanWaits = func(name, dir string) ([]team.Waiting, error) {
		ws, err := teamApp(name, dir, &bytes.Buffer{}).WaitsOn(context.Background(), name)
		var out []team.Waiting
		for _, w := range ws {
			out = append(out, team.Waiting{Kind: w.Kind, ID: w.ID, Command: w.Command, Since: w.Since})
		}
		return out, err
	}
	// 9er4ew: the start of a foreman writes "handover read by NAME" through hug task.
	team.MarkHandoverRead = func(name, dir, task string) error {
		var out bytes.Buffer
		if code := teamApp(name, dir, &out).Run(context.Background(), []string{"note", task, "--read-handover"}); code != 0 {
			return fmt.Errorf("hug task note %s --read-handover: exit %d: %s", task, code, strings.TrimSpace(out.String()))
		}
		return nil
	}
	team.LiveSessions = func(name, dir string) ([]string, error) {
		return msgEnv().LiveSessionsOf(name, dir), nil
	}
	// pg9hn8: the classifier's three hooks. The rows are the member's doing
	// tasks; the log is the session file of the pig this run started; a poke
	// reaches the member's own session as the team run.
	team.DoingRows = func(name, dir string) ([]byte, error) {
		var out bytes.Buffer
		if code := teamApp(name, dir, &out).Run(context.Background(), []string{"ls", "--state", "doing", "--mine", "--as", name, "--jsonl"}); code != 0 {
			return nil, fmt.Errorf("hug task ls: exit %d: %s", code, strings.TrimSpace(out.String()))
		}
		return out.Bytes(), nil
	}
	team.SessionLog = func() string {
		r, _ := pigRun()
		return r.SessionFile
	}
	team.PokeMember = func(sender, name, dir, text string) error {
		_, err := msgEnv().SendAsMemberSession(sender, dir, name, pigSession(), text)
		return err
	}
}

// ciTaskState is the stage of the member's doing task id and the CI runs it
// still waits on.
func ciTaskState(name, dir, id string) (stage string, runs []string, err error) {
	var out bytes.Buffer
	if code := teamApp(name, dir, &out).Run(context.Background(), []string{"ls", "--state", "doing", "--mine", "--as", name, "--jsonl"}); code != 0 {
		return "", nil, fmt.Errorf("hug task ls: exit %d: %s", code, strings.TrimSpace(out.String()))
	}
	for _, line := range strings.Split(out.String(), "\n") {
		var t struct {
			ID    string `json:"id"`
			Stage string `json:"stage"`
			Waits []struct {
				Text string `json:"text"`
			} `json:"waits"`
		}
		if json.Unmarshal([]byte(line), &t) != nil || t.ID != id {
			continue
		}
		for _, w := range t.Waits {
			if c, e := cond.Parse(w.Text); e == nil && c.Kind == cond.CI {
				runs = append(runs, c.Ref)
			}
		}
		return t.Stage, runs, nil
	}
	return "", nil, fmt.Errorf("hug task ls: %s is not one of %s's doing tasks", id, name)
}

// pigSession is the PiG session of the pig this run started: the live run
// whose pig process is that child. "": none found, the message goes by name.
func pigSession() string {
	_, s := pigRun()
	return s
}

// pigRun is the live run whose pig process is the one this run started, and
// its PiG session id; zero and "" when none is found.
func pigRun() (piginbox.Presence, string) {
	pid := team.PigPID()
	if pid == 0 {
		return piginbox.Presence{}, ""
	}
	for _, r := range piginbox.Runs(piginbox.AgentDirs(os.Getenv)) {
		if r.PPID == pid && !r.ExtensionGone {
			return r, r.Session
		}
	}
	return piginbox.Presence{}, ""
}

// TeamMain is hug team (2sc95z): args are those after "team".
func TeamMain(args []string, version string) int {
	return team.Main(args, version, os.Stdout, os.Stderr)
}

// ciLsArgs lists the tasks a CI watcher looks at: a doing one is the member's
// (--mine); a task given back has no assignee, only held_by (the member who
// held it), so the todo list is read whole and held_by picks (tyc8f8).
func ciLsArgs(state, name string) []string {
	if state == "todo" {
		return []string{"ls", "--state", "todo", "--jsonl"}
	}
	return []string{"ls", "--state", state, "--mine", "--as", name, "--jsonl"}
}

func heldBy(held []string, name string) bool {
	for _, h := range held {
		if strings.EqualFold(h, name) {
			return true
		}
	}
	return false
}

// busyOn is the task a refused resume says the member is on ("not taking X:
// NAME is on Y (title): one ticket in doing at a time"), "" for any other
// refusal.
func busyOn(refusal string) string {
	if !strings.Contains(refusal, "one ticket in doing at a time") {
		return ""
	}
	_, rest, ok := strings.Cut(refusal, " is on ")
	if !ok {
		return ""
	}
	id, _, _ := strings.Cut(rest, " ")
	return id
}

func init() {
	team.BoardStamp = func(name, dir string) (string, error) { return boardStamp(dir) }
}

// boardRoots remembers where each folder's board is: found with git once,
// then never again (a team run's folder does not move).
var boardRoots sync.Map // folder -> the board's directory

// boardStamp is a short string that changes when a file of the board of the
// repository around dir is written, added or removed (srnb1s): every file's
// path, size and modification time, hashed. It starts no git and reads no
// task, after the first call that finds the board's directory.
func boardStamp(dir string) (string, error) {
	root, ok := boardRoots.Load(dir)
	if !ok {
		main, err := gitbranch.MainRoot(dir)
		if err != nil {
			return "", err
		}
		root, _ = boardRoots.LoadOrStore(dir, filepath.Join(main, cli.TaskDir))
	}
	h, n := fnv.New64a(), 0
	err := filepath.WalkDir(root.(string), func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() && d.Name() == ".git" {
			return filepath.SkipDir
		}
		if d.IsDir() {
			return nil
		}
		fi, err := d.Info()
		if err != nil {
			return err
		}
		n++
		fmt.Fprintf(h, "%s|%d|%d\n", p, fi.Size(), fi.ModTime().UnixNano())
		return nil
	})
	if err != nil {
		return "", err
	}
	return strconv.Itoa(n) + "-" + strconv.FormatUint(h.Sum64(), 36), nil
}
