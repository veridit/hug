package run

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/veridit/hug/muninn/internal/store"
)

// Stack samples of a test's child process (rsb08b): with HUG_TEST_STACKS
// set to a folder, childMain samples every goroutine's stack every 50 ms
// while Main runs and writes them there when it returns, so a test that
// finds one child slow can show what it, and the other children at the
// same moments, waited on (the write turn, SQLite's lock, the embedder, or
// nothing at all yet: a process that was slow to start).

const stacksEnv = "HUG_TEST_STACKS"

// stackSample is one look at a process: when, and each goroutine that runs
// hug code, condensed to its state and innermost frames.
type stackSample struct {
	At    int64    `json:"at"` // unix ns
	Stack []string `json:"stack"`
}

// stackFile is what a child writes: when its Main began and ended, the
// samples between, and its write-turn events (store.TurnTrace).
type stackFile struct {
	Args    []string      `json:"args"`
	PID     int           `json:"pid"`
	Start   int64         `json:"start"`
	End     int64         `json:"end"`
	Samples []stackSample `json:"samples"`
	Turns   []turnEvent   `json:"turns"`
}

// turnEvent is one write-turn event of a child: "wait", "take", "drop".
type turnEvent struct {
	At    int64  `json:"at"` // unix ns
	Event string `json:"event"`
}

// childMain runs Main(args), sampled when HUG_TEST_STACKS is set.
func childMain(args []string) int {
	dir := os.Getenv(stacksEnv)
	if dir == "" {
		return Main(args)
	}
	f := stackFile{Args: args, PID: os.Getpid(), Start: time.Now().UnixNano()}
	var mu sync.Mutex
	store.TurnTrace = func(event string) {
		at := time.Now().UnixNano()
		mu.Lock()
		f.Turns = append(f.Turns, turnEvent{at, event})
		mu.Unlock()
	}
	stop := make(chan struct{})
	done := make(chan struct{})
	go func() {
		defer close(done)
		buf := make([]byte, 1<<20)
		t := time.NewTicker(50 * time.Millisecond)
		defer t.Stop()
		for {
			select {
			case <-stop:
				return
			case <-t.C:
			}
			n := runtime.Stack(buf, true)
			s := stackSample{At: time.Now().UnixNano(), Stack: condense(string(buf[:n]))}
			mu.Lock()
			f.Samples = append(f.Samples, s)
			mu.Unlock()
		}
	}()
	code := Main(args)
	close(stop)
	<-done
	mu.Lock()
	f.End = time.Now().UnixNano()
	b, _ := json.Marshal(f)
	mu.Unlock()
	os.WriteFile(filepath.Join(dir, fmt.Sprintf("%d-%s.json", f.PID, args[0])), b, 0o600)
	return code
}

// condense keeps the goroutines that run hug code (a muninn/ frame), each
// as one line: its state, its innermost 4 frames (what it is doing: a
// syscall under a SQLite sync, a lock wait), SQLite's frames that say why
// (a checkpoint, a sync, a lock, the busy handler), then its hug frames,
// innermost first.
func condense(dump string) []string {
	var out []string
	for _, g := range strings.Split(dump, "\n\n") {
		lines := strings.Split(g, "\n")
		if len(lines) == 0 || strings.Contains(g, "run.childMain.func1") {
			continue
		}
		state := lines[0]
		if i, j := strings.Index(state, "["), strings.Index(state, "]"); i >= 0 && j > i {
			state = state[i : j+1]
		}
		var frames []string
		hug := false
		for _, l := range lines[1:] {
			if strings.HasPrefix(l, "\t") || strings.HasPrefix(l, "created by") {
				continue
			}
			fn := l
			if i := strings.LastIndex(fn, "("); i > 0 {
				fn = fn[:i]
			}
			ours := strings.HasPrefix(fn, "github.com/veridit/hug/")
			fn = strings.TrimPrefix(fn, "github.com/veridit/hug/")
			if strings.HasPrefix(fn, "muninn/") && ours {
				hug = true
			}
			if (len(frames) < 4 || ours || telling(fn)) && len(frames) < 14 {
				frames = append(frames, fn)
			}
		}
		if hug {
			out = append(out, state+" "+strings.Join(frames, " < "))
		}
	}
	return out
}

