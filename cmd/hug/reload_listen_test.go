package main

import (
	"bufio"
	"context"
	"encoding/json"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

// A client on MCP 2026-07-28 (agy, 6pfrj7) sends no initialize: it opens
// with server/discover and keeps a subscriptions/listen request open for
// the whole session, which the server answers only when the subscription
// ends. That request is a standing stream, not work running: it must not
// hold a reload, and it must survive one.

func discoverLine(id string) string {
	return `{"jsonrpc":"2.0","id":` + id + `,"method":"server/discover","params":{"_meta":{"io.modelcontextprotocol/protocolVersion":"2026-07-28"}}}` + "\n"
}

func listenLine(id string) string {
	return `{"jsonrpc":"2.0","id":` + id + `,"method":"subscriptions/listen","params":{"_meta":{"io.modelcontextprotocol/protocolVersion":"2026-07-28"},"notifications":{"toolsListChanged":true}}}` + "\n"
}

// ackLine is the server's first message on a listen stream (go-sdk
// notifySubscriptionAcked); tools says whether it granted toolsListChanged.
func ackLine(id string, tools bool) string {
	n := `{}`
	if tools {
		n = `{"toolsListChanged":true}`
	}
	return `{"jsonrpc":"2.0","method":"notifications/subscriptions/acknowledged","params":{"_meta":{"io.modelcontextprotocol/subscriptionId":` + id + `},"notifications":` + n + `}}` + "\n"
}

func listChangedLine(id string) string {
	return `{"jsonrpc":"2.0","method":"notifications/tools/list_changed","params":{"_meta":{"io.modelcontextprotocol/subscriptionId":` + id + `}}}` + "\n"
}

func cancelLine(id string) string {
	return `{"jsonrpc":"2.0","method":"notifications/cancelled","params":{"requestId":` + id + `}}` + "\n"
}

func callLine(id string) string {
	return `{"jsonrpc":"2.0","id":` + id + `,"method":"tools/call","params":{"name":"task_list","arguments":{}}}` + "\n"
}

func resultLine(id string) string {
	return `{"jsonrpc":"2.0","id":` + id + `,"result":{}}` + "\n"
}

// handedOver is what a test reads from the resume file a reload wrote.
type handedOver struct {
	Pending []byte   `json:"pending"`
	Listens [][]byte `json:"listens"`
}

func (h handedOver) listens() []string {
	var out []string
	for _, l := range h.Listens {
		out = append(out, string(l))
	}
	return out
}

// listenRig is a reloader on a temp brew layout whose server is a channel
// of the lines it read, with each exec's resume file recorded (the exec
// fails, so the process stays). Nothing in it waits on a clock: serve and
// idleCheck run in the test's goroutine, exec is synchronous.
type listenRig struct {
	t         *testing.T
	dir, link string
	r         *reloader
	out, log  lockedBuf
	server    chan string // each line the server read
	execs     chan []byte // the resume file, per exec
}

func newListenRig(t *testing.T) *listenRig {
	t.Helper()
	g := &listenRig{t: t, dir: t.TempDir()}
	g.link = filepath.Join(g.dir, "bin", "hug")
	os.MkdirAll(filepath.Dir(g.link), 0o755)
	g.keg("0.0.1")
	if err := os.Symlink(filepath.Join("..", "Cellar", "hug", "0.0.1", "bin", "hug"), g.link); err != nil {
		t.Skipf("no symlinks: %v", err)
	}
	g.r = g.reloader(&g.out)
	return g
}

// reloader starts a reloader on the rig's launch path, as hug mcp does.
func (g *listenRig) reloader(out io.Writer) *reloader {
	r := newReloader(g.link, out, &g.log)
	r.probe = func(string) error { return nil }
	server, execs := make(chan string, 256), make(chan []byte, 8)
	g.server, g.execs = server, execs
	r.exec = func(path string, argv, env []string) error {
		for _, e := range env {
			if p, ok := strings.CutPrefix(e, resumeEnv+"="); ok {
				b, _ := os.ReadFile(p)
				execs <- b
			}
		}
		return os.ErrInvalid // stay in this process
	}
	go func() {
		br := bufio.NewReader(r)
		for {
			l, err := br.ReadString('\n')
			if l != "" {
				server <- l
			}
			if err != nil {
				return
			}
		}
	}()
	g.t.Cleanup(func() { r.pw.Close() })
	return r
}

func (g *listenRig) keg(v string) {
	p := filepath.Join(g.dir, "Cellar", "hug", v, "bin", "hug")
	os.MkdirAll(filepath.Dir(p), 0o755)
	os.WriteFile(p, []byte("hug "+v), 0o755)
}

// upgrade moves bin/hug to keg v, as brew does.
func (g *listenRig) upgrade(v string) {
	g.t.Helper()
	g.keg(v)
	os.Remove(g.link)
	if err := os.Symlink(filepath.Join("..", "Cellar", "hug", v, "bin", "hug"), g.link); err != nil {
		g.t.Fatal(err)
	}
}

// send passes one client line to the server, as the pump does.
func (g *listenRig) send(line string) {
	g.t.Helper()
	if !g.r.serve([]byte(line), []byte(line)) {
		g.t.Fatal("the server is gone")
	}
	if got := <-g.server; got != line {
		g.t.Fatalf("the server read %q, want %q", got, line)
	}
}

// execd is the resume file of the exec that has happened, if one has.
func (g *listenRig) execd() (handedOver, []byte, bool) {
	select {
	case b := <-g.execs:
		var h handedOver
		if err := json.Unmarshal(b, &h); err != nil {
			g.t.Fatalf("resume file %q: %v", b, err)
		}
		return h, b, true
	default:
		return handedOver{}, nil, false
	}
}

// agy's session (6pfrj7): discover, then a listen held open. An idle hug
// mcp is upgraded under it: it reloads, and hands on the listen still
// open, not one the client cancelled or one the server answered.
func TestIdleReloadWithOpenSubscription(t *testing.T) {
	g := newListenRig(t)
	g.send(discoverLine("1"))
	g.r.Write([]byte(resultLine("1")))
	g.send(listenLine("3"))
	g.r.Write([]byte(ackLine("3", true)))
	g.send(listenLine("5")) // cancelled before the upgrade
	g.r.Write([]byte(ackLine("5", true)))
	g.send(cancelLine("5"))
	g.send(listenLine("6")) // nothing granted: the server answers it at once
	g.r.Write([]byte(ackLine("6", false)))
	g.r.Write([]byte(resultLine("6")))
	g.upgrade("0.0.2")
	g.r.idleCheck(nil, false) // seen changed
	g.r.idleCheck(nil, false) // held still: reload
	h, _, ok := g.execd()
	if !ok {
		t.Fatalf("no idle reload with only a subscriptions/listen open (agy holds one for the session); log:\n%s", g.log.String())
	}
	if len(h.Pending) != 0 {
		t.Errorf("idle hand-over carried pending bytes %q", h.Pending)
	}
	if got, want := h.listens(), []string{listenLine("3")}; strings.Join(got, "") != strings.Join(want, "") {
		t.Errorf("handed-over listens %q, want only the open one %q", got, want)
	}
}

// A request after the upgrade reloads at once: the open listen is not a
// running request to drain for drainWait (30 s), and the request is served
// by the new hug.
func TestReloadAtRequestWithOpenSubscription(t *testing.T) {
	g := newListenRig(t)
	g.send(discoverLine("1"))
	g.r.Write([]byte(resultLine("1")))
	g.send(listenLine("3"))
	g.r.Write([]byte(ackLine("3", true)))
	g.upgrade("0.0.2")
	g.send(callLine("4"))
	h, _, ok := g.execd()
	if !ok {
		t.Fatalf("the call after the upgrade was not handed to the new hug; log:\n%s", g.log.String())
	}
	if string(h.Pending) != callLine("4") {
		t.Errorf("pending %q, want the call %q", h.Pending, callLine("4"))
	}
	if strings.Contains(g.log.String(), "still running") {
		t.Errorf("the open listen was waited for as a running request:\n%s", g.log.String())
	}
}

// The new hug replays every handed-over listen (ids 3 and 7) to its server
// before the held call, drops exactly one replayed ack per listen (the
// client has it) and sends in its place one tools/list_changed on that
// subscription, since the tools may differ in the new hug. Every other
// message passes as is, and the next reload hands the listens on again.
func TestResumeReplaysSubscriptions(t *testing.T) {
	g := newListenRig(t)
	g.send(discoverLine("1"))
	g.r.Write([]byte(resultLine("1")))
	g.send(listenLine("3"))
	g.r.Write([]byte(ackLine("3", true)))
	g.send(listenLine("7"))
	g.r.Write([]byte(ackLine("7", true)))
	g.upgrade("0.0.2")
	g.send(callLine("4"))
	_, raw, ok := g.execd()
	if !ok {
		t.Fatalf("no hand-over at the call after the upgrade; log:\n%s", g.log.String())
	}
	var st resumeState
	if err := json.Unmarshal(raw, &st); err != nil {
		t.Fatal(err)
	}

	// The new hug: same launch path, now the 0.0.2 keg.
	var out2 lockedBuf
	r2 := g.reloader(&out2)
	src, client := io.Pipe()
	defer client.Close()
	go r2.pump(src, &st)
	for i, want := range []string{listenLine("3"), listenLine("7"), callLine("4")} {
		if got := <-g.server; got != want {
			t.Fatalf("server line %d after the reload: %q, want %q", i, got, want)
		}
	}
	r2.Write([]byte(ackLine("3", true)))
	r2.Write([]byte(ackLine("7", true)))
	r2.Write([]byte(resultLine("4")))
	r2.Write([]byte(ackLine("3", true))) // not a replay's any more: passes
	client.Write([]byte(listenLine("9")))
	if got := <-g.server; got != listenLine("9") {
		t.Fatalf("server read %q, want listen 9", got)
	}
	r2.Write([]byte(ackLine("9", true)))
	want := listChangedLine("3") + listChangedLine("7") + resultLine("4") + ackLine("3", true) + ackLine("9", true)
	if got := out2.String(); got != want {
		t.Errorf("the client got\n%s\nwant\n%s", got, want)
	}

	// The next upgrade hands all three on.
	g.upgrade("0.0.3")
	client.Write([]byte(callLine("10")))
	if got := <-g.server; got != callLine("10") {
		t.Fatalf("server read %q, want call 10", got)
	}
	h, _, ok := g.execd()
	if !ok {
		t.Fatalf("no second hand-over; log:\n%s", g.log.String())
	}
	if got, want := strings.Join(h.listens(), ""), listenLine("3")+listenLine("7")+listenLine("9"); got != want {
		t.Errorf("second hand-over listens %q, want %q", got, want)
	}
}

// startMCPWith is startMCP with client options.
func startMCPWith(t *testing.T, dir, bin string, opts *sdk.ClientOptions) *brewRig {
	t.Helper()
	repo, home := filepath.Join(dir, "repo"), filepath.Join(dir, "home")
	gitRepo(t, repo)
	ctx, cancel := context.WithTimeout(context.Background(), 120*time.Second)
	t.Cleanup(cancel)
	cmd := exec.Command(bin, "mcp")
	cmd.Dir = repo
	cmd.Env = mcpEnv(dir, home)
	stderr := &lockedBuf{}
	cmd.Stderr = stderr
	cs, err := sdk.NewClient(&sdk.Implementation{Name: "t", Version: "0"}, opts).Connect(ctx, &sdk.CommandTransport{Command: cmd}, nil)
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	t.Cleanup(func() { cs.Close() })
	return &brewRig{t: t, dir: dir, link: bin, stderr: stderr, cmd: cmd, cs: cs, ctx: ctx}
}

// subscribedRig is a brew layout whose client asks for tools/list_changed,
// so the go-sdk client opens with server/discover and subscriptions/listen,
// as agy does; changed gets each tools/list_changed.
func subscribedRig(t *testing.T) (*brewRig, chan struct{}) {
	if runtime.GOOS == "windows" {
		t.Skip("no exec on Windows: the server stops and the app restarts it (TestMCPStopsForRestartWithoutExec)")
	}
	if testing.Short() {
		t.Skip("builds the hug binary twice")
	}
	dir := t.TempDir()
	link := filepath.Join(dir, "bin", "hug")
	cachedHug(t, keg(dir, "0.0.1"), "0.0.1-old")
	os.MkdirAll(filepath.Dir(link), 0o755)
	if err := os.Symlink(filepath.Join("..", "Cellar", "hug", "0.0.1", "bin", "hug"), link); err != nil {
		t.Skipf("no symlinks here: %v", err)
	}
	changed := make(chan struct{}, 16)
	r := startMCPWith(t, dir, link, &sdk.ClientOptions{
		ToolListChangedHandler: func(context.Context, *sdk.ToolListChangedRequest) { changed <- struct{}{} },
	})
	if v, err := callVersion(r.ctx, r.cs, "task_list"); err != nil || v != "0.0.1-old" {
		t.Fatalf("before the upgrade: version %q, err %v", v, err)
	}
	select {
	case <-changed:
		t.Fatal("a tools/list_changed before any upgrade")
	default:
	}
	return r, changed
}

// 6pfrj7 check 1, end to end: a client with a listen open (agy's protocol)
// sends nothing after brew upgrades hug; the same process reloads into the
// new hug by itself, the client hears tools/list_changed on its listen, and
// the next call is answered by the new hug.
func TestMCPReloadsWhileIdleWithSubscription(t *testing.T) {
	r, changed := subscribedRig(t)
	pid := r.cmd.Process.Pid
	r.upgrade()
	select {
	case <-changed:
	case <-r.ctx.Done():
		t.Fatalf("no tools/list_changed on the listen after the upgrade, with no request sent; stderr:\n%s", r.stderr)
	}
	// The new hug says it reloaded on stderr, a pipe of its own: the
	// tools/list_changed on stdout can come first (CI 48394720081, ubuntu).
	// Wait for the line; a reload that never happened is the rig's 120 s.
	for !strings.Contains(r.stderr.String(), "reloaded as hug 0.0.2-new (was 0.0.1-old), same connection") {
		select {
		case <-r.ctx.Done():
			t.Fatalf("tools/list_changed without a reload; stderr:\n%s", r.stderr)
		case <-time.After(10 * time.Millisecond):
		}
	}
	if v, err := callVersion(r.ctx, r.cs, "task_list"); err != nil || v != "0.0.2-new" {
		t.Fatalf("after the idle reload: version %q, err %v; stderr:\n%s", v, err, r.stderr)
	}
	if r.cmd.Process.Pid != pid {
		t.Fatal("pid changed")
	}
}

// The call right after the upgrade is answered by the new hug: the open
// listen is not drained as a running request.
func TestMCPRequestAfterUpgradeWithSubscription(t *testing.T) {
	r, _ := subscribedRig(t)
	r.upgrade()
	if v, err := callVersion(r.ctx, r.cs, "task_list"); err != nil || v != "0.0.2-new" {
		t.Fatalf("the call after the upgrade: version %q, err %v; stderr:\n%s", v, err, r.stderr)
	}
	if strings.Contains(r.stderr.String(), "still running") {
		t.Fatalf("the open listen was drained as a running request; stderr:\n%s", r.stderr)
	}
}

// resumeWith starts a second reloader on the rig from st, as the new hug
// does, with its client output in out; client writes the client's lines.
func (g *listenRig) resumeWith(t *testing.T, st *resumeState, out io.Writer) (*reloader, *io.PipeWriter) {
	t.Helper()
	r2 := g.reloader(out)
	src, client := io.Pipe()
	t.Cleanup(func() { client.Close() })
	go r2.pump(src, st)
	return r2, client
}

// A session from before 2026-07-28 (jcode: initialize, no listen) resumes
// as it did: the initialize and initialized are replayed, nothing else,
// and no message to the client is dropped or added, a tools/list_changed
// and an ack included.
func TestResumeWithoutListensUnchanged(t *testing.T) {
	g := newListenRig(t)
	var out lockedBuf
	r2, client := g.resumeWith(t, &resumeState{Init: []byte(initLine), Initialized: true, From: "0.0.1"}, &out)
	client.Write([]byte(callLine("2")))
	var got []string
	for len(got) < 3 {
		got = append(got, <-g.server)
	}
	replayedInit := `{"id":` + replayID + `,"jsonrpc":"2.0","method":"initialize","params":{"protocolVersion":"2025-06-18"}}` + "\n"
	if got[0] != replayedInit || got[1] != initedLine || got[2] != callLine("2") {
		t.Fatalf("the server read %q", got)
	}
	r2.Write([]byte(`{"jsonrpc":"2.0","id":` + replayID + `,"result":{}}` + "\n"))
	r2.Write([]byte(resultLine("2")))
	r2.Write([]byte(`{"jsonrpc":"2.0","method":"notifications/tools/list_changed"}` + "\n"))
	r2.Write([]byte(ackLine("3", true)))
	if got, want := out.String(), resultLine("2")+`{"jsonrpc":"2.0","method":"notifications/tools/list_changed"}`+"\n"+ackLine("3", true); got != want {
		t.Errorf("the client got\n%s\nwant\n%s", got, want)
	}
}

// A replayed listen whose ack does not grant toolsListChanged: the ack is
// dropped and nothing is sent in its place.
func TestResumeUngrantedListenSendsNothing(t *testing.T) {
	g := newListenRig(t)
	var out lockedBuf
	r2, client := g.resumeWith(t, &resumeState{Listens: [][]byte{[]byte(listenLine("3"))}, From: "0.0.1"}, &out)
	client.Write([]byte(callLine("4")))
	for _, want := range []string{listenLine("3"), callLine("4")} {
		if got := <-g.server; got != want {
			t.Fatalf("server read %q, want %q", got, want)
		}
	}
	r2.Write([]byte(ackLine("3", false)))
	r2.Write([]byte(resultLine("4")))
	if got, want := out.String(), resultLine("4"); got != want {
		t.Errorf("the client got %q, want %q", got, want)
	}
}

// A listen in a batch is kept as itself: the hand-over carries the listen
// alone, not the call beside it.
func TestBatchedListenHandedOverAlone(t *testing.T) {
	g := newListenRig(t)
	batch := `[` + strings.TrimSpace(listenLine("3")) + `,` + strings.TrimSpace(callLine("4")) + `]` + "\n"
	g.send(batch)
	g.r.Write([]byte(ackLine("3", true)))
	g.r.Write([]byte(resultLine("4")))
	g.upgrade("0.0.2")
	g.r.idleCheck(nil, false)
	g.r.idleCheck(nil, false)
	h, _, ok := g.execd()
	if !ok {
		t.Fatalf("no idle reload with a batched listen open; log:\n%s", g.log.String())
	}
	if got, want := strings.Join(h.listens(), ""), listenLine("3"); got != want {
		t.Errorf("handed-over listens %q, want %q", got, want)
	}
}

// Only an ack alone is the replay's: a notification on the replayed
// listen before it, or an ack inside a batch, passes as is.
func TestResumeAckSwapOnlyForAckAlone(t *testing.T) {
	g := newListenRig(t)
	var out lockedBuf
	r2, client := g.resumeWith(t, &resumeState{Listens: [][]byte{[]byte(listenLine("3"))}, From: "0.0.1"}, &out)
	client.Write([]byte(callLine("4")))
	for _, want := range []string{listenLine("3"), callLine("4")} {
		if got := <-g.server; got != want {
			t.Fatalf("server read %q, want %q", got, want)
		}
	}
	batch := `[` + strings.TrimSpace(ackLine("3", true)) + `,` + strings.TrimSpace(resultLine("4")) + `]` + "\n"
	r2.Write([]byte(listChangedLine("3")))
	r2.Write([]byte(batch))
	r2.Write([]byte(ackLine("3", true)))
	if got, want := out.String(), listChangedLine("3")+batch+listChangedLine("3"); got != want {
		t.Errorf("the client got\n%s\nwant\n%s", got, want)
	}
}

// An ack is the replay's only when it is for a replayed listen whose ack
// is still due: the ack of a listen the client opens after the reload
// passes as is, even while a replayed ack is still due.
func TestResumeNewListenAckPassesWhileReplayedAckDue(t *testing.T) {
	g := newListenRig(t)
	var out lockedBuf
	r2, client := g.resumeWith(t, &resumeState{Listens: [][]byte{[]byte(listenLine("3"))}, From: "0.0.1"}, &out)
	client.Write([]byte(listenLine("9")))
	for _, want := range []string{listenLine("3"), listenLine("9")} {
		if got := <-g.server; got != want {
			t.Fatalf("server read %q, want %q", got, want)
		}
	}
	r2.Write([]byte(ackLine("9", true))) // listen 3's ack is still due
	r2.Write([]byte(ackLine("3", true)))
	if got, want := out.String(), ackLine("9", true)+listChangedLine("3"); got != want {
		t.Errorf("the client got\n%s\nwant\n%s", got, want)
	}
}

// A subscriptions/listen with no id (or a null one) is a notification, not
// a request: it opens nothing, so it is not kept and a reload does not
// hand it on to be replayed.
func TestListenNotificationNotHandedOver(t *testing.T) {
	g := newListenRig(t)
	noID := `{"jsonrpc":"2.0","method":"subscriptions/listen","params":{"_meta":{"io.modelcontextprotocol/protocolVersion":"2026-07-28"},"notifications":{"toolsListChanged":true}}}` + "\n"
	nullID := `{"jsonrpc":"2.0","id":null,"method":"subscriptions/listen","params":{"_meta":{"io.modelcontextprotocol/protocolVersion":"2026-07-28"},"notifications":{"toolsListChanged":true}}}` + "\n"
	g.send(discoverLine("1"))
	g.r.Write([]byte(resultLine("1")))
	g.send(noID)
	g.send(nullID)
	g.send(listenLine("3"))
	g.r.Write([]byte(ackLine("3", true)))
	g.upgrade("0.0.2")
	g.r.idleCheck(nil, false)
	g.r.idleCheck(nil, false)
	h, _, ok := g.execd()
	if !ok {
		t.Fatalf("no idle reload; log:\n%s", g.log.String())
	}
	if got, want := strings.Join(h.listens(), ""), listenLine("3"); got != want {
		t.Errorf("handed-over listens %q, want only the request %q", got, want)
	}
}
