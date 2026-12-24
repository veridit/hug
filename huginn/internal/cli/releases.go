package cli

import "github.com/veridit/hug/huginn/internal/task"

// releasesReply is hug task ls --releases (75mxf3): one row per release,
// newest first, with the tickets it shipped and the open questions that
// count under it (a ticket's question counts under its newest release only).
func releasesReply(ts []task.Task) Reply {
	rows := []Reply{}
	for _, g := range task.ReleaseGroups(ts) {
		asked := 0
		for _, m := range g.Members {
			asked += len(task.ReleaseAsked(m, g.Tag))
		}
		rows = append(rows, Reply{"tag": g.Tag, "tickets": len(g.Members), "asked": asked})
	}
	reply := Reply{"releases": rows}
	if len(rows) > 0 {
		reply["next"] = "hug task ls --release " + rows[0]["tag"].(string)
	} else {
		reply["next"] = "hug task deduce"
	}
	return reply
}
