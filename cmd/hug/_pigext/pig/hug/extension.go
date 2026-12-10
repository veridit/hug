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
//     over piginbox.CompactAt (150k tokens, HUG_COMPACT_AT), so every call
//     re-reads 150k, not the 600-980k a long session reached. Other pig
//     sessions are not touched, and pig's own compaction settings stay as
//     they are.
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
	compactor := &piginbox.Compactor{At: piginbox.CompactAt(os.Getenv)}
	e.OnEvent("agent_end", func(ctx sdk.Context, _ map[string]any) (any, error) {
		if _, member := piginbox.TeamMember(os.Getenv); !member {
			return nil, nil
		}
		usage, err := ctx.GetContextUsage()
		if err != nil || usage == nil {
			return nil, nil
		}
		compactor.AgentEnd(usage.Tokens, func(done func()) {
			ctx.Notify("hug: context is "+strconv.Itoa(*usage.Tokens)+" tokens, over "+strconv.Itoa(compactor.At)+": compacting this team session", "info")
			ctx.CompactWithOptions(sdk.CompactOptions{
				CustomInstructions: piginbox.CompactInstructions,
				OnComplete:         func(map[string]any) { done() },
				OnError: func(err error) {
					done()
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
