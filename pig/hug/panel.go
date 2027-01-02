package hug

import (
	"os"
	"strings"
	"sync"
	"time"

	sdk "github.com/MichaelKinsy/PiG/extensions/sdk"
	"github.com/veridit/hug/huginn/piginbox"
)

// teamPanel is the coordinator's team panel (h89d0c): one floating overlay at
// the top of pig's screen, never taking the keys (NonCapturing, so the input
// box keeps the keyboard). At rest (0rj6k2, Jorgen's choice A) it is this
// session's row, a row per member and a rule; F2 folds it to one row and
// opens it again; /team-panel opens the list of every member, and a message
// the user sends folds that. What the rows cover, measured, is at the top of
// huginn/piginbox/panel.go.
// What is mounted, which rows it shows and when hug is read again is decided
// by piginbox.PanelCtl (tested without pig); this file only does what it says.
// It lives apart from the footer line (yc7kgz).
type teamPanel struct {
	state piginbox.PanelState
	ctl   piginbox.PanelCtl

	mu         sync.Mutex
	self       string
	role       string // the team role from the environment: "foreman", "" when started by hand
	invalidate func()
	height     func() int
	handle     *sdk.OverlayHandle
	// set by the extension: draw hug again now; put the widgets back; take
	// them away once the panel has drawn.
	read         func(ctx sdk.Context)
	showWidgets  func(ctx sdk.Context)
	clearWidgets func(ctx sdk.Context)
	ctx          sdk.Context
	hasCtx       bool
	renderedOnce bool
}

// Render is the overlay's rows at width w: nothing while nobody else is live.
// Its first call after a mount takes the widgets away.
func (p *teamPanel) Render(w int) []string {
	p.mu.Lock()
	rows, self, role, height, ctx, has := p.ctl.Rows(), p.self, p.role, p.height, p.ctx, p.hasCtx
	first := !p.renderedOnce
	p.renderedOnce = true
	p.mu.Unlock()
	if first {
		p.ctl.Rendered()
		if has && p.clearWidgets != nil {
			go p.clearWidgets(ctx) // not on the render's own path
		}
	}
	if self == "" {
		return nil // no read has named this session yet
	}
	w = max(w-1, 1) // a line as wide as the terminal ends pig
	if p.state.Open() {
		h := 0
		if height != nil {
			h = height()
		}
		return piginbox.PanelOpen(rows, self, role, w, h, time.Now())
	}
	if p.state.Folded() { // F2: the one row
		if line := piginbox.PanelFolded(rows, self, role, w); line != "" {
			return []string{line}
		}
		return nil
	}
	h := 0
	if height != nil {
		h = height()
	}
	lines := piginbox.PanelRowsWithInput(rows, self, role, w, h, p.state.LastInput())
	// This window's row: bold and in the accent colour (its bar shows without
	// colour); the person's last words in the colour of his own messages.
	if th, ok := p.theme(ctx, has); ok {
		lines = piginbox.MarkSelf(lines, func(s string) string { return th.Bold(th.Fg("accent", s)) })
		for i, l := range lines {
			if strings.HasPrefix(l, "you: ") || i > 0 && strings.HasPrefix(l, "     ") && strings.HasPrefix(lines[i-1], "you: ") {
				lines[i] = th.Fg("userMessageText", l)
			}
		}
	}
	return lines
}

// theme is pig's active theme, ok false when there is no session context or
// it is of a replaced session.
func (p *teamPanel) theme(ctx sdk.Context, has bool) (th sdk.UITheme, ok bool) {
	if !has {
		return th, false
	}
	defer func() {
		if recover() != nil { // a context of a replaced session
			ok = false
		}
	}()
	return ctx.UITheme(), true
}

// HandleInput is never called: the overlay does not take the keys.
func (p *teamPanel) HandleInput(string) (sdk.RemoteComponentResult, error) {
	return sdk.RemoteComponentResult{}, nil
}

// SetInvalidate is how the host asks for a new draw.
func (p *teamPanel) SetInvalidate(f func()) {
	p.mu.Lock()
	p.invalidate = f
	p.mu.Unlock()
}

func (p *teamPanel) redraw() {
	p.mu.Lock()
	f := p.invalidate
	p.mu.Unlock()
	if f != nil {
		f()
	}
}

