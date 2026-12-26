package msg

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/veridit/hug/huginn/agylive"
	"github.com/veridit/hug/huginn/agylive/agytest"
	"github.com/veridit/hug/huginn/piginbox"
)

// grw097: Antigravity conversations and PiG runs in the test world, as
// the probes on agy 1.5.26 and pig 1.7.0 saw them.

// agyConv is one Antigravity conversation: its own Language Server
// (agytest.LS), the agy process (a fake pid that runs, the shell's
// parent and the server's listener), its transcript, and its folder.
type agyConv struct {
	w          *world
	id, token  string
	ls         *agytest.LS
	pid        int
	transcript string
	folder     string
	step       int
}

// pigSessionID is the id of a world's n-th pig run. It is made of n alone, never
// of a pid: hug seeds the name it picks for an unnamed session with the id, so
// an id that changes between runs changes the name, and sometimes into one the
// test uses itself (8xb201). The seeds are those whose picked name no test of
// this package quotes (TestPigIDsAvoidTestNames checks it; when a test starts
// using another name, it names the seed to drop).
var pigSeeds = []int{2, 3, 4, 5, 7, 8, 9, 14, 16, 17, 18, 21, 22, 23, 24, 26, 27, 29, 32, 34, 36}

func pigSessionID(n int) string {
	if n < 1 || n > len(pigSeeds) {
		panic(fmt.Sprintf("pigSessionID(%d): a world starts at most %d pig runs; add seeds to pigSeeds (TestPigIDsAvoidTestNames shows which are safe)", n, len(pigSeeds)))
	}
	return fmt.Sprintf("019b0000-0000-7000-8000-%012d", pigSeeds[n-1])
}

func (w *world) newPID() int {
	w.nextPID++
	w.running[w.nextPID] = true
	return w.nextPID
}

// agy starts an Antigravity conversation in folder, started from a jcode
// bash under daemon (as agy -p from a jcode session): hug's hook has seen
// it (agylive.Seen) unless unseen.
func (w *world) agy(folder string) *agyConv {
	w.t.Helper()
	if w.agyExe == "" {
		w.agyExe, w.agyLog, w.agySent = agytest.AgentAPI(w.t, "tok-agy")
	}
	n := w.nextPID + 1
	c := &agyConv{w: w, id: fmt.Sprintf("0000%04d-1974-439f-87b5-6edda521c86b", n%10000), token: "tok-agy", folder: folder}
	c.ls = agytest.NewLS(w.t, c.token)
	c.ls.Set(c.id, "RUN_STATE_IDLE", false)
	c.pid = w.newPID()
	w.parents[c.pid] = w.daemon
	w.listener[c.ls.Addr()] = c.pid
	c.transcript = filepath.Join(w.root, "gemini", "brain", c.id, ".system_generated", "logs", "transcript_full.jsonl")
	must(w.t, os.MkdirAll(filepath.Dir(c.transcript), 0o700))
	c.add(map[string]any{"source": "USER_EXPLICIT", "type": "USER_INPUT", "status": "DONE", "content": "<USER_REQUEST>\nwork\n</USER_REQUEST>"})
	must(w.t, agylive.Seen(w.agyBase, c.id, c.pid, c.transcript, folder))
	return c
}

