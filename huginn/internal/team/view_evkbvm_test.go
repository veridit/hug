//go:build !windows

package team

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/veridit/hug/huginn/piginbox"
)

// evkbvm: what the TEAM page of hug tui asks of hug team. Live files and a
// process list stand in for members; the tmux binary is a script.

type viewRig struct {
	t    *testing.T
	c    Config
	live []Proc
}

func newViewRig(t *testing.T) *viewRig {
	t.Helper()
	root := t.TempDir()
	os.MkdirAll(filepath.Join(root, ".git"), 0o755)
	writeBoardToml(t, root, "[board]\ncoordinator = \"crab\"\n")
	r := &viewRig{t: t}
	r.c = Config{DataDir: filepath.Join(root, "data"), Cwd: root, Board: filepath.Join(root, ".git"), HostLabel: "hugtest", Tmux: "/bin/echo"}
	r.c.Procs = func() ([]Proc, error) { return r.live, nil }
	old := DoingRows
	t.Cleanup(func() { DoingRows = old; LiveSessions = nil })
	DoingRows = func(name, dir string) ([]byte, error) { return nil, nil }
	return r
}

// member makes name live; socket and pane as its run recorded them.
func (r *viewRig) member(name, socket, pane string) {
	r.t.Helper()
	pid := 5000 + len(r.live)
	r.live = append(r.live, Proc{Pid: pid, Ppid: 1, Args: []string{"/usr/bin/hug", "team", "run", "engineer", "--name", name}})
	os.MkdirAll(r.c.liveDir(), 0o755)
	raw, _ := json.Marshal(Live{Name: name, Pid: pid, Role: "engineer", Board: r.c.Board, Socket: socket, Pane: pane})
	if err := os.WriteFile(r.c.livePath(name), raw, 0o644); err != nil {
		r.t.Fatal(err)
	}
}

func (r *viewRig) marker(name string) string {
	c := r.c
	c.Name = name
	return c.IdleMarkerPath()
}

func (r *viewRig) doing(name string, lines ...string) {
	DoingRows = func(who, dir string) ([]byte, error) {
		if who != name {
			return nil, nil
		}
		return []byte(strings.Join(lines, "\n")), nil
	}
}

func (r *viewRig) rows() map[string]Row {
	r.t.Helper()
	rows, err := r.c.Rows()
	if err != nil {
		r.t.Fatal(err)
	}
	out := map[string]Row{}
	for _, x := range rows {
		out[x.Name] = x
	}
	return out
}

const activeTask = `{"id":"evkbvm","title":"the team view","stage":"active","assignee":["wren"],"acceptance":[]}`

func TestRowsNameTheTaskAndSayWorkingWhenNothingWaitsAndNoTurnHasEnded(t *testing.T) {
	r := newViewRig(t)
	r.member("wren", "", "")
	r.doing("wren", activeTask)
	row, ok := r.rows()["wren"]
	if !ok {
		t.Fatal("wren is live and not listed")
	}
	if row.Task != "evkbvm" || row.Title != "the team view" || row.State != "working" || row.Role != "engineer" || row.Icon != piginbox.Icon("wren") {
		t.Errorf("row = %+v", row)
	}
}

func TestRowsSayWaitingWithTheReasonAndSince(t *testing.T) {
	r := newViewRig(t)
	r.member("wren", "", "")
	r.doing("wren", `{"id":"evkbvm","title":"t","stage":"waiting","assignee":["wren"],"acceptance":[],"waiting":{"on":"CI run 53","since":"2027-01-02T09:10"}}`)
	row := r.rows()["wren"]
	if row.State != "waiting" || !strings.Contains(row.Reason, "CI run 53") || row.Since.IsZero() {
		t.Errorf("row = %+v", row)
	}
}

func TestRowsSayIdleByTheMarkerHugTeamRunReads(t *testing.T) {
	r := newViewRig(t)
	r.member("wren", "", "")
	r.doing("wren", activeTask)
	at := time.Date(2027, 1, 2, 9, 0, 0, 0, time.UTC)
	if err := piginbox.WriteIdle(r.marker("wren"), piginbox.Idle{Member: "wren", Task: "evkbvm", At: at}); err != nil {
		t.Fatal(err)
	}
	row := r.rows()["wren"]
	if row.State != "idle" || !row.Since.Equal(at) {
		t.Errorf("idle marker stands: row = %+v", row)
	}
	piginbox.ClearIdle(r.marker("wren")) // a turn starts
	if row := r.rows()["wren"]; row.State != "working" {
		t.Errorf("the marker is gone: state %q, want working", row.State)
	}
}

