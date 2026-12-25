package msg

import (
	"fmt"
	"io"
	"path/filepath"
	"strings"

	"github.com/veridit/hug/huginn/internal/harness"
)

// whoami is the caller as hug verified it, then what a member needs to start
// (q5fc65): its role (from the live hug team run of that name on this board),
// the board, its coordinator, the role's brief and the first steps. A session
// that runs no team role says so, with the command that starts one.
func (e Env) whoami(c me) (Reply, error) {
	r := Reply{"whoami": true, "name": c.Name, "harness": c.Harness, "session": c.Session, "folder": c.Folder, "board": c.Repo}
	coord := coordinatorOf(c.at.GitDir)
	if coord != "" {
		r["coordinator"] = coord
	}
	role := ""
	if c.at.GitDir != "" && e.AgentsDir != "" {
		for _, m := range harness.TeamLive(filepath.Dir(e.AgentsDir), c.at.GitDir) {
			if strings.EqualFold(m.Name, c.Name) {
				role = m.Role
			}
		}
	}
	// The board's coordinator (the foreman) needs no team run to be one.
	if coord != "" && strings.EqualFold(c.Name, coord) && (role == "" || role == "coordinator") {
		r["role"] = "coordinator"
		r["message"] = "You are " + c.Name + ", the coordinator of this board (foreman): requests and answers reach you when no agent holds the task, and you review and land. Reach an agent with hug msg send NAME \"text\" (hug msg who)."
		r["next"] = "hug msg inbox; hug task next; hug task ls --state doing; hug team ls"
		return r, nil
	}
	r["role"] = role
	if role == "" {
		r["message"] = "You are " + c.Name + ", not a member of a hug team run on this board: no role. A role's member is started with hug team run ROLE (hug team ls lists the roles)."
		r["next"] = "hug task next --mine; hug msg inbox"
		return r, nil
	}
	r["brief"] = e.teamConfig(repoOf(c.at.GitDir)).RoleText(role)
	r["message"] = "You are " + c.Name + ", the " + role + " on the hug team."
	if coord != "" {
		r["message"] = fmt.Sprint(r["message"]) + " The coordinator is " + coord + ": hug msg send " + coord + " \"text\"."
	}
	r["next"] = "read AGENTS.md in your worktree; hug task next --mine; hug msg inbox; then hug task show ID and read ALL of it"
	return r, nil
}

func printWhoami(out io.Writer, r Reply) {
	fmt.Fprintln(out, r["message"])
	for _, k := range []string{"harness", "board", "folder"} {
		if v, _ := r[k].(string); v != "" {
			fmt.Fprintf(out, "%s: %s\n", k, v)
		}
	}
	if b, _ := r["brief"].(string); b != "" {
		fmt.Fprintln(out, "\nbrief:\n"+b+"\n")
	}
}
