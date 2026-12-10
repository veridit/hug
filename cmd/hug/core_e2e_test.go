package main

import (
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/veridit/hug/internal/core"
)

// y61j85, with the real binary and a scratch HUG_HOME: the first hug mcp
// starts a serve, the next says hello to it, hug core status lists them and
// when each went away, and every tool works with the serve gone.
type coreRig struct {
	t    *testing.T
	exe  string
	env  []string
	repo string
}

func newCoreRig(t *testing.T) *coreRig {
	t.Helper()
	if testing.Short() || runtime.GOOS == "windows" {
		t.Skip("builds hug and runs unix-socket processes")
	}
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	exe := filepath.Join(dir, "hug")
	// As the release build does: the version in main and in the memory part.
	b := exec.Command("go", "build", "-ldflags", "-X main.Version=v9.9.9 -X github.com/veridit/hug/muninn/run.Version=v9.9.9", "-o", exe, ".")
	b.Env = append(os.Environ(), "GOMAXPROCS=2", "GOFLAGS=-p=2")
	if o, err := b.CombinedOutput(); err != nil {
		t.Fatalf("build: %v\n%s", err, o)
	}
	repo := filepath.Join(dir, "repo")
	for _, args := range [][]string{{"init", "-q", repo}, {"-C", repo, "config", "user.email", "t@example.com"}, {"-C", repo, "config", "user.name", "t"}} {
		if o, err := exec.Command("git", args...).CombinedOutput(); err != nil {
			t.Skipf("git unavailable: %v %s", err, o)
		}
	}
	var env []string
	for _, kv := range os.Environ() {
		k, _, _ := strings.Cut(kv, "=")
		if strings.HasPrefix(k, "HUG_") || strings.HasPrefix(k, "PI_") || strings.HasPrefix(k, "JCODE_") || strings.HasPrefix(k, "ANTIGRAVITY_") {
			continue
		}
		env = append(env, kv)
	}
	env = append(env, "HOME="+filepath.Join(dir, "home"), "HUG_HOME="+filepath.Join(dir, "hughome"), "HUG_NO_EMBED=1", "HUG_USER=tester")
	r := &coreRig{t: t, exe: exe, env: env, repo: repo}
	t.Cleanup(func() { // the serve this test started, by its own pid
		if rep, err := r.status(); err == nil && rep.ServePID > 0 {
			syscall.Kill(rep.ServePID, syscall.SIGKILL)
		}
	})
	return r
}

// mcp starts a hug mcp the test owns: its own process group, stdin held open.
func (r *coreRig) mcp() (*exec.Cmd, *sdk.ClientSession) {
	r.t.Helper()
	cmd := exec.Command(r.exe, "mcp")
	cmd.Dir, cmd.Env = r.repo, r.env
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cs, err := sdk.NewClient(&sdk.Implementation{Name: "t", Version: "0"}, nil).Connect(context.Background(), &sdk.CommandTransport{Command: cmd}, nil)
	if err != nil {
		r.t.Fatal(err)
	}
	r.t.Cleanup(func() {
		cs.Close()
		syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
	})
	return cmd, cs
}

func (r *coreRig) status() (core.Reply, error) {
	cmd := exec.Command(r.exe, "core", "status", "--json")
	cmd.Env = r.env
	out, err := cmd.Output()
	if err != nil {
		return core.Reply{}, err
	}
	var rep core.Reply
	return rep, json.Unmarshal(out, &rep)
}

// await polls hug core status until ok says so; a hang guard, not a speed bar.
func (r *coreRig) await(what string, ok func(core.Reply) bool) core.Reply {
	r.t.Helper()
	deadline := time.Now().Add(90 * time.Second)
	for {
		rep, err := r.status()
		if err == nil && ok(rep) {
			return rep
		}
		if time.Now().After(deadline) {
			r.t.Fatalf("never %s: status %+v %v", what, rep, err)
		}
		time.Sleep(50 * time.Millisecond)
	}
}

func live(rep core.Reply) (n int) {
	for _, c := range rep.Clients {
		if c.Left == nil {
			n++
		}
	}
	return
}

func (r *coreRig) toolWorks(cs *sdk.ClientSession) {
	r.t.Helper()
	res, err := cs.CallTool(context.Background(), &sdk.CallToolParams{Name: "task_types", Arguments: map[string]any{}})
	if err != nil || res.IsError {
		r.t.Fatalf("task_types: %v %+v", err, res)
	}
}

func ppid(t *testing.T, pid int) int {
	out, err := exec.Command("ps", "-o", "ppid=", "-p", strconv.Itoa(pid)).Output()
	if err != nil {
		t.Fatalf("ps %d: %v", pid, err)
	}
	n, _ := strconv.Atoi(strings.TrimSpace(string(out)))
	return n
}

func alive(pid int) bool { return syscall.Kill(pid, 0) == nil }

