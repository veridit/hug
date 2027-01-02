package tui

import (
	"errors"
	"fmt"
	"io"
	"strings"
	"sync"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
)

// evkbvm: the TEAM page (v t). The source is a fake; the page's clock is
// teamAfter, so a tick is fired by the test, never waited for.

type fakeTeam struct {
	mu                                sync.Mutex
	members                           []TeamMember
	costs                             map[string]TeamCost
	costRows                          [][]TeamMember
	peek                              map[string]string
	memberReads, costReads, peekReads int
	opened, stopped                   []string
	sent                              [][2]string
	openErr, sendErr                  error
}

func (f *fakeTeam) Members() ([]TeamMember, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.memberReads++
	return append([]TeamMember(nil), f.members...), nil
}
func (f *fakeTeam) Costs(rows []TeamMember) (map[string]TeamCost, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.costReads++
	f.costRows = append(f.costRows, rows)
	return f.costs, nil
}
func (f *fakeTeam) Open(name string) (tea.ExecCommand, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.opened = append(f.opened, name)
	return fakeExec{}, f.openErr
}
func (f *fakeTeam) Peek(name string) (string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.peekReads++
	return f.peek[name], nil
}
func (f *fakeTeam) Send(name, text string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.sent = append(f.sent, [2]string{name, text})
	return f.sendErr
}
func (f *fakeTeam) Stop(name string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.stopped = append(f.stopped, name)
	return nil
}
func (f *fakeTeam) Back() string { return "Ctrl+Q" }

type fakeExec struct{}

func (fakeExec) Run() error          { return nil }
func (fakeExec) SetStdin(io.Reader)  {}
func (fakeExec) SetStdout(io.Writer) {}
func (fakeExec) SetStderr(io.Writer) {}

// threeMembers: sheep works, badger is idle with a task in a window of its
// own, crab waits.
func threeMembers() *fakeTeam {
	// stageBoard's clock: the page counts from it
	at := func(min int) time.Time {
		return time.Date(2026, 11, 17, 9, 53, 0, 0, time.Local).Add(-time.Duration(min) * time.Minute)
	}
	return &fakeTeam{
		members: []TeamMember{
			{Name: "sheep", Role: "engineer", Icon: "🐑", Task: "evkbvm", Title: "hug tui: the team view, jump between members", State: "working", Since: at(4), Openable: true, Peekable: true},
			{Name: "badger", Role: "engineer", Icon: "🦡", Task: "2vjb3c", Title: "the palette in hug tui", State: "idle", Since: at(12),
				WhyNot: "badger can't be opened: it runs in a terminal window of its own, not in hug's server.\nfix: when it has finished its task: hug team stop badger, then hug team run badger"},
			{Name: "crab", Role: "foreman", Icon: "🦀", State: "waiting", Reason: "for CI run 53226728135 (zrym8c)", Since: at(6), Openable: true, Peekable: true},
		},
		costs: map[string]TeamCost{"sheep": {"evkbvm", "$1.20", "$16"}, "badger": {"2vjb3c", "$0.80", ""}, "crab": {"", "$3.10", ""}},
		peek:  map[string]string{"sheep": "l1\nl2\nl3\nl4\nl5\nl6\nl7\nl8"},
	}
}

type tickRec struct {
	d time.Duration
	f func() tea.Msg
}

// recordTicks replaces the page's clock: each wait is recorded and never
// elapses; the test fires it.
func recordTicks(t *testing.T) *[]tickRec {
	t.Helper()
	var got []tickRec
	old := teamAfter
	teamAfter = func(d time.Duration, f func() tea.Msg) tea.Cmd {
		got = append(got, tickRec{d, f})
		return nil
	}
	t.Cleanup(func() { teamAfter = old })
	return &got
}

// teamModel is the staged board with a team source, 100 wide.
func teamModel(t *testing.T, f *fakeTeam) model {
	t.Helper()
	t.Setenv("NO_COLOR", "1")
	m := stageBoard(t)
	m.opts.Team = f
	m.width, m.height = 100, 30
	m.resize()
	return m
}

// teamStep is one key, and every command it starts run as Bubble Tea would,
// their messages fed back. Commands that only wait (the input's blink) are
// left: runCmd gives up on them.
func teamStep(t *testing.T, m model, ks ...string) model {
	t.Helper()
	for _, k := range ks {
		next, cmd := key(m, k)
		m = teamFeed(t, next, cmd)
	}
	return m
}

