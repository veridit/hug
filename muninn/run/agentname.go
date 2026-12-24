package run

import (
	"os"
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
