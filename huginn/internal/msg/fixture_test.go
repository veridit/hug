package msg

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"github.com/veridit/hug/huginn/piginbox"
	"github.com/veridit/hug/internal/gitquiet"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/veridit/hug/internal/homeguard"
)

// No test reaches this machine's real harness configs, sessions or
// post offices (ynh84t): HOME and JCODE_HOME are temp folders.
func TestMain(m *testing.M) {
	gitquiet.Setenv()              // hnax43
	piginbox.Procs = listFakeProcs // the fake pigs' process table (0971dm)
	piginbox.ProcOf = func(pid int) (piginbox.Proc, bool) { p, ok := listFakeProcs()[pid]; return p, ok }
	os.Exit(homeguard.Run(m))
}

// world is a temp machine: one client (acme) with two repositories and a
// linked worktree, a second client (other), a repository outside any
// client, one jcode home, and jcode sessions in them. Every session is
// owned by daemon (this test process: a running pid), as jcode records it
// in active_pids; a dead session's daemon is a pid that does not run.
type world struct {
	pigSeq              int // pig runs started in this world (agents_fixture_test.go pigSessionID)
	clockMu             sync.Mutex
	t                   *testing.T
	root, home, jhome   string
	acme, repoA, repoB  string
	worktreeA           string
	other, repoC        string
	loose, repoD, repoE string
	daemon              int
	bgElsewhere         bool
	sessions            map[string]string // name -> session id (the newest made)
	folder              map[string]string // session id -> working_dir
	name                map[string]string // session id -> name
	owner               map[string]int    // session id -> its daemon
	callerPID, mcpPID   int
	getenv              map[string]string
	clock               time.Time
	toolN               atomic.Int64
	// grw097: Antigravity conversations and pig runs. parents overrides a
	// pid's parent (callerPID: the agy or pig run hug msg runs under);
	// running are the fake pids that run.
	parents   map[int]int
	procNames map[int]string // pid -> executable name (ykxvxk)
	running   map[int]bool
	agentsDir string
	agyBase   string
	pigDir    string
	agyExe    string
	agyLog    string
	agySent   string
	nextPID   int
	listener  map[string]int // LS address -> the pid listening on it
	socket    string         // the jcode daemon's socket (jcodeDaemon), as JCODE_SOCKET
	// dialAgy is how hug dials an Antigravity server (j2ks7d: agy's
	// sandbox refuses it); nil: a plain dial.
	dialAgy func(ctx context.Context, network, addr string) (net.Conn, error)
}

// at is the fixture's clock now; advance moves it and returns the new time.
// Every read and write goes through clockMu: several Envs may ask at once
// (qsv5yk), and a wake goroutine can run beside the test's own goroutine.
func (w *world) at() time.Time {
	w.clockMu.Lock()
	defer w.clockMu.Unlock()
	return w.clock
}

func (w *world) advance(d time.Duration) time.Time {
	w.clockMu.Lock()
	defer w.clockMu.Unlock()
	w.clock = w.clock.Add(d)
	return w.clock
}

const deadPID = 99999999

