package board

import "context"

// UpgradeWork is the board part of hug upgrade still to do in a repository
// (19z3db): what hug upgrade would change on the board, never this
// machine's part (hook and MCP configs, the memory store), which is
// hug upgrade --apply --machine and another decision.
type UpgradeWork struct {
	// Repo is the repository's main worktree; "" when cwd is in none.
	Repo string
	// Files counts the task files hug upgrade rewrites.
	Files int
	// Layout is the board's layout (hug.toml), Known this hug's.
	Layout, Known int
	// Branch: the tasks are still on the old huginn branch or .huginn/.
	Branch bool
	// Settings: huginn.toml is still to be renamed hug.toml.
	Settings bool
	// Memory: project memories are still on the old muninn-notes branch.
	Memory bool
}

// Pending reports whether hug upgrade has board work to do.
func (w UpgradeWork) Pending() bool { return false }

// Line is what hug says to the agent on the board, "" when nothing is
// pending.
func (w UpgradeWork) Line() string { return "" }

// Upgrade reads the board work hug upgrade would do in the repository that
// holds cwd. Read-only.
func Upgrade(ctx context.Context, cwd string) (UpgradeWork, error) {
	return UpgradeWork{}, nil
}
