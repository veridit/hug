package cli

import (
	"context"
	"strings"
	"sync"

	"github.com/veridit/hug/huginn/internal/task"
	"github.com/veridit/hug/huginn/piglog"
)

// runSession is the session this command runs in, as hug reads it from the
// process (33yvtg): a pig, Claude Code, Codex or Antigravity session hug
// verifies (Agents.Caller), HARNESS:ID, with a pig fork's ancestors from
// its session files; jcode: JCODE_SESSION_ID; a person (a name in hug.toml
// [people], or --model human with no agent found). ok is false when none
// of them is found: the review is then recorded as context unknown.
// It is read once, and only when a write asks.
func (a *App) runSession(ctx context.Context, s *session, f flags) func() (task.RunSession, bool) {
	var once sync.Once
	var sess task.RunSession
	var ok bool
	return func() (task.RunSession, bool) {
		once.Do(func() { sess, ok = a.readRunSession(ctx, s, f) })
		return sess, ok
	}
}

func (a *App) readRunSession(ctx context.Context, s *session, f flags) (task.RunSession, bool) {
	if a.Agents != nil {
		if ag, found, err := a.Agents.Caller(ctx); err == nil && found && ag.ID != "" {
			return task.RunSession{ID: ag.Harness + ":" + ag.ID}, true
		}
	}
	if id := strings.TrimSpace(a.getenv("JCODE_SESSION_ID")); id != "" {
		return task.RunSession{ID: "jcode:" + id}, true
	}
	who := s.s.Actor
	people, _ := task.People(s.r.Dir)
	_, known := task.PersonByName(people, who)
	if who != "" && (known || strings.EqualFold(strings.SplitN(a.takerModel(f), "/", 2)[0], "human")) {
		return task.RunSession{ID: "person:" + who, Person: true}, true
	}
	return task.RunSession{}, false
}

// pigAncestors are the sessions the pig session pig:ID was forked from,
// read from the session files; asked only when a session is recorded.
func (a *App) pigAncestors(s *session) func(id string) []string {
	return func(id string) []string {
		pid, ok := strings.CutPrefix(id, "pig:")
		if !ok {
			return nil
		}
		folders := s.r.Checkouts()
		if len(folders) == 0 {
			folders = []string{s.r.Root}
		}
		var out []string
		for _, anc := range piglog.Ancestors(piglog.Files(a.pigDirs(), folders), pid) {
			out = append(out, "pig:"+anc)
		}
		return out
	}
}