func newWorld(t *testing.T) *world {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("hug msg verifies the caller by its jcode daemon's pid; hug cannot read process parents on Windows (refused there)")
	}
	root := t.TempDir()
	if p, err := filepath.EvalSymlinks(root); err == nil {
		root = p
	}
	w := &world{t: t, root: root, home: filepath.Join(root, "home"), daemon: os.Getpid(),
		sessions: map[string]string{}, folder: map[string]string{}, name: map[string]string{}, owner: map[string]int{}, getenv: map[string]string{},
		callerPID: 4000001, mcpPID: 4000002, clock: time.Date(2026, 12, 7, 21, 0, 0, 0, time.UTC),
		parents: map[int]int{}, procNames: map[int]string{}, running: map[int]bool{}, nextPID: 4100000, listener: map[string]int{}}
	w.agentsDir = filepath.Join(root, "data", "agents")
	w.agyBase = filepath.Join(root, "data", "antigravity")
	w.pigDir = filepath.Join(root, "home", ".pig", "agent")
	w.jhome = filepath.Join(w.home, ".jcode")
	w.acme = filepath.Join(root, "Clients", "acme")
	w.repoA = filepath.Join(w.acme, "repoA")
	w.repoB = filepath.Join(w.acme, "repoB")
	w.worktreeA = filepath.Join(w.acme, "repoA-wt")
	w.other = filepath.Join(root, "Clients", "other")
	w.repoC = filepath.Join(w.other, "repoC")
	w.loose = filepath.Join(root, "loose")
	w.repoD = filepath.Join(w.loose, "repoD")
	w.repoE = filepath.Join(w.loose, "repoE")
	for _, d := range []string{filepath.Join(w.acme, ".muninn"), filepath.Join(w.other, ".muninn"), filepath.Join(w.jhome, "sessions"), filepath.Join(w.jhome, "active_pids")} {
		must(t, os.MkdirAll(d, 0o755))
	}
	must(t, os.WriteFile(filepath.Join(w.acme, ".muninn", "client"), []byte("acme\n"), 0o644))
	must(t, os.WriteFile(filepath.Join(w.other, ".muninn", "client"), []byte("other\n"), 0o644))
	for _, r := range []string{w.repoA, w.repoB, w.repoC, w.repoD, w.repoE} {
		w.initRepo(r)
	}
	git(t, w.repoA, "worktree", "add", "-q", "-b", "wt", w.worktreeA)
	w.addSession("alice", w.repoA, w.daemon)
	w.addSession("alfred", w.worktreeA, w.daemon)
	w.addSession("bob", w.repoB, w.daemon)
	w.addSession("carol", w.repoC, w.daemon)
	w.addSession("dave", w.repoD, w.daemon)
	w.addSession("erin", w.repoE, w.daemon)
	return w
}

func (w *world) initRepo(dir string) {
	must(w.t, os.MkdirAll(dir, 0o755))
	git(w.t, dir, "init", "-q", "-b", "main")
	git(w.t, dir, "config", "user.email", "t@example.com")
	git(w.t, dir, "config", "user.name", "t")
	must(w.t, os.WriteFile(filepath.Join(dir, "README"), []byte("x\n"), 0o644))
	git(w.t, dir, "add", "README")
	git(w.t, dir, "commit", "-q", "-m", "init")
}

// addSession makes a jcode session called name working in folder, owned by
// daemon pid (active_pids), newer than every session made before it.
func (w *world) addSession(name, folder string, pid int) string {
	now := w.advance(time.Minute)
	sid := fmt.Sprintf("session_%s_%d_%016x", name, now.UnixMilli(), now.UnixNano())
	snap := fmt.Sprintf(`{"id":%q,"title":"t","created_at":"x","messages":[],"working_dir":%q,"short_name":%q,"status":"Active","last_pid":%d,"last_active_at":"x"}`, sid, folder, name, pid)
	must(w.t, os.WriteFile(filepath.Join(w.jhome, "sessions", sid+".json"), []byte(snap), 0o644))
	must(w.t, os.WriteFile(filepath.Join(w.jhome, "active_pids", sid), []byte(strconv.Itoa(pid)), 0o644))
	mt := now
	os.Chtimes(filepath.Join(w.jhome, "sessions", sid+".json"), mt, mt)
	w.sessions[name] = sid
	w.folder[sid] = folder
	w.name[sid] = name
	w.owner[sid] = pid
	return sid
}

// close marks session sid Closed, as jcode does when it ends.
func (w *world) close(sid string) {
	f := filepath.Join(w.jhome, "sessions", sid+".json")
	b, err := os.ReadFile(f)
	must(w.t, err)
	must(w.t, os.WriteFile(f, bytes.Replace(b, []byte(`"status":"Active"`), []byte(`"status":"Closed"`), 1), 0o644))
	os.Remove(filepath.Join(w.jhome, "active_pids", sid))
	if _, err := os.Stat(filepath.Join(w.jhome, "sessions", sid+".journal.jsonl")); err == nil {
		w.appendJournal(sid, map[string]any{"meta": w.meta(sid, "Closed"), "append_messages": []any{}})
	}
}

