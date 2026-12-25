package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"time"
)

const appsHelp = `hug apps [install [--force]] [--dry-run]: desktop and CLI apps that should start hug mcp.

Checks Claude Desktop, Claude Code (~/.claude.json), ChatGPT/Codex
(~/.codex/config.toml), PiG (~/.pig/agent/mcp.json, or where
PIG_CODING_AGENT_DIR, PIG_HOME or XDG_CONFIG_HOME put it) and Antigravity
(~/.gemini/config/mcp_config.json, for agy, the IDE and the app): whether
each has a "hug" MCP server and whether it points at this hug. "hug apps
install" adds or updates the entry, keeping a timestamped backup and every
other server; --dry-run shows what would change.
Where pig is on PATH it also checks hug's PiG extension (recall and
delivery in pig runs): ok, missing, stale (an older hug's version) or newer (a newer hug's, left
as it is: ok; "install --force" replaces it). Install
writes this hug's copy to <hug data dir>/pig-extension/<version>/ and runs
"pig install -na <that>/pig/hug", then "pig remove -na" for an older hug's
copy; pig's other packages stay. Without pig it touches nothing.
Where ~/.gemini/config is (Antigravity: agy, the IDE and the app) it also
checks hug's hook in ~/.gemini/config/hooks.json (recall, and requests and
answers reaching live agy conversations): ok, missing, or stale (another
hug, or not on every event). Install adds it with a timestamped backup,
keeping every other hook; start a new agy session after.
Restart an app after installing so it starts the new server.
jcode instances are handled by "hug mem install jcode --all-instances".
`

type appTarget struct {
	Name   string `json:"name"`
	Path   string `json:"path"`
	Found  bool   `json:"found"`
	Status string `json:"status"` // ok, missing, stale, absent
	Detail string `json:"detail,omitempty"`
	kind   string // json-servers (key mcpServers) or toml
	// create: the app is set up when this file's folder exists, and
	// install writes the file when it does not (as pig mcp add, agy mcp
	// add do).
	create bool
}

func appTargets(home string) []appTarget {
	var out []appTarget
	if runtime.GOOS == "darwin" {
		out = append(out, appTarget{Name: "Claude Desktop", Path: filepath.Join(home, "Library/Application Support/Claude/claude_desktop_config.json"), kind: "json"})
	} else if runtime.GOOS == "windows" {
		out = append(out, appTarget{Name: "Claude Desktop", Path: filepath.Join(os.Getenv("APPDATA"), "Claude/claude_desktop_config.json"), kind: "json"})
	} else {
		out = append(out, appTarget{Name: "Claude Desktop", Path: filepath.Join(home, ".config/Claude/claude_desktop_config.json"), kind: "json"})
	}
	out = append(out,
		appTarget{Name: "Claude Code", Path: filepath.Join(home, ".claude.json"), kind: "json"},
		appTarget{Name: "ChatGPT / Codex", Path: filepath.Join(home, ".codex/config.toml"), kind: "toml"},
		appTarget{Name: "PiG", Path: filepath.Join(pigAgentDir(home), "mcp.json"), kind: "json", create: true},
		// One file for the agy CLI, the IDE and the app (agy's
		// mcp_servers.md, 1.5.25).
		appTarget{Name: "Antigravity", Path: filepath.Join(home, ".gemini", "config", "mcp_config.json"), kind: "json", create: true},
	)
	return out
}

// pigAgentDir is PiG's agent folder, as pig diagnose reports it:
// PIG_CODING_AGENT_DIR, else $PIG_HOME/agent, else
// $XDG_CONFIG_HOME/pig/agent, else ~/.pig/agent (PiG's
// environment-variables.md). An empty variable counts as unset.
func pigAgentDir(home string) string {
	if d := os.Getenv("PIG_CODING_AGENT_DIR"); d != "" {
		return d
	}
	if d := os.Getenv("PIG_HOME"); d != "" {
		return filepath.Join(d, "agent")
	}
	if d := os.Getenv("XDG_CONFIG_HOME"); d != "" {
		return filepath.Join(d, "pig", "agent")
	}
	return filepath.Join(home, ".pig", "agent")
}