func (c *agyConv) add(step map[string]any) {
	step["step_index"] = c.step
	c.step++
	b, _ := json.Marshal(step)
	f, err := os.OpenFile(c.transcript, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	must(c.w.t, err)
	defer f.Close()
	f.Write(append(b, '\n'))
}

// calls writes a PLANNER_RESPONSE with tool calls, as agy does before it
// runs them; done writes their results.
func (c *agyConv) calls(calls ...map[string]any) {
	c.add(map[string]any{"source": "MODEL", "type": "PLANNER_RESPONSE", "status": "DONE", "tool_calls": calls})
}

func (c *agyConv) done(n int) {
	for i := 0; i < n; i++ {
		c.add(map[string]any{"source": "MODEL", "type": "GENERIC", "status": "DONE", "content": "Command exited with code 0."})
	}
}

// env is the environment of conv's run_command shell: agy's variables
// and, leaked from the jcode bash that started agy, extra.
func (c *agyConv) env(extra map[string]string) map[string]string {
	m := map[string]string{
		"ANTIGRAVITY_CONVERSATION_ID": c.id,
		"ANTIGRAVITY_LS_ADDRESS":      c.ls.Addr(),
		"ANTIGRAVITY_CSRF_TOKEN":      c.token,
		"ANTIGRAVITY_AGENTAPI_EXE":    c.w.agyExe,
		"ANTIGRAVITY_APP_DATA_DIR":    filepath.Join(c.w.root, "gemini"),
	}
	for k, v := range extra {
		m[k] = v
	}
	return m
}

// cli runs hug msg ARGS --json from conv's run_command shell, the call in
// its transcript first, its result after.
func (c *agyConv) cli(args ...string) (map[string]any, int, string) {
	return c.cliEnv(nil, args...)
}

func (c *agyConv) cliEnv(extra map[string]string, args ...string) (map[string]any, int, string) {
	c.w.t.Helper()
	cmd := "hug msg"
	for _, a := range args {
		cmd += " " + strconv.Quote(a)
	}
	c.calls(map[string]any{"name": "run_command", "args": map[string]any{"CommandLine": cmd, "Cwd": c.folder, "WaitMsBeforeAsync": 5000}})
	defer c.done(1)
	return c.w.runAs(c.pid, c.folder, c.env(extra), args...)
}

// runAs is hug msg ARGS --json run by a shell whose parent is parent,
// with env as its environment (only).
func (w *world) runAs(parent int, folder string, env map[string]string, args ...string) (map[string]any, int, string) {
	w.t.Helper()
	hug := w.newPID()
	w.parents[hug] = parent
	saved := w.getenv
	w.getenv = env
	defer func() { w.getenv = saved }()
	e := w.env(folder)
	e.PID = hug
	return w.run(e, args...)
}

// sent are the messages agentapi handed to conversations.
func (w *world) agySentTo(conv string) []string {
	var out []string
	for _, l := range agytest.Calls(w.agyLog) {
		if strings.Contains(l, "send-message") && strings.Contains(l, " "+conv+" ") {
			out = append(out, l)
		}
	}
	return out
}

// pigRun is one pig run with hug's extension: the pig process (a fake pid
// that runs), the extension (a real process, its inbox keyed by its pid,
// as piginbox prunes dead ones), its session file and what it was sent.
type pigRun struct {
	w       *world
	id      string
	pid     int // pig
	ext     int // hug's extension
	file    string
	folder  string
	n       int
	mu      sync.Mutex
	got     []string
	stopped chan struct{}
	extCmd  *exec.Cmd // the extension's process (a sleep)
	reap    func()    // waits for it once it was killed (a pig reaps its children)
}

func (w *world) pig(folder string) *pigRun {
	w.t.Helper()
	sleep := exec.Command("sleep", "600")
	must(w.t, sleep.Start())
	var reap sync.Once
	w.t.Cleanup(func() { sleep.Process.Kill(); reap.Do(func() { sleep.Wait() }) })
	r := &pigRun{w: w, pid: w.newPID(), ext: sleep.Process.Pid, folder: folder, stopped: make(chan struct{}), extCmd: sleep}
	r.reap = func() { reap.Do(func() { sleep.Wait() }) }
	w.parents[r.pid] = w.daemon
	w.pigSeq++
	r.id = pigSessionID(w.pigSeq)
	r.file = filepath.Join(w.pigDir, "sessions", "--"+strings.ReplaceAll(strings.Trim(folder, "/"), "/", "-")+"--", "2026-12-08T18-34-21-141Z_"+r.id+".jsonl")
	must(w.t, os.MkdirAll(filepath.Dir(r.file), 0o700))
	r.line(map[string]any{"type": "session", "version": 3, "id": r.id, "timestamp": "2026-12-08T18:34:21.141Z", "cwd": folder})
	// The run's pig (a fake pid) and its extension's process (the sleep),
	// as the system lists them (piginbox.Procs: fakeProcs).
	fakeProc(r.pid, w.daemon, fmt.Sprintf("pig %d", r.pid))
	fakeProc(r.ext, r.pid, fmt.Sprintf("runner %d", r.ext))
	_, err := piginbox.RegisterRun(w.pigDir, piginbox.Presence{PID: r.ext, Session: r.id, Cwd: folder, Started: time.Now(), PPID: r.pid, SessionFile: r.file,
		PigStart: fmt.Sprintf("pig %d", r.pid), RunnerStart: fmt.Sprintf("runner %d", r.ext)})
	must(w.t, err)
	done := make(chan struct{})
	w.t.Cleanup(func() { close(r.stopped); <-done })
	stop := r.stopped
	go func() {
		defer close(done)
		for {
			piginbox.Take(w.pigDir, r.ext, r.id, func(m string) error {
				r.mu.Lock()
				r.got = append(r.got, m)
				r.mu.Unlock()
				return nil
			})
			select {
			case <-stop:
				return
			case <-time.After(20 * time.Millisecond):
			}
		}
	}()
	return r
}

func (r *pigRun) line(v any) {
	b, _ := json.Marshal(v)
	f, err := os.OpenFile(r.file, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	must(r.w.t, err)
	defer f.Close()
	f.Write(append(b, '\n'))
}

// call writes an assistant toolCall, as pig does before it runs it; the
// returned func writes its toolResult.
func (r *pigRun) call(name string, args map[string]any) func() {
	r.n++
	id := fmt.Sprintf("toolu_%s_%d", r.id[len(r.id)-6:], r.n)
	r.line(map[string]any{"type": "message", "id": id + "m", "message": map[string]any{"role": "assistant", "content": []any{map[string]any{"type": "toolCall", "id": id, "name": name, "arguments": args}}}})
	return func() {
		r.line(map[string]any{"type": "message", "id": id + "r", "message": map[string]any{"role": "toolResult", "toolCallId": id, "toolName": name, "content": []any{map[string]any{"type": "text", "text": "ok"}}}})
	}
}

func (r *pigRun) env(extra map[string]string) map[string]string {
	m := map[string]string{"PI_SESSION_ID": r.id, "PI_SESSION_FILE": r.file}
	for k, v := range extra {
		m[k] = v
	}
	return m
}

// cli runs hug msg ARGS --json from the run's bash tool.
func (r *pigRun) cli(args ...string) (map[string]any, int, string) {
	r.w.t.Helper()
	cmd := "hug msg"
	for _, a := range args {
		cmd += " " + strconv.Quote(a)
	}
	defer r.call("bash", map[string]any{"command": cmd})()
	return r.w.runAs(r.pid, r.folder, r.env(nil), args...)
}

func (r *pigRun) received() []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]string(nil), r.got...)
}

