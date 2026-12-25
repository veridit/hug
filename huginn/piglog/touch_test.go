package piglog

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/veridit/hug/huginn/touch"
)

func at(hm string) time.Time {
	t, err := time.Parse(time.RFC3339, "2026-12-25T"+hm+"Z")
	if err != nil {
		panic(err)
	}
	return t
}

func tcall(hm string, cost int, command string) string {
	content := `[{"type":"text","text":"w"}]`
	if command != "" {
		content = fmt.Sprintf(`[{"type":"toolCall","id":"id%s","name":"bash","arguments":{"command":%q}}]`, hm, command)
	}
	return fmt.Sprintf(`{"type":"message","timestamp":"2026-12-25T%sZ","message":{"role":"assistant","model":"m","usage":{"input":%d},"content":%s}}`, hm, cost, content)
}

func tres(hm, text string) string {
	return fmt.Sprintf(`{"type":"message","timestamp":"2026-12-25T%sZ","message":{"role":"toolResult","toolCallId":"id%s","content":%q}}`, hm, hm, text)
}

func session(id string, lines ...string) string {
	return `{"type":"session","id":"` + id + `"}` + "\n" + strings.Join(lines, "\n") + "\n"
}

// g7db6z check 2: once a session has touches, a call is the task of the
// touch before it; what a command's text says is read no more. Before the
// session's first touch the text reading stands (past logs read as before).
func TestCallsFollowTouchesOnceTheSessionHasThem(t *testing.T) {
	log := session("s1",
		tcall("10:00:10", 0, "hug task take aaaaaa --model m"), tres("10:00:10", "next: hug task show aaaaaa"),
		tcall("10:00:30", 1, ""),                                                                               // text reading: aaaaaa
		tcall("10:02:00", 10, ""),                                                                              // touch: bbbbbb
		tcall("10:02:10", 0, "hug task take cccccc --model m"), tres("10:02:10", "next: hug task show cccccc"), // text, ignored now
		tcall("10:03:00", 100, ""),  // still bbbbbb
		tcall("10:06:00", 1000, ""), // touch: aaaaaa
	)
	ts := []touch.Touch{
		{At: at("10:01:00"), Session: "s1", Task: "bbbbbb", Cmd: "take"},
		{At: at("10:05:00"), Session: "s1", Task: "aaaaaa", Cmd: "note"},
		{At: at("10:00:00"), Session: "other", Task: "dddddd", Cmd: "take"}, // another session's
	}
	got, err := ReadWith(strings.NewReader(log), ts)
	if err != nil {
		t.Fatal(err)
	}
	for task, want := range map[string]int64{"aaaaaa": 1 + 1000, "bbbbbb": 110, "cccccc": 0, "dddddd": 0} {
		var in int64
		for _, s := range Of(got, task) {
			in += s.Input
		}
		if in != want {
			t.Errorf("%s input = %d, want %d (%+v)", task, in, want, got)
		}
	}
	// no touches: the text reading, as before
	plain, _ := ReadWith(strings.NewReader(log), nil)
	var c int64
	for _, s := range Of(plain, "cccccc") {
		c += s.Input
	}
	if c != 1100 {
		t.Errorf("without touches cccccc input = %d, want 1100 (text reading)", c)
	}
}

// A refused take reads as a touch from text in some forms; as a touch it is none.
func TestARefusedTakeInTheTextIsNoTouchWhenTouchesExist(t *testing.T) {
	log := session("s1",
		tcall("10:02:00", 5, ""),
		tcall("10:02:10", 0, "hug task take eeeeee --model m"), tres("10:02:10", "next: hug task show eeeeee"),
		tcall("10:03:00", 7, ""),
	)
	ts := []touch.Touch{{At: at("10:01:00"), Session: "s1", Task: "bbbbbb", Cmd: "take"}}
	got, _ := ReadWith(strings.NewReader(log), ts)
	if len(Of(got, "eeeeee")) != 0 {
		t.Fatalf("eeeeee got spend: %+v", got)
	}
}

// Folders: a file's touches are found by the session id in the file or by
// its path, and the cache is not told about them (touches change under it).
func TestFoldersWithTouchesReadsTheFileByItsSession(t *testing.T) {
	agent := t.TempDir()
	dir := SessionDir(agent, "/p")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	f := filepath.Join(dir, "2026-12-25T10-00-00-000Z_s1.jsonl")
	if err := os.WriteFile(f, []byte(session("s1", tcall("10:02:00", 5, ""))), 0o600); err != nil {
		t.Fatal(err)
	}
	ts := []touch.Touch{{At: at("10:01:00"), Session: "s1", Task: "bbbbbb", Cmd: "take"}}
	if got := FoldersWith([]string{agent}, []string{"/p"}, Static(ts)); len(Of(got, "bbbbbb")) != 1 {
		t.Fatalf("by session id: %+v", got)
	}
	ts = []touch.Touch{{At: at("10:01:00"), SessionFile: f, Task: "cccccc", Cmd: "take"}}
	_ = os.RemoveAll(filepath.Join(agent, "hug")) // a fresh cache
	if got := FoldersWith([]string{agent}, []string{"/p"}, Static(ts)); len(Of(got, "cccccc")) != 1 {
		t.Fatalf("by session file: %+v", got)
	}
}