// call appends an unanswered tool_use to session sid's journal, as jcode
// writes it before it runs the tool: name is the tool (bash for the CLI,
// mcp__hug__msg_send for MCP), input its arguments.
func (w *world) call(sid, name string, input map[string]any) {
	w.t.Helper()
	n := w.toolN.Add(1)
	entry := map[string]any{
		"meta": w.meta(sid, "Active"),
		"append_messages": []any{map[string]any{"id": fmt.Sprintf("message_%d", n), "role": "assistant", "content": []any{
			toolUse{"tool_use", fmt.Sprintf("toolu_%d", n), name, input},
		}}},
	}
	w.appendJournal(sid, entry)
}

// meta is a journal line's meta, with jcode's field order.
type meta struct {
	WorkingDir         string  `json:"working_dir"`
	OriginalWorkingDir *string `json:"original_working_dir"`
	ShortName          string  `json:"short_name"`
	Status             string  `json:"status"`
	LastPID            int     `json:"last_pid"`
}

func (w *world) meta(sid, status string) meta {
	return meta{WorkingDir: w.folder[sid], ShortName: w.name[sid], Status: status, LastPID: w.owner[sid]}
}

// answerAll closes every open tool_use in sid's journal with a result.
func (w *world) answerAll(sid string) {
	w.t.Helper()
	f := filepath.Join(w.jhome, "sessions", sid+".journal.jsonl")
	b, _ := os.ReadFile(f)
	var results []any
	for _, line := range strings.Split(string(b), "\n") {
		var e struct {
			Append []struct {
				Content []struct{ Type, ID string } `json:"content"`
			} `json:"append_messages"`
		}
		if json.Unmarshal([]byte(line), &e) != nil {
			continue
		}
		for _, m := range e.Append {
			for _, c := range m.Content {
				if c.Type == "tool_use" {
					results = append(results, toolResult{"tool_result", c.ID, "ok"})
				}
			}
		}
	}
	if len(results) > 0 {
		w.appendJournal(sid, map[string]any{"append_messages": []any{map[string]any{"id": "r", "role": "user", "content": results}}})
	}
}

// toolUse and toolResult are content blocks with their fields in jcode's
// order, as its journal has them.
type toolUse struct {
	Type  string `json:"type"`
	ID    string `json:"id"`
	Name  string `json:"name"`
	Input any    `json:"input"`
}

type toolResult struct {
	Type      string `json:"type"`
	ToolUseID string `json:"tool_use_id"`
	Content   string `json:"content"`
}

