package piglog

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func sumCost(s []Spend) float64 { _, t := Sum(s); return t.Cost }

// B1: pig --fork copies the parent's entries into the new file (ids and
// timestamps kept; header has parentSession). A base built once for $1 and
// forked twice was billed $1 + the forks' own calls.
func TestFinchForkCopiesAreNotSpentAgain(t *testing.T) {
	agent := t.TempDir()
	d := SessionDir(agent, "/p")
	os.MkdirAll(d, 0o700)
	base := []string{
		`{"type":"session","version":3,"id":"hug-base-x","timestamp":"2026-12-11T00:00:00.000Z","cwd":"/p"}`,
		`{"type":"session_info","id":"772f460a","parentId":null,"timestamp":"2026-12-11T00:00:00.001Z","name":"hug-base-architect"}`,
		`{"type":"message","id":"aaaa0001","parentId":"772f460a","timestamp":"2026-12-11T00:00:00.002Z","message":{"role":"user","content":[{"type":"text","text":"ROLE TEXT"}]}}`,
		`{"type":"message","id":"aaaa0002","parentId":"aaaa0001","timestamp":"2026-12-11T00:00:05.000Z","message":{"role":"assistant","model":"claude-opus-5-5","usage":{"input":1,"output":1,"cacheRead":0,"cacheWrite":20000,"cost":{"total":1.0}},"content":[{"type":"text","text":"ready"}]}}`,
	}
	os.WriteFile(filepath.Join(d, "base.jsonl"), []byte(strings.Join(base, "\n")+"\n"), 0o600)
	for i, who := range []string{"finch", "wren"} {
		fork := []string{`{"type":"session","version":3,"id":"fork-` + who + `","timestamp":"2026-12-11T00:12:45.384Z","cwd":"/p","parentSession":"` + "base.jsonl" + `"}`}
		fork = append(fork, base[1:]...)
		fork = append(fork,
			`{"type":"session_info","id":"bbbb000`+string(rune('1'+i))+`","parentId":"aaaa0002","timestamp":"2026-12-11T00:12:45.500Z","name":"`+who+`"}`,
			`{"type":"message","id":"cccc0001","parentId":"bbbb0001","timestamp":"2026-12-11T00:13:00.000Z","message":{"role":"assistant","model":"claude-opus-5-5","usage":{"input":1,"output":1,"cacheRead":20000,"cacheWrite":0,"cost":{"total":0.25}},"content":[{"type":"text","text":"hi"}]}}`)
		os.WriteFile(filepath.Join(d, "fork-"+who+".jsonl"), []byte(strings.Join(fork, "\n")+"\n"), 0o600)
	}
	s := Folders([]string{agent}, []string{"/p"})
	if got := sumCost(s); !near(got, 1.5) {
		t.Errorf("total = $%.2f, want $1.50 (base $1 once, two forks $0.25 each): %+v", got, s)
	}
}

// B2: wren's real command (session 01a26270-9be2, 2026-12-11): a refused
// take and a show of the task she stayed on, in one bash call.
func TestFinchRefusedTakeBeforeAShowMovesNothing(t *testing.T) {
	l := newLog(t, "s1")
	l.bash(use(1, 1, 1, 1, 1), "hug task take aaaaaa --model m", "next: hug task show aaaaaa")
	l.bash(use(1, 1, 1, 1, 2), "hug task take bbbbbb --model m --as wren 2>&1 | head -10; hug task show aaaaaa 2>&1 | tail -15",
		"not taking bbbbbb: wren is on aaaaaa (x): one ticket in doing at a time\nfix: hug task done aaaaaa\nfix: hug task wait aaaaaa \"on what\"\n1. [ ] a check\nnext: hug task check aaaaaa 1")
	l.think(use(1, 1, 1, 1, 4))
	s := l.read(t)
	if got := Of(s, "bbbbbb"); len(got) != 0 {
		t.Errorf("bbbbbb got %+v from a refused take, want nothing", got)
	}
}

// B3: a refusal printed as JSON has no fix: line.
func TestFinchRefusedJSONTakeMovesNothing(t *testing.T) {
	l := newLog(t, "s1")
	l.bash(use(1, 1, 1, 1, 1), "hug task take aaaaaa --model m", "next: hug task show aaaaaa")
	l.bash(use(1, 1, 1, 1, 2), "hug task take bbbbbb --model m --json",
		`{"error":"not taking bbbbbb: finch is on aaaaaa","fix":"hug task done aaaaaa","fixes":["hug task done aaaaaa"]}`)
	l.think(use(1, 1, 1, 1, 4))
	if got := Of(l.read(t), "bbbbbb"); len(got) != 0 {
		t.Errorf("bbbbbb got %+v from a refused --json take, want nothing", got)
	}
}