// apply is one draw's reads: it keeps ctx for the timer's and /team-panel's draws,
// does what the decision says about the overlay and redraws it. It reports
// whether the panel now stands in for the widgets.
func (p *teamPanel) apply(ctx sdk.Context, self string, r piginbox.PanelRead) (hides bool) {
	p.mu.Lock()
	p.self, p.role, p.ctx, p.hasCtx = self, piginbox.TeamRole(os.Getenv), ctx, true
	p.height = func() (h int) {
		defer func() {
			if recover() != nil { // a context of a replaced session
				h = 0
			}
		}()
		return ctx.Height()
	}
	p.mu.Unlock()
	d := p.ctl.Apply(time.Now(), r)
	if d.Mount {
		p.mount(ctx)
	}
	if d.Unmount {
		p.mu.Lock()
		h := p.handle
		p.mu.Unlock()
		if h != nil {
			h.Hide()
		}
	}
	p.redraw()
	return p.ctl.HidesWidgets()
}

// mount runs the overlay until it ends, and says so: the widgets come back and
// the next draw mounts it again.
func (p *teamPanel) mount(ctx sdk.Context) {
	p.mu.Lock()
	p.renderedOnce = false
	p.mu.Unlock()
	go func() {
		start := time.Now()
		_, err := ctx.Custom(p, sdk.RemoteOverlayOptions{
			Overlay: true,
			OverlayOptions: &sdk.OverlayOptions{
				Anchor: "top-center", NonCapturing: true, Width: sdk.OverlayPercent(100),
			},
			OnHandle: func(h *sdk.OverlayHandle) {
				p.mu.Lock()
				p.handle = h
				p.mu.Unlock()
			},
		})
		p.mu.Lock()
		p.handle = nil
		p.mu.Unlock()
		gaveUp := p.ctl.Ended(time.Now(), time.Since(start))
		if p.showWidgets != nil {
			p.showWidgets(ctx)
		}
		if gaveUp {
			reason := "it ended at once"
			if err != nil {
				reason = err.Error()
			}
			ctx.Notify("hug: the team panel could not stay on screen ("+reason+"); /team-panel tries again", "warn")
		}
	}()
}

// fold is F2 (0rj6k2): the rows fold to the one line, and open again.
func (p *teamPanel) fold(ctx sdk.Context) error {
	if !p.ctl.Coordinator() {
		ctx.Notify("hug: the team panel is the coordinator's; this session has none", "info")
		return nil
	}
	p.state.ToggleFold()
	p.redraw()
	return nil
}

// toggle is /team-panel, the long list: opening it reads hug again at once.
func (p *teamPanel) toggle(ctx sdk.Context) error {
	if !p.ctl.Coordinator() {
		ctx.Notify("hug: the team panel is the coordinator's; this session has none", "info")
		return nil
	}
	if p.state.Toggle() {
		p.ctl.Opened(time.Now())
		if p.read != nil {
			p.read(ctx)
		}
	}
	p.redraw()
	return nil
}

// refreshDue is called by the watch's one-second loop: a read that failed, or
// is a minute old under a panel that is up, is read again.
func (p *teamPanel) refreshDue() {
	if !p.ctl.TakeDue(time.Now()) {
		return
	}
	p.mu.Lock()
	ctx, has := p.ctx, p.hasCtx
	p.mu.Unlock()
	if has && p.read != nil {
		p.read(ctx)
	}
}

// install registers the key, the command and the events that fold the panel.
func (p *teamPanel) install(e *sdk.Extension) {
	e.Shortcut("f2", "Fold the team rows to one line, or open them", p.fold)
	e.Command("team-panel", "Show or fold the team list with every member (the coordinator's)", func(ctx sdk.Context, _ string) error { return p.toggle(ctx) })
	// A message the user sends folds it; so does a new session.
	e.OnEvent("input", func(ctx sdk.Context, data map[string]any) (any, error) {
		src, _ := data["source"].(string)
		text, _ := data["text"].(string)
		// What the person typed is kept in the session file (j32bq9): pig
		// marks no source on a user message there.
		if typed := p.state.Input(src, text); typed != "" && p.ctl.Coordinator() {
			_ = ctx.AppendEntry(piginbox.InputEntry, map[string]string{"text": typed})
		}
		p.redraw()
		return nil, nil
	})
	e.OnEvent("session_start", func(ctx sdk.Context, _ map[string]any) (any, error) {
		p.state.Reset()
		if f, err := ctx.GetSessionFile(); err == nil && f != nil {
			p.state.SetLastInput(piginbox.LastInputFromSession(*f))
		}
		p.redraw()
		return nil, nil
	})
}
