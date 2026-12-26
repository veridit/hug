package hug

// Usage against time passed (yc7kgz): /usage and one footer line for every
// account pig is signed in to. This file is only the pig side: what is read,
// judged and drawn is huginn/pigusage, tested there with fake servers. Off by
// the setting pig.usage = false in hug's config.json: then nothing is asked,
// nothing is drawn, and /usage says it is off.

import (
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	sdk "github.com/MichaelKinsy/PiG/extensions/sdk"
	"github.com/MichaelKinsy/PiG/extensions/sdk/tui"
	"github.com/veridit/hug/huginn/piginbox"
	"github.com/veridit/hug/huginn/pigusage"
)

// usageStatusKey is the footer part's key. It is the key of the usage-pace
// extension this replaces, so that one line shows, never two, in a pig that
// still has both.
const usageStatusKey = "usage-pace"

// hugPartShown is set once hug's own footer part ("🦀 crab · foreman") is
// shown: pig puts it before this one, joined by a space.
var hugPartShown atomic.Bool

func usageReader(ctx sdk.Context) *pigusage.Reader {
	// An agent folder that cannot be found leaves AgentDir empty: the Reader
	// then reads and shows nothing (Problem), it does not look in this folder.
	agent, _ := sdk.AgentDir()
	var (
		once   sync.Once
		models = map[string]string{}
	)
	return &pigusage.Reader{
		AgentDir:     agent,
		CacheFile:    filepath.Join(piginbox.DataDir(os.Getenv, os.UserHomeDir), "usage-pace.json"),
		OldCacheFile: filepath.Join(filepath.Dir(agent), "cache", "usage-pace-pig.json"),
		SettingsFile: piginbox.SettingsPath(os.Getenv, os.UserConfigDir, os.UserHomeDir),
		Token: func(login string) (string, error) {
			// pig hands out a login's token by model; any model of the provider does.
			once.Do(func() {
				if all, err := ctx.ModelRegistry().GetAll(); err == nil {
					for _, m := range all {
						provider, _ := m["provider"].(string)
						if id, _ := m["id"].(string); models[provider] == "" {
							models[provider] = id
						}
					}
				}
			})
			raw, err := ctx.GetModelAuth(login, models[login])
			return pigusage.TokenFromAuth([]byte(raw), err)
		},
	}
}

func usageTrunc(s string, w int) string { return tui.TruncateToWidth(s, w, "…", false) }

// addUsage adds the footer part and /usage to e.
func addUsage(e *sdk.Extension) {
	var (
		mu   sync.Mutex
		stop chan struct{}
	)
	halt := func() {
		mu.Lock()
		defer mu.Unlock()
		if stop != nil {
			close(stop)
			stop = nil
		}
	}
	e.OnSessionStart(func(ctx sdk.Context, _ map[string]any) (any, error) {
		if !ctx.HasUI() || ctx.Mode() != "tui" {
			return nil, nil
		}
		halt()
		done := make(chan struct{})
		mu.Lock()
		stop = done
		mu.Unlock()
		go func() {
			for {
				// Read at each tick: turning pig.usage off ends the requests of a
				// running session, and the footer part goes with them.
				r := usageReader(ctx)
				wait := time.Minute
				line := ""
				if r.Enabled() && r.Problem() == "" {
					c, busy := r.Load(false)
					line = pigusage.Footer(c, time.Now())
					if busy {
						// Another session is reading: ask again soon, for its answer.
						wait = 5 * time.Second
					}
				}
				select {
				case <-done:
					return
				default:
					ctx.SetStatus(usageStatusKey, pigusage.StatusText(line, hugPartShown.Load()))
				}
				select {
				case <-done:
					return
				case <-time.After(wait):
				}
			}
		}()
		return nil, nil
	})
	e.OnSessionShutdown(func(sdk.Context, map[string]any) (any, error) {
		halt()
		return nil, nil
	})
	// Always registered: with the setting off pig would send "/usage" to the
	// model as a prompt, and a person who types it would pay for a call.
	{
		e.Command("usage", "Limits used against time passed, for every account", func(ctx sdk.Context, _ string) error {
			r := usageReader(ctx)
			if !r.Enabled() {
				ctx.Notify("usage is off: set \"pig\": {\"usage\": true} in hug's config.json (hug mem config shows where)", "info")
				return nil
			}
			if why := r.Problem(); why != "" {
				ctx.Notify("usage: "+why, "warn")
				return nil
			}
			if ctx.Mode() != "tui" {
				c, _ := r.Load(false)
				ctx.Notify(strings.Join(pigusage.Render(c, time.Now(), 100, false, usageTrunc), "\n"), "info")
				return nil
			}
			p := &usagePanel{ctx: ctx, r: r, cache: r.ReadCache(), busy: true}
			go p.refresh(false)
			_, err := ctx.Custom(p, sdk.RemoteOverlayOptions{})
			return err
		})
	}
}

type usagePanel struct {
	ctx        sdk.Context
	r          *pigusage.Reader
	mu         sync.Mutex
	cache      pigusage.Cache
	busy       bool
	invalidate func()
}

func (p *usagePanel) SetInvalidate(f func()) { p.mu.Lock(); p.invalidate = f; p.mu.Unlock() }

func (p *usagePanel) refresh(force bool) {
	// While another session reads, this one keeps "reading…" and takes that
	// read when it lands, for 30 s at most (pigusage.LoadWaiting).
	start := time.Now()
	c := p.r.LoadWaiting(force, func() bool {
		time.Sleep(time.Second)
		return time.Since(start) < pigusage.FetchTimeout
	})
	p.mu.Lock()
	p.cache, p.busy = c, false
	f := p.invalidate
	p.mu.Unlock()
	if f != nil {
		f()
	}
	p.ctx.SetStatus(usageStatusKey, pigusage.StatusText(pigusage.Footer(c, time.Now()), hugPartShown.Load()))
}

func (p *usagePanel) Render(width int) []string {
	p.mu.Lock()
	defer p.mu.Unlock()
	lines := pigusage.Render(p.cache, time.Now(), width, true, usageTrunc)
	foot := "r refresh · esc close"
	if p.busy {
		foot = "reading… · esc close"
	}
	return append(lines, tui.TruncateToWidth(pigusage.Dim(foot), width, "", false))
}

func (p *usagePanel) HandleInput(data string) (sdk.RemoteComponentResult, error) {
	switch data {
	case "r":
		p.mu.Lock()
		start := !p.busy
		p.busy = true
		p.mu.Unlock()
		if start {
			go p.refresh(true)
		}
	case "q", "\x1b", "\x03", "\r":
		return sdk.RemoteComponentResult{Done: true}, nil
	default:
		if tui.MatchesKey(data, "escape") || tui.MatchesKey(data, "ctrl+c") {
			return sdk.RemoteComponentResult{Done: true}, nil
		}
	}
	return sdk.RemoteComponentResult{}, nil
}