func (w *world) appendJournal(sid string, entry any) {
	b, err := json.Marshal(entry)
	must(w.t, err)
	f, err := os.OpenFile(filepath.Join(w.jhome, "sessions", sid+".journal.jsonl"), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	must(w.t, err)
	defer f.Close()
	_, err = f.Write(append(b, '\n'))
	must(w.t, err)
}

// env is the Env of a hug process whose parent is the daemon: the CLI's
// (pid callerPID) or hug mcp's (mcpPID). cwd is the process's folder.
func (w *world) env(cwd string) Env {
	return Env{
		Home:       w.home,
		JcodeHomes: []string{w.jhome},
		Getenv: func(k string) string {
			if k == "JCODE_SOCKET" && w.getenv[k] == "" {
				return w.socket
			}
			return w.getenv[k]
		},
		Cwd:      cwd,
		PID:      w.callerPID,
		ProcName: func(pid int) string { return w.procNames[pid] },
		ParentPID: func(pid int) int {
			if p, ok := w.parents[pid]; ok {
				return p
			}
			if pid == w.callerPID || pid == w.mcpPID {
				return w.daemon
			}
			return 0
		},
		Now:       func() time.Time { return w.advance(time.Second) },
		AgentsDir: w.agentsDir,
		WakeFile:  filepath.Join(w.root, "data", "wakes.json"),
		FreshDir:  filepath.Join(w.home, "fresh"),
		AgyBase:   w.agyBase,
		PigDirs:   []string{w.pigDir},
		Running: func(pid int) bool {
			return w.running[pid] || pid == w.daemon
		},
		Listener: func(addr string) int { return w.listener[addr] },
		DialAgy:  w.dialAgy,
	}
}

// cli runs hug msg ARGS --json as session sid would from its bash tool
// (the call is in its journal first, answered after), in sid's folder.
func (w *world) cli(sid string, args ...string) (map[string]any, int, string) {
	w.t.Helper()
	cmd := "hug msg"
	for _, a := range args {
		cmd += " " + strconv.Quote(a)
	}
	w.call(sid, "bash", map[string]any{"command": "cd " + w.folder[sid] + " && " + cmd, "intent": "msg"})
	defer w.answerAll(sid)
	w.getenv["JCODE_SESSION_ID"] = sid
	defer delete(w.getenv, "JCODE_SESSION_ID")
	return w.run(w.env(w.folder[sid]), args...)
}

// run is hug msg ARGS --json in env, with no journal entry written.
func (w *world) run(e Env, args ...string) (map[string]any, int, string) {
	w.t.Helper()
	var out, errw bytes.Buffer
	code := Main(e, append(append([]string{}, args...), "--json"), &out, &errw)
	r := map[string]any{}
	if s := strings.TrimSpace(out.String()); s != "" {
		if err := json.Unmarshal([]byte(s), &r); err != nil {
			w.t.Fatalf("hug msg %v: not JSON: %v\n%s\nstderr: %s", args, err, out.String(), errw.String())
		}
	}
	return r, code, out.String() + errw.String()
}

// office is a post office's git dir for inspection.
func (w *world) clientOffice() string { return filepath.Join(w.acme, ".muninn", "messages") }
func (w *world) globalOffice() string { return filepath.Join(w.home, ".hug", "messages") }
func (w *world) repoOffice(repo string) string {
	return strings.TrimSpace(git(w.t, repo, "rev-parse", "--path-format=absolute", "--git-common-dir"))
}

// commits is the number of commits on hug/messages in gitdir (0: none).
func (w *world) commits(gitdir string) int {
	out, err := exec.Command("git", "--git-dir="+gitdir, "rev-list", "--count", "refs/heads/hug/messages").Output()
	if err != nil {
		return 0
	}
	n, _ := strconv.Atoi(strings.TrimSpace(string(out)))
	return n
}

// files lists the files on hug/messages in gitdir.
func (w *world) files(gitdir string) []string {
	out, err := exec.Command("git", "--git-dir="+gitdir, "ls-tree", "-r", "--name-only", "refs/heads/hug/messages").Output()
	if err != nil {
		return nil
	}
	return strings.Fields(string(out))
}

// show is one file on hug/messages in gitdir.
func (w *world) show(gitdir, path string) string {
	out, err := exec.Command("git", "--git-dir="+gitdir, "show", "refs/heads/hug/messages:"+path).Output()
	if err != nil {
		w.t.Fatalf("git show %s in %s: %v", path, gitdir, err)
	}
	return string(out)
}

// changed lists the files the last commit on hug/messages added or changed.
func (w *world) lastCommitFiles(gitdir string) []string {
	out, err := exec.Command("git", "--git-dir="+gitdir, "show", "--name-status", "--format=", "refs/heads/hug/messages").Output()
	if err != nil {
		w.t.Fatalf("git show --name-status in %s: %v", gitdir, err)
	}
	return strings.Split(strings.TrimSpace(string(out)), "\n")
}

func str(m map[string]any, path ...string) string {
	var v any = m
	for _, p := range path {
		mm, ok := v.(map[string]any)
		if !ok {
			return ""
		}
		v = mm[p]
	}
	switch v := v.(type) {
	case string:
		return v
	case float64:
		return strconv.FormatFloat(v, 'f', -1, 64)
	case nil:
		return ""
	}
	b, _ := json.Marshal(v)
	return string(b)
}

func list(m map[string]any, key string) []map[string]any {
	var out []map[string]any
	xs, _ := m[key].([]any)
	for _, x := range xs {
		if mm, ok := x.(map[string]any); ok {
			out = append(out, mm)
		}
	}
	return out
}

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func gitCmd(dir string, args ...string) *exec.Cmd {
	return exec.Command("git", append([]string{"-C", dir}, args...)...)
}

func git(t *testing.T, dir string, args ...string) string {
	t.Helper()
	out, err := gitCmd(dir, args...).CombinedOutput()
	if err != nil {
		t.Fatalf("git %v in %s: %v\n%s", args, dir, err, out)
	}
	return string(out)
}

// hasFix reports whether out ends its error with a fix: line naming hug msg.
func hasFix(out string) bool {
	for _, l := range strings.Split(out, "\n") {
		if strings.HasPrefix(l, "fix: hug msg") {
			return true
		}
	}
	return false
}
