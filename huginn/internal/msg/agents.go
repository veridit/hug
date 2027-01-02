package msg

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/veridit/hug/huginn/agents"
	"github.com/veridit/hug/huginn/agylive"
	"github.com/veridit/hug/huginn/internal/harness"
	"github.com/veridit/hug/huginn/internal/task"
	"github.com/veridit/hug/huginn/internal/team"
	"github.com/veridit/hug/huginn/piginbox"
)

// grw097: Antigravity conversations and PiG sessions are agents hug msg
// knows, beside jcode sessions. Who runs hug is the nearest harness above
// it (agy, pig, a jcode daemon), never a variable another harness left in
// the environment; each claim is verified as jcode's is: the process
// tree, the harness's own record, and an open tool call running hug.

const (
	hJcode    = "jcode"
	hTerminal = "terminal"
	// hTeam is a member as hug team run speaks for it (9dks0z): the run
	// tells the coordinator in the member's name, with no pig above it.
	hTeam = "team"
	hAgy  = agents.Antigravity
	hPig  = agents.Pig
	// Claude Code and Codex sessions (ykxvxk).
	hClaude = agents.Claude
	hCodex  = agents.Codex
)

func harnessLabel(h string) string {
	switch h {
	case hAgy:
		return "Antigravity conversation"
	case hPig:
		return "PiG session"
	case hClaude:
		return "Claude Code session"
	case hCodex:
		return "Codex session"
	}
	return h + " session"
}

// inFolder is " (in FOLDER)", or nothing when hug does not know the
// folder (a jcode session whose working folder its daemon did not say).
func inFolder(f string) string {
	if f == "" {
		return ""
	}
	return " (in " + f + ")"
}

// agentRef is a verified Antigravity conversation or PiG session.
type agentRef struct {
	Harness, ID, Folder, Transcript string
	// PID runs it: agy (Antigravity), hug's PiG extension (PiG).
	PID int
	run piginbox.Presence
}

// running: pid is still the process a record written at (zero: unknown)
// named; a reused pid is not (k2kvm6). Env.Running, when set, decides alone.
func (e Env) running(pid int, written time.Time) bool {
	if pid <= 0 {
		return false
	}
	if e.Running != nil {
		return e.Running(pid)
	}
	return harness.PIDRunningSince(pid, written)
}

func (e Env) listener(addr string) int {
	if e.Listener == nil || addr == "" {
		return 0
	}
	return e.Listener(addr)
}

// near is the nearest harness process above hug.
type near struct {
	kind string // hAgy, hPig, hClaude, hCodex, hJcode or "" (none)
	pid  int
	run  piginbox.Presence
	cc   agents.Agent // a Claude Code or Codex session: hug's record of it (ID "": hug does not know it)
}

// nearest is the first of anc that runs a harness: a jcode daemon (jcode's
// own record), a pig run (hug's PiG extension's record of its parent), or
// agy (the process hug's hook recorded for a conversation; for the
// conversation claimed, the process listening on its server).
func (e Env) nearest(anc []int, claimLS string, claimConv string) near {
	agy := map[int]bool{}
	for _, b := range agylive.All(e.AgyBase) {
		if b.AgyPID > 0 {
			agy[b.AgyPID] = true
		}
	}
	if claimConv != "" {
		// The agy that runs the conversation now decides; hug's record is
		// a hint: a resumed conversation runs in a new agy, and agy fires
		// no SessionStart then (j2ks7d).
		if b, _ := agylive.Load(e.AgyBase, claimConv); !e.recordedAbove(b, anc) {
			if p := e.listener(claimLS); p > 0 {
				agy[p] = true
			}
		}
	}
	pig := map[int]piginbox.Presence{}
	for _, r := range piginbox.Runs(e.PigDirs) {
		if r.PPID > 0 {
			pig[r.PPID] = r
		}
	}
	cc := e.ccRunning()
	claudePID, _ := strconv.Atoi(strings.TrimSpace(e.Getenv("CLAUDE_PID")))
	jc := daemonPIDs(e.JcodeHomes)
	for _, p := range anc {
		// jcode's record is current; an agy pid a binding remembers may
		// have been reused since.
		switch {
		case jc[p]:
			return near{kind: hJcode, pid: p}
		case pig[p].PID > 0:
			return near{kind: hPig, pid: p, run: pig[p]}
		case agy[p]:
			return near{kind: hAgy, pid: p}
		case cc[p].ID != "":
			return near{kind: cc[p].Harness, pid: p, cc: cc[p]}
		default:
			// An app hug does not know is an agent all the same, and the
			// first process that is any agent decides (ykxvxk): by its
			// exact name, or by CLAUDE_PID naming it, whatever it is called.
			if h := e.ccApp(p, claudePID); h != "" {
				return near{kind: h, pid: p}
			}
		}
	}
	return near{}
}

// ccRunning are the Claude Code and Codex sessions hug's hook recorded whose
// process still runs (the same process, by its start time: a reused pid is
// not), by that pid; of two records of one pid the newer wins (a session
// cleared or resumed inside the same process).
func (e Env) ccRunning() map[int]agents.Agent {
	out := map[int]agents.Agent{}
	for _, a := range agents.All(e.AgentsDir) {
		if (a.Harness != hClaude && a.Harness != hCodex) || !e.running(a.PID, a.At) {
			continue
		}
		if o, ok := out[a.PID]; !ok || a.At.After(o.At) {
			out[a.PID] = a
		}
	}
	return out
}

// recordedAbove reports whether hug's record of b's agy is an ancestor
// (anc): only then does it stand without asking who listens on the
// conversation's server.
func (e Env) recordedAbove(b agylive.Binding, anc []int) bool {
	if b.AgyPID <= 0 {
		return false
	}
	for _, p := range anc {
		if p == b.AgyPID {
			return true
		}
	}
	return false
}

// checkAgy asks b's server for its conversation, dialling as e does.
func (e Env) checkAgy(ctx context.Context, b agylive.Binding, timeout time.Duration) agylive.Liveness {
	return agylive.CheckDial(ctx, b, timeout, e.DialAgy)
}

// claim is what an agy shell's environment says.
func (e Env) agyClaim() (agylive.Binding, bool) {
	return agylive.FromEnv(e.Getenv)
}