// B4: words that are not a command: prose in a message (finch's real
// "hug task done itself", session 01a26270-76d0) and a test source being
// written (hugr's real "hug task done abc123", session 01a2607e).
func TestFinchWordsAreNotATouch(t *testing.T) {
	l := newLog(t, "s1")
	l.bash(use(1, 1, 1, 1, 1), "hug task take aaaaaa --model m", "next: hug task show aaaaaa")
	l.bash(use(1, 1, 1, 1, 2), `hug msg reply pbwhj0 "best by letting hug task done itself leave the marker"`, "next: hug msg inbox")
	l.think(use(1, 1, 1, 1, 4))
	l.bash(use(1, 1, 1, 1, 8), "cat > x_test.go <<'EOF'\n{\"read\", bash(\"hug task done abc123\"), \"\"},\nEOF\ngo test ./x", "ok  \tx\t0.3s")
	l.think(use(1, 1, 1, 1, 16))
	s := l.read(t)
	for _, id := range []string{"itself", "abc123"} {
		if got := Of(s, id); len(got) != 0 {
			t.Errorf("%s got %+v, want nothing: no such command ran", id, got)
		}
	}
}

func TestForkResumesWithInheritedTaskAndModel(t *testing.T) {
	agent := t.TempDir()
	dir := SessionDir(agent, "/p")
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}
	f := filepath.Join(dir, "s.jsonl")
	header := `{"type":"session","parentSession":"base","timestamp":"2026-12-11T01:00:00+01:00"}` + "\n"
	write := func(s string) {
		t.Helper()
		if err := os.WriteFile(f, []byte(s), 0600); err != nil {
			t.Fatal(err)
		}
	}
	read := func() []Spend { return Folders([]string{agent}, []string{"/p"}) }
	write(header)
	read()
	write(header + `{"type":"session_info","name":"wren"}
{"type":"message","timestamp":"2026-12-10T23:59:59.999Z","message":{"role":"assistant","model":"m","usage":{"input":999},"content":[{"type":"toolCall","name":"bash","id":"b","arguments":{"command":"hug task take aaaaaa"}}]}}
{"type":"message","message":{"role":"toolResult","toolCallId":"b","content":"next: x"}}
{"type":"usage","timestamp":"2026-12-10T23:59:59Z","usage":{"input":999}}
{"type":"usage","timestamp":"2026-12-11T00:00:00Z","usage":{"input":7}}
{"type":"usage","usage":{"input":3}}
`)
	check := func() {
		t.Helper()
		s := read()
		if len(s) != 1 || s[0].Calls != 2 || s[0].Total() != 10 || s[0].Task != "aaaaaa" || s[0].Member != "wren" || s[0].Model != "m" {
			t.Fatalf("fork: %+v", s)
		}
	}
	check()
	b, err := os.ReadFile(CacheFile(agent))
	if err != nil {
		t.Fatal(err)
	}
	var c cache
	if err := json.Unmarshal(b, &c); err != nil {
		t.Fatal(err)
	}
	c.Version = 1
	c.Files[f].Sums = nil
	b, err = json.Marshal(c)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(CacheFile(agent), b, 0600); err != nil {
		t.Fatal(err)
	}
	check()
}

func TestShellExamplesDoNotMoveTask(t *testing.T) {
	for _, cmd := range []string{
		`echo 'x; hug task take bbbbbb'; HUG_USER=wren hug task note aaaaaa x`,
		"cat <<'END'\nhug task done bbbbbb\nEND\n(cd /p && env HUG_USER=wren hug task review aaaaaa)",
		"hug task take aaaaaa # example; hug task done bbbbbb",
		"hug task take aaaaaa; echo \"text\nhug task done bbbbbb\"",
	} {
		l := newLog(t, "s")
		l.bash(use(1, 1, 1, 1, 1), cmd, "next: x")
		l.think(use(1, 1, 1, 1, 2))
		s := l.read(t)
		if len(s) != 2 || sumCost(Of(s, "aaaaaa")) != 2 {
			t.Errorf("%q: %+v", cmd, s)
		}
	}
}

// 33yvtg: a fork's session file names its parent file on its first line; the
// ancestors are read up the chain, nearest first, and a session with no file
// or no parent has none.
func TestAncestorsReadTheParentSessionChain(t *testing.T) {
	d := t.TempDir()
	write := func(name, header string) string {
		p := filepath.Join(d, name)
		os.WriteFile(p, []byte(header+"\n"+`{"type":"message"}`+"\n"), 0o600)
		return p
	}
	base := write("2026-12-01T00-00-00Z_base1.jsonl", `{"type":"session","id":"base1"}`)
	parent, _ := json.Marshal(base) // a Windows path has backslashes
	mid := write("2026-12-02T00-00-00Z_mid2.jsonl", `{"type":"session","id":"mid2","parentSession":`+string(parent)+`}`)
	leaf := write("2026-12-03T00-00-00Z_leaf3.jsonl", `{"type":"session","id":"leaf3","parentSession":"/elsewhere/2026-12-02T00-00-00Z_mid2.jsonl"}`)
	files := []string{base, mid, leaf}
	if got := strings.Join(Ancestors(files, "leaf3"), ","); got != "mid2,base1" {
		t.Errorf("leaf3: %q, want mid2,base1", got)
	}
	if got := Ancestors(files, "base1"); len(got) != 0 {
		t.Errorf("base1 has no parent: %v", got)
	}
	if got := Ancestors(files, "nosuch"); len(got) != 0 {
		t.Errorf("a session with no file: %v", got)
	}
}
