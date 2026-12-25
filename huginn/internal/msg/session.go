package msg

import (
	"bytes"
	"encoding/json"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"regexp"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/veridit/hug/internal/gitbin"

	"github.com/veridit/hug/huginn/internal/harness"
	"github.com/veridit/hug/huginn/internal/task"
	"github.com/veridit/hug/internal/clientroot"
)

// A session is one jcode session as its files say: who it is, the folder
// it really works in (working_dir, never a folder a caller names), the
// daemon that owns it (active_pids, else last_pid: harness.OwnerPID, the
// rule 1n8qd7 delivers by) and whether it is live.
type session struct {
	ID, Name, Home string
	Start          int64 // ms, from the id
	Folder         string
	Status         string
	Owner          int
	OwnerAt        time.Time // when the record that names Owner was last written (k2kvm6)
}

var sessionID = regexp.MustCompile(`^session_([a-z0-9]+)_(\d+)_[0-9a-f]+$`)

// loadSession reads session sid in jcode home; ok false when it has no file.
func loadSession(home, sid string) (session, bool) {
	m := sessionID.FindStringSubmatch(sid)
	if m == nil {
		return session{}, false
	}
	base := filepath.Join(home, "sessions", sid)
	var files []string
	for _, f := range []string{base + ".json", base + ".journal.jsonl"} {
		if _, err := os.Stat(f); err == nil {
			files = append(files, f)
		}
	}
	if len(files) == 0 {
		return session{}, false
	}
	start, _ := strconv.ParseInt(m[2], 10, 64)
	s := session{ID: sid, Name: m[1], Home: home, Start: start}
	s.Status, s.Folder = task.SessionStatus(files...)
	if s.Folder != "" {
		s.Folder = canonical(s.Folder)
	}
	s.Owner, s.OwnerAt = harness.OwnerRecord(home, sid)
	return s, true
}

func (s session) files() []string {
	base := filepath.Join(s.Home, "sessions", s.ID)
	return []string{base + ".json", base + ".journal.jsonl"}
}

// writtenSince: one of the session's files was written at or after t.
func (s session) writtenSince(t time.Time) bool {
	for _, f := range s.files() {
		if fi, err := os.Stat(f); err == nil && !fi.ModTime().Before(t) {
			return true
		}
	}
	return false
}

// live: its daemon runs (the pid its record names is still that process:
// harness.PIDRunningSince) and jcode has not closed it.
func (s session) live() bool {
	return s.Status != "Closed" && s.Owner > 0 && harness.PIDRunningSince(s.Owner, s.OwnerAt)
}

// findSession is session sid in any of homes.
func findSession(homes []string, sid string) (session, bool) {
	for _, h := range homes {
		if s, ok := loadSession(h, sid); ok {
			return s, true
		}
	}
	return session{}, false
}

// named is every session called name in homes, the newest started first.
func named(homes []string, name string) []session {
	var out []session
	for _, n := range harness.SessionsNamed(homes, name) {
		if s, ok := loadSession(n.Home, n.ID); ok {
			out = append(out, s)
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Start > out[j].Start })
	return out
}

// owned is every session in homes that jcode lists as owned by one of
// pids (active_pids), the newest started first.
func owned(homes []string, pids map[int]bool) []session {
	var out []session
	for _, h := range homes {
		es, err := os.ReadDir(filepath.Join(h, "active_pids"))
		if err != nil {
			continue
		}
		for _, e := range es {
			b, err := os.ReadFile(filepath.Join(h, "active_pids", e.Name()))
			if err != nil {
				continue
			}
			pid, _ := strconv.Atoi(strings.TrimSpace(string(b)))
			if pid <= 0 || pids != nil && !pids[pid] {
				continue
			}
			if s, ok := loadSession(h, e.Name()); ok {
				out = append(out, s)
			}
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Start > out[j].Start })
	return out
}

// daemonPIDs is every pid jcode lists as owning a session in homes.
func daemonPIDs(homes []string) map[int]bool {
	out := map[int]bool{}
	for _, h := range homes {
		es, _ := os.ReadDir(filepath.Join(h, "active_pids"))
		for _, e := range es {
			if b, err := os.ReadFile(filepath.Join(h, "active_pids", e.Name())); err == nil {
				if pid, _ := strconv.Atoi(strings.TrimSpace(string(b))); pid > 0 {
					out[pid] = true
				}
			}
		}
	}
	return out
}

// ancestors is pid's parent, its parent, ... (at most 32, stopping at 1).
func (e Env) ancestors(pid int) []int {
	var out []int
	for i := 0; i < 32 && e.ParentPID != nil; i++ {
		pid = e.ParentPID(pid)
		if pid <= 1 {
			break
		}
		out = append(out, pid)
	}
	return out
}

