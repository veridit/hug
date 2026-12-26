// Package hug is hug's PiG extension. Two jobs:
//
//   - Recall (ajfy9q): at before_agent_start, once per user message (never
//     on the turns a tool call continues), it runs `hug mem hook pig`
//     (local search, no model call) and hands what hug remembers for that
//     message to the run, as Claude Code's UserPromptSubmit hook does.
//     Always on; a hug that is not on PATH or finds nothing adds nothing.
//   - Delivery (1n8qd7, grw097): every pig run says it is there
//     (huginn/piginbox runs/PID.json: the pig process, the session and
//     its file), so hug msg can verify the run and the run can name
//     itself (hug msg name NICK). With HUG_USER=NAME it is NAME's live
//     session for hug from the start, as a jcode session called NAME is.
//     Every second it takes what hug put in its inbox and hands it to the
//     session with sendUserMessage: at once when the agent is idle (a
//     turn starts, as jcode's notify_session does), steered into the
//     running turn when it is busy.
//   - Compaction (atbme8): a team member's session (HUG_USER set,
//     piginbox.TeamMember) compacts at the end of a run when its context is
//     over its threshold (hug settings team.compact, built in 256k tokens,
//     HUG_COMPACT_AT), so every call re-reads 256k at most, not the 600-980k a long session reached. Other pig
//     sessions are not touched, and pig's own compaction settings stay as
//     they are.
//   - Restart (snn616): under `hug team run` (HUG_TEAM_RESTART names a marker
//     file), hug itself leaves the marker when `hug task done` (the CLI or
//     the task_done tool) has recorded a task as done; at the end of that
//     run the extension shuts pig down and the supervisor forks a fresh
//     session from the role's base. Nothing is read from a bash command or
//     its exit status. pig lets an extension shut a session down but not
//     switch it. A session without HUG_TEAM_RESTART is never shut down.
//   - Idle (h31csj): under `hug team run` (HUG_TEAM_IDLE names a marker file),
//     the end of a run that nothing follows leaves the marker when the member
//     has a doing task in stage active (no wait, question or review); the
//     next run's start removes it. hug team run reads it as the member's last
//     activity. It alone classifies each doing task (working, live wait,
//     stalled), pokes a stalled member (xkc80k's text, two per unchanged
//     state) and tells the coordinator (pg9hn8); this extension sends no poke.
//   - Who and widget (r7pveh): a team member's terminal tab title, footer and
//     a two-line widget say "ICON NAME · ROLE" and its task, check dots, first
//     open check (or wait, with how long) and context used/window. The
//     coordinator's session also shows the team heading: one row per live
//     member. Drawn at load and at the start and end of each run, never on a
//     timer; the hug calls run off the handler's path. A pig started by hand
//     (no HUG_USER) shows the same under the name hug gave its run (0stvf7),
//     inside a folder with a hug board: with no task one line, name and
//     project. It is drawing only; it is not a team member.
//   - Guard (y70rra): at tool_call, a bash command that can end processes this
//     session did not start (pkill, killall, kill -1, kill fed by pgrep) is
//     blocked before it runs, with the reason and a fix: line, by the check
//     every harness shares (huginn/guard). No model call, no prompt.
//
//   - Usage (yc7kgz): /usage and one footer part show, for every account pig is
//     signed in to, how much of each limit is used against how much of its
//     time has passed (usage.go; the reading is huginn/pigusage). Sessions
//     share one read per five minutes through a cache in hug's data folder.
//     "pig": {"usage": false} in hug's config.json (hug mem config shows where) turns it
//     off: no request, no footer part.
//
// Load it: pig -e PATH/TO/hug/pig/hug, or pig install PATH/TO/hug/pig/hug.
package hug

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	sdk "github.com/MichaelKinsy/PiG/extensions/sdk"
	"github.com/veridit/hug/huginn/guard"
	"github.com/veridit/hug/huginn/piginbox"
	"github.com/veridit/hug/muninn/pigrecall"
)

