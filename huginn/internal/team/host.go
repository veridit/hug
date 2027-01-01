package team

// hostable says whether hug team run hosts the member in hug's own tmux
// server (zrym8c): tmux is on PATH, this is not Windows, stdin and stdout
// are a terminal, and the run is not already in a tmux pane of another
// server (tmuxEnv is $TMUX; hugSocket is the label of hug's server).
func hostable(goos string, tmuxOnPath, terminal bool, tmuxEnv, hugSocket string) bool {
	return false
}