// mcpUnder is a hug mcp started by process parent (agy or pig).
func (w *world) mcpUnder(parent int) *mcpClient {
	w.t.Helper()
	return w.mcpWithEnv(parent, func(string) string { return "" }) // hug mcp gets no ANTIGRAVITY_* (sqrsna)
}

// mcpUnderPig is a hug mcp that pig started: pig gives it PI_CODING_AGENT.
func (w *world) mcpUnderPig(parent int) *mcpClient {
	w.t.Helper()
	return w.mcpWithEnv(parent, func(k string) string {
		if k == "PI_CODING_AGENT" {
			return "true"
		}
		return ""
	})
}

func (w *world) mcpWithEnv(parent int, getenv func(string) string) *mcpClient {
	w.t.Helper()
	ctx := context.Background()
	s := sdk.NewServer(&sdk.Implementation{Name: "hug", Version: "test"}, nil)
	e := w.env(w.root)
	e.PID = w.newPID()
	w.parents[e.PID] = parent
	e.Getenv = getenv
	Register(s, e)
	st, ct := sdk.NewInMemoryTransports()
	ss, err := s.Connect(ctx, st, nil)
	must(w.t, err)
	w.t.Cleanup(func() { ss.Close() })
	cs, err := sdk.NewClient(&sdk.Implementation{Name: "agent", Version: "test"}, nil).Connect(ctx, ct, nil)
	must(w.t, err)
	w.t.Cleanup(func() { cs.Close() })
	return &mcpClient{t: w.t, w: w, cs: cs}
}