// Extension is the factory pig calls.
func Extension() *sdk.Extension {
	e := sdk.New("hug")
	tp := &teamPanel{} // the coordinator's panel (h89d0c): panel.go
	tp.install(e)
	// shown is the name this session's title, status and widget carry
	// (0stvf7): HUG_USER for a team member; for a pig started by hand the name
	// hug gave its session (the agents record of its id), inside a folder with
	// a hug board. The board folder is looked for once; the name is read again
	// at load and at the start and end of a run (hug msg name may rename a
	// session), never at a tool result and never on a timer. Showing is
	// drawing only: compaction, pokes and restart keep following HUG_USER.
	var (
		idMu     sync.Mutex
		idName   string
		idBoard  string
		idLooked bool
	)
	shownName := func(ctx sdk.Context, look bool) string {
		idMu.Lock()
		defer idMu.Unlock()
		if n, ok := piginbox.TeamMember(os.Getenv); ok {
			return n
		}
		if !idLooked {
			idLooked, idBoard = true, piginbox.BoardRoot(ctx.Cwd())
		}
		if look && idBoard != "" {
			if dir, err := sdk.AgentDir(); err == nil {
				sid, _ := ctx.GetSessionID()
				idName, _ = piginbox.Shown(os.Getenv, dir, piginbox.DataDir(os.Getenv, os.UserHomeDir), os.Getpid(), sid, idBoard)
			}
		}
		return idName
	}
	shown := func(ctx sdk.Context) string { return shownName(ctx, false) }
	project := func() string {
		idMu.Lock()
		defer idMu.Unlock()
		if _, ok := piginbox.TeamMember(os.Getenv); ok || idBoard == "" {
			return ""
		}
		return filepath.Base(idBoard)
	}
	// showWho reads the name again (a run's start, its end, the load).
	showWho := func(ctx sdk.Context) {
		if name := shownName(ctx, true); name != "" {
			who := piginbox.WhoLine(name, piginbox.TeamRole(os.Getenv))
			ctx.SetTitle(who)
			ctx.SetStatus("hug", who)
			hugPartShown.Store(true)
		}
	}
	// The widget and, for the coordinator, the team heading: redrawn at events
	// only, by one worker. hug runs off the handler's path; a request that comes
	// while a draw runs is kept (the latest) and drawn when it ends, so the end
	// of a run is never lost behind a slow start.
	var (
		viewMu  sync.Mutex
		viewIn  piginbox.SelfInfo
		viewRow []piginbox.Row
		// viewMine is the doing rows the last full draw read, so a draw that
		// only brings the context use up to date asks hug nothing (takvrv).
		viewMine []byte
		refresh  piginbox.RefreshPolicy
	)
	// The host calls the renderers at its terminal width, and again after every
	// width change, so a line is never laid out for another width; one cell is
	// kept free, since a line wider than the terminal ends pig. Before the host
	// reports a width (0) the lines are cut at 80.
	fit := func(w int) int {
		if w <= 0 {
			w = 80
		}
		return w - 1
	}
	type drawReq struct {
		ctx  sdk.Context
		in   piginbox.SelfInfo
		cwd  string
		mine []byte // this member's doing rows when the caller has them already
		// ctxOnly: only the context use is old; the rows and the team lines
		// stay as the last full draw read them.
		ctxOnly bool
	}
	selfWidget := func(w int) []string {
		viewMu.Lock()
		defer viewMu.Unlock()
		v := viewIn
		v.Now = time.Now()
		return piginbox.SelfLines(v, fit(w))
	}
	_, member := piginbox.TeamMember(os.Getenv)
	// The two widgets above the input: the session's own line, and for the
	// coordinator the team lines, until its panel has drawn (h89d0c).
	showWidgets := func(ctx sdk.Context) {
		ctx.SetWidgetRenderer("hug", selfWidget)
		viewMu.Lock()
		n := len(viewRow)
		viewMu.Unlock()
		if n == 0 {
			ctx.SetWidgetRenderer("hug-team", nil)
			return
		}
		ctx.SetWidgetRenderer("hug-team", func(w int) []string {
			viewMu.Lock()
			defer viewMu.Unlock()
			return piginbox.TeamLines(viewRow, fit(w), time.Now())
		})
	}
	clearWidgets := func(ctx sdk.Context) {
		ctx.SetWidgetRenderer("hug", nil)
		ctx.SetWidgetRenderer("hug-team", nil)
	}
	tp.showWidgets, tp.clearWidgets = showWidgets, clearWidgets
	draw := piginbox.NewCoalescer(func(q drawReq) {
		name := q.in.Name
		if name == "" { // not named yet: the line without a name, nothing asked of hug
			viewMu.Lock()
			viewIn = q.in
			viewMu.Unlock()
			q.ctx.SetWidgetRenderer("hug", selfWidget)
			return
		}
		if q.ctxOnly {
			viewMu.Lock()
			viewIn.Tokens, viewIn.Window, viewIn.Model = q.in.Tokens, q.in.Window, q.in.Model
			viewMu.Unlock()
			if !tp.ctl.HidesWidgets() { // the panel stands in for it once drawn
				q.ctx.SetWidgetRenderer("hug", selfWidget) // sets the renderer again: pig draws it
			}
			return
		}
		mine := q.mine
		if mine == nil {
			var ok bool
			if mine, ok = doingRows(q.cwd, name); !ok {
				tp.ctl.Apply(time.Now(), piginbox.PanelRead{}) // not a quiet team: read again in 5 s
				return
			}
		}
		in := q.in
		in.Row = piginbox.BoardRows(mine, time.Local)[name]
		// h89d0c: what hug said, and whether it said anything. A read that
		// fails is not an empty team: PanelCtl keeps what was shown and asks
		// for the draw again in 5 s.
		read := piginbox.PanelRead{CoordOK: true}
		var all, live []byte
		if member { // the team lines are a member's; a session shown by hand asks nothing more
			co, ok := hugOut(q.cwd, "task", "coordinator", "--json")
			read.CoordOK = ok
			read.IsCoord = ok && piginbox.CoordinatorName(co) == name
			if read.IsCoord {
				var ok1, ok2 bool
				all, ok1 = hugOut(q.cwd, "task", "ls", "--state", "doing", "--jsonl")
				live, ok2 = hugOut(q.cwd, "team", "ls")
				read.RowsOK = ok1 && ok2
			}
		}
		if read.RowsOK {
			board := piginbox.BoardRows(all, time.Local)
			for _, n := range piginbox.LiveNames(live) {
				r := board[n]
				r.Name = n
				read.Rows = append(read.Rows, r)
			}
		}
		hides := tp.apply(q.ctx, name, read)
		rows := tp.ctl.Rows() // the coordinator's last good rows; none for anyone else
		viewMu.Lock()
		viewIn, viewRow, viewMine = in, rows, mine
		viewMu.Unlock()
		if hides { // the panel has drawn: it stands in for both widgets
			clearWidgets(q.ctx)
			return
		}
		showWidgets(q.ctx)
	})
	// redraw asks for a draw; mine is this member's doing rows when the
	// handler read them already (agent_end), nil to read them.
	redraw := func(ctx sdk.Context, mine []byte) {
		name := shown(ctx)
		if name == "" && project() == "" {
			return
		}
		refresh.Drawn(time.Now())
		in := piginbox.SelfInfo{Name: name, Project: project(), Role: piginbox.TeamRole(os.Getenv), Model: ctx.ModelQualified()}
		if u, err := ctx.GetContextUsage(); err == nil && u != nil {
			in.Tokens, in.Window = u.Tokens, u.ContextWindow
		}
		draw.Do(drawReq{ctx: ctx, in: in, cwd: ctx.Cwd(), mine: mine})
	}
	tp.read = func(ctx sdk.Context) { redraw(ctx, nil) }
	// A finished tool call is the moment the task or the context use changed
	// inside a long turn (takvrv): a hug task write reads the rows again, an old
	// context use is redrawn with the rows already read, anything else does
	// nothing.
	e.OnEvent("tool_result", func(ctx sdk.Context, data map[string]any) (any, error) {
		if shown(ctx) == "" && project() == "" {
			return nil, nil
		}
		switch refresh.AfterTool(data, time.Now()) {
		case piginbox.RefreshTask:
			redraw(ctx, nil)
		case piginbox.RefreshContext:
			in := piginbox.SelfInfo{Name: shown(ctx), Model: ctx.ModelQualified()}
			if u, err := ctx.GetContextUsage(); err == nil && u != nil {
				in.Tokens, in.Window = u.Tokens, u.ContextWindow
			}
			viewMu.Lock()
			have := viewMine != nil
			viewMu.Unlock()
			if have {
				draw.Do(drawReq{ctx: ctx, in: in, cwd: ctx.Cwd(), ctxOnly: true})
			} else {
				redraw(ctx, nil)
			}
		}
		return nil, nil
	})
	e.OnEvent("tool_call", func(_ sdk.Context, data map[string]any) (any, error) {
		return guard.PiG(data), nil
	})
	e.OnEvent("before_agent_start", func(ctx sdk.Context, data map[string]any) (any, error) {
		showWho(ctx)
		redraw(ctx, nil)
		piginbox.ClearIdle(os.Getenv(piginbox.IdleEnv)) // a turn starts: the member is not idle
		bin, err := exec.LookPath("hug")
		if err != nil {
			return nil, nil
		}
		sid, _ := ctx.GetSessionID()
		res := pigrecall.BeforeAgentStart(context.Background(), data, sid, ctx.Cwd(), pigrecall.Hug(bin))
		// The hook above names a session that has no name yet: show it now.
		showWho(ctx)
		redraw(ctx, nil)
		if res != nil {
			return res, nil
		}
		return nil, nil
	})
	// Compaction clears old tool output first (q5t0yh): a team member's
	// compaction is answered here with no model call, and pig's own summary
	// runs only when this returns nil (over the limit, off, not a member, any
	// failure). Never a cancel. Every answer of a member is logged with why.
	e.OnEvent(sdk.EventSessionBeforeCompact, func(ctx sdk.Context, data map[string]any) (any, error) {
		member, isMember := piginbox.TeamMember(os.Getenv)
		settings, _ := piginbox.LoadCompactSettings(piginbox.SettingsPath(os.Getenv, os.UserConfigDir, os.UserHomeDir))
		file := ""
		if f, err := ctx.GetSessionFile(); err == nil && f != nil {
			file = *f
		}
		res, out := piginbox.BeforeCompactFrom(data, os.Getenv, settings, file)
		if !isMember {
			return res, nil
		}
		var before *int
		if prep, ok := data["preparation"].(map[string]any); ok {
			if f, ok := prep["tokensBefore"].(float64); ok {
				n := int(f)
				before = &n
			}
		}
		lastBefore.Store(before)
		if dir, err := sdk.AgentDir(); err == nil {
			sid, _ := ctx.GetSessionID()
			piginbox.AppendCompactEvent(dir, piginbox.CompactEvent{Status: "handler", Handler: out.Status, Why: out.Reason, Member: member, Role: piginbox.TeamRole(os.Getenv), Project: piginbox.TeamProject(os.Getenv), Model: ctx.ModelQualified(), Session: sid, Before: before, Task: doingTasks(ctx.Cwd(), member)})
		}
		return res, nil
	})
	// After every compaction of a member's session (hug's own, /compact, an
	// overflow's): one message, with no model call and no turn, that tells it
	// the context is small now and what the board says about its task. It is
	// the only message a compaction sends.
	e.OnEvent(sdk.EventSessionCompact, func(ctx sdk.Context, _ map[string]any) (any, error) {
		member, ok := piginbox.TeamMember(os.Getenv)
		if !ok {
			return nil, nil
		}
		known, _ := lastTasks.Load().(string)
		text := piginbox.RestoreText(func(args ...string) ([]byte, error) { return hugRun(ctx.Cwd(), args...) }, member, piginbox.TeamRole(os.Getenv), known, lastBefore.Load())
		ctx.SendMessage(piginbox.RestoreType, text, true, sdk.SendMessageOptions{TriggerTurn: sdk.Bool(false)})
		return nil, nil
	})
	compactor := &piginbox.Compactor{}
	e.OnEvent("turn_start", func(ctx sdk.Context, _ map[string]any) (any, error) {
		if _, ok := piginbox.TeamMember(os.Getenv); ok {
			sid, _ := ctx.GetSessionID()
			afters.TurnStart(sid)
		}
		return nil, nil
	})
	e.OnEvent("agent_end", func(ctx sdk.Context, data map[string]any) (any, error) {
		showWho(ctx)
		member, ok := piginbox.TeamMember(os.Getenv)
		if !ok {
			redraw(ctx, nil) // a session shown by hand: drawn, nothing more
			return nil, nil
		}
		// Work follows this agent_end (a retry, or a queued message such as
		// one hug's inbox steered in): do nothing, the next end decides. When
		// pig cannot say, treat it as busy.
		pending, perr := ctx.HasPendingMessages()
		busy := piginbox.WillRetry(data) || pending || perr != nil
		// hug left the restart marker when it recorded a task as done (hug
		// task done, the CLI or the task_done tool: hug's own say, never a
		// bash exit status): end pig at the end of the run that has nothing
		// after it. The supervisor takes the marker and forks next. Before
		// any compaction.
		if piginbox.EndNow(os.Getenv(piginbox.RestartEnv), busy) {
			ctx.Notify("hug: the task is done: ending this session; hug team run starts a fresh one", "info")
			ctx.Shutdown()
			return nil, nil
		}
		// Idle: nothing follows this end. The marker is left when the task is
		// active (no wait); hug team run reads it, and alone decides whether the
		// member is stalled and pokes it (pg9hn8).
		// The same read draws the widget, so agent_end asks hug once.
		rows, rowsOK := doingRows(ctx.Cwd(), member)
		if rowsOK && !busy {
			piginbox.MarkIdle(os.Getenv(piginbox.IdleEnv), member, busy, rows, time.Now())
		}
		if rowsOK {
			redraw(ctx, rows)
		} else {
			redraw(ctx, nil)
		}
		usage, err := ctx.GetContextUsage()
		if err != nil || usage == nil {
			return nil, nil
		}
		agentDir, _ := sdk.AgentDir()
		sid, _ := ctx.GetSessionID()
		// A size read from a call sent before the compaction ended is not the
		// size after it: unknown until a later call measures it (e4wde3).
		usage.Tokens = afters.Usable(sid, usage.Tokens)
		role, model := piginbox.TeamRole(os.Getenv), ctx.ModelQualified()
		// The thresholds are read at every run's end, so a change in hug's
		// settings (config.json, team.compact) applies at the next one, with
		// no restart. A settings file that cannot be read falls back to the
		// defaults, never to no compaction.
		settings, serr := piginbox.LoadCompactSettings(piginbox.SettingsPath(os.Getenv, os.UserConfigDir, os.UserHomeDir))
		if serr != nil {
			ctx.Notify("hug: cannot read the team settings ("+serr.Error()+"): using the defaults", "warn")
		}
		at, source := settings.Threshold(os.Getenv, member, role, model)
		ev := piginbox.CompactEvent{Member: member, Role: role, Project: piginbox.TeamProject(os.Getenv), Model: model, Session: sid, Threshold: at, Source: source}
		// hug task ls runs only when a line is written.
		log := func(e piginbox.CompactEvent) {
			e.Task = doingTasks(ctx.Cwd(), member)
			if e.Task != "" {
				lastTasks.Store(e.Task)
			}
			piginbox.AppendCompactEvent(agentDir, e)
		}
		// The context after the last compaction, once a run has measured it.
		if afters.Take(sid, usage.Tokens) {
			a := ev
			a.Status, a.After = "after", usage.Tokens
			log(a)
		}
		compactor.AgentEnd(usage.Tokens, at, busy, func(done func()) {
			before := ev
			before.Status, before.Before = "started", usage.Tokens
			log(before)
			ctx.Notify("hug: context is "+strconv.Itoa(*usage.Tokens)+" tokens, over "+strconv.Itoa(at)+" ("+source+"): compacting this team session", "info")
			ctx.CompactWithOptions(sdk.CompactOptions{
				CustomInstructions: piginbox.CompactInstructions,
				OnComplete: func(map[string]any) {
					done()
					d := before
					d.Status = "done"
					log(d)
					afters.Mark(sid)
				},
				OnError: func(err error) {
					done()
					f := before
					f.Status, f.Error = "failed", err.Error()
					log(f)
					ctx.Notify("hug: compaction failed: "+err.Error(), "warn")
				},
			})
		})
		return nil, nil
	})
	var (
		mu     sync.Mutex
		stop   chan struct{}
		done   chan struct{}
		remove func()
	)
	end := func() {
		mu.Lock()
		defer mu.Unlock()
		if stop != nil {
			close(stop)
			<-done
			stop = nil
		}
		if remove != nil {
			remove()
			remove = nil
		}
		// A name the session gave itself (hug msg name) goes with it.
		if dir, err := sdk.AgentDir(); err == nil {
			piginbox.Unname(dir, os.Getpid())
		}
	}
	e.OnLoaded(func(ctx sdk.Context) {
		showWho(ctx)
		redraw(ctx, nil)
		name := strings.TrimSpace(os.Getenv("HUG_USER"))
		dir, err := sdk.AgentDir()
		if err != nil {
			ctx.Notify("hug: no PiG agent folder, so hug cannot reach this session: "+err.Error(), "warn")
			return
		}
		// The session id is not known yet while the extension loads: the
		// presence says it once it is (sessionID, each tick).
		pid := os.Getpid()
		started := time.Now()
		sid, _ := ctx.GetSessionID()
		// When this process and its pig started (0971dm): hug tells them
		// from a later process that takes either pid, and keeps the run
		// (pig running) when this extension's process stops.
		var pigStart, runnerStart string
		if all := piginbox.Procs(); all != nil {
			pigStart, runnerStart = all[os.Getppid()].Start, all[pid].Start
		}
		presence := func() piginbox.Presence {
			p := piginbox.Presence{PID: pid, PPID: os.Getppid(), Session: sid, Name: name, Cwd: ctx.Cwd(), Started: started, PigStart: pigStart, RunnerStart: runnerStart}
			if f, err := ctx.GetSessionFile(); err == nil && f != nil {
				p.SessionFile = *f
			}
			return p
		}
		register := func() (func(), error) {
			rmRun, err := piginbox.RegisterRun(dir, presence())
			if err != nil || name == "" {
				return rmRun, err
			}
			rmName, err := piginbox.Register(dir, presence())
			if err != nil {
				rmRun()
				return nil, err
			}
			return func() { rmRun(); rmName() }, nil
		}
		rm, err := register()
		if err != nil {
			ctx.Notify("hug: cannot say this session is here: "+err.Error(), "warn")
			return
		}
		sessionID := func() string {
			if sid == "" {
				if id, err := ctx.GetSessionID(); err == nil && id != "" {
					sid = id
					register()
					// The id is known only now at a load: a resumed session's
					// name is found by it (no new timer: the watch's tick).
					showWho(ctx)
					redraw(ctx, nil)
				}
			}
			return sid
		}
		send := func(message string) error {
			idle, err := ctx.IsIdle()
			if err != nil {
				return err
			}
			if idle {
				return ctx.SendUserMessage(message, "")
			}
			return ctx.SendUserMessage(message, "steer")
		}
		mu.Lock()
		remove = rm
		stop, done = make(chan struct{}), make(chan struct{})
		s, d := stop, done
		mu.Unlock()
		// The watch is this extension's own work, stopped at
		// session_shutdown (end), not a handler's.
		go func() {
			defer close(d)
			t := time.NewTicker(time.Second)
			defer t.Stop()
			for {
				piginbox.Take(dir, pid, sessionID(), send)
				tp.refreshDue() // a failed read, or a minute-old one under a panel that is up (h89d0c)
				select {
				case <-s:
					return
				case <-t.C:
				}
			}
		}()
	})
	e.OnSessionShutdown(func(ctx sdk.Context, _ map[string]any) (any, error) {
		end()
		return nil, nil
	})
	addUsage(e) // usage against time passed (yc7kgz): usage.go
	return e
}

