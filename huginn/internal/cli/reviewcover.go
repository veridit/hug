package cli

import (
	"strings"

	"github.com/veridit/hug/huginn/gitbranch"
	"github.com/veridit/hug/huginn/internal/task"
)

// coverFields adds to a doing task's row, whose checks are all done, what
// its reviews cover (33yvtg): review_cover (covered, older or none) and
// review_tip, the commit asked about. hug team run's poke reads them.
func coverFields(row Reply, dir string, t task.Task) {
	if t.State != "doing" {
		return
	}
	if done, total := t.Progress(); total == 0 || done < total {
		return
	}
	tip := branchTip(dir, t.Branch)
	cover, _ := task.Coverage(t, tip, func(ancestor, descendant string) bool {
		_, err := gitbranch.Ask(dir, "merge-base", "--is-ancestor", ancestor, descendant)
		return err == nil
	}, "")
	row["review_cover"] = cover
	if tip != "" {
		row["review_tip"] = tip
	}
}

// branchTip is the last commit of the branch a task was taken on: the one
// pushed, origin/BRANCH, else the local branch; "" for work taken on the main
// branch or on no branch, which has no commits of its own to name.
func branchTip(dir, branch string) string {
	branch = strings.TrimSpace(branch)
	if branch == "" || branch == gitbranch.DefaultBranch(dir) {
		return ""
	}
	for _, ref := range []string{"refs/remotes/origin/" + branch, "refs/heads/" + branch} {
		if out, err := gitbranch.Ask(dir, "rev-parse", "--verify", "--quiet", ref); err == nil && strings.TrimSpace(out) != "" {
			return strings.TrimSpace(out)
		}
	}
	return ""
}