// agyMCP is conv calling hug's MCP tool with args through call_mcp_tool.
func (c *agyConv) mcp(m *mcpClient, tool string, args map[string]any) (map[string]any, bool, string) {
	c.calls(map[string]any{"name": "call_mcp_tool", "args": map[string]any{"ServerName": "hug", "ToolName": tool, "Arguments": args}})
	defer c.done(1)
	return m.raw(tool, args)
}

// mcp is the pig run calling hug's MCP tool from codemode, as pig 1.7.0
// does.
func (r *pigRun) mcp(m *mcpClient, tool string, args map[string]any) (map[string]any, bool, string) {
	b, _ := json.Marshal(args)
	defer r.call("codemode", map[string]any{"code": "const r = await tools.mcp__hug__" + tool + "(" + string(b) + "); return r;"})()
	return m.raw(tool, args)
}

// jcodeDaemon is the world's jcode daemon taking notify_session on a
// socket (JCODE_SOCKET), as harness.Notify speaks to it: this test
// process, so its peer pid is every session's owner.
type jcodeDaemon struct {
	mu  sync.Mutex
	got map[string][]string
}

func (w *world) jcodeDaemon() *jcodeDaemon {
	w.t.Helper()
	dir, err := os.MkdirTemp("", "jc")
	must(w.t, err)
	w.t.Cleanup(func() { os.RemoveAll(dir) })
	sock := filepath.Join(dir, "jcode.sock")
	l, err := net.Listen("unix", sock)
	must(w.t, err)
	w.t.Cleanup(func() { l.Close() })
	d := &jcodeDaemon{got: map[string][]string{}}
	go func() {
		for {
			c, err := l.Accept()
			if err != nil {
				return
			}
			go func(c net.Conn) {
				defer c.Close()
				sc := bufio.NewScanner(c)
				sc.Buffer(make([]byte, 0, 64<<10), 16<<20)
				for sc.Scan() {
					var req map[string]any
					json.Unmarshal(sc.Bytes(), &req)
					id := req["id"]
					reply := func(v map[string]any) { b, _ := json.Marshal(v); c.Write(append(b, '\n')) }
					reply(map[string]any{"type": "ack", "id": id})
					if req["type"] != "notify_session" {
						continue
					}
					sid, _ := req["session_id"].(string)
					m, _ := req["message"].(string)
					d.mu.Lock()
					d.got[sid] = append(d.got[sid], m)
					d.mu.Unlock()
					reply(map[string]any{"type": "done", "id": id})
				}
			}(c)
		}
	}()
	w.socket = sock
	return d
}

func (d *jcodeDaemon) to(sid string) []string {
	d.mu.Lock()
	defer d.mu.Unlock()
	return append([]string(nil), d.got[sid]...)
}

// fakeProcs is the process table piginbox.Procs reads in these tests: the
// fake pigs and their extensions' processes (0971dm).
var (
	fakeProcsMu sync.Mutex
	fakeProcs   = map[int]piginbox.Proc{}
)

func fakeProc(pid, ppid int, start string) {
	fakeProcsMu.Lock()
	defer fakeProcsMu.Unlock()
	fakeProcs[pid] = piginbox.Proc{PPID: ppid, Start: start}
}

func listFakeProcs() map[int]piginbox.Proc {
	fakeProcsMu.Lock()
	defer fakeProcsMu.Unlock()
	out := make(map[int]piginbox.Proc, len(fakeProcs))
	for k, v := range fakeProcs {
		out[k] = v
	}
	return out
}

// stopExtension ends the run's extension process while its pig runs on, as
// hugr's pkill ended pig's Go extension cell (0971dm): nothing takes from
// its inbox any more.
func (r *pigRun) stopExtension() {
	r.w.t.Helper()
	close(r.stopped)
	r.stopped = make(chan struct{}) // the cleanup closes this one
	fakeProcsMu.Lock()
	delete(fakeProcs, r.ext)
	fakeProcsMu.Unlock()
	r.extCmd.Process.Kill()
	r.reap() // not a zombie: a pig reaps the processes it started
}