func teamFeed(t *testing.T, m model, cmd tea.Cmd) model {
	t.Helper()
	for _, c := range flatten(cmd) {
		msg := c()
		if msg == nil {
			continue
		}
		next, more := m.Update(msg)
		m = teamFeed(t, next.(model), more)
	}
	return m
}

func teamScreen(m model) string { return ansi.Strip(m.View()) }

func teamRow(t *testing.T, m model, name string) string {
	t.Helper()
	for _, l := range strings.Split(teamScreen(m), "\n") {
		if strings.Contains(l, " "+name+" ") && !strings.Contains(l, "view:") {
			return strings.TrimRight(l, " ")
		}
	}
	t.Fatalf("no row for %s:\n%s", name, teamScreen(m))
	return ""
}

func TestTheTeamPageListsTheMembersAsAgreed(t *testing.T) {
	f := threeMembers()
	m := teamModel(t, f)
	m = teamStep(t, m, "v", "t")
	s := teamScreen(m)
	if !strings.Contains(s, "TEAM · 3 live") {
		t.Fatalf("no heading 'TEAM · 3 live':\n%s", s)
	}
	for name, want := range map[string][]string{
		"sheep":  {"🐑", "sheep", "working", "evkbvm", "hug tui: the team view", "4 min", "$1.20 of $16"},
		"badger": {"🦡", "badger", "idle", "2vjb3c", "the palette in hug tui", "12 min", "$0.80"},
		"crab":   {"🦀", "crab", "waiting", "runs the board", "6 min"}, // the foreman: no task, no cost
	} {
		row := teamRow(t, m, name)
		at := 0
		for _, w := range want {
			i := strings.Index(row[at:], w)
			if i < 0 {
				t.Errorf("%s: %q missing, or out of order, in %q", name, w, row)
				break
			}
			at += i + len(w)
		}
		if w := ansi.StringWidth(row); w > 100 {
			t.Errorf("%s: row is %d wide: %q", name, w, row)
		}
	}
	if row := teamRow(t, m, "sheep"); !strings.HasPrefix(row, "> ") {
		t.Errorf("the cursor is not on the first member: %q", row)
	}
	if !strings.Contains(s, "view: overview  list  board  !lint  team") {
		t.Errorf("the view line does not list team:\n%s", s)
	}
}

func TestAMemberWithNoTaskSaysSoAndAnIdleOneWithATaskShowsIt(t *testing.T) {
	f := threeMembers()
	f.members[2] = TeamMember{Name: "crab", Icon: "🦀", State: "idle", Since: time.Date(2026, 11, 17, 9, 50, 0, 0, time.Local), Openable: true}
	m := teamStep(t, teamModel(t, f), "v", "t")
	if row := teamRow(t, m, "crab"); !strings.Contains(row, "(no task)") || strings.Contains(row, "no task open") {
		t.Errorf("idle, no task: %q", row)
	}
	if row := teamRow(t, m, "badger"); !strings.Contains(row, "idle") || !strings.Contains(row, "2vjb3c") {
		t.Errorf("idle with a task must show the task: %q", row)
	}
}

func TestTheCostColumnIsEmptyUntilTheCostsArriveAndTheCostsAreAskedForTheRowsTasks(t *testing.T) {
	f := threeMembers()
	m := teamModel(t, f)
	m, _ = key(m, "v")
	m, cmd := key(m, "t")
	if f.memberReads != 0 || f.costReads != 0 {
		t.Fatalf("the source was read on the UI thread: members %d, costs %d", f.memberReads, f.costReads)
	}
	// The rows first; the costs are asked for once they are known.
	var costs tea.Cmd
	for _, c := range flatten(cmd) {
		msg := c()
		if msg == nil {
			continue
		}
		n, more := m.Update(msg)
		m = n.(model)
		if more != nil {
			costs = more
		}
	}
	if costs == nil || f.costReads != 0 {
		t.Fatalf("the rows did not start the costs read (cmd %v), or it ran on the UI thread (%d reads)", costs != nil, f.costReads)
	}
	if strings.Contains(teamScreen(m), "$") {
		t.Errorf("a cost shows before the costs are read:\n%s", teamScreen(m))
	}
	n, _ := m.Update(costs())
	m = n.(model)
	if !strings.Contains(teamScreen(m), "$1.20") {
		t.Errorf("the cost does not show once read:\n%s", teamScreen(m))
	}
	if len(f.costRows) != 1 || len(f.costRows[0]) != 3 || f.costRows[0][0].Task != "evkbvm" {
		t.Errorf("the costs were not asked for the rows' tasks: %v", f.costRows)
	}
}

