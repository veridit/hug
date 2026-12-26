package hug

import (
	"sync"
	"time"

	sdk "github.com/MichaelKinsy/PiG/extensions/sdk"
	"github.com/veridit/hug/huginn/piginbox"
)

// teamPanel is the coordinator's team panel (h89d0c): one floating overlay at
// the top of pig's screen, never taking the keys (NonCapturing, so the input
// box keeps the keyboard). At rest it is one row; F2 and /team-panel open the
// list, and a message the user sends folds it. Why one row, with the measured
// page numbers, is at the top of huginn/piginbox/panel.go: do not make it two.
// It lives here, in its own file, apart from the footer line (yc7kgz).
type teamPanel struct {
	state piginbox.PanelState

	mu         sync.Mutex
	self       string
	rows       []piginbox.Row
	live       bool // this session is the coordinator and its panel is mounted
	invalidate func()
	height     func() int
}

// Render is the overlay's rows at width w: nothing while nobody else is live.
func (p *teamPanel) Render(w int) []string {
	p.mu.Lock()
	rows, self, height := p.rows, p.self, p.height
	p.mu.Unlock()
	w = max(w-1, 1) // a line as wide as the terminal ends pig
	if p.state.Open() {
		h := 0
		if height != nil {
			h = height()
		}
		return piginbox.PanelOpen(rows, self, w, h, time.Now())
	}
	if line := piginbox.PanelFolded(rows, self, w); line != "" {
		return []string{line}
	}
	return nil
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

// active is whether this session shows the panel (it is the coordinator).
func (p *teamPanel) active() bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.live
}

// set is a full draw of the coordinator: the rows of every live member. The
// first one mounts the overlay.
func (p *teamPanel) set(ctx sdk.Context, self string, rows []piginbox.Row) {
	p.mu.Lock()
	p.self, p.rows = self, rows
	mount := !p.live
	p.live = true
	p.height = func() (h int) {
		defer func() {
			if recover() != nil { // a context of a replaced session
				h = 0
			}
		}()
		return ctx.Height()
	}
	p.mu.Unlock()
	if mount {
		go ctx.Custom(p, sdk.RemoteOverlayOptions{Overlay: true, OverlayOptions: &sdk.OverlayOptions{
			Anchor: "top-center", NonCapturing: true, Width: sdk.OverlayPercent(100),
		}})
	}
	p.redraw()
}

// toggle is F2 and /team-panel.
func (p *teamPanel) toggle(ctx sdk.Context) error {
	if !p.active() {
		ctx.Notify("hug: the team panel is the coordinator's; this session has none", "info")
		return nil
	}
	p.state.Toggle()
	p.redraw()
	return nil
}

// install registers the key, the command and the events that fold the panel.
func (p *teamPanel) install(e *sdk.Extension) {
	e.Shortcut("f2", "Open or fold the team panel", p.toggle)
	e.Command("team-panel", "Open or fold the team panel (the coordinator's)", func(ctx sdk.Context, _ string) error { return p.toggle(ctx) })
	// A message the user sends folds it; so does a new session.
	e.OnEvent("input", func(_ sdk.Context, data map[string]any) (any, error) {
		src, _ := data["source"].(string)
		p.state.Input(src)
		p.redraw()
		return nil, nil
	})
	e.OnEvent("session_start", func(sdk.Context, map[string]any) (any, error) {
		p.state.Fold()
		p.redraw()
		return nil, nil
	})
}