// verifyAgy checks the conversation the shell's environment names against
// n, the agy process above hug: hug's record of the conversation's agy
// (else the listener on its server) is n, and its server answers for it
// with the token. openCall, when not nil, must hold for its open calls.
//
// sandboxFix is the fix when agy's sandbox keeps hug from its server
// (j2ks7d): hug's MCP tool first, then the same command outside it.
func (e Env) verifyAgy(n near, openCall func([]toolCall) bool, what, sandboxFix string) (agentRef, error) {
	claim, ok := e.agyClaim()
	if !ok {
		return agentRef{}, refuse("hug msg runs under Antigravity (agy pid "+strconv.Itoa(n.pid)+"), but ANTIGRAVITY_CONVERSATION_ID, ANTIGRAVITY_LS_ADDRESS and ANTIGRAVITY_CSRF_TOKEN are not all set, so hug cannot tell which conversation "+what,
			"hug msg from your Antigravity conversation's own shell (run_command)")
	}
	conv := claim.Conversation
	b, _ := agylive.Load(e.AgyBase, conv)
	agyPID := b.AgyPID
	if agyPID != n.pid {
		// The record is a hint; who listens on the server decides.
		agyPID = e.listener(claim.LSAddress)
	}
	if agyPID != n.pid {
		who := "an agy hug cannot find"
		if agyPID > 0 {
			who = "agy " + strconv.Itoa(agyPID)
		}
		return agentRef{}, refuse("ANTIGRAVITY_CONVERSATION_ID names "+conv+", which "+who+" runs, not agy "+strconv.Itoa(n.pid)+", which started this hug msg",
			"hug msg from that conversation's own shell")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if l := e.checkAgy(ctx, claim, 3*time.Second); l.Blocked {
		return agentRef{}, refuse("hug runs in Antigravity's sandbox here, which lets it reach neither agy's server ("+l.Reason+") nor hug's own data, so hug cannot verify Antigravity conversation "+conv+"; nothing was done",
			sandboxFix)
	} else if !l.Live {
		return agentRef{}, refuse("Antigravity conversation "+conv+" is not verified by its server: "+l.Reason,
			"hug msg from that conversation's own shell")
	}
	transcript := b.Transcript
	if transcript == "" && claim.AppDataDir != "" {
		transcript = filepath.Join(claim.AppDataDir, "brain", conv, ".system_generated", "logs", "transcript_full.jsonl")
	}
	if openCall != nil && !openCall(agyOpenCalls(transcript)) {
		return agentRef{}, refuse("Antigravity conversation "+conv+" is not running hug msg now (no open run_command of it does)",
			"hug msg as its own command in that conversation's shell")
	}
	folder := b.Cwd
	if folder == "" {
		folder = e.Cwd
	}
	folder = canonical(folder)
	// What hug task commands record too (sqrsna), and what hug's hook
	// would have recorded at SessionStart. The agy first: a new one
	// forgets the server it replaced, then this one's is bound.
	if b.AgyPID != n.pid {
		agylive.Seen(e.AgyBase, conv, n.pid, transcript, folder)
	}
	agylive.Bind(e.AgyBase, claim)
	return agentRef{Harness: hAgy, ID: conv, Folder: folder, Transcript: transcript, PID: n.pid}, nil
}

// verifyPig checks the pig run n is: PI_SESSION_ID (when set) is its
// session, and its session file's header says so. openCall, when not nil,
// must hold for its open calls.
func (e Env) verifyPig(n near, openCall func([]toolCall) bool) (agentRef, error) {
	r := n.run
	sid := strings.TrimSpace(e.Getenv("PI_SESSION_ID"))
	if sid != "" && r.Session != "" && sid != r.Session && r.ExtensionGone {
		// The record's session is the one the pig ran when hug's extension
		// stopped; the pig has moved on since, and only a running
		// extension records the new one (0971dm, finch's H3).
		return agentRef{}, refuse("PI_SESSION_ID names "+sid+", but hug's PiG extension stopped in this pig (pid "+strconv.Itoa(n.pid)+") while it ran session "+r.Session+", so hug cannot verify "+sid,
			pigFix(e.Getenv, "the same hug msg command again"))
	}
	if sid != "" && r.Session != "" && sid != r.Session {
		return agentRef{}, refuse("PI_SESSION_ID names "+sid+", but the pig run that started this hug msg (pig pid "+strconv.Itoa(n.pid)+") is session "+r.Session,
			"hug msg from that pig session's own bash tool")
	}
	if r.Session == "" {
		r.Session = sid
	}
	file := r.SessionFile
	if file == "" {
		if f := strings.TrimSpace(e.Getenv("PI_SESSION_FILE")); f != "" && filepath.Dir(filepath.Dir(f)) == filepath.Join(r.Dir, "sessions") {
			file = f
		}
	}
	id, cwd := pigHeader(file)
	if r.Session == "" || id != r.Session {
		return agentRef{}, refuse("hug cannot verify the pig session running this hug msg (pig pid "+strconv.Itoa(n.pid)+"): its session file does not name it",
			"hug msg from your pig session's own bash tool, with hug's PiG extension installed (hug apps install)")
	}
	if openCall != nil && !openCall(pigOpenCalls(file)) {
		return agentRef{}, refuse("PiG session "+r.Session+" is not running hug msg now (no open tool call of it does)",
			"hug msg as its own command in that session's bash tool")
	}
	if cwd == "" {
		cwd = r.Cwd
	}
	if cwd == "" {
		cwd = e.Cwd
	}
	return agentRef{Harness: hPig, ID: r.Session, Folder: canonical(cwd), Transcript: file, PID: r.PID, run: r}, nil
}

// agentMe is ref as the caller: its name is the one it chose, "" when it
// has none.
func (e Env) agentMe(ref agentRef) (me, error) {
	p, err := locate(ref.Folder)
	if err != nil {
		return me{}, refuse("cannot place "+ref.Folder+": "+err.Error(), "hug msg from a folder whose .muninn/client is readable")
	}
	name := e.nameOf(context.Background(), ref.Harness, ref.ID)
	told := ""
	if name == "" {
		// Every verified agent has a name from its first contact (je6dqa).
		if n, line, err := e.ensureName(ref); err == nil {
			name, told = n, line
		} else {
			return me{}, err
		}
	}
	e.bindPig(ref, name)
	r := ref
	m := me{named: told, Party: Party{Name: name, Session: ref.ID, Harness: ref.Harness, Folder: ref.Folder, Repo: p.Repo, Client: p.Client}, at: p, agent: &r}
	return m, nil
}

// hugUserWhy says why a pig run that started with HUG_USER=NAME is not called
// NAME ("" when it has no HUG_USER): the rules of hug msg name, or another
// session that holds the name (b0d3n7, finch cdna1t S1).
func (e Env) hugUserWhy(ref agentRef) string {
	r, ok := piginbox.RunOf(e.PigDirs, ref.ID)
	if !ok || strings.TrimSpace(r.Name) == "" {
		return ""
	}
	nick := strings.ToLower(strings.TrimSpace(r.Name))
	pre := "HUG_USER=" + strings.TrimSpace(r.Name) + " is not used as this session's name: "
	if kind, why, s := e.nameBlock(ref.Folder, nick); kind == blockUsage {
		return pre + why
	} else if kind == blockJcode {
		return pre + nick + " is the name of a live jcode session " + s.ID + inFolder(s.Folder)
	}
	if runs := e.pigRunsByUser(nick); len(runs) > 1 {
		var l []string
		for _, x := range runs {
			l = append(l, "PiG session "+x.ID+inFolder(x.Folder))
		}
		return pre + nick + " is the HUG_USER of " + strconv.Itoa(len(runs)) + " live PiG runs: " + strings.Join(l, " and ")
	}
	if h, ok := e.agentNamed(context.Background(), nick); ok && !(h.Harness == hPig && h.ID == ref.ID) {
		return pre + nick + " is the name of a live " + harnessLabel(h.Harness) + " " + h.ID + inFolder(h.Folder)
	}
	return pre + "another session holds " + nick
}

// agyOpenCalls are the calls of the newest model step in an Antigravity
// transcript while fewer results than calls follow it: agy writes the
// PLANNER_RESPONSE with its tool_calls before it runs them, and one
// GENERIC step per result after.
func agyOpenCalls(transcript string) []toolCall {
	if transcript == "" {
		return nil
	}
	b := tail(transcript)
	var calls []toolCall
	results := 0
	sc := bufio.NewScanner(bytes.NewReader(b))
	sc.Buffer(make([]byte, 0, 64<<10), tailBytes+1)
	for sc.Scan() {
		var s struct {
			Type      string `json:"type"`
			ToolCalls []struct {
				Name string         `json:"name"`
				Args map[string]any `json:"args"`
			} `json:"tool_calls"`
		}
		if json.Unmarshal(sc.Bytes(), &s) != nil {
			continue
		}
		switch {
		case s.Type == "PLANNER_RESPONSE" && len(s.ToolCalls) > 0:
			calls, results = nil, 0
			for i, c := range s.ToolCalls {
				tc := toolCall{Type: "tool_use", ID: "agy-" + strconv.Itoa(i), Name: c.Name, Input: c.Args}
				if c.Name == "call_mcp_tool" {
					server, _ := c.Args["ServerName"].(string)
					tool, _ := c.Args["ToolName"].(string)
					in, _ := c.Args["Arguments"].(map[string]any)
					tc.Name, tc.Input = "mcp__"+server+"__"+tool, in
				}
				calls = append(calls, tc)
			}
		case s.Type == "PLANNER_RESPONSE":
			calls, results = nil, 0
		case s.Type == "GENERIC":
			results++
		}
	}
	if results >= len(calls) {
		return nil
	}
	return calls
}

// pigHeader is a PiG session file's first line: {type: session, id, cwd}.
func pigHeader(file string) (id, cwd string) {
	if file == "" {
		return "", ""
	}
	f, err := os.Open(file)
	if err != nil {
		return "", ""
	}
	defer f.Close()
	line, _ := bufio.NewReader(io.LimitReader(f, 64<<10)).ReadBytes('\n')
	var h struct{ Type, ID, Cwd string }
	if json.Unmarshal(line, &h) != nil || h.Type != "session" {
		return "", ""
	}
	return h.ID, h.Cwd
}

// pigOpenCalls are the toolCalls in a PiG session file with no toolResult
// yet: pig writes the assistant message before it runs its calls.
func pigOpenCalls(file string) []toolCall {
	if file == "" {
		return nil
	}
	b := tail(file)
	var calls []toolCall
	answered := map[string]bool{}
	sc := bufio.NewScanner(bytes.NewReader(b))
	sc.Buffer(make([]byte, 0, 64<<10), tailBytes+1)
	for sc.Scan() {
		var l struct {
			Message struct {
				Role       string `json:"role"`
				ToolCallID string `json:"toolCallId"`
				Content    []struct {
					Type      string         `json:"type"`
					ID        string         `json:"id"`
					Name      string         `json:"name"`
					Arguments map[string]any `json:"arguments"`
				} `json:"content"`
			} `json:"message"`
		}
		if json.Unmarshal(sc.Bytes(), &l) != nil {
			continue
		}
		switch l.Message.Role {
		case "assistant":
			for _, c := range l.Message.Content {
				if c.Type == "toolCall" && c.ID != "" {
					calls = append(calls, toolCall{Type: "tool_use", ID: c.ID, Name: c.Name, Input: c.Arguments})
				}
			}
		case "toolResult":
			answered[l.Message.ToolCallID] = true
		}
	}
	var open []toolCall
	for _, c := range calls {
		if !answered[c.ID] {
			open = append(open, c)
		}
	}
	return open
}

// runs is a test for open calls that run a command containing one of
// needles.
func runs(needles ...string) func([]toolCall) bool {
	return func(calls []toolCall) bool {
		for _, c := range calls {
			if anyString(c.Input, func(s string) bool {
				for _, n := range needles {
					if strings.Contains(s, n) {
						return true
					}
				}
				return false
			}) {
				return true
			}
		}
		return false
	}
}

// agentLive reports whether a's holder runs: agy's process and its
// server's answer (when hug knows the server); a pig run hug's extension
// says is there.
func (e Env) agentLive(ctx context.Context, a agents.Agent) bool {
	switch a.Harness {
	case hAgy:
		// hug's record of the agy that runs it now, which its hook and
		// hug msg keep current: a resumed conversation runs in a new agy
		// (j2ks7d); else the agy it was named in.
		b, ok := agylive.Load(e.AgyBase, a.ID)
		pid, at := a.PID, a.At
		if ok && b.AgyPID > 0 {
			pid, at = b.AgyPID, b.Updated
		}
		if !e.running(pid, at) {
			return false
		}
		if !ok || !b.Bound() {
			return true // no hug command run yet in this agy (at its start, or resumed): its agy runs
		}
		return e.checkAgy(ctx, b, 2*time.Second).Live
	case hPig:
		_, ok := piginbox.RunOf(e.PigDirs, a.ID)
		return ok
	case hClaude, hCodex:
		return e.running(a.PID, a.At)
	}
	return false
}

// liveJcode is a live jcode session called name, if any.
func (e Env) liveJcode(name string) (session, bool) {
	for _, s := range named(e.JcodeHomes, name) {
		if s.live() {
			return s, true
		}
	}
	return session{}, false
}

// free is the first of NAME2..NAME99 no live agent or jcode session
// holds, "" when none is.
func (e Env) free(name string, self agentRef) string {
	for i := 2; i <= 99; i++ {
		n := name + strconv.Itoa(i)
		if len(n) > 24 {
			n = name[:24-len(strconv.Itoa(i))] + strconv.Itoa(i)
		}
		if _, ok := e.liveJcode(n); ok {
			continue
		}
		if h, ok := e.agentNamed(context.Background(), n); ok && !(h.Harness == self.Harness && h.ID == self.ID) && e.agentLive(context.Background(), h) {
			continue
		}
		return n
	}
	return ""
}

func freeFix(n string) string {
	if n == "" {
		return "hug msg name NICK (another name: hug msg who shows the ones in use)"
	}
	return "hug msg name " + n
}

// peopleOn are the short names and aliases of hug.toml [people] on the
// board of the repository at gitdir.
func peopleOn(gitdir string) map[string]bool {
	out := map[string]bool{}
	if gitdir == "" {
		return out
	}
	for _, r := range []string{"refs/heads/hug/tasks", "refs/remotes/origin/hug/tasks"} {
		if b, err := gitDir(gitdir, nil, nil, "cat-file", "blob", r+":"+task.ConfigName); err == nil {
			for _, p := range task.ParsePeople([]byte(b)) {
				out[strings.ToLower(p.Short)] = true
				for _, a := range p.Alias {
					out[strings.ToLower(a)] = true
				}
			}
			break
		}
	}
	return out
}

// name is hug msg name NICK for caller c.
func (e Env) name(c me, nick string) (Reply, error) {
	nick = strings.TrimSpace(nick)
	if c.agent == nil {
		if c.Harness == hJcode {
			if strings.EqualFold(nick, c.Name) {
				return Reply{"name": c.Name, "harness": c.Harness, "session": c.Session, "message": "you are " + c.Name + ": jcode names its sessions", "next": "hug msg who"}, nil
			}
			return nil, refuse("you are "+c.Name+" ("+c.Session+"): jcode names its sessions, so hug msg name cannot rename a jcode session; nothing changed", "hug msg who")
		}
		return nil, refuse("you are "+c.Name+" at a terminal: a person's name is the OS user; hug msg name names an Antigravity or PiG agent", "hug msg who")
	}
	return e.nameAgent(*c.agent, nick)
}

const (
	blockNone  = iota
	blockUsage // not a name an agent may have: invalid, an address word, a person
	blockJcode // the name of a live jcode session
)

// nameBlock says whether an agent working in folder may be called nick: the
// rules of hug msg name, in ONE place, for a name an agent asks for (nameAgent)
// and for the one its HUG_USER gives it (pigByUser), so the two cannot drift
// (cdna1t, finch M1). kind is blockNone when the name is grantable; why is
// the usage problem, or the live jcode session's id.
func (e Env) nameBlock(folder, nick string) (kind int, why string, s session) {
	switch {
	case !agents.ValidName(nick):
		return blockUsage, strconv.Quote(nick) + " is not a name: 2 to 24 of a-z and 0-9", session{}
	case agents.ReservedWhy(nick) != "":
		return blockUsage, agents.ReservedWhy(nick), session{}
	case nick == "board" || nick == "coordinator":
		return blockUsage, nick + " is part of an address (board@coordinator), not a name", session{}
	}
	if p, err := locate(folder); err == nil && peopleOn(p.GitDir)[nick] {
		return blockUsage, nick + " is a person on this board (hug.toml [people]); an agent takes a name of its own", session{}
	}
	if js, ok := e.liveJcode(nick); ok {
		return blockJcode, js.ID, js
	}
	return blockNone, "", session{}
}

// nameAgent gives ref the name nick, machine-wide, unless another live
// agent or a live jcode session holds it.
func (e Env) nameAgent(ref agentRef, nick string) (Reply, error) {
	shape := "hug msg name NICK (2 to 24 of a-z and 0-9, e.g. owl)"
	if why := agents.ReservedWhy(nick); why != "" {
		// An app's or a model's name is every session's: the fix names the
		// one hug would give this session (je6dqa R7).
		fix := freeFix(e.pickPreview(ref))
		if cur, had := agents.Of(e.AgentsDir, ref.Harness, ref.ID); had {
			fix = "hug msg who (you stay " + cur.Name + ")"
		}
		return nil, refuse(why+"; nothing changed", fix)
	}
	switch kind, why, _ := e.nameBlock(ref.Folder, nick); kind {
	case blockUsage:
		return nil, usage(why, shape)
	}
	release, err := agents.Lock(e.AgentsDir)
	if err != nil {
		return nil, refuse("cannot lock hug's agent names: "+err.Error(), "hug msg name "+nick)
	}
	defer release()
	cur, had := agents.Of(e.AgentsDir, ref.Harness, ref.ID)
	if had && cur.Name == nick {
		return Reply{"name": nick, "was": nick, "harness": ref.Harness, "session": ref.ID, "message": "you are " + nick + " already", "next": "hug msg who"}, nil
	}
	if s, ok := e.liveJcode(nick); ok {
		return nil, refuse(nick+" is the name of a live jcode session "+s.ID+inFolder(s.Folder)+"; nothing changed", freeFix(e.free(nick, ref)))
	}
	replaced := ""
	if h, ok := e.agentNamed(context.Background(), nick); ok && !(h.Harness == ref.Harness && h.ID == ref.ID) {
		if e.agentLive(context.Background(), h) {
			return nil, refuse(nick+" is the name of a live "+harnessLabel(h.Harness)+" "+h.ID+" (in "+h.Folder+", since "+h.At.UTC().Format(time.RFC3339)+"); nothing changed", freeFix(e.free(nick, ref)))
		}
		replaced = harnessLabel(h.Harness) + " " + h.ID
	}
	if err := e.saveName(ref, cur, had, nick, false); err != nil {
		return nil, err
	}
	msg := "you are " + nick + " now: agents reach you with hug msg send " + nick + ` "text"`
	if had {
		msg += " (you were " + cur.Name + ")"
	}
	if replaced != "" {
		msg += "; " + nick + " was the name of " + replaced + ", which has ended"
	}
	return Reply{"name": nick, "was": cur.Name, "harness": ref.Harness, "session": ref.ID, "message": msg, "next": "hug msg who"}, nil
}

// bindPig binds a PiG session's name to its run, so what hug task delivers to
// the name reaches it: the hook names a session before the extension
// registers the run (je6dqa), and the first contact that finds both does it.
func (e Env) bindPig(ref agentRef, name string) {
	if ref.Harness == hPig && ref.run.PID > 0 && name != "" && !strings.EqualFold(ref.run.Name, name) {
		piginbox.Name(ref.run, ref.run.Name, name)
	}
}

// teamConfig is the board's naming state hug team run reads: its data dir is
// the parent of the agents dir.
func (e Env) teamConfig(folder string) team.Config {
	return team.Config{DataDir: filepath.Dir(e.AgentsDir), Cwd: folder, WhoNames: e.heldBySessions, Now: e.Now}
}

// givenHeld is how long a name hug gave stays held with no live run: the PiG
// hook names a session before its extension registers the run (je6dqa).
const givenHeld = 15 * time.Minute

// heldBySessions are the names of live sessions, and of those hug gave a
// moment ago whose run has not registered yet.
func (e Env) heldBySessions() []string {
	out := e.LiveNames()
	now := time.Now()
	if e.Now != nil {
		now = e.Now()
	}
	for _, a := range agents.All(e.AgentsDir) {
		if a.Given && now.Sub(a.At) < givenHeld && !slices.Contains(out, a.Name) {
			out = append(out, a.Name)
		}
	}
	return out
}

// pickPreview is the name hug would give ref now ("" when none is free).
func (e Env) pickPreview(ref agentRef) string {
	n, _ := e.teamConfig(ref.Folder).PickForSession(ref.ID, nil)
	return n
}

// ensureName gives agent ref a name at its first contact (je6dqa): its
// HUG_USER when that is a name it may have, else the pick from hug's list
// (the shared one hug team run uses), saved under the agents lock so two
// sessions never get one name. The second result is the line that tells it,
// with the rename fix; "" when it already had one.
func (e Env) ensureName(ref agentRef) (string, string, error) {
	release, err := agents.Lock(e.AgentsDir)
	if err != nil {
		return "", "", refuse("cannot lock hug's agent names: "+err.Error(), "hug msg who")
	}
	defer release()
	if cur, had := agents.Of(e.AgentsDir, ref.Harness, ref.ID); had {
		return cur.Name, "", nil // a name never changes under a session
	}
	why := ""
	if ref.Harness == hPig {
		if r, ok := piginbox.RunOf(e.PigDirs, ref.ID); ok && strings.TrimSpace(r.Name) != "" {
			nick := strings.ToLower(strings.TrimSpace(r.Name))
			if why = e.hugUserWhy(ref); why == "" {
				if kind, _, _ := e.nameBlock(ref.Folder, nick); kind == blockNone {
					if err := e.saveName(ref, agents.Agent{}, false, nick, false); err != nil {
						return "", "", err
					}
					return nick, "", nil
				}
				why = "HUG_USER=" + nick + " is not a name this session may have"
			}
		}
	}
	if ref.Harness == hClaude || ref.Harness == hCodex {
		// A name a person gave the session with HUG_USER, when it may have it.
		if nick := strings.ToLower(strings.TrimSpace(e.Getenv("HUG_USER"))); nick != "" {
			if kind, w, _ := e.nameBlock(ref.Folder, nick); kind == blockUsage {
				why = "HUG_USER=" + nick + " is not used: " + w
			} else if kind == blockJcode {
				why = "HUG_USER=" + nick + " is not used: " + nick + " is the name of a live jcode session " + w
			} else if h, ok := e.agentNamed(context.Background(), nick); ok && e.agentLive(context.Background(), h) {
				why = "HUG_USER=" + nick + " is not used: " + nick + " is the name of a live " + harnessLabel(h.Harness) + " " + h.ID + inFolder(h.Folder)
			} else {
				if err := e.saveName(ref, agents.Agent{}, false, nick, false); err != nil {
					return "", "", err
				}
				return nick, "", nil
			}
		}
	}
	nick, err := e.teamConfig(ref.Folder).PickForSession(ref.ID, nil)
	if err != nil {
		return "", "", refuse("every name hug has is held by a live session: "+err.Error(), "hug msg name NICK")
	}
	if err := e.saveName(ref, agents.Agent{}, false, nick, true); err != nil {
		return "", "", err
	}
	line := "hug named you " + nick + ": agents reach you with hug msg send " + nick + `. rename: hug msg name NICK`
	if why != "" {
		line += " (" + why + ")"
	}
	return nick, line, nil
}

// CoordinatorOf is the coordinator of the board of the repository at folder,
// "" when it has none (q5fc65).
func CoordinatorOf(folder string) string {
	p, err := locate(canonical(folder))
	if err != nil {
		return ""
	}
	return coordinatorOf(p.GitDir)
}

// EnsureAgentName is ensureName for the hook of conversation or session id:
// the name, and the line that tells it ("" when it had one).
func (e Env) EnsureAgentName(harnessName, id, cwd string) (string, string, error) {
	ref, err := e.agentRefOf(harnessName, id, cwd)
	if err != nil {
		return "", "", err
	}
	return e.ensureName(ref)
}

// saveName writes nick as ref's name, in place of cur's when it had one, and
// binds it where hug task deliveries find the agent (sqrsna, 1n8qd7). The
// caller holds the agents lock. given is true when hug picked the name.
func (e Env) saveName(ref agentRef, cur agents.Agent, had bool, nick string, given bool) error {
	if had {
		agents.Remove(e.AgentsDir, cur.Name)
	}
	now := time.Now().UTC()
	if e.Now != nil {
		now = e.Now().UTC()
	}
	if err := agents.Save(e.AgentsDir, agents.Agent{Name: nick, Harness: ref.Harness, ID: ref.ID, Folder: ref.Folder, PID: ref.PID, Transcript: ref.Transcript, At: now, Given: given}); err != nil {
		return refuse("cannot write hug's agent names: "+err.Error(), "hug msg name "+nick)
	}
	switch ref.Harness {
	case hAgy:
		agylive.Rename(e.AgyBase, ref.ID, cur.Name, nick)
	case hPig:
		if ref.run.PID > 0 {
			piginbox.Name(ref.run, cur.Name, nick)
		}
	}
	return nil
}

// agentParty is the agent called name as an addressee.
func agentParty(a agents.Agent, addr string) (Party, place, error) {
	p, err := locate(a.Folder)
	return Party{Address: addr, Name: a.Name, Session: a.ID, Harness: a.Harness, Folder: a.Folder, Repo: p.Repo, Client: p.Client}, p, err
}

// pushText is a message as a live session gets it.
func pushText(m Message) string {
	from := m.From.Name
	if from == "" {
		from = m.From.Session
	}
	return "hug msg from " + from + " (" + m.From.Harness + ", " + m.From.Folder + ") [" + m.ID + "]:\n" + m.Text +
		"\nreply: hug msg reply " + m.ID + ` "text"` + " (hug msg read " + m.ID + " marks it read)"
}

// noServerPrefix starts the reason of a push to an Antigravity conversation
// whose server hug does not know: agy hands the server's address and token
// only to the shells it starts (8bmevh), so after a restart hug cannot learn
// them. The message is filed and reaches the conversation at its next turn
// (DeliverAgy).
const noServerPrefix = "hug does not know the server of Antigravity conversation "

// agyNextTurnFix is the sender's fix line, and what the addressee does to
// be pushed to live again.
const agyNextTurnFix = "hug msg sent (shows when it was read); for live pushes again its conversation runs one hug command, e.g. hug msg inbox, in its shell with BypassSandbox: true (agy's sandbox blocks hug from writing ~/.hug)"

// waitingPath is the receipt of a message whose push to an Antigravity
// conversation failed because hug cannot know its server: the only kind
// the conversation's next turn hands over (DeliverAgy).
func waitingPath(id string, to Party) string {
	if to.Session == "" && to.Harness == hTeam {
		return "receipt/" + id + "/waiting-team-" + safe(to.Name) + ".json"
	}
	return "receipt/" + id + "/waiting-" + safe(to.Session) + ".json"
}

// markWaiting files the waiting receipt of m, after its push failed.
func (e Env) markWaiting(sk *sink, o Office, m Message) error {
	b, _ := json.MarshalIndent(Receipt{ID: m.ID, At: e.Now().UTC().Format(time.RFC3339), Kind: "waiting", Reader: m.To}, "", "  ")
	return sk.add(o, "hug msg waiting "+m.ID+" for "+m.To.Name+"'s next turn", map[string][]byte{waitingPath(m.ID, m.To): append(b, '\n')})
}

// DeliverAgy hands Antigravity conversation conv (folder: where hug's hook
// saw it) the messages whose push failed for want of its server, at its
// next turn: each once, however many hooks run at once. The delivered
// receipt is the claim: a post office never rewrites a file, so of two
// hooks one files it and the other is refused and skips the message.
// Unread stays unread until hug msg read. The texts are what a push would
// have said. When a later claim fails with a real error, the texts of the
// earlier claims are returned with it: they are already delivered.
func (e Env) DeliverAgy(conv, folder string) ([]string, error) {
	p, err := locate(canonical(folder))
	if err != nil {
		return nil, err
	}
	c := me{Party: Party{Session: conv, Harness: hAgy, Folder: canonical(folder), Repo: p.Repo, Client: p.Client}, at: p}
	// What is waiting is found by receipt names alone (one listing per
	// office, no message body): a waiting receipt of this conversation, no
	// read or delivered receipt of it. Only those messages are loaded, and
	// each is checked to be addressed to conv before it is claimed. Nothing
	// waiting: nothing more is read, whatever the history's size.
	key := safe(conv)
	type cand struct {
		m Message
		o Office
	}
	var cands []cand
	for _, o := range e.offices(c.at) {
		waiting, closed := map[string]bool{}, map[string]bool{}
		for _, rp := range o.list("receipt") {
			parts := strings.Split(rp, "/")
			if len(parts) != 3 {
				continue
			}
			switch parts[2] {
			case "waiting-" + key + ".json":
				waiting[parts[1]] = true
			case "read-" + key + ".json", "delivered-" + key + ".json":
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
			if json.Unmarshal(body, &m) != nil || m.ID != id || m.To.Harness != hAgy || m.To.Session != conv {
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
		path := deliveredPath(m.ID, m.To)
		b, _ := json.MarshalIndent(Receipt{ID: m.ID, At: e.Now().UTC().Format(time.RFC3339), Kind: "delivered", Reader: m.To}, "", "  ")
		add := Office.add
		if e.addReceipt != nil {
			add = e.addReceipt
		}
		if err := add(o, "hug msg delivered "+m.ID+" to "+m.To.Name+" at its next turn", map[string][]byte{path: append(b, '\n')}); err != nil {
			if _, taken := o.read(path); taken == nil {
				continue // another hook claimed it first
			}
			return out, err
		}
		out = append(out, pushText(m))
	}
	return out, nil
}

// push hands m to its addressee's live session now: an Antigravity
// conversation through its server (agentapi, to that conversation id
// only), a PiG session through hug's extension in that run, a jcode
// session through its own daemon (1n8qd7). tried is false for a person at
// a terminal, who reads with hug msg inbox.
func (e Env) push(m Message) (tried, ok bool, via, reason string) {
	to := m.To
	switch to.Harness {
	case hAgy:
		b, found := agylive.Load(e.AgyBase, to.Session)
		if !found || !b.Bound() {
			return true, false, "", noServerPrefix + to.Session + " (no hug command has run in its shell since it started or restarted)"
		}
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		l := e.checkAgy(ctx, b, 3*time.Second)
		if !l.Live {
			return true, false, "", l.Reason
		}
		if err := agylive.Send(ctx, b, "hug msg", pushText(m)); err != nil {
			return true, false, "", err.Error()
		}
		return true, true, "Antigravity LS at " + b.LSAddress + " (" + l.RunState + ")", ""
	case hPig:
		r, found := piginbox.RunOf(e.PigDirs, to.Session)
		if !found {
			return true, false, "", "no live pig run has PiG session " + to.Session
		}
		_, via, reason := piginbox.DeliverTo(r, to.Name, "msg-"+m.ID, pushText(m), m, 5*time.Second)
		return true, reason == "", via, reason
	case hJcode:
		s, found := findSession(e.JcodeHomes, to.Session)
		if !found {
			return true, false, "", "no jcode home here has session " + to.Session
		}
		// Only a live session is pushed to (85a5ht): a closed one, or one
		// whose daemon is gone, waits for its name's next session.
		if !s.live() {
			why := "its session " + s.ID + " is closed"
			if s.Status != "Closed" {
				why = "its session " + s.ID + " is owned by jcode daemon " + strconv.Itoa(s.Owner) + ", which is not running"
			}
			return true, false, "", why + "; it waits for " + to.Name + "'s next session"
		}
		getenv := e.Getenv
		if getenv == nil {
			getenv = func(string) string { return "" }
		}
		d, err := harness.Push(harness.Session{ID: s.ID, Home: s.Home}, getenv, pushText(m))
		if err != nil {
			return true, false, "", err.Error()
		}
		return true, d.OK, d.Via, d.Reason
	}
	return false, false, "", ""
}

// whoAgents are the live Antigravity and PiG agents c can reach, named
// or not; their servers are asked at once, so who stays fast.
func (e Env) whoAgents(c me) []Reply {
	type cand struct {
		a       agents.Agent
		unnamed bool
	}
	var cs []cand
	seen := map[string]bool{}
	for _, a := range agents.All(e.AgentsDir) {
		seen[a.Harness+" "+a.ID] = true
		cs = append(cs, cand{a: a})
	}
	for _, b := range agylive.All(e.AgyBase) {
		if b.AgyPID > 0 && !seen[hAgy+" "+b.Conversation] && e.running(b.AgyPID, b.Updated) {
			seen[hAgy+" "+b.Conversation] = true
			cs = append(cs, cand{a: agents.Agent{Harness: hAgy, ID: b.Conversation, Folder: b.Cwd, PID: b.AgyPID}, unnamed: true})
		}
	}
	for _, r := range piginbox.Runs(e.PigDirs) {
		if r.Session != "" && !seen[hPig+" "+r.Session] {
			seen[hPig+" "+r.Session] = true
			// The name HUG_USER gave it, when no live agent holds it
			// (cdna1t): its run record is the truth while it runs.
			if a, ok := e.pigByUser(r.Name); ok && a.ID == r.Session {
				cs = append(cs, cand{a: a})
				continue
			}
			cs = append(cs, cand{a: agents.Agent{Harness: hPig, ID: r.Session, Folder: r.Cwd, PID: r.PID}, unnamed: true})
		}
	}
	live := make([]bool, len(cs))
	var wg sync.WaitGroup
	for i, x := range cs {
		if x.a.Harness == c.Harness && x.a.ID == c.Session {
			continue
		}
		wg.Add(1)
		go func(i int, a agents.Agent) {
			defer wg.Done()
			ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
			defer cancel()
			live[i] = e.agentLive(ctx, a)
		}(i, x.a)
	}
	wg.Wait()
	var out []Reply
	for i, x := range cs {
		if !live[i] || x.a.Folder == "" {
			continue
		}
		pt, p, err := agentParty(x.a, "")
		if err != nil {
			continue
		}
		o, ok := e.officeFor(c.at, p)
		if !ok {
			continue
		}
		r := Reply{"name": pt.Name, "harness": pt.Harness, "session": pt.Session, "folder": pt.Folder, "repo": pt.Repo, "client": pt.Client, "office": string(o.Level)}
		if x.unnamed {
			r["name"] = "-"
			r["unnamed"] = "not reachable until it runs hug msg name NICK"
		}
		out = append(out, r)
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i]["name"].(string) < out[j]["name"].(string) })
	return out
}

// AgentCaller is the Antigravity conversation or PiG session running a
// hug task command (cli.Agents, grw097): over MCP (tool set), the one
// whose open call is tool with args; from a shell, the nearest harness
// above hug and the conversation its environment names, verified by its
// server. ok is false for jcode or a terminal. An agent hug cannot verify
// is an error, never the person or the model (j2ks7d, crab ruling F5): an
// agy or pig above hug mcp with no such open call, a claim that fails, or
// an agent's variables with no agent above hug.
func (e Env) AgentCaller(tool string, args map[string]any) (harnessName, id, name string, ok bool, err error) {
	anc := e.ancestors(e.PID)
	var ref agentRef
	if tool != "" {
		n, refs := e.mcpAgents(anc, tool, args)
		switch {
		case len(refs) == 1:
			ref = refs[0]
		case n.kind == hAgy || n.kind == hPig:
			return "", "", "", false, refuse("hug cannot verify which "+harnessLabel(n.kind)+" makes this "+tool+" call ("+strconv.Itoa(len(refs))+" of the "+map[string]string{hAgy: "agy", hPig: "pig"}[n.kind]+" that runs this hug mcp, pid "+strconv.Itoa(n.pid)+", have it open); nothing was done",
				tool+" again, as its own call in your conversation")
		default:
			return "", "", "", false, nil
		}
	} else {
		claim, _ := e.agyClaim()
		n := e.nearest(anc, claim.LSAddress, claim.Conversation)
		switch n.kind {
		case hAgy:
			ref, err = e.verifyAgy(n, nil, "runs hug", taskAgentFix)
		case hPig:
			ref, err = e.verifyPig(n, nil)
		case hClaude, hCodex:
			ref, err = e.verifyCC(n)
		case hJcode:
			return "", "", "", false, nil
		default:
			if h := e.ccUnknown(strings.TrimSpace(e.Getenv("JCODE_SESSION_ID")) == ""); h != "" {
				return "", "", "", false, refuseCCUnknown(h)
			}
			if v := agentMarker(e.Getenv); v != "" {
				return "", "", "", false, refuse("this hug command runs with "+v+" (an Antigravity or PiG agent's shell), but no agy or pig that hug can verify started it, so hug cannot tell who runs it; nothing was done", taskAgentFix)
			}
			return "", "", "", false, nil
		}
		if err != nil {
			return "", "", "", false, err
		}
	}
	name = e.nameOf(context.Background(), ref.Harness, ref.ID)
	if name == "" {
		if name, _, err = e.ensureName(ref); err != nil {
			return "", "", "", false, err
		}
	}
	e.bindPig(ref, name)
	return ref.Harness, ref.ID, name, true, nil
}

// taskAgentFix is the fix when hug task cannot verify the agent running
// it: hug's MCP tools, which run outside agy's sandbox, first.
const taskAgentFix = "task_take or task_update (hug's MCP tools, which run outside agy's sandbox); or the same hug task command again from your conversation's own shell (in agy's sandbox with BypassSandbox: true)"

// agentRefOf builds the ref of conversation or session id from what hug
// recorded of it (the hook's binding, the pig run), as NameAgent and
// EnsureAgentName need it.
func (e Env) agentRefOf(harnessName, id, folder string) (agentRef, error) {
	ref := agentRef{Harness: harnessName, ID: id}
	switch harnessName {
	case hAgy:
		b, _ := agylive.Load(e.AgyBase, id)
		ref.PID, ref.Transcript, ref.Folder = b.AgyPID, b.Transcript, b.Cwd
	case hPig:
		r, ok := piginbox.RunOf(e.PigDirs, id)
		if !ok {
			if folder != "" {
				// The hook runs before the extension registers the run: the
				// session is named by its id and folder alone (je6dqa).
				return agentRef{Harness: hPig, ID: id, Folder: canonical(folder)}, nil
			}
			return agentRef{}, refuse("no live pig run has PiG session "+id, "hug msg who")
		}
		ref.run, ref.PID, ref.Folder, ref.Transcript = r, r.PID, r.Cwd, r.SessionFile
		if _, cwd := pigHeader(r.SessionFile); cwd != "" {
			ref.Folder = cwd
		}
	case hClaude, hCodex:
		a, ok := agents.Of(e.AgentsDir, harnessName, id)
		if !ok {
			return agentRef{}, refuse("hug has no record of "+ccApps[harnessName]+" session "+id, "hug mem install "+harnessName+" (its hook registers the session at its next prompt)")
		}
		ref.PID, ref.Folder = a.PID, a.Folder
	default:
		return agentRef{}, refuse("hug names Antigravity, PiG, Claude Code and Codex agents, not "+harnessName, "hug msg who")
	}
	if ref.Folder == "" {
		ref.Folder = e.Cwd
	}
	ref.Folder = canonical(ref.Folder)
	return ref, nil
}

// NameAgent gives the Antigravity conversation or PiG session id the
// name nick, as hug msg name does: for hug task take --as NAME and for a
// HUG_USER set when the agent starts. A refusal is an *Error.
func (e Env) NameAgent(harnessName, id, nick string) (Reply, error) {
	// hug task take --as NAME says who writes, not who the session is
	// (7e3zv3): a name the session has by its own start (HUG_USER of hug
	// team run) or by hug msg name stands; only hug msg name changes it. A
	// name hug picked may still be replaced by --as (grw097, ruling a).
	// No record yet means the name is the run record's (HUG_USER at start).
	cur, had := agents.Of(e.AgentsDir, harnessName, id)
	if !had {
		cur.Name = e.nameOf(context.Background(), harnessName, id)
	}
	if cur.Name != "" && !cur.Given && !strings.EqualFold(cur.Name, nick) {
		return Reply{"name": cur.Name, "was": cur.Name, "harness": harnessName, "session": id, "message": "you stay " + cur.Name + ": a name the session has changes only with hug msg name; " + nick + " is who writes", "next": "hug msg who"}, nil
	}
	return e.NameAgentIn(harnessName, id, nick, "")
}

// NameAgentIn is NameAgent for a hook that knows the session's folder before
// the PiG extension registered the run.
func (e Env) NameAgentIn(harnessName, id, nick, cwd string) (Reply, error) {
	ref, err := e.agentRefOf(harnessName, id, cwd)
	if err != nil {
		return nil, err
	}
	return e.nameAgent(ref, strings.ToLower(strings.TrimSpace(nick)))
}

// agentNamed is the agent called name: hug's record of it (agents/NAME.json)
// while that session runs; else the live pig run whose HUG_USER is name
// (pigByUser, cdna1t: a fresh session whose naming at its first message
// lost the race with its run record, beside a record of the name's ended
// session); else the record, not live, as it is.
func (e Env) agentNamed(ctx context.Context, name string) (agents.Agent, bool) {
	a, ok := agents.Load(e.AgentsDir, name)
	if ok && e.agentLive(ctx, a) {
		return a, true
	}
	if p, found := e.pigByUser(name); found {
		return p, true
	}
	return a, ok
}

// pigByUser is the one live pig run started with HUG_USER=name (its run
// record's name) whose session has no other name in hug's records. Two
// such runs are no answer: hug never guesses.
func (e Env) pigByUser(name string) (agents.Agent, bool) {
	found := e.pigRunsByUser(name)
	if len(found) != 1 {
		return agents.Agent{}, false
	}
	return found[0], true
}

// pigRunsByUser are the live pig runs started with HUG_USER=name (the run
// record's name) that may be that name: whose session has no other name in
// hug's records, and for which hug msg name name would be granted (nameBlock:
// not a live jcode session's name, not an address word, not a person on the
// run's board). A run that fails it stays unnamed, as before HUG_USER counted.
func (e Env) pigRunsByUser(name string) []agents.Agent {
	name = strings.ToLower(strings.TrimSpace(name))
	if !agents.ValidName(name) {
		return nil
	}
	var found []agents.Agent
	for _, r := range piginbox.Runs(e.PigDirs) {
		if r.Session == "" || strings.ToLower(strings.TrimSpace(r.Name)) != name {
			continue
		}
		if a, ok := agents.Of(e.AgentsDir, hPig, r.Session); ok && a.Name != name {
			continue
		}
		folder := r.Cwd
		if _, cwd := pigHeader(r.SessionFile); cwd != "" {
			folder = cwd
		}
		folder = canonical(folder)
		if kind, _, _ := e.nameBlock(folder, name); kind != blockNone {
			continue
		}
		found = append(found, agents.Agent{Name: name, Harness: hPig, ID: r.Session, Folder: folder, PID: r.PID, Transcript: r.SessionFile, At: r.Started})
	}
	return found
}

// nameOf is the name agent id of harnessName goes by: the one it chose
// (hug's record), else for a pig run the HUG_USER it started with, when
// that name is its (agentNamed).
func (e Env) nameOf(ctx context.Context, harnessName, id string) string {
	if a, ok := agents.Of(e.AgentsDir, harnessName, id); ok {
		return a.Name
	}
	if harnessName != hPig {
		return ""
	}
	r, ok := piginbox.RunOf(e.PigDirs, id)
	if !ok || r.Name == "" {
		return ""
	}
	if a, ok := e.agentNamed(ctx, strings.ToLower(strings.TrimSpace(r.Name))); ok && a.Harness == hPig && a.ID == id {
		return a.Name
	}
	return ""
}

// AgentName is the name the agent id of harnessName chose, "" for none.
func (e Env) AgentName(harnessName, id string) string {
	return e.nameOf(context.Background(), harnessName, id)
}

// mcpAgents are the agents of the nearest agy or pig above hug mcp whose
// open call is tool with args, and n that harness. A resumed Antigravity
// conversation runs in a new agy: hug's hook records it at the
// PreInvocation that precedes the call (j2ks7d).
func (e Env) mcpAgents(anc []int, tool string, args map[string]any) (near, []agentRef) {
	n := e.nearest(anc, "", "")
	var out []agentRef
	hour := time.Now().Add(-time.Hour)
	switch n.kind {
	case hAgy:
		for _, b := range agylive.All(e.AgyBase) {
			if b.AgyPID != n.pid || b.Transcript == "" {
				continue
			}
			if fi, err := os.Stat(b.Transcript); err != nil || fi.ModTime().Before(hour) {
				continue
			}
			if callsTool(agyOpenCalls(b.Transcript), tool, args) {
				out = append(out, agentRef{Harness: hAgy, ID: b.Conversation, Folder: canonical(b.Cwd), Transcript: b.Transcript, PID: b.AgyPID})
			}
		}
	case hPig:
		r := n.run
		if id, cwd := pigHeader(r.SessionFile); id != "" && id == r.Session && callsTool(pigOpenCalls(r.SessionFile), tool, args) {
			if cwd == "" {
				cwd = r.Cwd
			}
			out = append(out, agentRef{Harness: hPig, ID: r.Session, Folder: canonical(cwd), Transcript: r.SessionFile, PID: r.PID, run: r})
		}
	}
	return n, out
}