func TestTheColumnsAreNamedAndAMemberThatWorkedJustNowSaysNow(t *testing.T) {
	f := threeMembers()
	f.members[0].Since = time.Date(2026, 11, 17, 9, 53, 0, 0, time.Local) // its last word: this minute
	m := teamStep(t, teamModel(t, f), "v", "t")
	s := teamScreen(m)
	for _, want := range []string{"quiet for", "this task"} {
		if !strings.Contains(s, want) {
			t.Errorf("no column heading %q:\n%s", want, s)
		}
	}
	if row := teamRow(t, m, "sheep"); !strings.Contains(row, " now ") {
		t.Errorf("a member that spoke this minute: %q", row)
	}
}

func TestTheLimitShowsOnlyWhereThereIsRoom(t *testing.T) {
	f := threeMembers()
	m := teamModel(t, f)
	m.width = 70
	m.resize()
	m = teamStep(t, m, "v", "t")
	row := teamRow(t, m, "sheep")
	if !strings.HasSuffix(row, "$1.20") || strings.Contains(row, " of ") {
		t.Errorf("at 70 columns the limit should give way: %q", row)
	}
}

func TestNobodyRunsSaysSoAndHowToStartOne(t *testing.T) {
	f := &fakeTeam{}
	m := teamStep(t, teamModel(t, f), "v", "t")
	s := teamScreen(m)
	for _, want := range []string{"TEAM · nobody runs", "No member runs in this project.", "hug team run engineer"} {
		if !strings.Contains(s, want) {
			t.Errorf("missing %q:\n%s", want, s)
		}
	}
	for _, k := range []string{"enter", "m", " ", "s"} {
		m = teamStep(t, m, k)
		if len(f.opened)+len(f.sent)+len(f.stopped) != 0 || f.peekReads != 0 {
			t.Fatalf("%q did something with nobody running", k)
		}
		if !strings.Contains(m.message, "nobody") {
			t.Errorf("%q says %q, want a line with 'nobody'", k, m.message)
		}
		m.message = ""
	}
}

func TestEnterOnAMemberThatCannotBeOpenedSaysWhyAndWhatToDo(t *testing.T) {
	f := threeMembers()
	m := teamStep(t, teamModel(t, f), "v", "t", "j", "enter")
	if len(f.opened) != 0 {
		t.Fatalf("Open was called for a member that cannot be opened: %v", f.opened)
	}
	s := teamScreen(m)
	for _, want := range []string{"badger can't be opened", "fix: when it has finished its task: hug team stop badger, then hug team run badger"} {
		if !strings.Contains(s, want) {
			t.Errorf("missing %q:\n%s", want, s)
		}
	}
	if !strings.Contains(teamRow(t, m, "badger"), "badger") {
		t.Error("the member is not listed")
	}
}

func TestEnterOpensTheMemberAndTheReturnKeepsTheRow(t *testing.T) {
	f := threeMembers()
	m := teamModel(t, f)
	m = teamStep(t, m, "v", "t", "j", "j") // crab
	next, cmd := key(m, "enter")
	m = next
	if len(f.opened) != 1 || f.opened[0] != "crab" {
		t.Fatalf("opened %v, want [crab]", f.opened)
	}
	if cmd == nil {
		t.Fatal("no command: the page did not step aside")
	}
	if msg := cmd(); fmt.Sprintf("%T", msg) != "tea.execMsg" {
		t.Fatalf("Enter returned %T, want tea.execMsg (the terminal is given away as for the editor)", msg)
	}
	// The member runs on; the list comes back in another order.
	f.members[0], f.members[1] = f.members[1], f.members[0] // crab stays last; the others swap
	before := f.memberReads
	m = teamFeed(t, m, func() tea.Msg { return teamOpenedMsg{name: "crab"} })
	if f.memberReads != before+1 {
		t.Errorf("the list was read %d times after the return, want 1", f.memberReads-before)
	}
	if row := teamRow(t, m, "crab"); !strings.HasPrefix(row, "> ") {
		t.Errorf("the cursor is not on crab after the return: %q\n%s", row, teamScreen(m))
	}
}

