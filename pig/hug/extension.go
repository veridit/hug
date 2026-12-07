// Package hug is hug's PiG extension. Two jobs:
//
//   - Recall (ajfy9q): at before_agent_start, once per user message (never
//     on the turns a tool call continues), it runs `hug mem hook pig`
//     (local search, no model call) and hands what hug remembers for that
//     message to the run, as Claude Code's UserPromptSubmit hook does.
//     Always on; a hug that is not on PATH or finds nothing adds nothing.
//   - Delivery (1n8qd7): in a pig run whose HUG_USER is NAME it is NAME's
//     live session for hug, as a jcode session called NAME is. It writes
//     its presence where hug looks (huginn/piginbox), and every second
//     takes what hug put in its inbox and hands it to the session with
//     sendUserMessage: at once when the agent is idle (a turn starts, as
//     jcode's notify_session does), steered into the running turn when it
//     is busy. Without HUG_USER it does not deliver.
//
// Load it: pig -e PATH/TO/hug/pig/hug, or pig install PATH/TO/hug/pig/hug.
package hug

import (
	"context"
	"os"
	"os/exec"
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
	}
	e.OnLoaded(func(ctx sdk.Context) {
		name := strings.TrimSpace(os.Getenv("HUG_USER"))
		if name == "" {
			return
		}
		dir, err := sdk.AgentDir()
		if err != nil {
			ctx.Notify("hug: no PiG agent folder, so hug cannot deliver to "+name+": "+err.Error(), "warn")
			return
		}
		// The session id is not known yet while the extension loads: the
		// presence says it once it is (sessionID, each tick).
		pid := os.Getpid()
		started := time.Now()
		sid, _ := ctx.GetSessionID()
		rm, err := piginbox.Register(dir, piginbox.Presence{PID: pid, Session: sid, Name: name, Cwd: ctx.Cwd(), Started: started})
		if err != nil {
			ctx.Notify("hug: cannot say "+name+" is here: "+err.Error(), "warn")
			return
		}
		sessionID := func() string {
			if sid == "" {
				if id, err := ctx.GetSessionID(); err == nil && id != "" {
					sid = id
					piginbox.Register(dir, piginbox.Presence{PID: pid, Session: sid, Name: name, Cwd: ctx.Cwd(), Started: started})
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
