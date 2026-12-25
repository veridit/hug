package project

import (
	"github.com/veridit/hug/internal/env"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/veridit/hug/huginn/gitbranch"
)

// Background sync of project memories (0hkaa5): the board's protocol on the
// muninn-notes branch. A project memory remembered or forgotten nudges one
// detached `hug mem sync --background-pass`; recall and search nudge it when
// the last pass is older than FetchAfter. A pass runs SyncBranch, which
// merges the branch file into the local store and writes it back.
var (
	FetchAfter = 5 * time.Second
	Settle     = 1500 * time.Millisecond
	SettleMax  = 10 * time.Second
	// Spawn is the command that runs a pass; nil (tests, HUG_SYNC=off): none.
	Spawn []string
)

// SyncChildArg is the hidden flag of hug mem sync that runs one pass.
const SyncChildArg = "--background-pass"

// SpawnSelf makes passes run this executable, never from a test binary.
func SpawnSelf() {
	if strings.EqualFold(env.Get(env.Sync), "off") || testing.Testing() {
		return
	}
	exe, e := os.Executable()
	if e != nil {
		return
	}
	Spawn = []string{exe, "mem", "sync", SyncChildArg}
	if strings.TrimSuffix(filepath.Base(exe), ".exe") == "muninn" {
		Spawn = []string{exe, "sync", SyncChildArg}
	}
}

// background is the notes branch's sync files for dir's project, without
// opening the branch: only the shared git folder is read.
func background(dir string) (gitbranch.Background, bool) {
	r := &gitbranch.Repository{Dir: dir, Branch: NotesBranch}
	b, e := r.Background()
	return b, e == nil
}

// Nudge starts a background pass for the project at dir, unless one is
// queued or dir is not a git checkout with a remote. It never waits.
func Nudge(dir string) {
	nudge(dir, false)
}

// NudgeIfStale is Nudge when the last pass is older than FetchAfter: for
// reads (recall, search), which then wait for nothing.
func NudgeIfStale(dir string) {
	nudge(dir, true)
}

// Read reports whether a pass is a read's: nothing remembered since the
// last one, so no burst to wait for.
func readPass(b gitbranch.Background, nativePath string) bool {
	st, e := os.Stat(nativePath)
	last := b.State().At
	return e == nil && !last.IsZero() && st.ModTime().Before(last)
}

func nudge(dir string, stale bool) {
	n := PrepareNudge(dir)
	if n == nil || (stale && !n.b.Stale(FetchAfter)) {
		return
	}
	n.Fire()
}

// A PreparedNudge is a nudge whose questions were asked (PrepareNudge), to
// be started later with no git process (jpt1cq: hug mcp asks at the start
// of a write and starts the pass once it gave its memory back, so the child
// shares no large heap with it).
type PreparedNudge struct {
	top string
	b   gitbranch.Background
}

// PrepareNudge asks what Nudge asks (the checkout's top level, a remote,
// whether it shares memories, the pass's state files): nil when no pass is
// wanted there.
func PrepareNudge(dir string) *PreparedNudge {
	if len(Spawn) == 0 {
		return nil
	}
	top, e := knownTop(dir)
	if e != nil || top == "" || !nudgeWanted(top) {
		return nil
	}
	b, ok := background(top)
	if !ok {
		return nil
	}
	return &PreparedNudge{top: top, b: b}
}

// Fire starts the pass (a detached child) unless one is queued already.
func (n *PreparedNudge) Fire() {
	if n != nil {
		_ = n.b.Nudge(n.top, Spawn)
	}
}

// Stale reports whether the last pass finished more than FetchAfter ago (or
// never): a read's nudge fires only then.
func (n *PreparedNudge) Stale() bool { return n != nil && n.b.Stale(FetchAfter) }

// Queued reports whether a pass for this checkout is queued (its pending
// file is written before the child starts).
func (n *PreparedNudge) Queued() bool { return n != nil && n.b.Queued() }

// nudgeWanted: a pass at top could do something. It needs a remote, and a
// repository that shares its memories (34r1ft): in one that keeps them
// local a pass could only refuse, so none is started.
func nudgeWanted(top string) bool {
	if remotes, e := git(top, "remote"); e != nil || strings.TrimSpace(remotes) == "" {
		return false
	}
	share, e := shareSetting(top)
	return e == nil && share
}

// Exclusive keeps background passes for the project at dir out while a
// foreground hug mem sync runs; the release is a no-op outside git.
func Exclusive(dir string) func() {
	if b, ok := background(dir); ok {
		if release, e := b.Exclusive(); e == nil {
			return release
		}
	}
	return func() {}
}

// BackgroundPass runs one queued pass: let the burst settle, then sync. It
// returns at once when a pass is queued already.
func BackgroundPass(p Project, nativePath string, sync func() error) error {
	b, ok := background(p.Root)
	if !ok {
		return sync()
	}
	// A burst is remembers and forgets: they write the local store file.
	head := func() string {
		st, e := os.Stat(nativePath)
		if e != nil {
			return ""
		}
		return st.ModTime().String()
	}
	settle := gitbranch.Settle{Quiet: Settle, Max: SettleMax, Probe: head}
	if readPass(b, nativePath) {
		settle.Quiet = 0
	}
	return b.Run(settle, func(func() (func(), error)) gitbranch.State {
		if e := sync(); e != nil {
			line, _, _ := strings.Cut(e.Error(), "\n")
			return gitbranch.State{Error: line}
		}
		return gitbranch.State{Fetched: true, Pushed: true}
	})
}

// knownTop is dir's checkout top level. Find kept it while the checkout is
// unchanged (gitState, read from files: never stale), so a hook that found
// the project asks git nothing more; otherwise git is asked. A project whose
// root has no .git of its own (an id file in a plain folder) is not a
// checkout top level, so git decides.
func knownTop(dir string) (string, error) {
	if p, err := find(dir, false); err == nil && p.Root != "" {
		if _, e := os.Lstat(filepath.Join(p.Root, ".git")); e == nil {
			return p.Root, nil
		}
	}
	return git(dir, "rev-parse", "--show-toplevel")
}
