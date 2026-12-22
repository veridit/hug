package msg

import (
	"context"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/veridit/hug/huginn/agents"
	"github.com/veridit/hug/huginn/internal/harness"
	"github.com/veridit/hug/huginn/piginbox"
)

// Two live sessions may share a name (sqmry3): a jcode and a PiG session in
// different repositories, say. hug never guesses between them; it refuses
// and names each with an address that works: its session id (the one hug msg
// who prints), or NAME@REPO, REPO being the basename of its repository's
// folder.

// liveSess is one live session of a name, as an addressee.
type liveSess struct {
	to Party
	at place
}

// liveOf are every live session called name: jcode, Antigravity and PiG.
func (e Env) liveOf(name string) []liveSess {
	var out []liveSess
	for _, s := range named(e.JcodeHomes, name) {
		if !s.live() {
			continue
		}
		if pt, p, err := partyOf(s); err == nil {
			out = append(out, liveSess{pt, p})
		}
	}
	ctx := context.Background()
	seen := map[string]bool{}
	var as []agents.Agent
	if a, ok := agents.Load(e.AgentsDir, name); ok {
		as = append(as, a)
	}
	as = append(as, e.pigRunsByUser(name)...)
	for _, a := range as {
		if seen[a.ID] || !e.agentLive(ctx, a) {
			continue
		}
		seen[a.ID] = true
		if pt, p, err := agentParty(a, ""); err == nil {
			out = append(out, liveSess{pt, p})
		}
	}
	return out
}

// liveJcodeIn counts the live jcode sessions called name in repository gitdir.
func (e Env) liveJcodeIn(name, gitdir string) int {
	n := 0
	for _, s := range named(e.JcodeHomes, name) {
		if p, err := locate(s.Folder); s.live() && err == nil && p.GitDir == gitdir {
			n++
		}
	}
	return n
}

// byID is the session whose id is addr: a jcode session, an Antigravity
// conversation or a PiG session; ok false when addr is no session's id.
func (e Env) byID(addr string) (Party, place, bool, error) {
	if s, ok := findSession(e.JcodeHomes, addr); ok {
		pt, p, err := partyOf(s)
		pt.Address = addr
		return pt, p, true, err
	}
	var a agents.Agent
	for _, x := range agents.All(e.AgentsDir) {
		if x.ID == addr {
			a = x
		}
	}
	if a.ID == "" {
		r, ok := piginbox.RunOf(e.PigDirs, addr)
		if !ok {
			return Party{}, place{}, false, nil
		}
		a = agents.Agent{Name: e.nameOf(context.Background(), hPig, addr), Harness: hPig, ID: addr, Folder: r.Cwd}
	}
	pt, p, err := agentParty(a, addr)
	return pt, p, true, err
}

// atRepo is NAME@REPO: NAME's one live session in the repository whose
// folder is called REPO.
func (e Env) atRepo(c me, addr, name, repo string) (Party, place, error) {
	var in []liveSess
	for _, s := range e.liveOf(name) {
		if s.at.Repo != "" && filepath.Base(s.at.Repo) == repo {
			in = append(in, s)
		}
	}
	switch len(in) {
	case 1:
		to := in[0].to
		to.Address = addr
		if in[0].at.ClientRoot != c.at.ClientRoot {
			return Party{}, place{}, crossing(to, in[0].at.Client, c)
		}
		return to, in[0].at, nil
	case 0:
		return Party{}, place{}, refuse("no live session named "+name+" works in a repository called "+repo+"; nothing was sent", "hug msg who")
	}
	return Party{}, place{}, refuse(addr+" names "+strconv.Itoa(len(in))+" live sessions: "+sessList(in)+"; nothing was sent", idFix(in))
}

// sessList is the sessions with their ids and folders.
func sessList(ss []liveSess) string {
	var l []string
	for _, s := range ss {
		l = append(l, harnessLabel(s.to.Harness)+" "+s.to.Session+inFolder(s.to.Folder))
	}
	return strings.Join(l, " and ")
}

// idFix is a fix line addressing the sessions by id.
func idFix(ss []liveSess) string {
	if len(ss) == 0 {
		return "hug msg who"
	}
	f := "hug msg send " + ss[0].to.Session + ` "text"`
	if len(ss) > 1 {
		var rest []string
		for _, s := range ss[1:] {
			rest = append(rest, s.to.Session)
		}
		f += " (or to " + strings.Join(rest, ", ") + "; hug msg who lists them)"
	}
	return f
}

// LiveNames are the names of every live session hug msg who knows, in any
// repository or client: jcode sessions, named agents, and the HUG_USER of
// a live PiG run. hug team run never picks one of them for a member.
func (e Env) LiveNames() []string {
	seen := map[string]bool{}
	var out []string
	add := func(n string) {
		n = strings.ToLower(strings.TrimSpace(n))
		if n != "" && n != "-" && !seen[n] {
			seen[n] = true
			out = append(out, n)
		}
	}
	// Every session of a home, not only the ones active_pids lists: a
	// session whose daemon is only in last_pid holds its name for nameBlock
	// too, and the two give one answer (k2kvm6). The owner is checked first,
	// cheaply; only a session whose owner is still that process is loaded.
	for _, hs := range harness.AllSessions(e.JcodeHomes) {
		if pid, at := harness.OwnerRecord(hs.Home, hs.ID); pid <= 0 || !harness.PIDRunningSince(pid, at) {
			continue
		}
		if s, ok := loadSession(hs.Home, hs.ID); ok && s.live() {
			add(s.Name)
		}
	}
	ctx := context.Background()
	for _, a := range agents.All(e.AgentsDir) {
		if e.agentLive(ctx, a) {
			add(a.Name)
		}
	}
	for _, r := range piginbox.Runs(e.PigDirs) {
		if r.Session != "" {
			add(r.Name)
		}
	}
	return out
}