func TestAnOpenThatFailsSaysSo(t *testing.T) {
	f := threeMembers()
	m := teamStep(t, teamModel(t, f), "v", "t")
	m = teamFeed(t, m, func() tea.Msg {
		return teamOpenedMsg{name: "sheep", err: errors.New("hug team run sheep: could not start\nfix: hug team ls")}
	})
	if s := teamScreen(m); !strings.Contains(s, "could not start") || !strings.Contains(s, "fix: hug team ls") {
		t.Errorf("the failure is not said:\n%s", s)
	}
}

func TestMSendsAMessageAndEscSendsNothing(t *testing.T) {
	f := threeMembers()
	m := teamStep(t, teamModel(t, f), "v", "t", "m")
	if s := teamScreen(m); !strings.Contains(s, "message to sheep") {
		t.Fatalf("no input line for the message:\n%s", s)
	}
	m = teamStep(t, m, "h", "i", "esc")
	if len(f.sent) != 0 {
		t.Fatalf("Esc sent %v", f.sent)
	}
	if !strings.Contains(teamScreen(m), "TEAM") {
		t.Fatalf("Esc left the page:\n%s", teamScreen(m))
	}
	m = teamStep(t, m, "m", "h", "e", "y", " ", "y", "o", "u", "enter")
	if len(f.sent) != 1 || f.sent[0] != [2]string{"sheep", "hey you"} {
		t.Fatalf("sent %v, want [sheep hey you]", f.sent)
	}
	if !strings.Contains(m.message, "sent to sheep") {
		t.Errorf("message %q", m.message)
	}
	if len(f.opened) != 0 {
		t.Error("m opened the member")
	}
}

func TestSAsksFirstAndStopsThatOneOnly(t *testing.T) {
	f := threeMembers()
	m := teamStep(t, teamModel(t, f), "v", "t", "j", "s")
	if s := teamScreen(m); !strings.Contains(s, "stop badger") || !strings.Contains(s, "2vjb3c") {
		t.Fatalf("the question names neither the member nor its task:\n%s", s)
	}
	if len(f.stopped) != 0 {
		t.Fatal("stopped before the answer")
	}
	m = teamStep(t, m, "j") // any other key cancels
	if len(f.stopped) != 0 {
		t.Fatalf("j stopped %v", f.stopped)
	}
	m = teamStep(t, m, "s", "esc")
	if len(f.stopped) != 0 {
		t.Fatalf("Esc stopped %v", f.stopped)
	}
	m = teamStep(t, m, "s", "enter")
	if len(f.stopped) != 1 || f.stopped[0] != "badger" {
		t.Fatalf("stopped %v", f.stopped)
	}
	if len(f.stopped) != 1 {
		t.Errorf("stopped more than one: %v", f.stopped)
	}
}

func TestSpacePeeksAtTheMembersScreenAndSpaceAgainCloses(t *testing.T) {
	f := threeMembers()
	m := teamStep(t, teamModel(t, f), "v", "t", " ")
	s := teamScreen(m)
	for _, want := range []string{"l3", "l4", "l5", "l6", "l7", "l8", "sheep"} {
		if !strings.Contains(s, want) {
			t.Errorf("peek lacks %q:\n%s", want, s)
		}
	}
	m = teamStep(t, m, " ")
	if strings.Contains(teamScreen(m), "l8") {
		t.Errorf("Space again did not close the peek:\n%s", teamScreen(m))
	}
	m = teamStep(t, m, "j", " ") // badger has no pane
	if !strings.Contains(m.message, "no screen to show") {
		t.Errorf("a member with no pane: message %q", m.message)
	}
}

func TestTheOpenPeekIsReadEveryTwoSecondsAndNeverWhenClosed(t *testing.T) {
	ticks := recordTicks(t)
	f := threeMembers()
	m := teamStep(t, teamModel(t, f), "v", "t", " ")
	reads := f.peekReads
	var peek *tickRec
	for i := range *ticks {
		if (*ticks)[i].d == 2*time.Second {
			peek = &(*ticks)[i]
		}
	}
	if peek == nil {
		t.Fatalf("no 2 s wait armed: %v", *ticks)
	}
	f.peek["sheep"] = "new1\nnew2"
	m = teamFeed(t, m, func() tea.Msg { return peek.f() })
	if f.peekReads != reads+1 || !strings.Contains(teamScreen(m), "new2") {
		t.Fatalf("the tick did not read the peek anew (reads %d, want %d)\n%s", f.peekReads, reads+1, teamScreen(m))
	}
	m = teamStep(t, m, " ") // closed
	reads = f.peekReads
	m = teamFeed(t, m, func() tea.Msg { return peek.f() })
	if f.peekReads != reads {
		t.Errorf("a tick read a closed peek")
	}
}

