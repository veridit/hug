package guard

import (
	"bytes"
	"encoding/json"
	"regexp"
	"strings"
	"testing"
)

// Commands that can reach processes the agent did not start (y70rra).
var refused = []string{
	// the two cases that cost a session (0971dm, 8fj2jx)
	`pkill -f 'hug mcp' -u jhf`,
	`pkill -f scripts/pretest`,
	// wren 0971dm: a trailing 0 became one more broad pattern
	`pkill -f 'hug mcp' -n 0`,
	`pkill -f 0`,
	`killall hug`,
	`/usr/bin/pkill -9 node`,
	`kill -9 -1`,
	`kill -1`,
	`kill -TERM -1`,
	`kill 0`,
	`kill $(pgrep -f 'hug mcp')`,
	"kill `pgrep -f 'hug mcp'`",
	`kill -9 $(pidof hug)`,
	`kill $(lsof -ti :8080)`,
	`kill $(ps aux | grep hug | awk '{print $2}')`,
	`pgrep -f 'hug mcp' | xargs kill`,
	`pgrep -f 'hug mcp' | xargs -r kill -9`,
	`ps aux | grep pretest | awk '{print $2}' | xargs kill -9`,
	`fuser -k 8080/tcp`,
	// after &&, ;, ||, newline, & and a subshell
	`go build ./... && pkill -f hug`,
	`sleep 1; pkill -f hug`,
	`false || killall hug`,
	"echo start\npkill -f hug",
	`sleep 100 & pkill -f hug`,
	`(pkill -f hug)`,
	`{ pkill -f hug; }`,
	`if true; then pkill -f hug; fi`,
	// inside sh -c, eval, and a wrapper
	`sh -c 'pkill -f hug'`,
	`bash -lc "go test ./... && pkill -f hug"`,
	`sh -c "sh -c 'killall hug'"`,
	`eval 'pkill -f hug'`,
	`sudo pkill -f hug`,
	`nice -n 19 pkill -f hug`,
	`timeout 5 pkill -f hug`,
	`env FOO=1 pkill -f hug`,
	`FOO=1 pkill -f hug`,
	`\pkill -f hug`,
	`echo "$(pkill -f hug)"`,
	// a pattern kept in a variable or a loop, then killed
	`pids=$(pgrep -f hug); kill $pids`,
	`P=$(pgrep x); kill ${P}`,
	`P=$(pgrep x); kill $P`,
	`for p in $(pgrep -f hug); do kill $p; done`,
	`pgrep -f hug | while read p; do kill -9 $p; done`,
}

// Commands that only touch what the agent started, or that merely mention a kill.
var passes = []string{
	``,
	`ls -la`,
	`kill 12345`,
	`kill -9 12345`,
	`kill -TERM 12345 12346`,
	`kill -s TERM 12345`,
	`kill -1 12345`,
	`kill $!`,
	`P=$(pgrep x); kill $PID`,
	`kill -0 $(pgrep -f x)`,
	`kill -s 0 $(pgrep -f x)`,
	`kill $PID`,
	`kill "$pid"`,
	`kill -TERM -- -12345`,
	`kill -TERM -- -$(cat run.pid)`,
	`kill $(cat run.pid)`,
	`kill %1`,
	`kill -l`,
	`pgrep -f 'hug mcp'`,
	`pgrep -f 'hug mcp' | wc -l`,
	`ps aux | grep hug`,
	`ps -p 12345 -o pid=; kill 12345`,
	`lsof -ti :8080`,
	`sleep 30 & kill $!`,
	`echo pkill`,
	`echo "do not run pkill -f hug"`,
	`grep -rn pkill .`,
	`git commit -m "refuse pkill and killall"`,
	"git commit -m \"$(cat <<'EOF'\nguard: refuse pkill -f 'hug mcp'\n\nIt's the pkill case: killall too.\nEOF\n)\"",
	"cat > notes.txt <<EOF\npkill -f hug\nEOF\nls",
	`sh -c 'echo pkill'`,
	`cat run.pid | xargs kill`,
	`xargs echo kill < ids`,
	`which pkill`,
	`man killall`,
	`./scripts/pkill-demo.sh`,
	`rm -f pkill.log`,
	`go test -run TestPkill ./...`,
	`unbalanced "quote pkill`,
}

