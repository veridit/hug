package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"

	"github.com/veridit/hug/internal/clientroot"
	"github.com/veridit/hug/internal/core"
	"github.com/veridit/hug/internal/datadir"
)

const coreHelp = `hug core status [--json]

Who is connected to hug's serve (hug mem serve): each hug mcp says hello when
it starts and keeps its connection, so a client listed without a "gone" time is
alive now, and one that went away shows when. The first hug mcp starts the
serve when none runs (a detached process with no web UI, no embedding and
memory not opened; it exits when no client has been there for 10 minutes).
HUG_CORE=off: hug mcp neither starts nor joins it. No hug call depends on the
serve: with it down every tool works as before.
`

// harnessOf names the agent app that runs this hug mcp, from the variables its
// shell carries, and its session id.
func harnessOf() (harness, session string) {
	for _, h := range []struct{ name, key string }{
		{"pig", "PI_SESSION_ID"}, {"jcode", "JCODE_SESSION_ID"}, {"antigravity", "ANTIGRAVITY_CONVERSATION_ID"},
	} {
		if v := os.Getenv(h.key); v != "" {
			return h.name, v
		}
	}
	return "unknown", ""
}

// spawnServe starts hug mem serve --on-demand: its launcher exits at once
// after starting the real one detached (parent 1), and gets none of this
// process's stdio.
func spawnServe() error {
	// The path this hug was launched by, as reload uses: after an upgrade it
	// names the new hug, so the serve is the new version.
	bin := launchPath()
	if bin == "" {
		bin = hugBin()
	}
	c := exec.Command(bin, "mem", "serve", "--on-demand")
	return c.Run() // Stdin, Stdout, Stderr nil: the null device
}

// joinServe is hug mcp's hello (blocks until ctx ends).
func joinServe(ctx context.Context, jcodeHome string) {
	cwd, _ := os.Getwd()
	h, sid := harnessOf()
	root := jcodeHome
	if _, r, err := clientroot.Find(cwd); err == nil && r != "" {
		root = r
	}
	core.Join(ctx, core.JoinOptions{DataDir: datadir.Dir(nil), Version: Version, PID: os.Getpid(), Harness: h, Session: sid,
		Folder: cwd, ClientRoot: root, Spawn: spawnServe,
		Log: func(f string, a ...any) { fmt.Fprintf(os.Stderr, f+"\n", a...) }})
}

func runCore(args []string) int {
	if len(args) == 0 || args[0] == "help" || args[0] == "--help" || args[0] == "-h" {
		fmt.Print(coreHelp)
		return 0
	}
	if args[0] != "status" {
		fmt.Fprintf(os.Stderr, "hug core: unknown command %q\nfix: hug core help\n", args[0])
		return 2
	}
	asJSON := false
	for _, a := range args[1:] {
		if a != "--json" {
			fmt.Fprintf(os.Stderr, "hug core: unexpected %q\nfix: hug core help\n", a)
			return 2
		}
		asJSON = true
	}
	rep, err := core.Status(datadir.Dir(nil))
	if err != nil {
		fmt.Fprintf(os.Stderr, "hug core: no hug serve answers (%v)\nfix: start any hug mcp (it starts one), or: hug mem serve --on-demand\n", err)
		return 1
	}
	if asJSON {
		b, _ := json.MarshalIndent(rep, "", "  ")
		fmt.Println(string(b))
		return 0
	}
	fmt.Printf("hug serve pid %d, hug %s, up %s\n", rep.ServePID, rep.ServeVersion, time.Since(rep.Started).Round(time.Second))
	if len(rep.Clients) == 0 {
		fmt.Println("no client has said hello")
		return 0
	}
	fmt.Printf("%-7s %-12s %-14s %-9s %-19s %s\n", "PID", "HARNESS", "SESSION", "VERSION", "CONNECTED", "FOLDER (client root)")
	for _, c := range rep.Clients {
		state := c.Connected.Local().Format("2006-01-02 15:04:05")
		note := ""
		if c.Left != nil {
			note = "  gone " + c.Left.Local().Format("2006-01-02 15:04:05")
		}
		if !c.Verified {
			note += "  (pid unverified)"
		} else if c.ClaimedPID != 0 {
			note += fmt.Sprintf("  (claimed pid %d)", c.ClaimedPID)
		}
		if c.Version != rep.ServeVersion {
			note += "  (hug " + c.Version + ", not the serve's)"
		}
		folder := c.Folder
		if c.ClientRoot != "" && c.ClientRoot != c.Folder {
			folder += " (" + c.ClientRoot + ")"
		}
		fmt.Printf("%-7d %-12s %-14s %-9s %-19s %s%s\n", c.PID, c.Harness, short(c.Session, 14), c.Version, state, folder, strings.TrimRight(note, " "))
	}
	return 0
}

func short(s string, n int) string {
	if len(s) > n {
		return s[:n]
	}
	return s
}