// A toolCall is one tool_use a session's transcript holds.
type toolCall struct {
	Type  string         `json:"type"`
	ID    string         `json:"id"`
	Name  string         `json:"name"`
	Input map[string]any `json:"input"`
}

var (
	toolUseStart = []byte(`{"type":"tool_use"`)
	toolResultID = regexp.MustCompile(`"tool_use_id":"([^"\\]+)"`)
	// backgroundResult is jcode's answer to a bash call it moved to the
	// background: the command keeps running, and the result names jcode's
	// record of it (Task ID, Status file).
	// autoMoveResult is the answer when jcode moves a call itself after its
	// foreground time (3 s): only the task id, no path. The status file is
	// <temp dir>/jcode-bg-tasks/<id>.status.json.
	autoMoveResult   = regexp.MustCompile(`"tool_use_id":"([^"\\]+)","content":"Tool '[^']*' was moved to background automatically after [0-9.]+ seconds \(task_id: (\w+)\)`)
	backgroundResult = regexp.MustCompile(`"tool_use_id":"([^"\\]+)","content":"(?:[^"\\]|\\.)*?Task ID: (\w+)(?:[^"\\]|\\.)*?Status file: ([^"\\]+?\.status\.json)`)
)

// tailBytes is how much of each session file is read for its open calls:
// jcode journals an assistant message (with its tool_use) before it runs
// the tool, and the result after, so a call in flight is at the end.
const tailBytes = 1 << 20

// openCalls are the tool calls in a session's files with no result yet:
// the calls it is making now. A call jcode moved to the background (a
// slow command, then hug msg after it in the same bash call) has a result
// but still runs: it is open while jcode's status file for it says running
// and names this session (2rmfsm).
func (s session) openCalls(getenv func(string) string) []toolCall {
	var calls []toolCall
	answered := map[string]bool{}
	background := map[string]bool{} // tool_use id -> its task still runs
	for _, f := range s.files() {
		b := tail(f)
		if !bytes.Contains(b, toolUseStart) {
			continue
		}
		for i := 0; ; {
			j := bytes.Index(b[i:], toolUseStart)
			if j < 0 {
				break
			}
			i += j
			var c toolCall
			if json.NewDecoder(bytes.NewReader(b[i:])).Decode(&c) == nil && c.ID != "" {
				calls = append(calls, c)
			}
			i += len(toolUseStart)
		}
		for _, m := range toolResultID.FindAllSubmatch(b, -1) {
			answered[string(m[1])] = true
		}
		for _, m := range backgroundResult.FindAllSubmatch(b, -1) {
			if s.taskRuns(string(m[2]), string(m[3])) {
				background[string(m[1])] = true
			}
		}
		for _, m := range autoMoveResult.FindAllSubmatch(b, -1) {
			if s.autoTaskRuns(string(m[2]), getenv) {
				background[string(m[1])] = true
			}
		}
	}
	var open []toolCall
	seen := map[string]bool{}
	for _, c := range calls {
		if (!answered[c.ID] || background[c.ID]) && !seen[c.ID] {
			seen[c.ID] = true
			open = append(open, c)
		}
	}
	return open
}

// userTempDir is the daemon's temp folder on macOS (getconf
// DARWIN_USER_TEMP_DIR), where jcode keeps its background records while its
// tool shells run with TMPDIR set to jcode's scratch folder. A seam for
// tests; "" elsewhere.
var userTempDir = func() string {
	if runtime.GOOS != "darwin" {
		return ""
	}
	out, err := exec.Command("getconf", "DARWIN_USER_TEMP_DIR").Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}

// bgTaskDirs yields where jcode keeps its background tasks' records
// (jcode-bg-tasks under): TMPDIR, the OS temp folder, the macOS user temp
// folder (looked up only when the first two missed), then /tmp. Repeats
// are skipped.
func bgTaskDirs(getenv func(string) string) []func() string {
	return []func() string{
		func() string { return strings.TrimSpace(getenv("TMPDIR")) },
		os.TempDir,
		userTempDir,
		func() string { return "/tmp" },
	}
}

// autoTaskRuns: an auto-moved task runs for s, by the first status file found.
func (s session) autoTaskRuns(task string, getenv func(string) string) bool {
	seen := map[string]bool{}
	for _, f := range bgTaskDirs(getenv) {
		d := f()
		if d == "" || seen[d] {
			continue
		}
		seen[d] = true
		if s.taskRuns(task, filepath.Join(d, "jcode-bg-tasks", task+".status.json")) {
			return true
		}
	}
	return false
}

// taskRuns: jcode's status file for task says it runs, for this session.
func (s session) taskRuns(task, statusFile string) bool {
	b, err := os.ReadFile(statusFile)
	if err != nil {
		return false
	}
	var st struct {
		TaskID    string `json:"task_id"`
		SessionID string `json:"session_id"`
		Status    string `json:"status"`
	}
	return json.Unmarshal(b, &st) == nil && st.TaskID == task && st.SessionID == s.ID && st.Status == "running"
}

