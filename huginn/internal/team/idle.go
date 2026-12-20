package team

import (
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/veridit/hug/huginn/piginbox"
)

// IdleMarkerPath is where the extension of member name's pig session leaves
// the idle marker (HUG_TEAM_IDLE).
func (c Config) IdleMarkerPath() string {
	return filepath.Join(c.DataDir, "team", "idle", c.Name+".json")
}

func (c Config) now() time.Time {
	if c.Now != nil {
		return c.Now()
	}
	return time.Now()
}

// watcher is hug team run's own work beside the child pig (h31csj): once a
// second it looks at what the extension left. told is the episode (the
// marker's At) it has already told, so one idle episode tells once.
type watcher struct {
	c    Config
	told time.Time
	// CI waits (ci.go): when gh was last asked, and since when each run has
	// been unreadable, and whether the coordinator was told.
	lastCI      time.Time
	unknown     map[string]time.Time
	unknownTold map[string]bool
}

// tell says text to the board's coordinator; a failure is said in the pane.
func (w *watcher) tell(text string) {
	if w.c.Notify == nil {
		return
	}
	if err := w.c.Notify(text); err != nil {
		fmt.Fprintf(w.c.Out, "hug team run: could not tell the coordinator: %v\n", err)
	}
}

// idleStep tells the coordinator once that the member has been idle, its
// task active and no wait recorded, for IdleGrace.
func (w *watcher) idleStep() {
	c := w.c
	i, ok := piginbox.ReadIdle(c.IdleMarkerPath())
	if !ok || i.At.Equal(w.told) || c.now().Sub(i.At) < piginbox.IdleGrace {
		return
	}
	w.told = i.At
	if c.Notify == nil {
		return
	}
	text := fmt.Sprintf("hug team run: %s has been idle for %s with %s still doing and no wait recorded: nothing will wake it.\nfix: hug task show %s", c.Name, piginbox.IdleGrace, i.Task, i.Task)
	if err := c.Notify(text); err != nil {
		fmt.Fprintf(c.Out, "hug team run: could not tell the coordinator: %v\n", err)
	}
}

// watch runs the steps once a second (or on c.IdleTick, for tests) until the
// returned stop is called, which waits for the last step.
func (c Config) watch() (stop func()) {
	w := &watcher{c: c}
	tick := c.IdleTick
	var done = make(chan struct{})
	quit := make(chan struct{})
	var t *time.Ticker
	if tick == nil {
		t = time.NewTicker(time.Second)
		ts := make(chan chan struct{})
		tick = ts
		go func() {
			for {
				select {
				case <-t.C:
					select {
					case ts <- nil:
					case <-quit:
						return
					}
				case <-quit:
					return
				}
			}
		}()
	}
	go func() {
		defer close(done)
		for {
			select {
			case <-quit:
				return
			case ack := <-tick:
				w.idleStep()
				w.ciStep()
				if ack != nil {
					close(ack)
				}
			}
		}
	}()
	var once sync.Once
	return func() {
		once.Do(func() {
			close(quit)
			<-done
			if t != nil {
				t.Stop()
			}
			os.Remove(c.IdleMarkerPath())
		})
	}
}
