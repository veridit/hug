package msg

import (
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/veridit/hug/huginn/agents"
)

// ykxvxk: a Claude Code or Codex session is an agent hug knows by what its
// hook recorded (UserPromptSubmit: session id and the pid of the agent's
// process), and a hug msg or hug task command is that session's when the
// recorded process is above it and the session id its shell carries, if any,
// is the recorded one. An id in the environment alone proves nothing: a shell
// started by the session and left running keeps it.

// ccApps are the apps by harness name, for texts.
var ccApps = map[string]string{hClaude: "Claude Code", hCodex: "Codex"}

// ccEnvID is the variable the app's tool shell carries the session id in.
var ccEnvID = map[string]string{hClaude: "CLAUDE_CODE_SESSION_ID", hCodex: "CODEX_THREAD_ID"}

// ccMarkers are the variables that say a shell is an app's agent, whether or
// not hug knows its session.
var ccMarkers = map[string][]string{hClaude: {"CLAUDECODE", "CLAUDE_CODE_SESSION_ID"}, hCodex: {"CODEX_THREAD_ID"}}

// verifyCC is the session n names (hug's record whose process is above hug):
// refused when the shell's own session id is another one.
func (e Env) verifyCC(n near) (agentRef, error) {
	a := n.cc
	if a.ID == "" {
		return agentRef{}, refuseCCUnknown(n.kind)
	}
	if v := strings.TrimSpace(e.Getenv(ccEnvID[a.Harness])); v != "" && v != a.ID {
		return agentRef{}, refuse(ccEnvID[a.Harness]+" names "+v+", but the "+ccApps[a.Harness]+" session whose process runs this command (pid "+strconv.Itoa(n.pid)+") is "+a.ID+"; hug does not know session "+v,
			"hug mem install "+a.Harness+" (its hook registers a session at its next prompt), then the same command again")
	}
	folder := canonical(e.Cwd)
	if e.Cwd == "" {
		folder = a.Folder
	}
	return agentRef{Harness: a.Harness, ID: a.ID, Folder: folder, PID: a.PID}, nil
}

// ccApp is the app whose process p is, by its exact executable name or, for
// Claude Code, because CLAUDE_PID names it; "" for any other process.
func (e Env) ccApp(p, claudePID int) string {
	if claudePID > 0 && p == claudePID {
		return hClaude
	}
	if e.ProcName != nil {
		if n := e.ProcName(p); n == hClaude || n == hCodex {
			return n
		}
	}
	return ""
}

// ccUnknown is the app ("claude" or "codex") whose variables hug runs with
// when no process above it is an agent (nearest decides those) and no jcode
// session is claimed. "" for a person's terminal.
func (e Env) ccUnknown(viaEnv bool) string {
	if viaEnv {
		for _, h := range []string{hClaude, hCodex} {
			for _, k := range ccMarkers[h] {
				if strings.TrimSpace(e.Getenv(k)) != "" {
					return h
				}
			}
		}
	}
	return ""
}

// refuseCCUnknown says hug does not know the session of app h's agent, and
// what makes it known.
func refuseCCUnknown(h string) error {
	return refuse("hug does not know this "+ccApps[h]+" session yet, so hug cannot tell who runs this command; it is never sent or recorded as the person at the terminal",
		"hug mem install "+h+" (its hook registers the session at its next prompt), then the same command again")
}

// EnsureAgentSession is the hook of a Claude Code or Codex session (ykxvxk):
// it records that session id of harnessName runs as process pid in folder
// (a resumed session: the new pid replaces the old) and names the session
// when it has no name, as EnsureAgentName does. pid must be above this
// process; for Codex, which has no pid variable, pid 0 means the nearest
// process above named exactly codex. With no such process nothing is
// recorded: a session hug cannot place stays unknown and is refused.
func (e Env) EnsureAgentSession(harnessName, id string, pid int, folder string) (name, told string, err error) {
	app := ccApps[harnessName]
	if app == "" || strings.TrimSpace(id) == "" {
		return "", "", refuse("hug records Claude Code and Codex sessions, not "+harnessName+" "+id, "hug mem install claude")
	}
	anc := e.ancestors(e.PID)
	if pid <= 0 && harnessName == hCodex && e.ProcName != nil {
		for _, p := range anc {
			if e.ProcName(p) == hCodex {
				pid = p
				break
			}
		}
	}
	switch {
	case pid <= 0 || !slices.Contains(anc, pid):
		return "", "", refuse("hug cannot place this "+app+" session's process above its hook, so it records nothing", "hug msg who")
	case harnessName == hCodex && (e.ProcName == nil || e.ProcName(pid) != hCodex):
		return "", "", refuse("the process above this hook is not codex, so hug records nothing", "hug msg who")
	case !e.running(pid, e.now()):
		return "", "", refuse("process "+strconv.Itoa(pid)+" does not run, so hug records nothing", "hug msg who")
	}
	if folder == "" {
		folder = e.Cwd
	}
	ref := agentRef{Harness: harnessName, ID: id, Folder: canonical(folder), PID: pid}
	release, err := agents.Lock(e.AgentsDir)
	if err != nil {
		return "", "", refuse("cannot lock hug's agent names: "+err.Error(), "hug msg who")
	}
	cur, had := agents.Of(e.AgentsDir, harnessName, id)
	if had {
		cur.PID, cur.Folder, cur.At = pid, ref.Folder, e.now().UTC()
		err = agents.Save(e.AgentsDir, cur)
	}
	release()
	if had {
		if err != nil {
			return "", "", refuse("cannot write hug's agent names: "+err.Error(), "hug msg who")
		}
		return cur.Name, "", nil
	}
	return e.ensureName(ref)
}

func (e Env) now() time.Time {
	if e.Now != nil {
		return e.Now()
	}
	return time.Now()
}