func TestTheRowsAreReadEveryTenSecondsWhileShownAndNeverElse(t *testing.T) {
	ticks := recordTicks(t)
	f := threeMembers()
	m := teamStep(t, teamModel(t, f), "v", "t")
	var rows *tickRec
	for i := range *ticks {
		if (*ticks)[i].d == 10*time.Second {
			rows = &(*ticks)[i]
		}
	}
	if rows == nil {
		t.Fatalf("no 10 s wait armed: %v", *ticks)
	}
	fire := func() { m = teamFeed(t, m, func() tea.Msg { return rows.f() }) }
	base := f.memberReads
	fire()
	if f.memberReads != base+1 {
		t.Fatalf("a tick while shown read %d times, want 1", f.memberReads-base)
	}
	n := len(*ticks)
	rows = &(*ticks)[n-1] // the tick re-armed itself
	if rows.d != 10*time.Second {
		t.Fatalf("the tick did not re-arm: %v", *ticks)
	}
	// Help over the page: the page is not shown.
	m = teamStep(t, m, "?")
	base = f.memberReads
	fire()
	if f.memberReads != base {
		t.Errorf("help over the page: %d reads", f.memberReads-base)
	}
	m = teamStep(t, m, "?")
	// Another view.
	m = teamStep(t, m, "v", "o")
	base, armed := f.memberReads, len(*ticks)
	fire()
	if f.memberReads != base || len(*ticks) != armed {
		t.Errorf("another view: %d reads, %d waits armed", f.memberReads-base, len(*ticks)-armed)
	}
	// Back on the page: read at once, and a new wait.
	m = teamStep(t, m, "v", "t")
	if f.memberReads <= base {
		t.Errorf("entering the page did not read the list")
	}
	// The wait of the first showing dies: two chains of reads would run.
	base, armed = f.memberReads, len(*ticks)
	fire()
	if f.memberReads != base || len(*ticks) != armed {
		t.Errorf("a wait of an earlier showing read %d times and armed %d", f.memberReads-base, len(*ticks)-armed)
	}
}

func TestTheCostsAreReadEveryFiveMinutesAtMost(t *testing.T) {
	ticks := recordTicks(t)
	f := threeMembers()
	m := teamStep(t, teamModel(t, f), "v", "t")
	if f.costReads != 1 {
		t.Fatalf("costs read %d times on opening, want 1", f.costReads)
	}
	var rows tickRec
	for _, tk := range *ticks {
		if tk.d == 10*time.Second {
			rows = tk
		}
	}
	for i := 0; i < 3; i++ { // 30 s of ticks
		m = teamFeed(t, m, func() tea.Msg { return rows.f() })
	}
	if f.costReads != 1 {
		t.Fatalf("costs read %d times in 30 s, want 1", f.costReads)
	}
	old := now
	t.Cleanup(func() { now = old })
	now = func() time.Time { return old().Add(61 * time.Second) }
	m = teamFeed(t, m, func() tea.Msg { return rows.f() })
	if f.costReads != 1 {
		t.Fatalf("costs read %d times after a minute, want 1", f.costReads)
	}
	now = func() time.Time { return old().Add(301 * time.Second) }
	m = teamFeed(t, m, func() tea.Msg { return rows.f() })
	if f.costReads != 2 {
		t.Fatalf("costs read %d times after 5 minutes, want 2", f.costReads)
	}
	_ = m
}

func TestTheBoardChangingReadsTheRowsAgain(t *testing.T) {
	f := threeMembers()
	m := teamStep(t, teamModel(t, f), "v", "t")
	base := f.memberReads
	n, cmd := m.Update(changedMsg{})
	m = teamFeed(t, n.(model), cmd)
	if f.memberReads <= base {
		t.Errorf("a board change did not read the list")
	}
}

