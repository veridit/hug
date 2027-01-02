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
		costs: map[string]TeamCost{"sheep": {"$1.20", "$16"}, "badger": {"$0.80", ""}, "crab": {"$3.10", ""}},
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
		"crab":   {"🦀", "crab", "waiting", "for CI run 53226728135 (zrym8c)", "6 min", "$3.10"},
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

func TestSpacePeeksAtTheLastSixLinesAndSpaceAgainCloses(t *testing.T) {
	f := threeMembers()
	m := teamStep(t, teamModel(t, f), "v", "t", " ")
	s := teamScreen(m)
	for _, want := range []string{"l3", "l4", "l5", "l6", "l7", "l8", "sheep"} {
		if !strings.Contains(s, want) {
			t.Errorf("peek lacks %q:\n%s", want, s)
		}
	}
	if strings.Contains(s, "l2") {
		t.Errorf("peek shows more than six lines:\n%s", s)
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

func TestTheCostsAreReadOnceAMinuteAtMost(t *testing.T) {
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
	if f.costReads != 2 {
		t.Fatalf("costs read %d times after a minute, want 2", f.costReads)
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