var afters = &piginbox.AfterMarks{}

// lastBefore is the context size the last before-compact event of this process
// reported, lastTasks the task ids the member held when the log last asked:
// the restore names them when the board cannot be read.
var (
	lastBefore atomic.Pointer[int]
	lastTasks  atomic.Value
)

// doingTasks is the ids of the tasks member is doing, for the compaction log: ""
// when hug cannot say (not a hug repository, no hug, no task, a slow answer).
func doingTasks(cwd, member string) string {
	out, ok := doingRows(cwd, member)
	if !ok {
		return ""
	}
	return piginbox.DoingIDs(out)
}

// doingRows is `hug task ls --state doing --mine --jsonl` for member; ok is
// false when hug cannot say (no hug, not a hug repository, a slow answer).
func doingRows(cwd, member string) ([]byte, bool) {
	return hugOut(cwd, "task", "ls", "--state", "doing", "--mine", "--as", member, "--jsonl")
}

// hugOut is what `hug ARGS` prints in cwd; ok is false when hug cannot say.
func hugOut(cwd string, args ...string) ([]byte, bool) {
	out, err := hugRun(cwd, args...)
	return out, err == nil
}

// hugRun is hugOut with the reason: hug's own first error line, or why it
// could not run.
func hugRun(cwd string, args ...string) ([]byte, error) {
	bin, err := exec.LookPath("hug")
	if err != nil {
		return nil, err
	}
	c, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	cmd := exec.CommandContext(c, bin, args...)
	cmd.Dir = cwd
	var stderr strings.Builder
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		if first, _, _ := strings.Cut(strings.TrimSpace(stderr.String()), "\n"); first != "" {
			err = fmt.Errorf("%s", first)
		}
		return nil, err
	}
	return out, nil
}