func TestTheTeamPageTakesNoTaskKeysAndKeepsTheGlobalOnes(t *testing.T) {
	f := threeMembers()
	m := teamStep(t, teamModel(t, f), "v", "t")
	for _, k := range []string{"t", "d", "x", "e", "N", "y", "J", "K", "a", "w", "u", "1", "2"} {
		n := teamStep(t, m, k)
		if n.confirm != "" || n.prompt != "" || n.view != "team" || n.message != "" {
			t.Errorf("%q acted on the team page: confirm %q prompt %q view %q message %q", k, n.confirm, n.prompt, n.view, n.message)
		}
	}
	if _, cmd := key(m, "q"); cmd == nil || fmt.Sprintf("%T", cmd()) != "tea.QuitMsg" {
		t.Error("q does not quit")
	}
	if n := teamStep(t, m, "esc"); n.view != "overview" {
		t.Errorf("Esc went to %q, want overview", n.view)
	}
	if n := teamStep(t, m, "v", "o"); n.view != "overview" {
		t.Errorf("v o went to %q", n.view)
	}
	if n := teamStep(t, m, ":"); n.prompt != ":" {
		t.Errorf(": did not open the palette")
	}
	if n := teamStep(t, m, "?"); !n.help {
		t.Errorf("? did not open help")
	}
}

func TestTheFooterNamesTheKeysAndTheWayBack(t *testing.T) {
	f := threeMembers()
	m := teamStep(t, teamModel(t, f), "v", "t")
	s := teamScreen(m)
	for _, want := range []string{"Enter open (Ctrl+Q back)", "message", "Space peek", "stop"} {
		if !strings.Contains(s, want) {
			t.Errorf("footer lacks %q:\n%s", want, s)
		}
	}
}

func TestAtSixtyColumnsNamesIdsMinutesAndCostsAreNeverCut(t *testing.T) {
	f := threeMembers()
	m := teamModel(t, f)
	m.width = 60
	m.resize()
	m = teamStep(t, m, "v", "t")
	for _, c := range []struct{ name, id, mins, cost string }{{"sheep", "evkbvm", "4 min", "$1.20"}, {"badger", "2vjb3c", "12 min", "$0.80"}} {
		row := teamRow(t, m, c.name)
		if ansi.StringWidth(row) > 60 {
			t.Errorf("%s: %d wide: %q", c.name, ansi.StringWidth(row), row)
		}
		for _, w := range []string{c.name, c.id, c.mins, c.cost} {
			if !strings.Contains(row, w) {
				t.Errorf("%s: %q was cut: %q", c.name, w, row)
			}
		}
	}
}

func TestNothingIsReadWhenThePageWasNeverShown(t *testing.T) {
	f := threeMembers()
	m := teamModel(t, f)
	m = teamStep(t, m, "v", "l", "j", "v", "b")
	if f.memberReads+f.costReads+f.peekReads != 0 {
		t.Errorf("reads without the page: %d %d %d", f.memberReads, f.costReads, f.peekReads)
	}
}

func TestTheCursorDoesNotComeBackToAMemberThatWentAway(t *testing.T) {
	f := threeMembers()
	m := teamStep(t, teamModel(t, f), "v", "t", "j", "j") // crab
	all := f.members
	f.members = all[:2]
	m = teamStep(t, m, "r")
	if row := teamRow(t, m, "sheep"); !strings.HasPrefix(row, "> ") {
		t.Fatalf("crab left: the cursor is not on the first row: %q", row)
	}
	f.members = all
	m = teamStep(t, m, "r")
	if row := teamRow(t, m, "crab"); strings.HasPrefix(row, "> ") {
		t.Errorf("crab came back and took the cursor: %q", row)
	}
}

// lastTick is the newest recorded wait of d.
func lastTick(ticks *[]tickRec, d time.Duration) *tickRec {
	var r *tickRec
	for i := range *ticks {
		if (*ticks)[i].d == d {
			r = &(*ticks)[i]
		}
	}
	return r
}