// telling is a SQLite frame that says why a write is slow.
func telling(fn string) bool {
	if !strings.HasPrefix(fn, "modernc.org/sqlite/lib._") {
		return false
	}
	for _, w := range []string{"Checkpoint", "Sync", "sync", "Lock", "lock", "Busy", "busy", "Sleep", "WalBegin", "WalFrames", "Commit"} {
		if strings.Contains(fn, w) {
			return true
		}
	}
	return false
}

// readStacks reads every child's samples from dir.
func readStacks(dir string) []stackFile {
	var out []stackFile
	paths, _ := filepath.Glob(filepath.Join(dir, "*.json"))
	for _, p := range paths {
		b, err := os.ReadFile(p)
		if err != nil {
			continue
		}
		var f stackFile
		if json.Unmarshal(b, &f) == nil {
			out = append(out, f)
		}
	}
	return out
}

// stacksBetween writes, for each child, its samples from a to b (unix ns),
// a stack printed once until it changes, each line marked with its time
// since t0.
func stacksBetween(files []stackFile, a, b int64, t0 time.Time) string {
	var sb strings.Builder
	w := bufio.NewWriter(&sb)
	ms := func(ns int64) string { return fmt.Sprintf("%.3fs", float64(ns-t0.UnixNano())/1e9) }
	for _, f := range files {
		if f.End < a || f.Start > b {
			continue
		}
		fmt.Fprintf(w, "  pid %d %v: Main %s..%s\n", f.PID, f.Args[:1], ms(f.Start), ms(f.End))
		last := ""
		for _, s := range f.Samples {
			if s.At < a || s.At > b {
				continue
			}
			cur := strings.Join(s.Stack, "\n      ")
			if cur == last {
				continue
			}
			last = cur
			fmt.Fprintf(w, "    %s\n      %s\n", ms(s.At), cur)
		}
	}
	w.Flush()
	return sb.String()
}

// maxPassTurns bounds how often the pass lets the write turn go and takes
// it again while one remember waits for it (rsb08b). flock does not queue
// its waiters; the pass pauses stepGap between steps so a waiter is woken
// and gets in. One drop means the remember got the turn at the pass's next
// step boundary.
const maxPassTurns = 3

// maxEmbedsWaited bounds the slow embed calls the pass begins while one
// remember waits for the turn: the pass embeds with no turn held, so none,
// but for one that began just before its wait was recorded.
const maxEmbedsWaited = 1

// starvation reads the write-turn events of the index child and of each
// remember child (in the order they started): how often the pass took the
// turn, and per remember the most times the pass let the turn go while
// that remember waited for it (from its "wait" to its next "take"), and
// how many of calls (unix ns, the pass's slow embed calls) began then.
func starvation(t *testing.T, files []stackFile, calls []int64) (passTurns int, waits, embeds []int) {
	t.Helper()
	var pass []turnEvent
	var remembers []stackFile
	for _, f := range files {
		switch f.Args[0] {
		case "index":
			pass = f.Turns
		case "remember":
			remembers = append(remembers, f)
		}
	}
	for _, e := range pass {
		if e.Event == "take" {
			passTurns++
		}
	}
	sort.Slice(remembers, func(i, j int) bool { return remembers[i].Start < remembers[j].Start })
	for _, r := range remembers {
		most, during := 0, 0
		for i, e := range r.Turns {
			if e.Event != "wait" {
				continue
			}
			end := r.End
			for _, f := range r.Turns[i+1:] {
				if f.Event == "take" {
					end = f.At
					break
				}
			}
			n := 0
			for _, p := range pass {
				if p.Event == "drop" && p.At > e.At && p.At < end {
					n++
				}
			}
			most = max(most, n)
			for _, c := range calls {
				if c > e.At && c < end {
					during++
				}
			}
		}
		waits = append(waits, most)
		embeds = append(embeds, during)
	}
	return passTurns, waits, embeds
}
