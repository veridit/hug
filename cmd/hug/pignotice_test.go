package main

import (
	"context"
	"os"
	"runtime"
	"strings"
	"testing"
	"time"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/veridit/hug/huginn/piginbox"
)

// 0971dm, finch's H4: a PiG session whose hug extension stopped while it
// runs on is told on its next hug tool result, with what restores it; a
// session whose extension runs, and a hug mcp outside PiG, get nothing.
func TestPigExtensionNoticeOnToolResults(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("PiG runs on macOS and Linux; hug cannot tell a stopped extension on Windows (piginbox pid_other.go)")
	}
	agent := t.TempDir()
	const pig, runner = 4500001, 4500002
	procs := map[int]piginbox.Proc{pig: {PPID: 1, Start: "pig"}}
	real, realOf := piginbox.Procs, piginbox.ProcOf
	t.Cleanup(func() { piginbox.Procs, piginbox.ProcOf = real, realOf })
	piginbox.Procs = func() map[int]piginbox.Proc { return procs }
	piginbox.ProcOf = func(pid int) (piginbox.Proc, bool) { p, ok := procs[pid]; return p, ok }
	// runner is a pid no process has: the extension stopped.
	if _, err := piginbox.RegisterRun(agent, piginbox.Presence{PID: runner, PPID: pig, Session: "s7", PigStart: "pig", RunnerStart: "runner", Started: time.Now()}); err != nil {
		t.Fatal(err)
	}
	env := func(pigVar string) func(string) string {
		return func(k string) string {
			switch k {
			case "PIG_CODING_AGENT_DIR":
				return agent
			case "PI_CODING_AGENT":
				return pigVar
			}
			return ""
		}
	}
	call := func(getenv func(string) string, parent int) string {
		h := pigExtensionNotice(getenv, func() int { return parent })(func(context.Context, string, sdk.Request) (sdk.Result, error) {
			return &sdk.CallToolResult{Content: []sdk.Content{&sdk.TextContent{Text: "{}"}}}, nil
		})
		res, err := h(context.Background(), "tools/call", nil)
		if err != nil {
			t.Fatal(err)
		}
		var out []string
		for _, c := range res.(*sdk.CallToolResult).Content {
			out = append(out, c.(*sdk.TextContent).Text)
		}
		return strings.Join(out, "\n")
	}
	if got := call(env("true"), pig); !strings.Contains(got, "note: ") || !strings.Contains(got, "/reload") || !strings.Contains(got, "msg_inbox") {
		t.Errorf("a PiG session whose extension stopped: no note naming /reload and msg_inbox:\n%s", got)
	}
	if got := call(env(""), pig); strings.Contains(got, "note: ") {
		t.Errorf("a hug mcp outside PiG got a note:\n%s", got)
	}
	if got := call(env("true"), pig+100); strings.Contains(got, "note: ") {
		t.Errorf("another pig's hug mcp got this pig's note:\n%s", got)
	}
	// The extension runs (this test's own pid stands for it): no note.
	if _, err := piginbox.RegisterRun(agent, piginbox.Presence{PID: os.Getpid(), PPID: pig, Session: "s7", PigStart: "pig", RunnerStart: "me", Started: time.Now()}); err != nil {
		t.Fatal(err)
	}
	procs[os.Getpid()] = piginbox.Proc{PPID: pig, Start: "me"}
	listed := 0
	piginbox.Procs = func() map[int]piginbox.Proc { listed++; return procs }
	if got := call(env("true"), pig); strings.Contains(got, "note: ") {
		t.Errorf("a PiG session whose extension runs got a note:\n%s", got)
	}
	// Every tool call checks: while the extension runs, without listing
	// the machine's processes (ps on macOS).
	if listed != 0 {
		t.Errorf("a tool call in a PiG session whose extension runs listed the processes %d times, want 0", listed)
	}
}
