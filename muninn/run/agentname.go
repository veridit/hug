package run

import (
	"os"
	"strconv"
	"strings"

	"github.com/veridit/hug/huginn/agents"
	"github.com/veridit/hug/huginn/agylive"
	huginn "github.com/veridit/hug/huginn/run"
)

// agyParent is the agy that runs this hook (its parent process); a test
// sets it to be a new agy run of a conversation (8bmevh).
var agyParent = os.Getppid

// deliverMsgAgy hands a conversation the hug msg messages filed for its next
// turn; a test replaces it.
var deliverMsgAgy = huginn.DeliverMsgAgy

// deliverMsgTeam hands a PiG session the messages filed for the team member
// of its name while it was starting (h98fb0); a test replaces it.
var deliverMsgTeam = huginn.DeliverMsgTeam

// deliverMsgHolder is deliverMsgTeam for the other harnesses (wftee6); a test
// replaces it.
var deliverMsgHolder = huginn.DeliverMsgHolder

// agentSeen reports whether hug's hook has recorded agy, the process that
// runs conv now. A record of another agy is stale: agy --conversation=C
// resumes C in a new agy and fires no SessionStart then (j2ks7d).
func agentSeen(base, conv string, agy int) bool {
	b, ok := agylive.Load(base, conv)
	return ok && b.AgyPID == agy
}

// firstLine is the first thing a session hears from hug (q5fc65): who it is
// and who the board's coordinator is, with how to reach it. The coordinator
// hears who it is; a board with none says only the name.
func firstLine(name, coord string) string {
	switch {
	case coord == "":
		return "You are " + name + "."
	case strings.EqualFold(coord, name):
		return "You are " + name + ", the coordinator (foreman) of this board."
	}
	return "You are " + name + ". The coordinator (foreman) of this board is " + coord + ": hug msg send " + coord
}

// agentNameStep is what hug says, once, at the start of an Antigravity
// conversation or PiG session (h, id) in folder cwd: its name, which hug gives
// it from its list when it has none (je6dqa), and the board's coordinator
// (q5fc65). A HUG_USER set when it started is a name a person chose: it
// names it, when free. "" when there is nothing to say (told before).
func agentNameStep(h, id, user, cwd string, start bool) string {
	dir := huginn.AgentsDir()
	if !start || id == "" {
		return ""
	}
	// Once per session, whatever the outcome.
	if !agents.Told(dir, h, id) {
		return ""
	}
	name, told, why := "", "", ""
	if cur, named := agents.Of(dir, h, id); named {
		name = cur.Name
	} else if user = strings.ToLower(user); user != "" {
		if err := huginn.NameAgentIn(h, id, user, cwd); err == nil {
			logHook("%s %s: named %s from HUG_USER", h, short(id), user)
			name = user
		} else {
			why = "HUG_USER=" + user + " is not used: " + strings.ReplaceAll(err.Error(), "\n", "; ")
		}
	}
	if name == "" {
		n, line, err := huginn.EnsureAgentName(h, id, cwd)
		if err != nil {
			return "hug: could not name this session: " + strings.ReplaceAll(err.Error(), "\n", "; ")
		}
		name, told = n, line
		if why != "" {
			told += " (" + why + ")"
		}
		logHook("%s %s: hug named it %s", h, short(id), name)
	}
	out := "hug: " + firstLine(name, huginn.CoordinatorAt(cwd))
	if told != "" {
		out += "\n" + told
	}
	return out
}

// ccSessionStep is the hook of a Claude Code or Codex prompt (ykxvxk): it
// records the session with its process and names it when it has no name (the
// agent's own name then goes with every hug msg and task note it writes), and
// says once who it is and who the coordinator is, with how to reach it. When
// hug cannot place the session's process nothing is recorded and the line
// gives the coordinator's name only: no command, since hug refuses a send
// from a session it does not know. The name's own line comes whenever hug
// gave a name.
func ccSessionStep(h, id, user, cwd string) string {
	if id == "" {
		return ""
	}
	pid := 0
	if h == "claude" {
		pid, _ = strconv.Atoi(os.Getenv("CLAUDE_PID"))
	}
	name, told, err := huginn.EnsureAgentSession(h, id, pid, cwd)
	if err != nil {
		logHook("%s %s: not recorded: %v", h, short(id), err)
		return sessionFirstLine(h, id, user, cwd, false)
	}
	if first := agents.Told(huginn.AgentsDir(), h, id); told == "" && !first {
		return ""
	}
	if told != "" {
		logHook("%s %s: hug named it %s", h, short(id), name)
	}
	out := "hug: " + firstLine(name, huginn.CoordinatorAt(cwd))
	if told != "" {
		out += "\n" + told
	}
	return out
}

// sessionFirstLine is the first line for a session that hug does not name:
// jcode (name is its own session name, it can send) and Claude Code and Codex
// (name is HUG_USER when a person gave one, else ""; a hug msg from their
// shell goes out as the person at the terminal, so the line gives the
// coordinator's name and no command: a message must never look like it is
// from the person when an agent wrote it). Once per session; "" when there is
// nothing to say.
func sessionFirstLine(h, id, name, cwd string, canSend bool) string {
	if id == "" || !agents.Told(huginn.AgentsDir(), h, id) {
		return ""
	}
	coord := huginn.CoordinatorAt(cwd)
	switch {
	case name == "" && coord == "", h == "jcode" && coord == "":
		return "" // jcode tells its own sessions their names
	case canSend:
		return "hug: " + firstLine(name, coord)
	}
	head := ""
	if name != "" {
		head = "You are " + name + ". "
	}
	if coord == "" {
		return "hug: " + strings.TrimSpace(head)
	}
	if strings.EqualFold(coord, name) {
		return "hug: You are " + name + ", the coordinator (foreman) of this board."
	}
	return "hug: " + head + "The coordinator (foreman) of this board is " + coord + "."
}
