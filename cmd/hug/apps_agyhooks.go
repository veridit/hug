package main

import (
	"os"
	"path/filepath"

	"github.com/veridit/hug/internal/agyhooks"
	"github.com/veridit/hug/internal/hugconf"
)

// agyHooksName is hug apps' and hug setup's row for Antigravity's hooks.
const agyHooksName = "Antigravity hooks"

// agyHooksRow is hug apps' row for hug's hook in Antigravity's hooks.json
// (sqrsna), installing it with install (dry: saying so); open is 1 when
// it is missing or stale and was not installed.
func agyHooksRow(home, bin string, install, dry bool) (r map[string]any, open int) {
	bin = agyHookBin(bin)
	path := agyhooks.Path(home)
	st, detail := agyhooks.Inspect(path, bin)
	r = map[string]any{"name": agyHooksName, "path": path, "status": st}
	if detail != "" {
		r["detail"] = detail
	}
	if st == "error" {
		r["fix"] = "repair or move " + path + ", then hug apps install"
	}
	if st != "missing" && st != "stale" {
		return r, 0
	}
	if !install {
		return r, 1
	}
	changed, backup, err := agyhooks.Edit(path, hugconf.HookCommand(bin, "antigravity"), true, dry)
	switch {
	case err != nil:
		r["error"], r["fix"] = err.Error(), "check "+path+", then hug apps install"
	case !changed:
	case dry && backup != "":
		r["action"] = "would update (backup " + filepath.Base(backup) + ")"
	case dry:
		r["action"] = "would create"
	case backup != "":
		r["action"] = "updated (backup " + filepath.Base(backup) + "); start a new agy session"
	default:
		r["action"] = "created; start a new agy session"
	}
	return r, 0
}

// agyHooksStatus is hug setup's view of the same row (via
// huginn.AgyHooks): absent, ok, missing, stale or error, with detail.
func agyHooksStatus() (string, string) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "absent", err.Error()
	}
	return agyhooks.Inspect(agyhooks.Path(home), agyHookBin(hugBin()))
}

// agyHookBin is the hug a hook runs: bin when it is hug (or an old link),
// else hugconf.HugPath when that is, else plain "hug" (bin is a test
// binary, whose handler would not read as hug's: CI has no brew hug).
func agyHookBin(bin string) string {
	if hugconf.Ours(bin) {
		return bin
	}
	if p := hugconf.HugPath(); hugconf.Ours(p) {
		return p
	}
	return "hug"
}
