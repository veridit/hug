package piglog

import (
	"encoding/json"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// fakeLog builds a pig session file the way pig writes one
// (~/.pig/agent/sessions/*/*.jsonl, session-format.md).
type fakeLog struct {
	t     *testing.T
	lines []string
	n     int
}

func newLog(t *testing.T, session string) *fakeLog {
	l := &fakeLog{t: t}
	l.put(map[string]any{"type": "session", "version": 3, "id": session, "cwd": "/p"})
	l.put(map[string]any{"type": "model_change", "provider": "anthropic", "modelId": "claude-opus-5-5"})
	return l
}

func (l *fakeLog) put(e map[string]any) {
	b, err := json.Marshal(e)
	if err != nil {
		l.t.Fatal(err)
	}
	l.lines = append(l.lines, string(b))
}

func use(in, out, read, write int64, cost float64) map[string]any {
	return map[string]any{"input": in, "output": out, "cacheRead": read, "cacheWrite": write, "totalTokens": in + out + read + write,
		"cost": map[string]any{"input": 0, "output": 0, "cacheRead": 0, "cacheWrite": 0, "total": cost}}
}

// call is one assistant message: its usage, and a bash call of command
// when command is not "".
func (l *fakeLog) call(model string, u map[string]any, tool, args map[string]any) string {
	l.n++
	id := "toolu_" + string(rune('a'+l.n))
	content := []any{map[string]any{"type": "text", "text": "working"}}
	if tool != nil {
		c := map[string]any{"type": "toolCall", "id": id, "name": tool["name"], "arguments": args}
		content = append(content, c)
	}
	l.put(map[string]any{"type": "message", "message": map[string]any{"role": "assistant", "model": model, "provider": "anthropic", "usage": u, "content": content}})
	return id
}

func (l *fakeLog) result(id, text string) {
	l.put(map[string]any{"type": "message", "message": map[string]any{"role": "toolResult", "toolCallId": id, "toolName": "bash", "isError": false,
		"content": []any{map[string]any{"type": "text", "text": text}}}})
}

// bash runs command in one call and logs its output.
func (l *fakeLog) bash(u map[string]any, command, output string) {
	id := l.call("claude-opus-5-5", u, map[string]any{"name": "bash"}, map[string]any{"command": command})
	l.result(id, output)
}

func (l *fakeLog) think(u map[string]any) { l.call("claude-opus-5-5", u, nil, nil) }

func (l *fakeLog) read(t *testing.T) []Spend {
	t.Helper()
	s, err := Read(strings.NewReader(strings.Join(l.lines, "\n") + "\n"))
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func near(a, b float64) bool { return math.Abs(a-b) < 1e-9 }

func one(t *testing.T, spends []Spend, task string) Spend {
	t.Helper()
	got := Of(spends, task)
	if len(got) != 1 {
		t.Fatalf("task %q: %d spends, want 1: %+v", task, len(got), spends)
	}
	return got[0]
}

// Touch A, calls, touch B, calls: each call sums to the task touched last
// before it; the call that runs the touch is still the old task's.
func TestCallsSumToTheTaskTouchedLastBeforeThem(t *testing.T) {
	l := newLog(t, "01a26270-9be2-7317-a878-89c08a65dc21")
	l.put(map[string]any{"type": "session_info", "name": "wren"})
	l.bash(use(1, 10, 100, 1000, 0.5), "cd /p && hug task take aaaaaa --model claude-opus-5-5 --as wren", "taken\nnext: hug task show aaaaaa")
	l.think(use(2, 20, 200, 2000, 1.0))
	l.bash(use(3, 30, 300, 3000, 2.0), `hug task note aaaaaa "half way" 2>&1 | tail -1`, "next: hug task check aaaaaa 1")
	l.bash(use(4, 40, 400, 4000, 4.0), `hug task check bbbbbb 1 "TestX passes"`, "next: hug task done bbbbbb")
	l.think(use(5, 50, 500, 5000, 8.0))
	l.think(use(6, 60, 600, 6000, 16.0))
	s := l.read(t)

	un := one(t, s, "")
	if un.Calls != 1 || !near(un.Cost, 0.5) || un.Input != 1 {
		t.Errorf("unattributed = %+v, want the take's own call: 1 call, $0.5", un)
	}
	a := one(t, s, "aaaaaa")
	if a.Calls != 3 || !near(a.Cost, 7.0) || a.Input != 9 || a.Output != 90 || a.CacheRead != 900 || a.CacheWrite != 9000 {
		t.Errorf("aaaaaa = %+v, want 3 calls, $7, input 9, output 90, cacheRead 900, cacheWrite 9000", a)
	}
	b := one(t, s, "bbbbbb")
	if b.Calls != 2 || !near(b.Cost, 24.0) || b.Total() != 11*1111 {
		t.Errorf("bbbbbb = %+v, want 2 calls, $24, %d tokens", b, 11*1111)
	}
	if a.Member != "wren" || a.Model != "claude-opus-5-5" {
		t.Errorf("aaaaaa member/model = %q/%q, want wren/claude-opus-5-5", a.Member, a.Model)
	}
}

// A refused take between two tasks moves nothing: the calls after it stay
// with the task touched before it.
func TestARefusedTakeMovesNothing(t *testing.T) {
	l := newLog(t, "s1")
	l.bash(use(1, 1, 1, 1, 1), "hug task take aaaaaa --model m", "next: hug task show aaaaaa")
	l.bash(use(1, 1, 1, 1, 2), "hug task take bbbbbb --model m --as wren 2>&1 | tail -5",
		"not taking bbbbbb: wren is on aaaaaa: one ticket in doing at a time\nfix: hug task done aaaaaa\nfix: hug task wait aaaaaa \"on what\"")
	l.think(use(1, 1, 1, 1, 4))
	l.bash(use(1, 1, 1, 1, 8), "hug task note zzzzzz x", "not-found: zzzzzz\nfix: hug task ls")
	l.think(use(1, 1, 1, 1, 16))
	s := l.read(t)
	if got := Of(s, "bbbbbb"); len(got) != 0 {
		t.Errorf("bbbbbb got %+v from a refused take, want nothing", got)
	}
	if got := Of(s, "zzzzzz"); len(got) != 0 {
		t.Errorf("zzzzzz got %+v from a refused note, want nothing", got)
	}
	if a := one(t, s, "aaaaaa"); a.Calls != 4 || !near(a.Cost, 30) {
		t.Errorf("aaaaaa = %+v, want 4 calls, $30", a)
	}
}

// Calls before any touch are unattributed, and every spend of the file
// adds up to the file's total; a cache_warm usage entry counts once, for
// the task touched last.
func TestUnattributedAndCacheWarmAddUpToTheFile(t *testing.T) {
	l := newLog(t, "s2")
	l.think(use(1, 2, 3, 4, 0.25))
	l.put(map[string]any{"type": "usage", "kind": "cache_warm", "provider": "anthropic", "model": "claude-opus-5-5", "usage": use(0, 1, 50, 0, 0.125)})
	l.bash(use(1, 2, 3, 4, 0.5), "hug task review aaaaaa --by finch", "asked finch\nnext: hug task show aaaaaa")
	l.put(map[string]any{"type": "usage", "kind": "cache_warm", "provider": "anthropic", "model": "claude-opus-5-5", "usage": use(0, 1, 70, 0, 2)})
	l.put(map[string]any{"type": "compaction", "summary": "s", "firstKeptEntryId": "x", "tokensBefore": 10, "usage": use(10, 20, 0, 0, 4)})
	l.think(use(1, 2, 3, 4, 8))
	s := l.read(t)

	un := one(t, s, "")
	if un.Calls != 3 || !near(un.Cost, 0.875) || un.CacheRead != 56 {
		t.Errorf("unattributed = %+v, want 3 calls (2 messages, 1 cache_warm), $0.875, cacheRead 56", un)
	}
	if a := one(t, s, "aaaaaa"); a.Calls != 3 || !near(a.Cost, 14) || a.CacheRead != 73 || a.Input != 11 {
		t.Errorf("aaaaaa = %+v, want 3 calls (cache_warm, compaction, message), $14, cacheRead 73, input 11", a)
	}
	calls, tot := Sum(s)
	if calls != 6 || !near(tot.Cost, 14.875) || tot.Total() != 10+51+10+71+30+10 {
		t.Errorf("sum = %d calls %+v, want the file's 6 calls, $14.875", calls, tot)
	}
	// The member is the session's own name when pig has none:
	// HUG_USER= or --as in its commands, else the session.
	if un.Member != "pig s2" {
		t.Errorf("member = %q, want %q (no name in the log)", un.Member, "pig s2")
	}
}

// task_* tools count as touches: called directly or from codemode; an
// MCP refusal (exit_code) does not; task_update counts only for note,
// check and review.
func TestTaskToolsTouch(t *testing.T) {
	l := newLog(t, "s3")
	id := l.call("claude-fable-5-2", use(1, 1, 1, 1, 1), map[string]any{"name": "codemode"},
		map[string]any{"code": `const r = await tools.mcp__hug__task_take({cwd: "/p", id: "aaaaaa", model: "claude-fable-5-2", agent: "finch"}); return r`})
	l.result(id, `{"task":{"id":"aaaaaa"},"next":"hug task show aaaaaa"}`)
	l.call("claude-fable-5-2", use(1, 1, 1, 1, 2), nil, nil)
	id = l.call("claude-fable-5-2", use(1, 1, 1, 1, 4), map[string]any{"name": "mcp__hug__task_update"},
		map[string]any{"id": "bbbbbb", "action": "set", "title": "x"})
	l.result(id, `{"next":"hug task show bbbbbb"}`)
	id = l.call("claude-fable-5-2", use(1, 1, 1, 1, 8), map[string]any{"name": "mcp__hug__task_update"},
		map[string]any{"id": "cccccc", "action": "note", "text": "x"})
	l.result(id, `{"error":"not-found: cccccc","fix":"hug task ls","next":"hug task ls","exit_code":2}`)
	id = l.call("claude-fable-5-2", use(1, 1, 1, 1, 16), map[string]any{"name": "task_update"},
		map[string]any{"id": "dddddd", "action": "check", "item": 1, "text": "evidence here"})
	l.result(id, `{"next":"hug task done dddddd"}`)
	l.call("claude-fable-5-2", use(1, 1, 1, 1, 32), nil, nil)
	s := l.read(t)
	if a := one(t, s, "aaaaaa"); a.Calls != 4 || !near(a.Cost, 30) || a.Model != "claude-fable-5-2" || a.Member != "pig s3" {
		t.Errorf("aaaaaa = %+v, want 4 calls $30 claude-fable-5-2 (the set, the refused note and the check call itself)", a)
	}
	for _, id := range []string{"bbbbbb", "cccccc"} {
		if got := Of(s, id); len(got) != 0 {
			t.Errorf("%s = %+v, want nothing (a set; a refusal)", id, got)
		}
	}
	if d := one(t, s, "dddddd"); d.Calls != 1 || !near(d.Cost, 32) {
		t.Errorf("dddddd = %+v, want 1 call $32", d)
	}
}

// With no session_info name, the member is the HUG_USER the session's
// commands set, for every call of the session.
func TestMemberFromHugUser(t *testing.T) {
	l := newLog(t, "s4")
	l.think(use(1, 1, 1, 1, 1))
	l.bash(use(1, 1, 1, 1, 1), "export HUG_USER=wren; hug task take aaaaaa --model m", "next: x")
	s := l.read(t)
	for _, x := range s {
		if x.Member != "wren" {
			t.Errorf("%+v: member %q, want wren", x, x.Member)
		}
	}
}

// Files finds a folder's sessions where pig puts them.
func TestFilesOfAFolder(t *testing.T) {
	agent := t.TempDir()
	d := SessionDir(agent, "/Users/jhf/Projects/hug")
	if want := filepath.Join(agent, "sessions", "--Users-jhf-Projects-hug--"); d != want {
		t.Fatalf("SessionDir = %s, want %s", d, want)
	}
	if err := os.MkdirAll(d, 0o700); err != nil {
		t.Fatal(err)
	}
	l := newLog(t, "s5")
	l.bash(use(1, 1, 1, 1, 1), "hug task take aaaaaa --model m", "next: x")
	l.think(use(1, 1, 1, 1, 2))
	for _, n := range []string{"a.jsonl", "b.jsonl"} {
		if err := os.WriteFile(filepath.Join(d, n), []byte(strings.Join(l.lines, "\n")+"\n"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(d, "c.txt"), []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	s := Folders([]string{agent}, []string{"/Users/jhf/Projects/hug", "/Users/jhf/Projects/hug/"})
	if a := one(t, s, "aaaaaa"); a.Calls != 2 || !near(a.Cost, 4) {
		t.Errorf("aaaaaa = %+v, want 2 calls $4 (one from each file, the folder read once)", a)
	}
}

// A session read on from the cache, as pig appends to it (a line cut in
// the middle included), sums to what reading the whole file does, and
// nothing is counted twice.
func TestReadOnAsPigAppendsEqualsReadingItWhole(t *testing.T) {
	agent := t.TempDir()
	d := SessionDir(agent, "/p")
	if err := os.MkdirAll(d, 0o700); err != nil {
		t.Fatal(err)
	}
	l := newLog(t, "s6")
	l.put(map[string]any{"type": "session_info", "name": "hugr"})
	l.think(use(1, 1, 1, 1, 1))
	l.bash(use(1, 1, 1, 1, 2), "hug task take aaaaaa --model m", "next: x")
	l.think(use(1, 1, 1, 1, 4))
	l.put(map[string]any{"type": "usage", "kind": "cache_warm", "model": "claude-opus-5-5", "usage": use(0, 1, 9, 0, 8)})
	l.bash(use(1, 1, 1, 1, 16), "hug task note bbbbbb 'moving on'", "next: x")
	l.think(use(1, 1, 1, 1, 32))
	whole := strings.Join(l.lines, "\n") + "\n"
	want := l.read(t)

	f := filepath.Join(d, "s6.jsonl")
	var got []Spend
	for _, cut := range []int{0, 40, len(whole) / 3, len(whole) / 2, len(whole) - 7, len(whole)} {
		if err := os.WriteFile(f, []byte(whole[:cut]), 0o600); err != nil {
			t.Fatal(err)
		}
		got = Folders([]string{agent}, []string{"/p"})
	}
	if len(got) != len(want) {
		t.Fatalf("read on = %+v\nwhole   = %+v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("read on %+v, whole %+v", got[i], want[i])
		}
	}
	if _, err := os.Stat(CacheFile(agent)); err != nil {
		t.Errorf("no cache: %v", err)
	}
	// Read again with nothing appended: the same, from the cache alone.
	if again := Folders([]string{agent}, []string{"/p"}); len(again) != len(want) || again[0] != want[0] {
		t.Errorf("again = %+v, want %+v", again, want)
	}
}

// One command that touches two tasks leaves the session on the last one.
func TestTheLastTouchInACommandWins(t *testing.T) {
	l := newLog(t, "s7")
	l.bash(use(1, 1, 1, 1, 1), `hug task wait aaaaaa "CI" && hug task note aaaaaa "parked" && hug task take bbbbbb --model m`, "next: hug task show bbbbbb")
	l.think(use(1, 1, 1, 1, 2))
	s := l.read(t)
	if b := one(t, s, "bbbbbb"); b.Calls != 1 || !near(b.Cost, 2) {
		t.Errorf("bbbbbb = %+v, want 1 call $2", b)
	}
	if got := Of(s, "aaaaaa"); len(got) != 0 {
		t.Errorf("aaaaaa = %+v, want nothing", got)
	}
}