// brewHugs are Homebrew's stable hug links, the first present wins; a
// test sets none to run as a machine without brew (as CI is).
var brewHugs = []string{"/opt/homebrew/bin/hug", "/usr/local/bin/hug", "/home/linuxbrew/.linuxbrew/bin/hug"}

// hugBin is the path apps should run: the stable link (e.g.
// /opt/homebrew/bin/hug), never a versioned Cellar path.
func hugBin() string {
	for _, p := range brewHugs {
		if _, e := os.Stat(p); e == nil {
			return p
		}
	}
	if p, e := os.Executable(); e == nil {
		return p
	}
	return "hug"
}

var tomlHugSection = regexp.MustCompile(`(?m)^\[mcp_servers\.hug\]\s*$`)

func inspectApp(t appTarget, bin string) appTarget {
	b, e := os.ReadFile(t.Path)
	if e != nil && t.create && dirExists(filepath.Dir(t.Path)) {
		// The app is set up but has no MCP server yet: install writes the
		// file, as pig mcp add does.
		t.Found, t.Status, t.Detail = true, "missing", "no "+filepath.Base(t.Path)+" yet"
		return t
	}
	if e != nil {
		t.Status, t.Detail = "absent", "app config not found"
		return t
	}
	t.Found = true
	switch t.kind {
	case "json":
		var doc map[string]json.RawMessage
		if json.Unmarshal(b, &doc) != nil {
			t.Status, t.Detail = "error", "config is not valid JSON; not touched"
			return t
		}
		var servers map[string]json.RawMessage
		_ = json.Unmarshal(doc["mcpServers"], &servers)
		raw, ok := servers["hug"]
		if !ok {
			t.Status = "missing"
			if _, old := servers["muninn"]; old {
				t.Detail = "has old muninn/huginn servers"
			}
			return t
		}
		// The decoded command, not the raw bytes: JSON escapes a Windows
		// path's backslashes (CI 47719714214).
		var entry struct {
			Command  string `json:"command"`
			Disabled bool   `json:"disabled"`
		}
		_ = json.Unmarshal(raw, &entry)
		if entry.Command != bin && entry.Command != "hug" {
			t.Status, t.Detail = "stale", "hug entry points elsewhere: "+string(raw)
			return t
		}
		if entry.Disabled {
			// Antigravity's switch: the app does not start it.
			t.Status, t.Detail = "stale", "hug entry is disabled"
			return t
		}
		t.Status = "ok"
	case "toml":
		if !tomlHugSection.Match(b) {
			t.Status = "missing"
			return t
		}
		t.Status = "ok"
	}
	return t
}

func installApp(t appTarget, bin string, dry bool) (string, error) {
	b, e := os.ReadFile(t.Path)
	fresh := false
	if os.IsNotExist(e) && t.create && dirExists(filepath.Dir(t.Path)) {
		b, e, fresh = []byte("{}"), nil, true
	}
	if e != nil {
		return "", e
	}
	var out []byte
	switch t.kind {
	case "json":
		var doc map[string]json.RawMessage
		if e = json.Unmarshal(b, &doc); e != nil {
			return "", e
		}
		servers := map[string]json.RawMessage{}
		if raw, ok := doc["mcpServers"]; ok {
			if e = json.Unmarshal(raw, &servers); e != nil {
				return "", e
			}
		}
		entry := map[string]any{"command": bin, "args": []string{"mcp"}}
		if t.Name == "Claude Code" {
			entry["type"] = "stdio"
		}
		servers["hug"], _ = json.Marshal(entry)
		// The old part servers are replaced by hug (same tools, task_ prefix).
		delete(servers, "muninn")
		delete(servers, "huginn")
		doc["mcpServers"], _ = json.Marshal(servers)
		out, e = json.MarshalIndent(doc, "", "  ")
		if e != nil {
			return "", e
		}
		out = append(out, '\n')
	case "toml":
		if tomlHugSection.Match(b) {
			return "already present", nil
		}
		out = append(bytes.TrimRight(b, "\n"), []byte(fmt.Sprintf("\n\n[mcp_servers.hug]\ncommand = %q\nargs = [\"mcp\"]\nstartup_timeout_sec = 60\n", bin))...)
	}
	if dry {
		return "would update", nil
	}
	if fresh {
		if e = writeAtomic(t.Path, out, 0o600); e != nil {
			return "", e
		}
		return "created; restart the app", nil
	}
	backup := t.Path + ".bak-" + time.Now().Format("20060102T150405")
	if e = os.WriteFile(backup, b, 0o600); e != nil {
		return "", e
	}
	info, _ := os.Stat(t.Path)
	if e = writeAtomic(t.Path, out, info.Mode().Perm()); e != nil {
		return "", e
	}
	return "updated (backup " + filepath.Base(backup) + "); restart the app", nil
}