func fixture(t *testing.T, lines ...string) (agent, file string) {
	t.Helper()
	agent = t.TempDir()
	dir := SessionDir(agent, "/p")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	file = filepath.Join(dir, "2026-12-25T10-00-00-000Z_s1.jsonl")
	if err := os.WriteFile(file, []byte(session("s1", lines...)), 0o600); err != nil {
		t.Fatal(err)
	}
	return
}

func input(sp []Spend, task string) (n int64) {
	for _, s := range Of(sp, task) {
		n += s.Input
	}
	return
}

// g7db6z amend 1: a session with touches stays in the cache. A second read
// of an unchanged file opens nothing (the file is unreadable now) and asks
// for no touches.
func TestAnUnchangedFileWithTouchesIsNotOpenedAgain(t *testing.T) {
	agent, f := fixture(t, tcall("10:02:00", 5, ""))
	ts := []touch.Touch{{At: at("10:01:00"), Session: "s1", Task: "bbbbbb", Cmd: "take"}}
	calls := 0
	load := func(time.Time) []touch.Touch { calls++; return ts }
	if got := FoldersWith([]string{agent}, []string{"/p"}, load); input(got, "bbbbbb") != 5 || calls != 1 {
		t.Fatalf("first read: %+v, load called %d times", got, calls)
	}
	if err := os.Chmod(f, 0); err != nil {
		t.Fatal(err)
	}
	defer os.Chmod(f, 0o600)
	got := FoldersWith([]string{agent}, []string{"/p"}, load)
	if input(got, "bbbbbb") != 5 || calls != 1 {
		t.Fatalf("second read of an unchanged file: %+v, load called %d times (want 1)", got, calls)
	}
}

// A grown file reads only its new part: the old part is overwritten with
// something else of the same length, and the cached sums still stand.
func TestAGrownFileWithTouchesReadsOnlyItsNewPart(t *testing.T) {
	agent, f := fixture(t, tcall("10:02:00", 5, ""))
	ts := []touch.Touch{{At: at("10:01:00"), Session: "s1", Task: "bbbbbb", Cmd: "take"}}
	FoldersWith([]string{agent}, []string{"/p"}, Static(ts))
	b, _ := os.ReadFile(f)
	junk := []byte(strings.Repeat("x", len(b)-1) + "\n")
	more := tcall("10:03:00", 7, "") + "\n"
	if err := os.WriteFile(f, append(junk, more...), 0o600); err != nil {
		t.Fatal(err)
	}
	ts = append(ts, touch.Touch{At: at("10:02:30"), Session: "s1", Task: "cccccc", Cmd: "note"})
	got := FoldersWith([]string{agent}, []string{"/p"}, Static(ts))
	if input(got, "bbbbbb") != 5 || input(got, "cccccc") != 7 {
		t.Fatalf("after growing: %+v, want bbbbbb 5 (cached) and cccccc 7 (the new touch, the new part)", got)
	}
}

// A touch older than what was read changes what was read: start over.
func TestATouchOlderThanWhatWasReadStartsOver(t *testing.T) {
	agent, f := fixture(t, tcall("10:02:00", 5, ""))
	ts := []touch.Touch{{At: at("10:01:00"), Session: "s1", Task: "bbbbbb", Cmd: "take"}}
	FoldersWith([]string{agent}, []string{"/p"}, Static(ts))
	b, _ := os.ReadFile(f)
	if err := os.WriteFile(f, append(b, []byte(tcall("10:04:00", 7, "")+"\n")...), 0o600); err != nil {
		t.Fatal(err)
	}
	ts = append(ts, touch.Touch{At: at("10:01:30"), Session: "s1", Task: "cccccc", Cmd: "note"}) // before the 10:02 call
	got := FoldersWith([]string{agent}, []string{"/p"}, Static(ts))
	if input(got, "cccccc") != 12 || input(got, "bbbbbb") != 0 {
		t.Fatalf("%+v, want cccccc 12 (both calls follow the older touch)", got)
	}
}

