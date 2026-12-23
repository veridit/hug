// Package fresh records when hug team run gave a member a name of its own
// pick (az7zxy). A message to a name whose session ended goes to the next
// session of that name (the same agent coming back); a name hug picked itself
// belongs to somebody new, who must not read what was sent to the one before:
// hug msg leaves out the messages sent before Since.
package fresh

import (
	"encoding/json"
	"net/url"
	"os"
	"path/filepath"
	"time"
)

type mark struct {
	Since string `json:"since"`
}

// path is one file per name and repository: the same name picked in two
// repositories is two members.
func path(dir, name, repo string) string {
	return filepath.Join(dir, name+"@"+url.PathEscape(repo)+".json")
}

// Mark records that name was picked in repo (the repository root as hug msg
// names it in a message's To.Repo), and its run started, at t.
func Mark(dir, name, repo string, t time.Time) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	b, _ := json.Marshal(mark{Since: t.UTC().Format(time.RFC3339)})
	return os.WriteFile(path(dir, name, repo), append(b, '\n'), 0o644)
}

// Clear forgets the mark of name: a name given with --name takes over what
// was sent to it, as ever.
func Clear(dir, name, repo string) { os.Remove(path(dir, name, repo)) }

// Since is when name was last picked in repo; false when it was not (or dir
// or repo is "").
func Since(dir, name, repo string) (time.Time, bool) {
	if dir == "" || name == "" || repo == "" {
		return time.Time{}, false
	}
	b, err := os.ReadFile(path(dir, name, repo))
	if err != nil {
		return time.Time{}, false
	}
	var m mark
	if json.Unmarshal(b, &m) != nil {
		return time.Time{}, false
	}
	t, err := time.Parse(time.RFC3339, m.Since)
	return t, err == nil
}