func writeAtomic(path string, b []byte, mode os.FileMode) error {
	tmp := path + ".tmp"
	if e := os.WriteFile(tmp, b, mode); e != nil {
		return e
	}
	return os.Rename(tmp, path)
}

func dirExists(p string) bool {
	fi, e := os.Stat(p)
	return e == nil && fi.IsDir()
}

func runApps(args []string) int {
	install, dry, jsonOut, force := false, false, false, false
	for _, a := range args {
		switch a {
		case "--force":
			force = true
		case "install":
			install = true
		case "--dry-run":
			dry = true
		case "--json":
			jsonOut = true
		case "-h", "--help", "help":
			fmt.Print(appsHelp)
			return 0
		default:
			fmt.Fprintf(os.Stderr, "hug apps: unknown argument %q\nfix: hug apps --help\n", a)
			return 2
		}
	}
	home, e := os.UserHomeDir()
	if e != nil {
		fmt.Fprintln(os.Stderr, "hug apps:", e)
		return 1
	}
	bin := hugBin()
	var results []map[string]any
	open := 0
	for _, t := range appTargets(home) {
		t = inspectApp(t, bin)
		r := map[string]any{"name": t.Name, "path": t.Path, "status": t.Status}
		if t.Detail != "" {
			r["detail"] = t.Detail
		}
		if install && (t.Status == "missing" || t.Status == "stale") {
			msg, err := installApp(t, bin, dry)
			if err != nil {
				r["error"], r["fix"] = err.Error(), "check "+t.Path+", then hug apps install"
			} else {
				r["action"] = msg
			}
		} else if t.Status == "missing" || t.Status == "stale" {
			open++
		}
		results = append(results, r)
	}
	// hug's PiG extension: only where pig is on PATH (6stht9).
	px := inspectPigExt()
	r := map[string]any{"name": px.row.Name, "path": px.row.Path, "status": px.row.Status}
	if px.row.Detail != "" {
		r["detail"] = px.row.Detail
	}
	if px.fix != "" {
		r["fix"] = px.fix
	}
	if install && (px.row.Status == "missing" || px.row.Status == "stale" || force && px.row.Status == "newer") {
		msg, err, fix := installPigExt(px, dry, force)
		if err != nil {
			r["error"], r["fix"] = err.Error(), fix
		} else {
			r["action"] = msg
		}
	} else if px.row.Status == "missing" || px.row.Status == "stale" {
		open++
	}
	results = append(results, r)
	// Antigravity's hooks (sqrsna): delivery, receipt and catch-up in agy
	// conversations, beside its MCP entry; only where ~/.gemini/config is.
	hr, hopen := agyHooksRow(home, bin, install, dry)
	results = append(results, hr)
	open += hopen
	if jsonOut {
		next := "hug apps install"
		if open == 0 {
			next = "hug setup"
		}
		_ = json.NewEncoder(os.Stdout).Encode(map[string]any{"apps": results, "open": open, "next": next})
		return 0
	}
	for _, r := range results {
		line := strings.TrimRight(fmt.Sprintf("%-16s %-8s %s", r["name"], r["status"], r["path"]), " ")
		if d, ok := r["detail"]; ok {
			line += "  (" + d.(string) + ")"
		}
		if a, ok := r["action"]; ok {
			line += "  -> " + a.(string)
		}
		if er, ok := r["error"]; ok {
			line += "  error: " + er.(string)
		}
		if f, ok := r["fix"]; ok {
			line += "\n  fix: " + f.(string)
		}
		fmt.Println(line)
	}
	if open > 0 {
		fmt.Printf("next: hug apps install --dry-run, then hug apps install\n")
	} else {
		fmt.Println("next: restart any app that was just updated")
	}
	return 0
}