func TestAnOpenPeekFollowsTheCursorAndKeepsItsTwoSecondChain(t *testing.T) {
	ticks := recordTicks(t)
	f := threeMembers()
	f.members[1], f.members[2] = f.members[2], f.members[1] // sheep, crab, badger
	f.peek["crab"] = "c1\nc2"
	m := teamStep(t, teamModel(t, f), "v", "t", " ")
	armed := len(*ticks)
	m = teamStep(t, m, "j") // crab: the peek follows
	if !strings.Contains(teamScreen(m), "c2") {
		t.Fatalf("the peek did not move to crab:\n%s", teamScreen(m))
	}
	if len(*ticks) <= armed || lastTick(ticks, 2*time.Second) == nil {
		t.Fatalf("no new 2 s wait after the cursor moved: the open peek would freeze (%d waits, %d before)", len(*ticks), armed)
	}
	f.peek["crab"] = "c1\nc2\nc3"
	tk := lastTick(ticks, 2*time.Second)
	m = teamFeed(t, m, func() tea.Msg { return tk.f() })
	if !strings.Contains(teamScreen(m), "c3") {
		t.Errorf("the chain after the move does not read:\n%s", teamScreen(m))
	}
}

func TestAPeekEndsWhenTheCursorGoesToAMemberWithNoPaneOrTheMemberGoesAway(t *testing.T) {
	ticks := recordTicks(t)
	f := threeMembers()
	m := teamStep(t, teamModel(t, f), "v", "t", " ", "j") // badger has no pane
	tk := lastTick(ticks, 2*time.Second)
	reads := f.peekReads
	m = teamFeed(t, m, func() tea.Msg { return tk.f() })
	if f.peekReads != reads || strings.Contains(teamScreen(m), "── ") {
		t.Errorf("the peek went on at a member with no pane (%d reads)\n%s", f.peekReads-reads, teamScreen(m))
	}
	// The member under an open peek goes away.
	f2 := threeMembers()
	m = teamStep(t, teamModel(t, f2), "v", "t", " ")
	f2.members = f2.members[1:]
	m = teamStep(t, m, "r")
	tk = lastTick(ticks, 2*time.Second)
	reads = f2.peekReads
	m = teamFeed(t, m, func() tea.Msg { return tk.f() })
	if f2.peekReads != reads {
		t.Errorf("the peek of a member that went away was read again")
	}
}

func TestACostBelongsToTheTaskItWasReadFor(t *testing.T) {
	f := threeMembers()
	m := teamStep(t, teamModel(t, f), "v", "t")
	if !strings.Contains(teamRow(t, m, "sheep"), "$1.20") {
		t.Fatalf("no cost at first:\n%s", teamScreen(m))
	}
	f.members[0].Task, f.members[0].Title = "zzzzzz", "the next task" // sheep takes its next task
	m = teamStep(t, m, "r")
	if row := teamRow(t, m, "sheep"); strings.Contains(row, "$1.20") || !strings.Contains(row, "zzzzzz") {
		t.Errorf("the old task's money stands beside the new task: %q", row)
	}
}

func TestThePeekFillsWhatTheListLeavesFree(t *testing.T) {
	f := threeMembers()
	var lines []string
	for i := 1; i <= 60; i++ {
		lines = append(lines, fmt.Sprintf("p%d", i))
	}
	f.peek["sheep"] = strings.Join(lines, "\n")
	m := teamStep(t, teamModel(t, f), "v", "t", " ")
	free := m.bodyHeight() - (1 + 1 + 3 + 1) // heading, column heads, rows, the peek's rule
	shown := 0
	for _, l := range strings.Split(teamScreen(m), "\n") {
		if strings.HasPrefix(strings.TrimSpace(l), "p") && len(strings.TrimSpace(l)) <= 3 {
			shown++
		}
	}
	if shown != free || free <= 6 {
		t.Errorf("peek shows %d lines, want the %d the list leaves free (more than 6)\n%s", shown, free, teamScreen(m))
	}
	if !strings.Contains(teamScreen(m), "p60") || strings.Contains(teamScreen(m), "p1 ") {
		t.Errorf("the peek is not the end of the screen")
	}
	if !strings.Contains(teamScreen(m), "sheep · its screen, as of ") {
		t.Errorf("heading:\n%s", teamScreen(m))
	}
	if n := len(strings.Split(teamScreen(m), "\n")); n > 30 {
		t.Errorf("the frame is %d lines, the screen 30", n)
	}
}

func TestAWaitingRowNamesItsTaskFirstAndTheTitleWhereThereIsRoom(t *testing.T) {
	f := threeMembers()
	f.members[0] = TeamMember{Name: "sheep", Icon: "🐑", Task: "evkbvm", Title: "hug tui: the team view", State: "waiting", Reason: "in review by crab", Since: f.members[0].Since, Openable: true}
	m := teamStep(t, teamModel(t, f), "v", "t")
	row := teamRow(t, m, "sheep")
	if !strings.Contains(row, "evkbvm in review by crab · hug tui: the team view") {
		t.Errorf("row: %q", row)
	}
	m2 := teamModel(t, f)
	m2.width = 60
	m2.resize()
	m2 = teamStep(t, m2, "v", "t")
	if row := teamRow(t, m2, "sheep"); !strings.Contains(row, "evkbvm in") || ansi.StringWidth(row) > 60 {
		t.Errorf("at 60: %q", row)
	}
}

