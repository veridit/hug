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
	if got := FoldersWith([]string{agent}, []string{"/p"}, ts); len(Of(got, "bbbbbb")) != 1 {
		t.Fatalf("by session id: %+v", got)
	}
	ts = []touch.Touch{{At: at("10:01:00"), SessionFile: f, Task: "cccccc", Cmd: "take"}}
	if got := FoldersWith([]string{agent}, []string{"/p"}, ts); len(Of(got, "cccccc")) != 1 {
		t.Fatalf("by session file: %+v", got)
	}
	if got := Folders([]string{agent}, []string{"/p"}); len(Of(got, "bbbbbb"))+len(Of(got, "cccccc")) != 0 {
		t.Fatalf("a read without touches took them from the cache: %+v", got)
	}
}