// g7db6z amend 2: a task_* tool called directly writes no session on its
// touch (the MCP server is another process); it is read from the log, after
// the session's first touch too, and so is one in codemode. Text is not.
func TestStructuredToolCallsStayReadAfterTheFirstTouch(t *testing.T) {
	tool := func(hm string, cost int, id string) string {
		return fmt.Sprintf(`{"type":"message","timestamp":"2026-12-25T%sZ","message":{"role":"assistant","model":"m","usage":{"input":%d},"content":[{"type":"toolCall","id":"id%s","name":"task_take","arguments":{"id":%q}}]}}`, hm, cost, hm, id)
	}
	log := session("s1",
		tcall("10:02:00", 1, ""), // touch bbbbbb
		tool("10:03:00", 0, "ffffff"), tres("10:03:00", `{"task":{"id":"ffffff"},"changed":true}`),
		tcall("10:04:00", 10, ""),                                                           // MCP take: ffffff
		tcall("10:04:10", 0, "hug task take cccccc --model m"), tres("10:04:10", "next: x"), // text: ignored
		tcall("10:05:00", 100, ""),  // still ffffff
		tcall("10:07:00", 1000, ""), // touch: gggggg
	)
	ts := []touch.Touch{
		{At: at("10:01:00"), Session: "s1", Task: "bbbbbb", Cmd: "take"},
		{At: at("10:06:00"), Session: "s1", Task: "gggggg", Cmd: "take"},
	}
	got, err := ReadWith(strings.NewReader(log), ts)
	if err != nil {
		t.Fatal(err)
	}
	for task, want := range map[string]int64{"bbbbbb": 1, "ffffff": 110, "gggggg": 1000, "cccccc": 0} {
		if n := input(got, task); n != want {
			t.Errorf("%s input = %d, want %d (%+v)", task, n, want, got)
		}
	}
}

// A touch recorded between a structured call and its result comes before
// the result: the later of the two wins, not the order the calls are read.
func TestAStructuredResultAfterATouchWins(t *testing.T) {
	tool := fmt.Sprintf(`{"type":"message","timestamp":"2026-12-25T10:04:00Z","message":{"role":"assistant","model":"m","usage":{"input":0},"content":[{"type":"toolCall","id":"idx","name":"task_take","arguments":{"id":"ffffff"}}]}}`)
	res := `{"type":"message","timestamp":"2026-12-25T10:04:10Z","message":{"role":"toolResult","toolCallId":"idx","content":"{\"changed\":true}"}}`
	log := session("s1", tool, res, tcall("10:05:00", 10, ""))
	ts := []touch.Touch{
		{At: at("10:01:00"), Session: "s1", Task: "bbbbbb", Cmd: "take"},
		{At: at("10:04:05"), Session: "s1", Task: "gggggg", Cmd: "note"},
	}
	got, _ := ReadWith(strings.NewReader(log), ts)
	if input(got, "ffffff") != 10 || input(got, "gggggg") != 0 {
		t.Fatalf("%+v, want the call after the result on ffffff", got)
	}
}

// The touches a cached state used must still be the first ones: a shorter
// list or another last touch is a different history, read again from the start.
func TestChangedTouchesAreReadAgainFromTheStart(t *testing.T) {
	grow := func(f string) {
		b, _ := os.ReadFile(f)
		if err := os.WriteFile(f, append(b, []byte(tcall("10:06:00", 7, "")+"\n")...), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	two := []touch.Touch{{At: at("10:01:00"), Session: "s1", Task: "bbbbbb"}, {At: at("10:02:30"), Session: "s1", Task: "cccccc"}}
	agent, f := fixture(t, tcall("10:02:00", 5, ""), tcall("10:03:00", 3, ""))
	FoldersWith([]string{agent}, []string{"/p"}, Static(two)) // 5 on bbbbbb, 3 on cccccc
	grow(f)
	one := []touch.Touch{{At: at("10:01:00"), Session: "s1", Task: "bbbbbb"}} // trimmed away: one fewer
	if got := FoldersWith([]string{agent}, []string{"/p"}, Static(one)); input(got, "bbbbbb") != 15 || input(got, "cccccc") != 0 {
		t.Fatalf("fewer touches: %+v, want bbbbbb 15", got)
	}
	// the same count, another last touch (a replaced history): all read again
	_ = os.RemoveAll(filepath.Join(agent, "hug"))
	FoldersWith([]string{agent}, []string{"/p"}, Static(two))
	grow(f)
	moved := []touch.Touch{two[0], {At: at("10:02:45"), Session: "s1", Task: "dddddd"}}
	if got := FoldersWith([]string{agent}, []string{"/p"}, Static(moved)); input(got, "dddddd") != 17 {
		t.Fatalf("another last touch: %+v, want dddddd 17 (all of it read again)", got)
	}
}

// A touch with an id and a file is found once, so a state's touch count is not doubled.
func TestTheIndexGivesEachTouchOnce(t *testing.T) {
	f := "/a/2026-12-25T10-00-00-000Z_s1.jsonl"
	ts := []touch.Touch{
		{At: at("10:01:00"), Session: "s1", SessionFile: f, Task: "aaaaaa"},
		{At: at("10:02:00"), Session: "s1", Task: "bbbbbb"},
		{At: at("10:03:00"), SessionFile: f, Task: "cccccc"},
		{At: at("10:04:00"), Session: "s2", SessionFile: "/a/other.jsonl", Task: "dddddd"},
	}
	got := newTouchIndex(ts).of(f)
	if len(got) != 3 || got[0].Task != "aaaaaa" || got[1].Task != "bbbbbb" || got[2].Task != "cccccc" {
		t.Fatalf("of = %+v, want aaaaaa bbbbbb cccccc once each", got)
	}
}
