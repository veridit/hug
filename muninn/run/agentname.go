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

// agentNameStep is what hug says, once, at the start of an Antigravity
// conversation or PiG session (h, id) that has no name (grw097): nobody
// can message it, and it cannot send, until it picks one. A HUG_USER set
// when it started is a name a person chose: it names it, when free. ""
// when there is nothing to say (named, or handled before). A named
// session costs one small directory read.
func agentNameStep(h, id, user string, start bool) string {
	dir := huginn.AgentsDir()
	if !start || id == "" {
		return ""
	}
	if _, named := agents.Of(dir, h, id); named {
		return ""
	}
	// Once per session, whatever the outcome.
	if !agents.Told(dir, h, id) {
		return ""
	}
	what := map[string]string{agents.Antigravity: "Antigravity conversation", agents.Pig: "PiG session"}[h]
	if user = strings.ToLower(user); user != "" {
		err := huginn.NameAgent(h, id, user)
		if err == nil {
			logHook("%s %s: named %s from HUG_USER", h, short(id), user)
			return ""
		}
		return "hug: this " + what + " could not take the name " + user + " from HUG_USER: " + strings.ReplaceAll(err.Error(), "\n", "; ")
	}
	return "hug: this " + what + " has no name yet, so no agent can message you and hug msg send is refused.\n" +
		"fix: hug msg name NICK (in your shell, a short name you choose, a-z and 0-9, e.g. owl; hug msg who shows the names in use)"
}