func TestAMemberWithNoTaskIsIdleWithNoTask(t *testing.T) {
	r := newViewRig(t)
	r.member("wren", "", "")
	row := r.rows()["wren"]
	if row.State != "idle" || row.Task != "" {
		t.Errorf("row = %+v", row)
	}
}

func TestOnlyThisProjectsMembersAreListed(t *testing.T) {
	r := newViewRig(t)
	r.member("wren", "", "")
	r.member("fox", "", "")
	other := Live{Name: "fox", Pid: r.live[1].Pid, Role: "engineer", Board: filepath.Join(t.TempDir(), ".git")}
	raw, _ := json.Marshal(other)
	os.WriteFile(r.c.livePath("fox"), raw, 0o644)
	rows := r.rows()
	if _, ok := rows["fox"]; ok || len(rows) != 1 {
		t.Errorf("rows = %v, want wren only (fox runs in another project)", rows)
	}
}

func TestAMemberInHugsOwnServerCanBeOpened(t *testing.T) {
	r := newViewRig(t)
	r.member("wren", "/tmp/tmux-1/hugtest", "%3")
	row := r.rows()["wren"]
	if !row.Openable || row.WhyNot != "" || !row.Peekable {
		t.Errorf("row = %+v", row)
	}
}

func TestAMemberInAWindowOfItsOwnSaysWhyAndNeverToStopWhileItWorks(t *testing.T) {
	r := newViewRig(t)
	r.member("wren", "", "")
	r.doing("wren", activeTask)
	row := r.rows()["wren"]
	if row.Openable || row.Peekable {
		t.Fatalf("a plain window is openable: %+v", row)
	}
	for _, want := range []string{"wren can't be opened: it runs in a terminal window of its own, not in hug's server.\n", "fix: when it has finished its task: hug team stop wren, then hug team run wren"} {
		if !strings.Contains(row.WhyNot, want) {
			t.Errorf("WhyNot lacks %q:\n%s", want, row.WhyNot)
		}
	}
	r.doing("wren") // no task: nothing to finish
	if why := r.rows()["wren"].WhyNot; !strings.Contains(why, "\nfix: hug team stop wren, then hug team run wren") || strings.Contains(why, "finished") {
		t.Errorf("no task: %s", why)
	}
}

func TestAMemberInAnotherTmuxServerNamesTheAttachCommandThere(t *testing.T) {
	r := newViewRig(t)
	r.member("wren", "/tmp/tmux-1/team", "%7")
	row := r.rows()["wren"]
	if row.Openable {
		t.Fatalf("another server's member is openable: %+v", row)
	}
	if !strings.Contains(row.WhyNot, "another tmux server") || !strings.Contains(row.WhyNot, "fix: tmux -S /tmp/tmux-1/team attach -t %7") {
		t.Errorf("WhyNot:\n%s", row.WhyNot)
	}
	if !row.Peekable {
		t.Error("a pane on another server is read only: it can be peeked at")
	}
}

func TestWithoutTmuxNothingIsOpenable(t *testing.T) {
	r := newViewRig(t)
	r.c.Tmux = ""
	t.Setenv("PATH", t.TempDir())
	r.member("wren", "/tmp/tmux-1/hugtest", "%3")
	row := r.rows()["wren"]
	if row.Openable || !strings.Contains(row.WhyNot, "tmux is not installed") || !strings.Contains(row.WhyNot, "fix:") {
		t.Errorf("row = %+v", row)
	}
}

func TestTheCoordinatorInAnotherHarnessIsListedAndCannotBeOpened(t *testing.T) {
	r := newViewRig(t)
	r.member("wren", "", "")
	LiveSessions = func(name, dir string) ([]string, error) { return []string{"session_crab_1_abc"}, nil }
	rows := r.rows()
	row, ok := rows["crab"]
	if !ok {
		t.Fatalf("crab is not listed: %v", rows)
	}
	if row.Role != Foreman || row.Openable || !strings.Contains(row.WhyNot, "crab can't be opened") || !strings.Contains(row.WhyNot, "\nfix:") {
		t.Errorf("row = %+v", row)
	}
}

