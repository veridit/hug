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
//     file), a team member whose bash ran `hug task done ID` successfully (or
//     whose task_done tool did) writes the marker at the end of that run and
//     shuts pig down; the supervisor forks a fresh session from the role's
//     base. pig lets an extension shut a session down but not switch it. A
//     session without HUG_TEAM_RESTART is never shut down.
//
// Load it: pig -e PATH/TO/hug/pig/hug, or pig install PATH/TO/hug/pig/hug.
package hug

import (
	"context"
	"encoding/json"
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
	var (
		doneMu   sync.Mutex
		doneTask string
	)
	e.OnToolResult(func(ctx sdk.Context, data map[string]any) (any, error) {
		if os.Getenv(piginbox.RestartEnv) == "" {
			return nil, nil
		}
		if _, ok := piginbox.TeamMember(os.Getenv); !ok {
			return nil, nil
		}
		if failed, _ := data["isError"].(bool); failed {
			return nil, nil
		}
		name, _ := data["toolName"].(string)
		input, _ := data["input"].(map[string]any)
		if id, ok := piginbox.TaskDone(name, input); ok {
			doneMu.Lock()
			doneTask = id
			doneMu.Unlock()
		}
		return nil, nil
	})
	compactor := &piginbox.Compactor{}
	e.OnEvent("agent_end", func(ctx sdk.Context, _ map[string]any) (any, error) {
		member, ok := piginbox.TeamMember(os.Getenv)
		if !ok {
			return nil, nil
		}
		// A task ended in this run: leave the marker, then end pig. This
		// run's last message has been delivered; the supervisor forks next.
		doneMu.Lock()
		task := doneTask
		doneTask = ""
		doneMu.Unlock()
		if marker := os.Getenv(piginbox.RestartEnv); marker != "" && task != "" {
			if err := piginbox.WriteRestart(marker, piginbox.Restart{Member: member, Task: task, At: time.Now().UTC()}); err != nil {
				ctx.Notify("hug: cannot leave the restart marker ("+err.Error()+"): this session stays", "warn")
				return nil, nil
			}
			ctx.Notify("hug: task "+task+" is done: ending this session; hug team run starts a fresh one", "info")
			ctx.Shutdown()
			return nil, nil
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
		ev := piginbox.CompactEvent{Member: member, Role: role, Project: piginbox.TeamProject(os.Getenv), Model: model, Session: sid, Threshold: at, Source: source, Task: doingTask(ctx.Cwd(), member)}
		// The context after the last compaction, once the next run has measured it.
		if pending := takeAfter(sid); pending && usage.Tokens != nil {
			a := ev
			a.Status, a.After = "after", usage.Tokens
			piginbox.AppendCompactEvent(agentDir, a)
		}
		compactor.AgentEnd(usage.Tokens, at, func(done func()) {
			before := ev
			before.Status, before.Before = "started", usage.Tokens
			piginbox.AppendCompactEvent(agentDir, before)
			ctx.Notify("hug: context is "+strconv.Itoa(*usage.Tokens)+" tokens, over "+strconv.Itoa(at)+" ("+source+"): compacting this team session", "info")
			ctx.CompactWithOptions(sdk.CompactOptions{
				CustomInstructions: piginbox.CompactInstructions,
				OnComplete: func(map[string]any) {
					done()
					d := before
					d.Status = "done"
					piginbox.AppendCompactEvent(agentDir, d)
					markAfter(sid)
				},
				OnError: func(err error) {
					done()
					f := before
					f.Status, f.Error = "failed", err.Error()
					piginbox.AppendCompactEvent(agentDir, f)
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
		presence := func() piginbox.Presence {
			p := piginbox.Presence{PID: pid, PPID: os.Getppid(), Session: sid, Name: name, Cwd: ctx.Cwd(), Started: started}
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

var (
	afterMu      sync.Mutex
	afterPending = map[string]bool{}
)

// markAfter remembers that session sid just compacted, so the next run's end
// logs the context size that is left.
func markAfter(sid string) {
	afterMu.Lock()
	afterPending[sid] = true
	afterMu.Unlock()
}

func takeAfter(sid string) bool {
	afterMu.Lock()
	defer afterMu.Unlock()
	p := afterPending[sid]
	delete(afterPending, sid)
	return p
}

// doingTask is the id of the task member is doing, for the compaction log: ""
// when hug cannot say (not a hug repository, no hug, no task, a slow answer).
func doingTask(cwd, member string) string {
	bin, err := exec.LookPath("hug")
	if err != nil {
		return ""
	}
	c, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	cmd := exec.CommandContext(c, bin, "task", "ls", "--state", "doing", "--mine", "--as", member, "--jsonl")
	cmd.Dir = cwd
	out, err := cmd.Output()
	if err != nil {
		return ""
	}
	var row struct {
		ID string `json:"id"`
	}
	for _, line := range strings.Split(string(out), "\n") {
		if json.Unmarshal([]byte(line), &row) == nil && row.ID != "" {
			return row.ID
		}
	}
	return ""
}