// Checks 1 and 2: with no serve running the first hug mcp starts one, a second
// says hello to the same serve, and status lists each with pid, harness,
// folder, version and when it connected; a client killed by pid shows as gone.
func TestFirstMCPStartsServeSecondSaysHello(t *testing.T) {
	r := newCoreRig(t)
	if _, err := r.status(); err == nil {
		t.Fatal("a serve answers before any hug mcp started")
	}
	a, _ := r.mcp()
	first := r.await("listed the first hug mcp", func(rep core.Reply) bool { return live(rep) == 1 })
	b, _ := r.mcp()
	both := r.await("listed both", func(rep core.Reply) bool { return live(rep) == 2 })
	if both.ServePID != first.ServePID {
		t.Fatalf("the second hug mcp started another serve: %d then %d", first.ServePID, both.ServePID)
	}
	if both.ServeVersion != "v9.9.9" {
		t.Fatalf("serve version %q", both.ServeVersion)
	}
	got := map[int]core.Client{}
	for _, c := range both.Clients {
		got[c.PID] = c
	}
	for _, p := range []int{a.Process.Pid, b.Process.Pid} {
		c, ok := got[p]
		if !ok || !c.Verified || c.Harness != "unknown" || c.Version != "v9.9.9" || c.Folder != r.repo || c.Connected.IsZero() || c.Left != nil {
			t.Fatalf("client %d: %+v (want verified, folder %s)", p, c, r.repo)
		}
	}
	if pp := ppid(t, both.ServePID); pp != 1 {
		t.Fatalf("the serve's parent is %d, want 1 (started through a launcher that exited)", pp)
	}
	if text := r.statusText(); !strings.Contains(text, strconv.Itoa(a.Process.Pid)) || !strings.Contains(text, "FOLDER") {
		t.Fatalf("hug core status:\n%s", text)
	}

	before := time.Now()
	syscall.Kill(a.Process.Pid, syscall.SIGKILL)
	gone := r.await("shown the killed client as gone", func(rep core.Reply) bool {
		for _, c := range rep.Clients {
			if c.PID == a.Process.Pid && c.Left != nil {
				return true
			}
		}
		return false
	})
	for _, c := range gone.Clients {
		if c.PID == a.Process.Pid && c.Left.Before(before) {
			t.Fatalf("gone at %v, before it was killed (%v)", c.Left, before)
		}
		if c.PID == b.Process.Pid && c.Left != nil {
			t.Fatal("the other client shows as gone")
		}
	}
	if !strings.Contains(r.statusText(), "gone ") {
		t.Fatalf("status text has no 'gone':\n%s", r.statusText())
	}
}

func (r *coreRig) statusText() string {
	cmd := exec.Command(r.exe, "core", "status")
	cmd.Env = r.env
	out, _ := cmd.CombinedOutput()
	return string(out)
}

// Finch (c): the serve survives its starter's death, by kill -9 of the hug mcp
// and of its whole process group (the pkill that took every hug mcp, 2026-12-10).
func TestServeSurvivesItsStartersDeath(t *testing.T) {
	r := newCoreRig(t)
	a, _ := r.mcp()
	rep := r.await("started a serve", func(rep core.Reply) bool { return live(rep) == 1 })
	syscall.Kill(a.Process.Pid, syscall.SIGKILL)
	syscall.Kill(-a.Process.Pid, syscall.SIGKILL) // its process group too
	r.await("shown the starter as gone", func(rep core.Reply) bool { return live(rep) == 0 && len(rep.Clients) == 1 })
	if !alive(rep.ServePID) {
		t.Fatalf("the serve %d died with its starter", rep.ServePID)
	}
}

// Check 3: with the serve killed every tool still works, and a hug mcp starts
// a new serve and is listed on it again (it reconnects at once).
func TestToolsWorkWithTheServeKilled(t *testing.T) {
	r := newCoreRig(t)
	_, cs := r.mcp()
	old := r.await("listed the hug mcp", func(rep core.Reply) bool { return live(rep) == 1 })
	syscall.Kill(old.ServePID, syscall.SIGKILL)
	r.toolWorks(cs) // at once, whatever the serve is doing
	again := r.await("a new serve with the hug mcp on it", func(rep core.Reply) bool { return rep.ServePID != old.ServePID && live(rep) == 1 })
	if !alive(again.ServePID) {
		t.Fatal("the new serve is not running")
	}
	// A hug mcp started now finds the new serve and says hello to it.
	r.mcp()
	r.await("listed a second hug mcp on the new serve", func(rep core.Reply) bool { return rep.ServePID == again.ServePID && live(rep) == 2 })
	r.toolWorks(cs)
}

// HUG_CORE=off: a hug mcp neither starts nor joins a serve.
func TestCoreOffStartsNothing(t *testing.T) {
	r := newCoreRig(t)
	r.env = append(r.env, "HUG_CORE=off")
	_, cs := r.mcp()
	r.toolWorks(cs) // the server is up and answered
	if _, err := r.status(); err == nil {
		t.Fatal("a serve started with HUG_CORE=off")
	}
}
