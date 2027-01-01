package msg

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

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

// LiveSessionsOf describes every live session called name in the repository
// of folder dir, one line each
// (3cxk52: hug team run foreman refuses a second foreman while the
// coordinator's own session is live).
func (e Env) LiveSessionsOf(name, dir string) []string {
	var out []string
	here, herr := locate(dir)
	for _, s := range e.liveOf(name) {
		if herr != nil || here.GitDir == "" || s.at.GitDir != here.GitDir {
			continue // another repository's session of that name is not this board's
		}
		out = append(out, "session "+name+" in "+s.at.Folder+" ("+s.to.Harness+")")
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

// startingMember is the member of the board at gitdir that hug team run
// started under name when no live session of that name works in the board
// yet (h98fb0): DATA/team/live/NAME.json of this board names a running hug
// team run. Its PiG run has not registered, or its next session has not
// started (the gap between two sessions of a running member). Any session of
// the name that works in the board wins, as before: the member's own run is
// then found by the ordinary path.
func (e Env) startingMember(addr, name, gitdir string) (Party, place, bool) {
	if gitdir == "" || e.AgentsDir == "" {
		return Party{}, place{}, false
	}
	now := time.Now()
	if e.Now != nil {
		now = e.Now()
	}
	l := harness.AddTeamLive(nil, filepath.Dir(e.AgentsDir), gitdir, now)
	if l == nil {
		return Party{}, place{}, false
	}
	if _, ok := l.Names[name]; !ok {
		return Party{}, place{}, false
	}
	if e.liveJcodeIn(name, gitdir) > 0 {
		return Party{}, place{}, false
	}
	if ag, ok := e.agentNamed(context.Background(), name); ok && e.agentLive(context.Background(), ag) {
		if _, tp, err := agentParty(ag, addr); err == nil && tp.GitDir == gitdir {
			return Party{}, place{}, false
		}
	}
	folder := repoOf(gitdir)
	tp, err := locate(folder)
	if err != nil {
		return Party{}, place{}, false
	}
	return Party{Address: addr, Name: name, Harness: hTeam, Folder: folder, Repo: tp.Repo, Client: tp.Client}, tp, true
}

// holdsHere reports whether name is the assignee of a todo or doing task on
// the board of the repository at gitdir (wftee6): one git grep of the task
// branch, the same refs taskHolder reads. Only the front matter counts (the
// lines between the file's first two --- lines): a note in the body that
// opens with "state:" or "assignee:" is text, not the task's state.
func holdsHere(gitdir, name string) bool {
	if gitdir == "" || name == "" {
		return false
	}
	for _, r := range []string{"refs/heads/hug/tasks", "refs/remotes/origin/hug/tasks"} {
		out, err := gitDir(gitdir, nil, nil, "grep", "-n", "-I", "-i", "-E", "-e", `^(---|state:|assignee:)`, r, "--", "*.md")
		if err != nil && out == "" {
			continue
		}
		type hit struct {
			n    int
			text string
		}
		files := map[string][]hit{}
		var order []string
		for _, l := range strings.Split(out, "\n") {
			// REF:path:LINENO:text
			rest, ok := strings.CutPrefix(l, r+":")
			if !ok {
				continue
			}
			path, rest, ok := strings.Cut(rest, ":")
			if !ok {
				continue
			}
			no, text, ok := strings.Cut(rest, ":")
			n, nerr := strconv.Atoi(no)
			if !ok || nerr != nil {
				continue
			}
			if _, seen := files[path]; !seen {
				order = append(order, path)
			}
			files[path] = append(files[path], hit{n, strings.TrimRight(text, " \r")})
		}
		for _, path := range order {
			hs := files[path]
			if len(hs) < 2 || hs[0].n != 1 || hs[0].text != "---" {
				continue // no front matter
			}
			state, mine, closed := "", false, false
			for _, h := range hs[1:] {
				if h.text == "---" {
					closed = true
					break
				}
				if v, ok := strings.CutPrefix(strings.ToLower(h.text), "state:"); ok && state == "" {
					state = strings.Trim(strings.TrimSpace(v), `"'`)
				} else if v, ok := strings.CutPrefix(h.text, "assignee:"); ok {
					for _, a := range strings.Split(strings.Trim(strings.TrimSpace(v), "[]"), ",") {
						mine = mine || strings.EqualFold(strings.Trim(strings.TrimSpace(a), `"'`), name)
					}
				}
			}
			if !closed {
				continue
			}
			if mine && (state == "todo" || state == "doing") {
				return true
			}
		}
		return false
	}
	return false
}

// holderHere is the board's holder of a task called name when no session of
// that name works in this repository, ended or not (wftee6): the message is
// filed for the board's member, as for a starting one, never for a namesake
// of another repository. Not for board@coordinator (strict).
func (e Env) holderHere(addr, name, gitdir string) (Party, place, bool) {
	if gitdir == "" || e.AgentsDir == "" {
		return Party{}, place{}, false
	}
	if ch := harness.Choose(harness.Candidates(e.JcodeHomes, name), gitdir); len(ch.Live)+len(ch.Unknown) > 0 || ch.Ended != nil {
		return Party{}, place{}, false
	}
	if ag, ok := e.agentNamed(context.Background(), name); ok {
		if _, tp, err := agentParty(ag, addr); err == nil && tp.GitDir == gitdir {
			return Party{}, place{}, false
		}
	}
	folder := repoOf(gitdir)
	tp, err := locate(folder)
	if err != nil {
		return Party{}, place{}, false
	}
	// The one expensive question, last: git over every task of the board.
	if !holdsHere(gitdir, name) {
		return Party{}, place{}, false
	}
	return Party{Address: addr, Name: name, Harness: hTeam, Folder: folder, Repo: tp.Repo, Client: tp.Client}, tp, true
}

// waitingMarker is the file a send leaves in DATA/team/waiting when it files
// a message for starting member name of the board at gitdir ("" for none).
func (e Env) waitingMarker(gitdir, name string) string {
	if gitdir == "" || e.AgentsDir == "" || name == "" {
		return ""
	}
	h := sha256.Sum256([]byte(filepath.Clean(gitdir)))
	return filepath.Join(filepath.Dir(e.AgentsDir), "team", "waiting", hex.EncodeToString(h[:6])+"-"+safe(name))
}

// DeliverTeam is hug's hook at a PiG session's turn (h98fb0): the messages
// filed for member NAME of this board while it was starting, each once. The
// session is NAME by its record or its HUG_USER (user). The delivered receipt
// is the claim, so a later session of the member never gets them again, and of
// two hooks at once one gets them. Unread stays unread until hug msg read.
func (e Env) DeliverTeam(session, user, folder string) ([]string, error) {
	return e.DeliverHolder(hPig, session, user, folder)
}

// DeliverHolder is DeliverTeam for the session of any harness hug knows by
// name (wftee6): jcode (its session's name), Antigravity, Claude Code, Codex
// and PiG (the name it chose, else user). What a send filed for the board's
// holder NAME, who had no session here, comes with that session's first turn.
func (e Env) DeliverHolder(h, session, user, folder string) ([]string, error) {
	// The ordinary case costs one directory read: no marker, no member is
	// starting, so no name is looked up and no office is read. A sender left
	// one when it filed for a starting member (DATA/team/waiting/BOARD-NAME).
	if e.AgentsDir == "" || session == "" {
		return nil, nil
	}
	ents, _ := os.ReadDir(filepath.Join(filepath.Dir(e.AgentsDir), "team", "waiting"))
	if len(ents) == 0 {
		return nil, nil
	}
	var name string
	if h == hJcode {
		s, ok := findSession(e.JcodeHomes, session)
		if !ok {
			return nil, nil
		}
		name, folder = strings.ToLower(s.Name), s.Folder
	} else {
		name = strings.ToLower(e.AgentName(h, session))
		if name == "" {
			name = strings.ToLower(strings.TrimSpace(user))
		}
	}
	if name == "" {
		return nil, nil
	}
	var any bool
	for _, en := range ents {
		if strings.HasSuffix(en.Name(), "-"+safe(name)) {
			any = true
		}
	}
	if !any {
		return nil, nil
	}
	p, err := locate(canonical(folder))
	if err != nil {
		return nil, err
	}
	c := me{Party: Party{Name: name, Session: session, Harness: h, Folder: canonical(folder), Repo: p.Repo, Client: p.Client}, at: p}
	// Of this board and name. The marker goes before the offices are read, so
	// a message filed meanwhile leaves a new one; a lost marker loses no
	// message: it stays unread in hug msg inbox.
	marker := e.waitingMarker(p.GitDir, name)
	if marker == "" {
		return nil, nil
	}
	if _, err := os.Stat(marker); err != nil {
		return nil, nil
	}
	os.Remove(marker)
	wait, done := "waiting-team-"+safe(name)+".json", "delivered-team-"+safe(name)+".json"
	type cand struct {
		m Message
		o Office
	}
	var cands []cand
	for _, o := range e.offices(c.at) {
		if e.onList != nil {
			e.onList()
		}
		waiting, closed := map[string]bool{}, map[string]bool{}
		for _, rp := range o.list("receipt") {
			parts := strings.Split(rp, "/")
			if len(parts) != 3 {
				continue
			}
			switch parts[2] {
			case wait:
				waiting[parts[1]] = true
			case done:
				closed[parts[1]] = true
			}
		}
		for id := range waiting {
			if closed[id] {
				continue
			}
			body, err := o.read("msg/" + id + ".json")
			if err != nil {
				continue
			}
			var m Message
			if json.Unmarshal(body, &m) != nil || m.ID != id || m.To.Harness != hTeam || m.To.Name != name || m.To.Repo != c.Repo || e.forEarlierHolder(c, m) {
				continue
			}
			cands = append(cands, cand{m, o})
		}
	}
	sort.SliceStable(cands, func(i, j int) bool {
		a, b := cands[i].m, cands[j].m
		return a.At < b.At || a.At == b.At && a.ID < b.ID // stamps: text order (messages are RFC 3339 UTC)
	})
	var out []string
	for _, cd := range cands {
		m, o := cd.m, cd.o
		b, _ := json.MarshalIndent(Receipt{ID: m.ID, At: e.Now().UTC().Format(time.RFC3339), Kind: "delivered", Reader: c.Party}, "", "  ")
		add := Office.add
		if e.addReceipt != nil {
			add = e.addReceipt
		}
		if err := add(o, "hug msg delivered "+m.ID+" to "+name+" at its first turn", map[string][]byte{deliveredPath(m.ID, m.To): append(b, '\n')}); err != nil {
			if _, taken := o.read(deliveredPath(m.ID, m.To)); taken == nil {
				continue
			}
			return out, err
		}
		out = append(out, pushText(m))
	}
	return out, nil
}