func tail(path string) []byte {
	f, err := os.Open(path)
	if err != nil {
		return nil
	}
	defer f.Close()
	if fi, err := f.Stat(); err == nil && fi.Size() > tailBytes {
		f.Seek(fi.Size()-tailBytes, io.SeekStart)
	}
	b, _ := io.ReadAll(io.LimitReader(f, tailBytes))
	return b
}

// runsHugMsg: an open call of the session runs hug msg (or hug message):
// a bash command, a batch of them, a script.
func runsHugMsg(calls []toolCall) bool {
	for _, c := range calls {
		if anyString(c.Input, func(s string) bool {
			return strings.Contains(s, "hug msg") || strings.Contains(s, "hug message") || strings.Contains(s, "hug whoami")
		}) {
			return true
		}
	}
	return false
}

func anyString(v any, f func(string) bool) bool {
	switch v := v.(type) {
	case string:
		return f(v)
	case map[string]any:
		for _, x := range v {
			if anyString(x, f) {
				return true
			}
		}
	case []any:
		for _, x := range v {
			if anyString(x, f) {
				return true
			}
		}
	}
	return false
}

// callsTool: an open call of the session is MCP tool (msg_send) with args:
// directly (mcp__SERVER__msg_send), through jcode's mcp tool (action call,
// tool msg_send, arguments), inside a batch, or in a codemode script that
// names the tool and every string argument.
func callsTool(calls []toolCall, tool string, args map[string]any) bool {
	isTool := func(n string) bool { return n == tool || strings.HasSuffix(n, "__"+tool) }
	for _, c := range calls {
		switch {
		case isTool(c.Name):
			if subset(args, c.Input) {
				return true
			}
		case c.Name == "mcp":
			if t, _ := c.Input["tool"].(string); isTool(t) {
				a, _ := c.Input["arguments"].(map[string]any)
				if subset(args, a) {
					return true
				}
			}
		case c.Name == "batch":
			calls, _ := c.Input["tool_calls"].([]any)
			for _, x := range calls {
				if m, ok := x.(map[string]any); ok {
					if t, _ := m["tool"].(string); isTool(t) && subset(args, m) {
						return true
					}
				}
			}
		case c.Name == "codemode":
			code, _ := c.Input["code"].(string)
			if strings.Contains(code, tool) && !anyString(args, func(s string) bool { return !strings.Contains(code, s) }) {
				return true
			}
		}
	}
	return false
}

// nonLiteral: the first string argument that an open codemode call naming
// tool does not hold literally in its script, "" when there is none (no such
// call, or every argument is written out). Such a call cannot be verified:
// pig records the script, not the calls it makes (wmvp49).
func nonLiteral(calls []toolCall, tool string, args map[string]any) string {
	bad := ""
	for _, c := range calls {
		code, _ := c.Input["code"].(string)
		if c.Name != "codemode" || !strings.Contains(code, tool) {
			continue
		}
		anyString(args, func(s string) bool {
			if bad == "" && !strings.Contains(code, s) {
				bad = s
			}
			return false
		})
	}
	return bad
}

// subset: every argument is in the recorded input with the same value.
func subset(args, input map[string]any) bool {
	if input == nil {
		return len(args) == 0
	}
	for k, v := range args {
		if !reflect.DeepEqual(normal(v), normal(input[k])) {
			return false
		}
	}
	return true
}

func normal(v any) any {
	b, _ := json.Marshal(v)
	var out any
	json.Unmarshal(b, &out)
	return out
}

// place is where a folder is: its repository (the git common dir and the
// main checkout) and its client (name and root, "" outside any).
type place struct {
	Folder, GitDir, Repo string
	Client, ClientRoot   string
}

func locate(folder string) (place, error) {
	p := place{Folder: folder}
	if folder == "" {
		return p, nil
	}
	out, err := exec.Command(gitbin.Path(), "-C", folder, "rev-parse", "--path-format=absolute", "--git-common-dir").Output()
	if err == nil {
		p.GitDir = canonical(strings.TrimSpace(string(out)))
		if filepath.Base(p.GitDir) == ".git" {
			p.Repo = filepath.Dir(p.GitDir)
		} else {
			p.Repo = strings.TrimSuffix(p.GitDir, ".git")
		}
	}
	name, root, err := clientroot.Find(folder)
	if err != nil {
		return p, err
	}
	p.Client, p.ClientRoot = name, root
	return p, nil
}

func canonical(p string) string {
	p = filepath.Clean(p)
	if r, err := filepath.EvalSymlinks(p); err == nil {
		p = r
	}
	return p
}
