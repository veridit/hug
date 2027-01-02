package team

import (
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"
)

// IdleMarkerPath is where the extension of member name's pig session leaves
// the idle marker (HUG_TEAM_IDLE).
func (c Config) IdleMarkerPath() string {
	return filepath.Join(c.DataDir, "team", "idle", c.keyed(c.Name))
}

// watcher is hug team run's own work beside the child pig (h31csj): once a
// second it looks at what the extension left and at the member's session.
type watcher struct {
	c Config
	// CI waits (ci.go): when gh was last asked, and since when each run has
	// been unreadable, and whether the coordinator was told.
	lastCI         time.Time
	unknown        map[string]time.Time
	unknownTold    map[string]bool
	wakeTold       map[string]bool  // a wake that failed, told once (1qy8cq)
	woken          map[string]bool  // a wake that told the member, not repeated (e3x9kp)
	runs           map[string]ciRun // what gh last said of each run a wait names (pg9hn8 reads it)
	live           liveState
	lastReview     time.Time // when the waiting reviews were last looked at (review.go)
	foremanState   string    // the waiting things the foreman was last poked for (foreman.go)
	foremanPoked   time.Time
	sess, sessTask string    // the session log last recorded and the task it was on (ak2mas)
	tick           int       // the watcher's beat count: the board's stamp is taken once per tick (board.go)
	board          boardMemo // what the passes last read of the board (board.go)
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
				w.tick++
				w.ciStep()
				w.liveStep()
				w.reviewStep()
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