func TestCheckRefusesBroadKills(t *testing.T) {
	for _, c := range refused {
		out := Check(c)
		if out == "" {
			t.Errorf("Check(%q) passed, want a refusal", c)
			continue
		}
		if !strings.Contains(out, "\nfix: ") {
			t.Errorf("Check(%q) = %q, want a fix: line", c, out)
		}
	}
}

func TestCheckPassesOwnPidsAndMentions(t *testing.T) {
	for _, c := range passes {
		if out := Check(c); out != "" {
			t.Errorf("Check(%q) refused: %s, want it to run", c, out)
		}
	}
}

// The fix line names the form that works, so the form must pass the guard.
func TestRefusalFixPassesTheGuard(t *testing.T) {
	out := Check(`pkill -f scripts/pretest`)
	_, fix, ok := strings.Cut(out, "\nfix: ")
	if !ok {
		t.Fatalf("no fix: line in %q", out)
	}
	if !strings.Contains(fix, "kill ") || !strings.Contains(fix, ".pid") {
		t.Errorf("fix %q does not say how to keep a pid and stop it", fix)
	}
	forms := regexp.MustCompile("`([^`]+)`").FindAllStringSubmatch(fix, -1)
	if len(forms) == 0 {
		t.Errorf("fix %q has no `command` form", fix)
	}
	for _, m := range forms {
		if r := Check(m[1]); r != "" {
			t.Errorf("fix form %q is itself refused: %s", m[1], r)
		}
	}
	if !strings.Contains(out, "pkill -f scripts/pretest") {
		t.Errorf("refusal %q does not name the command it refused", out)
	}
}

func TestPiGToolCallBlocksBash(t *testing.T) {
	ev := func(tool, cmd string) map[string]any {
		return map[string]any{"type": "tool_call", "toolName": tool, "toolCallId": "c1", "input": map[string]any{"command": cmd}}
	}
	got, ok := PiG(ev("bash", `pkill -f 'hug mcp'`)).(map[string]any)
	if !ok || got["block"] != true || !strings.Contains(got["reason"].(string), "\nfix: ") {
		t.Fatalf("PiG(bash pkill) = %#v, want {block:true, reason: ... fix: ...}", got)
	}
	if r := PiG(ev("bash", `kill 12345`)); r != nil {
		t.Errorf("PiG(bash kill 12345) = %#v, want nil (runs)", r)
	}
	if r := PiG(ev("read", `pkill -f x`)); r != nil {
		t.Errorf("PiG(read tool) = %#v, want nil: only bash commands are checked", r)
	}
	if r := PiG(map[string]any{"toolName": "bash"}); r != nil {
		t.Errorf("PiG(no input) = %#v, want nil", r)
	}
}

func TestHookDeniesPreToolUse(t *testing.T) {
	payload := func(tool, cmd string) *bytes.Reader {
		b, _ := json.Marshal(map[string]any{"hook_event_name": "PreToolUse", "tool_name": tool, "tool_input": map[string]any{"command": cmd}})
		return bytes.NewReader(b)
	}
	out := Hook(payload("Bash", `killall node`))
	var got struct {
		H struct {
			Event    string `json:"hookEventName"`
			Decision string `json:"permissionDecision"`
			Reason   string `json:"permissionDecisionReason"`
		} `json:"hookSpecificOutput"`
	}
	if err := json.Unmarshal(out, &got); err != nil {
		t.Fatalf("Hook output %q is not JSON: %v", out, err)
	}
	if got.H.Event != "PreToolUse" || got.H.Decision != "deny" || !strings.Contains(got.H.Reason, "\nfix: ") {
		t.Fatalf("Hook(Bash killall) = %s, want a PreToolUse deny with a fix: line", out)
	}
	if out := Hook(payload("Bash", `kill 12345`)); out != nil {
		t.Errorf("Hook(Bash kill 12345) = %s, want no output (runs)", out)
	}
	if out := Hook(strings.NewReader(`not json`)); out != nil {
		t.Errorf("Hook(garbage) = %s, want no output: a hook never breaks the harness", out)
	}
}

// BenchmarkCheck is check 3 of y70rra: ns per command over every case above.
func BenchmarkCheck(b *testing.B) {
	cmds := append(append([]string{}, refused...), passes...)
	for i := 0; i < b.N; i++ {
		for _, c := range cmds {
			Check(c)
		}
	}
	b.ReportMetric(float64(b.Elapsed().Nanoseconds())/float64(b.N*len(cmds)), "ns/cmd")
}