func TestTheForemanRunsTheBoardAndHasNoCost(t *testing.T) {
	f := threeMembers()
	f.members[2] = TeamMember{Name: "crab", Role: "foreman", Icon: "🦀", Task: "8vw5fy", Title: "Defects waived", State: "working", Since: f.members[2].Since, Openable: true}
	f.costs["crab"] = TeamCost{Task: "8vw5fy", Spent: "$9.99"}
	m := teamStep(t, teamModel(t, f), "v", "t")
	row := teamRow(t, m, "crab")
	if !strings.Contains(row, "runs the board") || strings.Contains(row, "8vw5fy") || strings.Contains(row, "$9.99") {
		t.Errorf("foreman row: %q", row)
	}
	m = teamStep(t, m, "j", "j", "s")
	if !strings.Contains(teamScreen(m), "stop crab, the foreman?") {
		t.Errorf("the question:\n%s", teamScreen(m))
	}
}

func TestHelpOnThePageIsThePagesOwnThenEverywhereWithVT(t *testing.T) {
	f := threeMembers()
	m := teamStep(t, teamModel(t, f), "v", "t", "?")
	s := teamScreen(m)
	for _, want := range []string{"TEAM", "Enter", "Ctrl+Q", "message", "peek", "stop", "EVERYWHERE", "v t"} {
		if !strings.Contains(s, want) {
			t.Errorf("help lacks %q:\n%s", want, s)
		}
	}
	for _, not := range []string{"open the task", "t / d / x", "edit in $VISUAL"} {
		if strings.Contains(s, not) {
			t.Errorf("help shows a task-list key, %q:\n%s", not, s)
		}
	}
	if strings.Index(s, "TEAM") > strings.Index(s, "EVERYWHERE") {
		t.Errorf("TEAM must come before EVERYWHERE")
	}
}

func TestSClearsTheEarlierMessage(t *testing.T) {
	f := threeMembers()
	m := teamStep(t, teamModel(t, f), "v", "t", "j", "enter") // badger cannot be opened: a message
	if !strings.Contains(teamScreen(m), "can't be opened") {
		t.Fatalf("no message to clear:\n%s", teamScreen(m))
	}
	m = teamStep(t, m, "s")
	if s := teamScreen(m); strings.Contains(s, "can't be opened") || strings.Contains(s, "fix:") {
		t.Errorf("the question stands over the old message:\n%s", s)
	}
}

func TestTheCostsAreReadAgainWhenARowsTaskChangesAndOnR(t *testing.T) {
	f := threeMembers()
	m := teamStep(t, teamModel(t, f), "v", "t")
	base := f.costReads
	m = teamStep(t, m, "r") // same tasks: r reads the costs once more
	if f.costReads != base+1 {
		t.Fatalf("r: costs read %d times, want %d", f.costReads, base+1)
	}
	m = teamStep(t, m, "r")
	m = teamStep(t, m, "r")
	f.members[0].Task, f.members[0].Title = "zzzzzz", "next"
	n := f.costReads
	m = teamStep(t, m, "r") // rows and costs by r
	if f.costReads <= n {
		t.Fatalf("no read after the task changed")
	}
}

func TestTheRowsReadAloneReadTheCostsOnlyWhenATaskChanged(t *testing.T) {
	f := threeMembers()
	m := teamStep(t, teamModel(t, f), "v", "t")
	base := f.costReads
	n, cmd := m.Update(changedMsg{}) // board change: rows again, same tasks
	m = teamFeed(t, n.(model), cmd)
	if f.costReads != base {
		t.Fatalf("same tasks: costs read %d more times", f.costReads-base)
	}
	f.members[0].Task = "zzzzzz"
	n, cmd = m.Update(changedMsg{})
	m = teamFeed(t, n.(model), cmd)
	if f.costReads != base+1 {
		t.Fatalf("a changed task: costs read %d more times, want 1", f.costReads-base)
	}
}
