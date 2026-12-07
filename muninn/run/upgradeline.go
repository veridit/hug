package run

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/veridit/hug/huginn/board"
	"github.com/veridit/hug/muninn/internal/config"
)

// upgradeWork reads the board part of hug upgrade (19z3db); tests replace
// it to count its calls.
var upgradeWork = board.Upgrade

// upgradeOnce returns the pending-upgrade line for the board of the
// repository at cwd, the first time session sid asks while that board has
// hug upgrade work, "" otherwise (19z3db: Jørgen 2026-12-07 14:35Z, hug
// says it, nobody relays it). It runs on every prompt, with no setting:
// on a board that has not moved it costs one ref read and one small file
// (board.Upgrade keeps its count per board HEAD). The marker is made only
// when the line is said, so a session that began on a current board hears
// it once the board falls behind. This machine's part (hook and MCP
// configs, the memory store) is never read: it is hug upgrade --apply
// --machine, another decision. Nothing is applied.
func upgradeOnce(ctx context.Context, sid, cwd string) string {
	if sid == "" || cwd == "" {
		return ""
	}
	w, err := upgradeWork(ctx, cwd)
	if err != nil {
		logHook("%s: upgrade check: %v", short(sid), err)
		return ""
	}
	if !w.Pending() {
		return ""
	}
	marker := upgradeMarker(sid, w.Repo)
	dir := filepath.Dir(marker)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return ""
	}
	// The marker first: two hooks of one session never both say it.
	f, err := os.OpenFile(marker, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		return ""
	}
	f.Close()
	if ents, err := os.ReadDir(dir); err == nil {
		for _, e := range ents {
			if info, err := e.Info(); err == nil && time.Since(info.ModTime()) > 7*24*time.Hour {
				os.Remove(filepath.Join(dir, e.Name()))
			}
		}
	}
	logHook("%s: told board upgrade pending in %s", short(sid), w.Repo)
	return w.Line()
}

// upgradeMarker says session sid was told of the board at repo.
func upgradeMarker(sid, repo string) string {
	h := sha256.Sum256([]byte(filepath.Clean(repo)))
	name := strings.Map(func(r rune) rune {
		if r == '/' || r == '\\' || r == ':' || r == 0 {
			return '_'
		}
		return r
	}, sid)
	if name == "." || name == ".." {
		name = "_" + name
	}
	return filepath.Join(config.DataDir(), "upgrade-told", name+"."+hex.EncodeToString(h[:4]))
}