func TestPeekReadsTheRecordedPaneOnItsSocket(t *testing.T) {
	r := newViewRig(t)
	bin := filepath.Join(t.TempDir(), "tmux")
	os.WriteFile(bin, []byte("#!/bin/sh\necho \"$@\"\n"), 0o755)
	r.c.Tmux = bin
	r.member("wren", "/tmp/tmux-1/team", "%7")
	got, err := r.c.Peek("wren")
	if err != nil {
		t.Fatal(err)
	}
	if strings.TrimSpace(got) != "-S /tmp/tmux-1/team capture-pane -p -t %7" {
		t.Errorf("tmux was run as %q", got)
	}
	if _, err := r.c.Peek("nobody"); err == nil || !strings.Contains(err.Error(), "fix:") {
		t.Errorf("a name that does not run: %v", err)
	}
	r.member("plain", "", "")
	if _, err := r.c.Peek("plain"); err == nil || !strings.Contains(err.Error(), "no screen to show") {
		t.Errorf("a member with no pane: %v", err)
	}
}

func TestOpenRunsHugTeamRunNameInTheProjectFolder(t *testing.T) {
	r := newViewRig(t)
	r.c.Exe = "/opt/hug/bin/hug"
	cmd, err := r.c.OpenCmd("wren")
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(cmd.Args, " "); got != "/opt/hug/bin/hug team run wren" || cmd.Dir != r.c.Cwd {
		t.Errorf("command %q in %q", got, cmd.Dir)
	}
	if _, err := r.c.OpenCmd("Wren 2"); err == nil || !strings.Contains(err.Error(), "fix:") {
		t.Errorf("a bad name: %v", err)
	}
}

func TestBackWordsFollowTheSetting(t *testing.T) {
	r := newViewRig(t)
	if got := r.c.BackWords(); got != "Ctrl+Q" {
		t.Errorf("default %q", got)
	}
	r.c.DetachKey = "C-e"
	if got := r.c.BackWords(); got != "Ctrl+E" {
		t.Errorf("C-e: %q", got)
	}
}

func TestAWorkingMemberIsQuietSinceItsLastWordInItsSessionLog(t *testing.T) {
	r := newViewRig(t)
	r.member("wren", "", "")
	r.doing("wren", activeTask)
	log := filepath.Join(t.TempDir(), "session.jsonl")
	at := time.Date(2027, 1, 2, 9, 30, 0, 0, time.UTC)
	os.WriteFile(log, []byte(`{"type":"message","timestamp":"`+at.Format(time.RFC3339Nano)+`"}`+"\n"), 0o644)
	old := SessionLogOf
	t.Cleanup(func() { SessionLogOf = old })
	SessionLogOf = func(name string) string {
		if name == "wren" {
			return log
		}
		return ""
	}
	if row := r.rows()["wren"]; !row.Since.Equal(at) || row.State != "working" {
		t.Errorf("row = %+v, want working since %v", row, at)
	}
	SessionLogOf = nil
	if row := r.rows()["wren"]; !row.Since.IsZero() {
		t.Errorf("no log is known: Since = %v, want none", row.Since)
	}
}

func TestAWaitingMemberIsQuietSinceTheWaitBeganWhateverItsLogSays(t *testing.T) {
	r := newViewRig(t)
	r.member("wren", "", "")
	r.doing("wren", `{"id":"evkbvm","title":"t","stage":"waiting","assignee":["wren"],"acceptance":[],"waiting":{"on":"CI run 53","since":"2027-01-02T09:10"}}`)
	log := filepath.Join(t.TempDir(), "session.jsonl")
	os.WriteFile(log, []byte(`{"type":"message","timestamp":"2027-01-02T09:59:00Z"}`+"\n"), 0o644)
	old := SessionLogOf
	t.Cleanup(func() { SessionLogOf = old })
	SessionLogOf = func(string) string { return log }
	want := time.Date(2027, 1, 2, 9, 10, 0, 0, time.Local)
	if row := r.rows()["wren"]; !row.Since.Equal(want) {
		t.Errorf("Since = %v, want the wait's %v", row.Since, want)
	}
}
