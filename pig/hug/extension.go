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
//     next run's start removes it. hug team run tells the coordinator when it
//     has stood for five minutes: a member that stops to wait for CI is not
//     silent.
//   - Poke (xkc80k): at the same turn end, a member whose doing task is
//     active (no wait) with an own check open, a check ticked without its
//     evidence note, or all own checks ticked and no review, is sent a poke as
//     its next turn (piginbox.Poker): two per unchanged state, reset by a
//     note, a tick or a commit; after that the idle notice above tells the
//     coordinator. A recorded wait is a blocker, never a poke.
//
// Load it: pig -e PATH/TO/hug/pig/hug, or pig install PATH/TO/hug/pig/hug.
package hug

import (
	"context"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"sync"
	"time"

	sdk "github.com/MichaelKinsy/PiG/extensions/sdk"
	"github.com/veridit/hug/huginn/piginbox"
	"github.com/veridit/hug/muninn/pigrecall"
)

// Extension is the factory pig calls.
func Extension() *sdk.Extension {
	e := sdk.New("hug")
	e.OnEvent("before_agent_start", func(ctx sdk.Context, data map[string]any) (any, error) {
		piginbox.ClearIdle(os.Getenv(piginbox.IdleEnv)) // a turn starts: the member is not idle
		bin, err := exec.LookPath("hug")
		if err != nil {
			return nil, nil
		}
		sid, _ := ctx.GetSessionID()
		if res := pigrecall.BeforeAgentStart(context.Background(), data, sid, ctx.Cwd(), pigrecall.Hug(bin)); res != nil {
			return res, nil
		}
		return nil, nil
	})
	compactor := &piginbox.Compactor{}
	e.OnEvent("agent_end", func(ctx sdk.Context, data map[string]any) (any, error) {
		member, ok := piginbox.TeamMember(os.Getenv)
		if !ok {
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
		// Idle and poke: nothing follows this end. The marker is left when the
		// task is active (no wait), and the open checks poke the member on
		// (xkc80k); sent last, after any compaction this end starts.
		if rows, ok := doingRows(ctx.Cwd(), member); ok && !busy {
			if text := pokes.End(piginbox.TurnEnd{Path: os.Getenv(piginbox.IdleEnv), Member: member, Busy: busy, Rows: rows, Head: gitHead(ctx.Cwd()), Now: time.Now()}); text != "" {
				defer func() {
					if idle, err := ctx.IsIdle(); err == nil && idle {
						ctx.SendUserMessage(text, "")
						return
					}
					ctx.SendUserMessage(text, "followUp")
				}()
			}
		}
		usage, err := ctx.GetContextUsage()
		if err != nil || usage == nil {
			return nil, nil
		}
		agentDir, _ := sdk.AgentDir()
		sid, _ := ctx.GetSessionID()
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
	return e
}

var afters = &piginbox.AfterMarks{}

// pokes is this session's turn-end poke budget (xkc80k).
var pokes = &piginbox.Poker{}

// gitHead is cwd's HEAD, "" when it cannot say: a commit is progress for the poke budget.
func gitHead(cwd string) string {
	c, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	cmd := exec.CommandContext(c, "git", "rev-parse", "HEAD")
	cmd.Dir = cwd
	out, err := cmd.Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}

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
	bin, err := exec.LookPath("hug")
	if err != nil {
		return nil, false
	}
	c, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	cmd := exec.CommandContext(c, bin, "task", "ls", "--state", "doing", "--mine", "--as", member, "--jsonl")
	cmd.Dir = cwd
	out, err := cmd.Output()
	return out, err == nil
}
