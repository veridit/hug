// Package msg is hug msg (4j18k7, design btk63z): messages between agent
// sessions on one machine, filed in local git post offices that are never
// pushed. Phase 1: send, inbox, read, reply and who, within one client.
package msg

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/veridit/hug/huginn/piginbox"
	"github.com/veridit/hug/internal/fresh"
	"github.com/veridit/hug/internal/shellquote"

	"github.com/veridit/hug/huginn/agents"
	"github.com/veridit/hug/huginn/internal/harness"
	"github.com/veridit/hug/huginn/internal/id"
	"github.com/veridit/hug/huginn/internal/task"
	"github.com/veridit/hug/huginn/internal/textin"
)

// Env is where hug msg runs: the folders and processes it may look at.
type Env struct {
	Home       string              // the user's home: the global post office is Home/.hug/messages
	JcodeHomes []string            // the jcode homes whose sessions send and receive
	Getenv     func(string) string // the process environment (JCODE_SESSION_ID, USER)
	Cwd        string              // the process's folder (CLI)
	In         io.Reader           // stdin, read only for a text given as "-" (m1t7je)
	PID        int                 // this process: hug msg's, or hug mcp's
	ParentPID  func(int) int       // a process's parent, 0 when unknown
	// ProcName is a process's executable name, without its folder ("claude",
	// "codex"), "" when unknown: hug msg and the hook tell a Claude Code or
	// Codex process by it (ykxvxk).
	ProcName func(int) string
	Now      func() time.Time
	// Antigravity and PiG agents (grw097). AgentsDir keeps the names they
	// chose (<hug data dir>/agents); AgyBase is hug's Antigravity state
	// (agylive bindings); PigDirs are the PiG agent folders (piginbox).
	AgentsDir string
	AgyBase   string
	// WakeFile is the machine-local list of pending wakes (qsv5yk):
	// <hug data dir>/wakes.json.
	WakeFile string
	// FreshDir is <hug data dir>/team/fresh: when hug team run picked a
	// member's name (az7zxy), so that the name's earlier messages stay out.
	FreshDir string
	PigDirs  []string
	// Running reports whether a process runs (agy's, pig's); Listener is
	// the pid listening on an Antigravity server's host:port, 0 when
	// unknown (lsof: only for a conversation hug's hook has not seen).
	Running  func(int) bool
	Listener func(addr string) int
	// DialAgy dials an Antigravity server (nil: a plain TCP dial). Tests
	// make it fail as agy's sandbox does (j2ks7d).
	DialAgy func(ctx context.Context, network, addr string) (net.Conn, error)
	// Test seams (8bmevh): afterFile runs between a send filing its message
	// and pushing it; addReceipt replaces the post office's add for the
	// delivered receipt of DeliverAgy.
	afterFile   func()
	beforeClaim func() error // test seam (qsv5yk): a wake's claim that fails for a passing reason
	onList      func()       // test seam (h98fb0): DeliverTeam reads an office
	addReceipt  func(o Office, subject string, files map[string][]byte) error
}

// Party is one end of a message, as hug verified it: a jcode session (its
// id, name, real folder and daemon) or a person at a terminal (the OS user
// and the folder hug ran in). Never a name a caller passed.
type Party struct {
	Address string `json:"address,omitempty"` // what the sender wrote (to only)
	Name    string `json:"name"`
	Session string `json:"session,omitempty"`
	Harness string `json:"harness"` // jcode, antigravity, pig or terminal
	Folder  string `json:"folder"`
	Repo    string `json:"repo,omitempty"`
	Client  string `json:"client,omitempty"`
	Daemon  int    `json:"daemon_pid,omitempty"`
}

// Message is one file, msg/<id>.json, never rewritten.
type Message struct {
	ID          string   `json:"id"`
	At          string   `json:"at"`
	From        Party    `json:"from"`
	To          Party    `json:"to"`
	Office      Level    `json:"office"`
	Thread      string   `json:"thread,omitempty"`
	ReplyTo     string   `json:"reply_to,omitempty"`
	Task        string   `json:"task,omitempty"`
	Text        string   `json:"text"`
	Due         string   `json:"due,omitempty"` // a wake (qsv5yk): not shown, not pushed before this time
	Attachments []string `json:"attachments,omitempty"`
}

// Receipt is one file, receipt/<id>/read-<reader>.json: the reader read
// message id (a read mark never edits the message).
type Receipt struct {
	ID     string `json:"id"`
	At     string `json:"at"`
	Kind   string `json:"kind"` // read
	Reader Party  `json:"reader"`
}

// Error is a refusal: what is wrong and the command that fixes it.
type Error struct {
	Problem, Fix string
	Usage        bool // a mistake in the call (exit 2), not in the world (exit 1)
	// Elsewhere is the id of an ended session of the name in another
	// repository (wftee6): send's fix becomes the whole command to it.
	Elsewhere string
}

// endedElsewhere refuses a message to name when only an ended session of it,
// in another repository, is left (wftee6): hug never files for it there on
// a guess. The fix is the command that does, by the session's id.
func endedElsewhere(name, sid, folder string) error {
	e := refuse("no "+name+" on this board; an ended "+name+" ("+sid+") is in "+folder+"; nothing was sent",
		`hug msg send `+sid+` "text" (files it for that session, which gets it when it starts again)`).(*Error)
	e.Elsewhere = sid
	return e
}

func (e *Error) Error() string { return e.Problem + "\nfix: " + e.Fix }

func refuse(problem, fix string) error { return &Error{Problem: problem, Fix: fix} }
func usage(problem, fix string) error  { return &Error{Problem: problem, Fix: fix, Usage: true} }

// asUsage is a textin refusal as hug msg's usage error; other errors as they are.
func asUsage(err error) error {
	var p *textin.Problem
	if errors.As(err, &p) {
		return usage(p.Problem, p.Fix)
	}
	return err
}

// Reply is a command's result, printed as JSON with --json and over MCP.
type Reply map[string]any

// me is the verified caller: its party, where it is, and its session.
type me struct {
	Party
	at    place
	sess  *session
	agent *agentRef // an Antigravity conversation or PiG session (grw097)
	// hugUserWhy: why a pig run's HUG_USER was not taken as its name, "" when
	// it had none (b0d3n7).
	hugUserWhy string
	// named is the line telling the agent hug gave it this name now (je6dqa):
	// the reply of the command that caused it carries it once.
	named string
}

// key names the caller in receipt files: its session id, or terminal-USER.
func (m me) key() string {
	if m.Session != "" {
		return m.Session
	}
	return "terminal-" + safe(m.Name)
}

func safe(s string) string {
	return strings.Map(func(r rune) rune {
		if r == '/' || r == '\\' || r == '.' || r == ' ' || r < 32 {
			return '_'
		}
		return r
	}, s)
}

// partyOf is a session as a party, with its place.
func partyOf(s session) (Party, place, error) {
	p, err := locate(s.Folder)
	pt := Party{Name: s.Name, Session: s.ID, Harness: "jcode", Folder: s.Folder, Repo: p.Repo, Client: p.Client, Daemon: s.Owner}
	return pt, p, err
}

// officeFor is the narrowest post office both a and b share: one
// repository (its git, branch hug/messages), else one client (the bare
// repository beside .muninn/client), else both outside every client
// (~/.hug/messages). Two clients, or a client and outside, share none:
// phase 1 keeps clients sealed (Jørgen 2026-12-04 20:09Z).
func (e Env) officeFor(a, b place) (Office, bool) {
	switch {
	case a.GitDir != "" && a.GitDir == b.GitDir:
		return Office{Level: Repo, GitDir: a.GitDir}, true
	case a.Client != "" && a.ClientRoot == b.ClientRoot:
		return Office{Level: Client, GitDir: filepath.Join(a.ClientRoot, ".muninn", "messages")}, true
	case a.Client == "" && b.Client == "":
		return e.globalOffice(), true
	}
	return Office{}, false
}

func (e Env) globalOffice() Office {
	return Office{Level: Global, GitDir: filepath.Join(e.Home, ".hug", "messages")}
}

// offices are the post offices a caller at p receives in: its
// repository's and its client's, or the global one outside every client.
func (e Env) offices(p place) []Office {
	var out []Office
	if p.GitDir != "" {
		out = append(out, Office{Level: Repo, GitDir: p.GitDir})
	}
	if p.Client != "" {
		out = append(out, Office{Level: Client, GitDir: filepath.Join(p.ClientRoot, ".muninn", "messages")})
	} else {
		out = append(out, e.globalOffice())
	}
	return out
}

func clientLabel(c string) string {
	if c == "" {
		return "no client"
	}
	return "client " + c
}

func crossing(to Party, toClient string, from me) error {
	who := to.Name
	if to.Session != "" {
		who += " (" + to.Session + ")"
	}
	return refuse(who+" works in another client ("+clientLabel(toClient)+") than you ("+clientLabel(from.Client)+"): clients are sealed in this phase of hug msg, nothing was sent",
		"hug msg who (the sessions you can reach)")
}

// sendArgs is one send: the address or the message replied to, the text,
// and the options.
type sendArgs struct {
	To, ReplyTo, Text, Thread, Task string
	Attach                          []string
	Unread                          bool   // sent: only what nobody read
	Base                            string // relative attachments are read from here
	Party                           *Party // already resolved: the addressee, not found by To (1qy8cq)
	role                            string // the role To named, when it did (y363q4)
	At                              string // --at: the time a wake is due (qsv5yk)
}

// send files one message in the narrowest office it and its addressee
// share, in one commit.
func (e Env) send(c me, a sendArgs) (Reply, error) {
	o, err := e.prepareSend(c, a)
	if err != nil {
		return nil, err
	}
	if err := o.office.add(o.subject, o.files); err != nil {
		return nil, refuse("could not file the message: "+err.Error(), "hug msg send again; hug msg who shows who you can reach")
	}
	if o.m.Due != "" {
		return e.filedWake(o), nil
	}
	return e.finishSend(o, &sink{}), nil
}

// outgoing is a message resolved and built, not yet filed (p3jy2y: a send to
// several files what resolved together).
type outgoing struct {
	m       Message
	to      Party
	tp      place
	office  Office
	files   map[string][]byte
	subject string
	a       sendArgs
	c       me
}

// prepareSend resolves the addressee and builds the message and its files.
func (e Env) prepareSend(c me, a sendArgs) (*outgoing, error) {
	if strings.TrimSpace(a.Text) == "" {
		return nil, usage("the text is empty: a message says something", `hug msg send TO "text"`)
	}
	var to Party
	var tp place
	var orig *Message
	if a.ReplyTo != "" {
		m, _, err := e.find(c, a.ReplyTo)
		if err != nil {
			return nil, err
		}
		orig = m
		to = m.From
		to.Address = m.From.Name
		var err2 error
		if tp, err2 = locate(to.Folder); err2 != nil {
			return nil, refuse("cannot place "+to.Name+"'s folder "+to.Folder+": "+err2.Error(), "hug msg who")
		}
		if to.Session == c.Session && to.Harness == c.Harness && to.Name == c.Name && c.Session != "" {
			to = m.To
			tp, _ = locate(to.Folder)
		}
	} else if a.Party != nil {
		var err error
		to = *a.Party
		if tp, err = locate(to.Folder); err != nil {
			return nil, refuse("cannot place "+to.Name+"'s folder "+to.Folder+": "+err.Error(), "hug msg who")
		}
	} else {
		var err error
		// y363q4: a role of this board names the member that holds it.
		to0 := a.To
		role, holder, err := e.roleHolder(c, a.To)
		if err != nil {
			return nil, err
		}
		if role != "" {
			to0 = holder
		}
		if to, tp, err = e.resolve(c, to0); err != nil {
			var ee *Error
			if errors.As(err, &ee) && ee.Elsewhere != "" {
				args := []string{a.Text}
				if a.Task != "" {
					args = append(args, "--task", a.Task)
				}
				ee.Fix = commandLine("hug msg send "+ee.Elsewhere, args)
			}
			return nil, err
		}
		a.role = role
	}
	office, ok := e.officeFor(c.at, tp)
	if !ok {
		return nil, crossing(to, tp.Client, c)
	}
	files := map[string][]byte{}
	ident, err := id.New(nil)
	if err != nil {
		return nil, err
	}
	m := Message{ID: ident, At: e.Now().UTC().Format(time.RFC3339), From: c.Party, To: to, Office: office.Level, Thread: a.Thread, Task: a.Task, Text: a.Text}
	if a.At != "" {
		due, err := parseAt(a.At, e.Now())
		if err != nil {
			return nil, err
		}
		if office.Level != Repo {
			return nil, refuse("a wake is kept in the repository's own post office, and "+to.Name+" is not on your board", "hug msg send NAME \"text\" --at TIME, with NAME a member of this repository (hug msg who)")
		}
		m.Due = due.Format(time.RFC3339)
	}
	if orig != nil {
		m.ReplyTo = orig.ID
		if m.Thread == "" {
			m.Thread = orig.Thread
		}
		if m.Thread == "" {
			m.Thread = orig.ID
		}
		if m.Task == "" {
			m.Task = orig.Task
		}
	}
	for _, f := range a.Attach {
		p := f
		if !filepath.IsAbs(p) {
			p = filepath.Join(a.Base, p)
		}
		b, err := readAttachment(p)
		if err != nil {
			return nil, usage("cannot attach "+f+": "+err.Error(), `hug msg send TO "text" --attach FILE (a file that exists, up to 10 MB)`)
		}
		name := attachName(filepath.Base(p))
		if _, dup := files["att/"+ident+"/"+name]; dup {
			return nil, usage("two attachments are called "+name, `hug msg send TO "text" --attach FILE (each file once, or rename one)`)
		}
		files["att/"+ident+"/"+name] = b
		m.Attachments = append(m.Attachments, name)
	}
	body, _ := json.MarshalIndent(m, "", "  ")
	files["msg/"+ident+".json"] = append(body, '\n')
	subject := "hug msg " + ident + ": " + c.Name + " to " + to.Name
	return &outgoing{m: m, to: to, tp: tp, office: office, files: files, subject: subject, a: a, c: c}, nil
}

// finishSend is what follows a message being filed: the receipt, and the push
// to the addressee's live session. The commits it adds after the message (a
// delivered or waiting receipt) go through sk.
func (e Env) finishSend(o *outgoing, sk *sink) Reply {
	m, to, tp, office, a, c := o.m, o.to, o.tp, o.office, o.a, o.c
	ident := m.ID
	r := Reply{"id": ident, "office": string(office.Level), "post_office": office.GitDir, "from": c.Party, "to": to, "thread": m.Thread, "reply_to": m.ReplyTo,
		"message": "sent " + ident + " to " + describe(to) + " in the " + string(office.Level) + " post office",
		"next":    "hug msg inbox"}
	if e.afterFile != nil {
		e.afterFile()
	}
	// Pushed to the addressee's live session now (crab ruling b), with one
	// delivered receipt; a push that fails leaves it filed and unread.
	if to.Harness == hTeam && a.ReplyTo == "" && a.Party == nil {
		// h98fb0: a member that is starting has no session to push to: the
		// message waits for its first turn, which hug's hook hands it (DeliverTeam).
		if e.markWaiting(sk, office, m) == nil {
			if mk := e.waitingMarker(tp.GitDir, to.Name); mk != "" {
				sk.after(func() {
					os.MkdirAll(filepath.Dir(mk), 0o755)
					os.WriteFile(mk, []byte(m.ID+"\n"), 0o644)
				})
			}
			if sid, under := e.memberSessionUnder(to.Name, tp.GitDir); sid != "" {
				// 7e3zv3: the member's hug team run is live and its session
				// runs under another name: nobody is starting, and the
				// sender must not believe the member will see this soon.
				fix := commandLine("hug msg send "+under, []string{a.Text})
				r["message"] = "filed for " + to.Name + ", whose hug team run is live, but its pig session " + sid + " runs as " + under + " and did not get it: " + fix
				r["live_under"] = under
				r["fix"] = fix
			} else if _, _, starting := e.startingMember(to.Address, to.Name, tp.GitDir); starting {
				r["message"] = "filed for " + to.Name + ", a team member that is starting; it gets it at its first turn (hug's hook hands it over; it also sees it with hug msg inbox)"
			} else {
				// wftee6: nobody is starting; the name holds a task here.
				r["message"] = "filed for " + to.Name + ", who holds a task on this board and has no session here; it gets it at the first turn of its next session here, which may be days away (hug's hook hands it over; it also sees it with hug msg inbox)"
			}
			// wftee6: a live session of the name in another repository did
			// not get it, and the sender must not believe it did.
			if sid, folder := e.liveNamesakeElsewhere(to.Name, tp.GitDir); sid != "" {
				r["message"] = r["message"].(string) + "; a live " + to.Name + " is in " + folder + " and did not get it: " + commandLine("hug msg send "+sid, []string{a.Text})
				r["live_elsewhere"] = sid
			}
			r["when"] = "at its first turn"
		}
		r["next"] = "hug msg sent"
		return withRole(a.role, to, r)
	}
	if tried, ok, via, reason := e.push(m); tried {
		r["pushed"] = ok
		if ok {
			r["via"] = via
			r["message"] = r["message"].(string) + ", and pushed to its session (" + via + ")"
			b, _ := json.MarshalIndent(Receipt{ID: m.ID, At: e.Now().UTC().Format(time.RFC3339), Kind: "delivered", Reader: to}, "", "  ")
			sk.add(office, "hug msg delivered "+m.ID+" to "+to.Name, map[string][]byte{deliveredPath(m.ID, to): append(b, '\n')})
		} else if to.Harness == hAgy && strings.HasPrefix(reason, noServerPrefix) && e.markWaiting(sk, office, m) == nil {
			// Its server cannot be learned by hug (8bmevh): the conversation's
			// next turn carries it, through hug's hook. Only a message marked
			// waiting here is handed over there: one whose push is still being
			// tried, or went live, never is.
			r["message"] = r["message"].(string) + "; filed for its next turn, not pushed: " + reason + " (hug's hook hands it over when " + to.Name + "'s conversation next starts a turn; it also sees it with hug msg inbox)"
			r["when"] = "at its next turn"
			r["fix"] = agyNextTurnFix
			r["next"] = "hug msg sent" // whether it was ever read
		} else {
			r["message"] = r["message"].(string) + "; filed, not pushed: " + reason + " (" + to.Name + " sees it with hug msg inbox)"
			r["next"] = "hug msg sent" // whether it was ever read
		}
	}
	return withRole(a.role, to, r)
}

// SendAsMember files text to the address to (board@coordinator, a name) as
// member name of the team, from the member's folder (9dks0z). It is for hug
// team run, which tells the coordinator in the member's name after the
// member's pig has ended: harness "team", so the line reads 'hug msg from
// NAME (team, FOLDER)'. No command and no flag reaches it: a shell never
// sends as anyone but who hug verified.
func (e Env) SendAsMember(name, folder, to, text string) (Reply, error) {
	return e.sendAs(name, folder, to, "", text)
}

// sendAs is SendAsMember about task ("" none).
func (e Env) sendAs(name, folder, to, task, text string) (Reply, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return nil, usage("a member's message needs the member's name", "hug team run NAME ... (--name NAME)")
	}
	folder = canonical(folder)
	p, err := locate(folder)
	if err != nil {
		return nil, refuse("cannot place "+folder+": "+err.Error(), "hug team run from a folder whose .muninn/client is readable")
	}
	c := me{Party: Party{Name: name, Harness: hTeam, Folder: folder, Repo: p.Repo, Client: p.Client}, at: p}
	return e.send(c, sendArgs{To: to, Text: text, Task: task, Base: folder})
}

// SendAsMemberSession is SendAsMember to the member's own pig session
// (1qy8cq): to is the member's name, session the PiG session id hug team
// run found for its pig. The id decides, so another live run of the same
// name neither refuses the message nor gets it. A session that is not
// found is refused, never replaced by the name; session "" is the name.
func (e Env) SendAsMemberSession(name, folder, to, session, text string) (Reply, error) {
	if session == "" {
		return e.SendAsMember(name, folder, to, text)
	}
	r, ok := piginbox.RunOf(e.PigDirs, session)
	if !ok {
		return nil, refuse("no live pig run has PiG session "+session+"; nothing was sent to "+to, "hug msg who")
	}
	name = strings.TrimSpace(name)
	if name == "" {
		return nil, usage("a member's message needs the member's name", "hug team run NAME ... (--name NAME)")
	}
	folder = canonical(folder)
	p, err := locate(folder)
	if err != nil {
		return nil, refuse("cannot place "+folder+": "+err.Error(), "hug team run from a folder whose .muninn/client is readable")
	}
	party, _, err := agentParty(agents.Agent{Name: to, Harness: hPig, ID: session, Folder: r.Cwd}, to)
	if err != nil {
		return nil, refuse("cannot place "+to+"'s folder "+r.Cwd+": "+err.Error(), "hug msg who")
	}
	c := me{Party: Party{Name: name, Harness: hTeam, Folder: folder, Repo: p.Repo, Client: p.Client}, at: p}
	return e.send(c, sendArgs{To: to, Text: text, Base: folder, Party: &party})
}

// deliveredPath is the receipt a push files, once per message and
// addressee.
func deliveredPath(id string, to Party) string {
	key := to.Session
	if key == "" && to.Harness == hTeam {
		key = "team-" + safe(to.Name)
	}
	if key == "" {
		key = "terminal-" + safe(to.Name)
	}
	return "receipt/" + id + "/delivered-" + safe(key) + ".json"
}

const maxAttachment = 10 << 20

// attachName is a file name as it is kept in the office: no separators,
// control characters or leading dot.
func attachName(n string) string {
	n = strings.Map(func(r rune) rune {
		if r == '/' || r == '\\' || r < 32 {
			return '_'
		}
		return r
	}, n)
	if strings.HasPrefix(n, ".") {
		n = "_" + n[1:]
	}
	return n
}

func readAttachment(p string) ([]byte, error) {
	fi, err := os.Stat(p)
	if err != nil {
		return nil, err
	}
	if fi.IsDir() {
		return nil, errors.New("it is a folder")
	}
	if fi.Size() > maxAttachment {
		return nil, fmt.Errorf("it is %d bytes, over 10 MB", fi.Size())
	}
	return os.ReadFile(p)
}

func describe(p Party) string {
	if p.Session != "" && p.Repo != "" {
		return p.Name + " (" + p.Session + ") in " + p.Repo
	}
	if p.Session != "" {
		return p.Name + " (" + p.Session + ")"
	}
	return p.Name + " at a terminal in " + p.Folder
}

// resolve finds the addressee (85a5ht, crab's ruling 2026-12-09 21:26Z):
// a session NAME is NAME's one live jcode session in my repository, else
// the one live NAME in my reach (my client, or outside every client);
// board@coordinator (my board's coordinator) and REPO@coordinator
// (repository REPO's in my client) are the coordinator's one live session
// in that board's repository, never one in another. Every session of the
// name counts, however many are newer: a dead one never shadows a live
// one, and two live ones are refused, never guessed. With none live, it
// waits for the newest session of the name there (filed, not pushed). An
// ended one in another repository is refused unless NAME holds a task here
// (wftee6).
// #channels and people come in later phases.
func (e Env) resolve(c me, addr string) (Party, place, error) {
	addr = strings.TrimSpace(addr)
	switch {
	case addr == "":
		return Party{}, place{}, usage("no addressee", `hug msg send NAME "text" (hug msg who lists them)`)
	case strings.HasPrefix(addr, "#"):
		return Party{}, place{}, usage("#channels come in a later phase of hug msg: "+addr+" is not an address yet", `hug msg send NAME "text" (hug msg who lists them)`)
	}
	if to, tp, ok, err := e.byID(addr); ok {
		if err != nil {
			return Party{}, place{}, refuse("cannot place session "+addr+"'s folder: "+err.Error(), "hug msg who")
		}
		if tp.ClientRoot != c.at.ClientRoot {
			return Party{}, place{}, crossing(to, tp.Client, c)
		}
		return to, tp, nil
	}
	name := strings.ToLower(addr)
	gitdir, strict := c.at.GitDir, false
	if left, right, ok := strings.Cut(addr, "@"); ok {
		if right != "coordinator" && sessionName(strings.ToLower(left)) && right != "" {
			return e.atRepo(c, addr, strings.ToLower(left), right)
		}
		if right != "coordinator" {
			return Party{}, place{}, usage(addr+" is not an address: after @ only coordinator (board@coordinator, REPO@coordinator)", `hug msg send board@coordinator "text"`)
		}
		g, label, err := e.board(c, left)
		if err != nil {
			return Party{}, place{}, err
		}
		coord := coordinatorOf(g)
		if coord == "" {
			return Party{}, place{}, refuse(label+" has no coordinator (hug.toml [board] coordinator on hug/tasks)", `hug msg send NAME "text" (hug msg who lists them; a board names one with hug task coordinator NAME)`)
		}
		name = strings.ToLower(coord)
		gitdir, strict = g, true
	}
	if !sessionName(name) {
		return Party{}, place{}, usage(strconv.Quote(addr)+" is not an address: a session NAME, board@coordinator or REPO@coordinator", `hug msg send NAME "text" (hug msg who lists them)`)
	}
	// h98fb0: hug team run started a member of this board under name and its
	// PiG run has not registered (or its next session has not started yet):
	// the message is for that member, never for an older session of the name
	// elsewhere. It waits in the board's office for the member's first hook.
	if to, tp, ok := e.startingMember(addr, name, gitdir); ok {
		return to, tp, nil
	}
	if !strict {
		if to, tp, ok := e.holderHere(addr, name, gitdir); ok {
			return to, tp, nil
		}
	}
	// An Antigravity or PiG agent that named itself name (grw097): while
	// a live jcode session is called name too, the address is two
	// sessions, and hug never guesses (crab ruling e). board@coordinator
	// is strict to the board's repository for every harness (85a5ht): an
	// agent working elsewhere is not it, and only a jcode session live in
	// the board's repository makes the address two.
	ag, agOK := e.agentNamed(context.Background(), name)
	// Two PiG runs started with HUG_USER=name (also in another client) are
	// no answer, and hug says so instead of "no session named name" (cdna1t,
	// finch S1): hug never guesses.
	if !(agOK && e.agentLive(context.Background(), ag)) {
		if runs := e.pigRunsByUser(name); len(runs) > 1 {
			var l []string
			for _, r := range runs {
				l = append(l, "PiG session "+r.ID+inFolder(r.Folder))
			}
			return Party{}, place{}, refuse(name+" is the HUG_USER of "+strconv.Itoa(len(runs))+" live PiG runs: "+strings.Join(l, " and ")+"; nothing was sent. Ask all but one of them to take another name (each runs hug msg name NICK in its own session)",
				"hug msg who")
		}
	}
	var agElsewhere string // strict: the live agent of the name outside the board's repository
	// sqmry3: when the sender's repository holds one live NAME and another
	// is elsewhere, the one here wins, as hug msg help says. A jcode NAME
	// here beats an agent elsewhere (the jcode path below finds it).
	skipAgent := false
	if agOK && !strict && gitdir != "" && e.agentLive(context.Background(), ag) {
		if _, tp, err := agentParty(ag, addr); !(err == nil && tp.GitDir == gitdir) && e.liveJcodeIn(name, gitdir) > 0 {
			skipAgent = true
		}
	}
	if agOK && !skipAgent && e.agentLive(context.Background(), ag) {
		to, tp, err := agentParty(ag, addr)
		if strict && (err != nil || gitdir == "" || tp.GitDir != gitdir) {
			agElsewhere = harnessLabel(ag.Harness) + " " + ag.ID + inFolder(ag.Folder)
		} else {
			s, live := e.liveJcode(name)
			if strict {
				if in := harness.Choose(harness.Candidates(e.JcodeHomes, name), gitdir).Live; len(in) > 0 {
					s, live = session{ID: in[0].ID, Folder: in[0].Folder}, true
				} else {
					live = false
				}
			}
			// The agent here, no jcode NAME here: the agent wins.
			if live && !strict && err == nil && gitdir != "" && tp.GitDir == gitdir && e.liveJcodeIn(name, gitdir) == 0 {
				live = false
			}
			if live {
				return Party{}, place{}, refuse(name+" names two live sessions: jcode session "+s.ID+inFolder(s.Folder)+" and "+harnessLabel(ag.Harness)+" "+ag.ID+inFolder(ag.Folder)+"; nothing was sent",
					`hug msg send `+s.ID+` "text" (or to the other by its id, `+ag.ID+`; hug msg who lists them)`)
			}
			if err != nil {
				return Party{}, place{}, refuse("cannot place "+name+"'s folder: "+err.Error(), "hug msg who")
			}
			if tp.ClientRoot != c.at.ClientRoot {
				return Party{}, place{}, crossing(to, tp.Client, c)
			}
			return to, tp, nil
		}
	}
	repo := repoOf(gitdir)
	cands := harness.Candidates(e.JcodeHomes, name)
	ch := harness.Choose(cands, gitdir)
	if len(ch.Live) > 1 {
		return Party{}, place{}, refuse(name+" names "+strconv.Itoa(len(ch.Live))+" live jcode sessions in "+repo+": "+listed(ch.Live)+"; nothing was sent",
			`hug msg send `+ch.Live[0].ID+` "text" (or to another by its id; hug msg who lists them; or ask all but one to take another name)`)
	}
	var pick *harness.Candidate
	if len(ch.Live) == 1 {
		pick = &ch.Live[0]
	}
	// Not strict (send NAME, cross-project by design): the one live NAME
	// in my reach when my repository has none.
	var elsewhere *harness.Candidate
	var elsewhereClient string
	if pick == nil && !strict {
		var reach []harness.Candidate
		for i, x := range ch.Elsewhere {
			if !x.Live() {
				continue
			}
			p, err := locate(x.Folder)
			if err != nil {
				continue
			}
			if p.ClientRoot == c.at.ClientRoot {
				reach = append(reach, x)
			} else if elsewhere == nil {
				elsewhere, elsewhereClient = &ch.Elsewhere[i], p.Client
			}
		}
		if len(reach) > 1 {
			return Party{}, place{}, refuse(name+" names "+strconv.Itoa(len(reach))+" live jcode sessions, none in "+orNone(repo)+": "+listed(reach)+"; nothing was sent",
				`hug msg send `+reach[0].ID+` "text" (or to another by its id; hug msg who lists them; or ask all but one to take another name)`)
		}
		if len(reach) == 1 {
			pick = &reach[0]
		}
	}
	if pick == nil && ch.Ended != nil {
		pick = ch.Ended // none live in the repository: it waits for the next session there
	}
	if pick == nil && len(ch.Unknown) > 0 {
		pick = &ch.Unknown[0] // jcode recorded no daemon for it: filed, as for one not live
	}
	if pick == nil && !strict {
		// None of the name in my repository: the newest in my reach, which
		// waits in its inbox.
		for i := range cands {
			if p, err := locate(cands[i].Folder); err == nil && cands[i].Folder != "" && p.ClientRoot == c.at.ClientRoot {
				if gitdir != "" {
					return Party{}, place{}, endedElsewhere(name, cands[i].ID, cands[i].Folder)
				}
				pick = &cands[i]
				break
			}
		}
	}
	if pick == nil {
		// An agent that named itself name and is not live now: it waits in
		// its inbox, as for a jcode session no daemon has live; for
		// board@coordinator only one working in the board's repository
		// (crab 03:44, as for an ended jcode coordinator there).
		if agOK {
			if to, tp, err := agentParty(ag, addr); err == nil && (!strict || (gitdir != "" && tp.GitDir == gitdir)) {
				if !strict && gitdir != "" && tp.GitDir != gitdir && tp.ClientRoot == c.at.ClientRoot {
					return Party{}, place{}, endedElsewhere(name, ag.ID, ag.Folder)
				}
				if tp.ClientRoot != c.at.ClientRoot {
					return Party{}, place{}, crossing(to, tp.Client, c)
				}
				return to, tp, nil
			}
		}
		if strict {
			why := name + " has no jcode session in " + repo
			var away []string
			if len(ch.Elsewhere) > 0 {
				away = append(away, listed(ch.Elsewhere))
			}
			if agElsewhere != "" {
				away = append(away, agElsewhere)
			}
			if len(away) > 0 {
				why += " (" + strings.Join(away, ", ") + " works in another repository, which board@coordinator never reaches)"
			}
			return Party{}, place{}, refuse(why+"; nothing was sent", "hug msg who (the coordinator's next session in "+repo+" can be reached; until then: hug msg send NAME \"text\")")
		}
		if elsewhere != nil {
			return Party{}, place{}, crossing(Party{Name: name, Session: elsewhere.ID}, elsewhereClient, c)
		}
		return Party{}, place{}, refuse("no jcode session, Antigravity conversation or PiG session named "+name+" on this machine", "hug msg who")
	}
	s, ok := loadSession(pick.Home, pick.ID)
	if !ok {
		return Party{}, place{}, refuse("cannot read "+name+"'s session "+pick.ID, "hug msg who")
	}
	to, tp, err := partyOf(s)
	if err != nil {
		return Party{}, place{}, refuse("cannot place "+name+"'s folder: "+err.Error(), "hug msg who")
	}
	to.Address = addr
	return to, tp, nil
}

// repoOf is the main worktree of the repository whose git common dir is
// gitdir, "" for none.
func repoOf(gitdir string) string {
	if gitdir == "" {
		return ""
	}
	if filepath.Base(gitdir) == ".git" {
		return filepath.Dir(gitdir)
	}
	return strings.TrimSuffix(gitdir, ".git")
}

func orNone(repo string) string {
	if repo == "" {
		return "your folder (no repository)"
	}
	return repo
}

// listed names sessions and where each works.
func listed(cs []harness.Candidate) string {
	var out []string
	for _, c := range cs {
		out = append(out, c.ID+inFolder(c.Folder))
	}
	return strings.Join(out, ", ")
}

func sessionName(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if !(r >= 'a' && r <= 'z' || r >= '0' && r <= '9') {
			return false
		}
	}
	return true
}

// board is the git dir of board REPO in my client ("board": my own), and
// how to name it.
func (e Env) board(c me, repo string) (string, string, error) {
	if repo == "board" || repo == "" {
		if c.at.GitDir == "" {
			return "", "", refuse("you work outside any git repository ("+c.Folder+"), so you have no board", `hug msg send NAME "text" (hug msg who lists them)`)
		}
		return c.at.GitDir, "your board (" + c.Repo + ")", nil
	}
	if c.at.ClientRoot == "" {
		return "", "", refuse("you work outside any client, so "+repo+"@coordinator names nothing: only your own board@coordinator", `hug msg send board@coordinator "text"`)
	}
	var dirs []string
	for _, d := range []string{filepath.Join(c.at.ClientRoot, repo)} {
		dirs = append(dirs, d)
	}
	es, _ := os.ReadDir(c.at.ClientRoot)
	for _, en := range es {
		if en.IsDir() && !strings.HasPrefix(en.Name(), ".") {
			dirs = append(dirs, filepath.Join(c.at.ClientRoot, en.Name(), repo))
		}
	}
	for _, s := range owned(e.JcodeHomes, nil) {
		if p, err := locate(s.Folder); err == nil && p.ClientRoot == c.at.ClientRoot && filepath.Base(p.Repo) == repo {
			dirs = append(dirs, p.Repo)
		}
	}
	for _, d := range dirs {
		if _, err := os.Stat(d); err != nil {
			continue
		}
		if p, err := locate(d); err == nil && p.GitDir != "" && filepath.Base(p.Repo) == repo && p.ClientRoot == c.at.ClientRoot {
			return p.GitDir, "board " + repo + " (" + p.Repo + ")", nil
		}
	}
	return "", "", refuse("no repository "+repo+" in "+clientLabel(c.Client)+" ("+c.at.ClientRoot+")", `hug msg send board@coordinator "text" (hug msg who lists the sessions you can reach)`)
}

// coordinatorOf is hug.toml [board] coordinator on the task branch of the
// repository at gitdir, "" when none.
func coordinatorOf(gitdir string) string {
	for _, r := range []string{"refs/heads/hug/tasks", "refs/remotes/origin/hug/tasks"} {
		for _, f := range []string{task.ConfigName, "huginn.toml"} {
			if out, err := gitDir(gitdir, nil, nil, "cat-file", "blob", r+":"+f); err == nil {
				return task.ParseCoordinator([]byte(out))
			}
		}
	}
	return ""
}

// stored is a message with the office it is in.
type stored struct {
	Message
	office Office
	read   bool
	wake   string // a fired wake: "wake set by X for 09:00, fired 11:42 (2 h late)"
}

// mine reports whether message m is for caller c: to c's session, or to
// c's name in c's repository while the session it was sent to has ended
// (its successor takes over), or, at a terminal, to c's user.
func (e Env) mine(c me, m Message) bool {
	if m.To.Harness == hTeam {
		// A reply to hug team run's message: the member's pig session.
		return c.Session != "" && m.To.Name != "" && m.To.Name == c.Name && m.To.Repo != "" && m.To.Repo == c.Repo && !e.forEarlierHolder(c, m)
	}
	if m.To.Harness == "terminal" {
		return c.Session == "" && m.To.Name == c.Name
	}
	if c.Session == "" || m.To.Session == "" {
		return false
	}
	if m.To.Session == c.Session {
		return true
	}
	if m.To.Name == "" || m.To.Name != c.Name || m.To.Harness != c.Harness || m.To.Repo == "" || m.To.Repo != c.Repo {
		return false
	}
	if s, ok := findSession(e.JcodeHomes, m.To.Session); ok && s.live() {
		return false
	}
	return !e.forEarlierHolder(c, m)
}

// liveNamesakeElsewhere is a live session called name that works outside the
// repository at gitdir (wftee6): its id and folder, "" when there is none.
func (e Env) liveNamesakeElsewhere(name, gitdir string) (sid, folder string) {
	for _, s := range named(e.JcodeHomes, name) {
		if p, err := locate(s.Folder); s.live() && err == nil && p.GitDir != gitdir {
			return s.ID, s.Folder
		}
	}
	if ag, ok := e.agentNamed(context.Background(), name); ok && e.agentLive(context.Background(), ag) {
		if _, tp, err := agentParty(ag, name); err == nil && tp.GitDir != gitdir {
			return ag.ID, ag.Folder
		}
	}
	return "", ""
}

// memberSessionUnder is the live pig session of member name's hug team run on
// the board at gitdir when it runs under another name (7e3zv3): the session
// id and the name it has. "" when there is none.
func (e Env) memberSessionUnder(name, gitdir string) (sid, under string) {
	if gitdir == "" || e.AgentsDir == "" {
		return "", ""
	}
	for _, m := range harness.TeamLive(filepath.Dir(e.AgentsDir), gitdir) {
		if m.Name != name {
			continue
		}
		for _, r := range piginbox.Runs(e.PigDirs) {
			if r.Session == "" || !slices.Contains(e.ancestors(r.PPID), m.Pid) {
				continue
			}
			if n := e.nameOf(context.Background(), hPig, r.Session); n != "" && !strings.EqualFold(n, name) {
				return r.Session, n
			}
		}
	}
	return "", ""
}

// forEarlierHolder reports whether m was sent before hug team run picked
// c's name for a new member (az7zxy): it was for whoever held the name then.
// Only a pig session's name in the repository it was picked in is marked: a
// jcode session of the same name, or a member in another repository, is not
// that member.
func (e Env) forEarlierHolder(c me, m Message) bool {
	if c.Harness != hPig {
		return false
	}
	since, ok := fresh.Since(e.FreshDir, c.Name, c.Repo)
	if !ok {
		return false
	}
	at, err := time.Parse(time.RFC3339, m.At)
	return err == nil && at.Before(since)
}

// messages are every message in c's offices, oldest first, each marked
// read when c has a read receipt for it.
func (e Env) messages(c me) []stored {
	var out []stored
	for _, o := range e.offices(c.at) {
		files := o.readAll("msg")
		if len(files) == 0 {
			continue
		}
		receipts := map[string]bool{}
		for _, p := range o.list("receipt") {
			receipts[p] = true
		}
		var ms []Message
		for _, b := range files {
			var m Message
			if json.Unmarshal(b, &m) == nil && m.ID != "" {
				ms = append(ms, m)
			}
		}
		wr := wakeReceipts(o, ms, receipts)
		for _, m := range ms {
			if e.hidden(m, wr[m.ID]) {
				continue
			}
			s := stored{Message: m, office: o, read: receipts[receiptPath(m.ID, c.key())]}
			if r := wr[m.ID]; r != nil {
				s.wake = wakeNote(m, *r)
			}
			out = append(out, s)
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].At < out[j].At || out[i].At == out[j].At && out[i].ID < out[j].ID }) // stamps: text order (messages are RFC 3339 UTC)
	return out
}

func receiptPath(id, reader string) string { return "receipt/" + id + "/read-" + reader + ".json" }

func (s stored) reply() Reply {
	b, _ := json.Marshal(s.Message)
	r := Reply{}
	json.Unmarshal(b, &r)
	r["read"] = s.read
	if s.wake != "" {
		r["wake"] = s.wake
	}
	return r
}

// inbox lists c's unread messages (all of them with all).
func (e Env) inbox(c me, all bool) (Reply, error) {
	var ms []Reply
	unread := 0
	for _, s := range e.messages(c) {
		if !e.mine(c, s.Message) {
			continue
		}
		if !s.read {
			unread++
		}
		if s.read && !all {
			continue
		}
		ms = append(ms, s.reply())
	}
	if ms == nil {
		ms = []Reply{}
	}
	next := "hug msg who"
	if unread > 0 {
		next = "hug msg read ID"
	}
	return Reply{"for": c.Party, "messages": ms, "unread": unread, "next": next}, nil
}

// find is message ident in c's offices.
func (e Env) find(c me, ident string) (*Message, Office, error) {
	ident = strings.TrimSpace(ident)
	if !id.Valid(ident) {
		return nil, Office{}, usage(strconv.Quote(ident)+" is not a message id (6 letters and digits)", "hug msg inbox --all")
	}
	for _, o := range e.offices(c.at) {
		b, err := o.read("msg/" + ident + ".json")
		if err != nil {
			continue
		}
		var m Message
		if err := json.Unmarshal(b, &m); err != nil {
			return nil, Office{}, refuse("message "+ident+" in the "+string(o.Level)+" post office cannot be read: "+err.Error(), "hug msg inbox --all")
		}
		return &m, o, nil
	}
	return nil, Office{}, refuse("no message "+ident+" in your post offices", "hug msg inbox --all")
}

// read shows message ident and, when it is c's, marks it read with a
// receipt file in its own commit (once).
func (e Env) read(c me, ident string) (Reply, error) {
	m, o, err := e.find(c, ident)
	if err != nil {
		return nil, err
	}
	s := stored{Message: *m, office: o}
	receipt := receiptPath(m.ID, c.key())
	if _, err := o.read(receipt); err == nil {
		s.read = true
	} else if e.mine(c, *m) {
		b, _ := json.MarshalIndent(Receipt{ID: m.ID, At: e.Now().UTC().Format(time.RFC3339), Kind: "read", Reader: c.Party}, "", "  ")
		if err := o.add("hug msg read "+m.ID+" by "+c.Name, map[string][]byte{receipt: append(b, '\n')}); err != nil {
			return nil, refuse("could not mark "+m.ID+" read: "+err.Error(), "hug msg read "+m.ID)
		}
		s.read = true
	}
	if m.Due != "" {
		if b, err := o.read(wakePath(m.ID)); err == nil {
			var r wakeReceipt
			if json.Unmarshal(b, &r) == nil {
				s.wake = wakeNote(*m, r)
			}
		}
	}
	return Reply{"message": s.reply(), "next": "hug msg reply " + m.ID + ` "text"`}, nil
}

// who lists the live sessions c can reach: in c's client (or, outside
// every client, outside every client too), each with the office a send
// would use.
func (e Env) who(c me) (Reply, error) {
	var out []Reply
	seen := map[string]bool{}
	for _, s := range owned(e.JcodeHomes, nil) {
		if s.ID == c.Session || seen[s.ID] || !s.live() {
			continue
		}
		seen[s.ID] = true
		pt, p, err := partyOf(s)
		if err != nil {
			continue
		}
		o, ok := e.officeFor(c.at, p)
		if !ok {
			continue
		}
		out = append(out, Reply{"name": pt.Name, "harness": pt.Harness, "session": pt.Session, "folder": pt.Folder, "repo": pt.Repo, "client": pt.Client, "daemon_pid": pt.Daemon, "office": string(o.Level)})
	}
	// Antigravity conversations and PiG sessions (grw097), asked at once.
	out = append(out, e.whoAgents(c)...)
	if out == nil {
		out = []Reply{}
	}
	r := Reply{"me": c.Party, "sessions": out, "next": `hug msg send NAME "text"`}
	// The board's coordinator, live or not (q5fc65): its row is marked, and
	// the reply names it even when no session of it runs.
	if coord := coordinatorOf(c.at.GitDir); coord != "" {
		r["coordinator"] = coord
		for _, s := range out {
			if n, _ := s["name"].(string); strings.EqualFold(n, coord) {
				s["coordinator"] = true
			}
		}
	}
	return r, nil
}

// Main runs hug msg ARGS.
func Main(e Env, args []string, out, errw io.Writer) int {
	jsonOut := false
	var rest []string
	for _, a := range args {
		if a == "--json" {
			jsonOut = true
			continue
		}
		rest = append(rest, a)
	}
	r, err := e.cli(rest, out)
	if err == nil && r == nil {
		return 0 // help, printed
	}
	if err != nil {
		var me *Error
		if !errors.As(err, &me) {
			me = &Error{Problem: err.Error(), Fix: "hug msg help"}
		}
		code := 1
		if me.Usage {
			code = 2
		}
		if jsonOut {
			json.NewEncoder(out).Encode(Reply{"error": me.Problem, "fix": me.Fix, "next": me.Fix, "exit_code": code})
		} else {
			fmt.Fprintln(errw, "hug msg: "+strings.ReplaceAll(me.Problem, "\n", "; "))
			fmt.Fprintln(errw, "fix: "+me.Fix)
		}
		return code
	}
	if n := e.stoppedExtensionNote(); n != "" {
		r["note"] = n
	}
	if jsonOut {
		enc := json.NewEncoder(out)
		enc.SetIndent("", "  ")
		enc.Encode(r)
		if code, ok := r["exit_code"].(int); ok {
			return code
		}
		return 0
	}
	printText(out, r)
	if code, ok := r["exit_code"].(int); ok {
		return code
	}
	return 0
}

// stoppedExtensionNote tells a PiG session whose hug extension stopped
// while it runs on (0971dm, finch's H4) why nothing is pushed to it and
// what restores it; "" otherwise. hug mcp adds the same to tool results.
func (e Env) stoppedExtensionNote() string {
	if !inPig(e.Getenv) {
		return ""
	}
	for _, p := range e.ancestors(e.PID) {
		if r, ok := piginbox.Stopped(e.PigDirs, p); ok {
			return piginbox.GoneReason("", r) + "; until then hug files messages for this session: hug msg inbox lists them"
		}
	}
	return ""
}

// cli parses one hug msg command and runs it; nil, nil after help.
func (e Env) cli(args []string, out io.Writer) (Reply, error) {
	if len(args) == 0 || args[0] == "help" || args[0] == "--help" || args[0] == "-h" {
		io.WriteString(out, Help)
		return nil, nil
	}
	cmd, args := args[0], args[1:]
	allowed := map[string][]string{
		"send":   {"thread", "task", "attach", "at", "file"},
		"wakes":  {"all", "cancel"},
		"reply":  {"task", "attach", "file"},
		"inbox":  {"all"},
		"sent":   {"unread"},
		"read":   nil,
		"who":    nil,
		"name":   nil,
		"whoami": nil,
	}
	flags, ok := allowed[cmd]
	if !ok {
		return nil, usage("unknown command "+strconv.Quote(cmd)+": hug msg has send, inbox, sent, read, reply, who, whoami and name", "hug msg help")
	}
	var pos []string
	vals := map[string][]string{}
	for i := 0; i < len(args); i++ {
		a := args[i]
		if a == "--help" || a == "-h" {
			io.WriteString(out, Help)
			return nil, nil
		}
		if !strings.HasPrefix(a, "--") || a == "--" {
			pos = append(pos, a)
			continue
		}
		k, v, hasV := strings.Cut(a[2:], "=")
		known := false
		for _, f := range flags {
			known = known || f == k
		}
		if !known {
			why := ""
			if k == "from" || k == "as" || k == "sender" || k == "session" || k == "agent" {
				why = ": hug msg never takes a sender, it reads who you are from your session"
			}
			return nil, usage("unknown flag --"+k+" for hug msg "+cmd+why, "hug msg "+cmd+" --help")
		}
		if k == "all" || k == "unread" {
			vals[k] = append(vals[k], "true")
			continue
		}
		if !hasV {
			if i+1 >= len(args) {
				return nil, usage("--"+k+" needs a value", "hug msg "+cmd+" --help")
			}
			i++
			v = args[i]
		}
		vals[k] = append(vals[k], v)
	}
	one := func(k string) string {
		if v := vals[k]; len(v) > 0 {
			return v[len(v)-1]
		}
		return ""
	}
	// The text comes from a file (--file PATH), or from stdin when it is "-":
	// bytes, never re-parsed (m1t7je), by the reader hug task answer - uses.
	textAt := map[string]int{"send": 1, "reply": 1}
	if at, ok := textAt[cmd]; ok {
		again := "hug msg " + cmd + " " + map[string]string{"send": "TO", "reply": "ID"}[cmd]
		switch {
		case one("file") != "":
			if len(pos) != at {
				return nil, usage("hug msg "+cmd+" --file PATH takes the "+map[string]string{"send": "address", "reply": "message ID"}[cmd]+" and no text, got "+strconv.Itoa(len(pos))+" arguments", again+" --file PATH")
			}
			text, err := textin.File(one("file"), again+" --file PATH (a file that exists)")
			if err != nil {
				return nil, asUsage(err)
			}
			pos = append(pos, text)
		case len(pos) == at+1 && pos[at] == "-":
			text, err := textin.Stdin(e.In, `printf '%s' "the text" | `+again+" -")
			if err != nil {
				return nil, asUsage(err)
			}
			pos[at] = text
		}
	}
	want := map[string]int{"send": 2, "reply": 2, "read": 1, "inbox": 0, "sent": 0, "who": 0, "name": 1, "wakes": 0}[cmd]
	if len(pos) != want {
		shape := map[string]string{"send": `hug msg send TO "text"`, "reply": `hug msg reply ID "text"`, "read": "hug msg read ID", "inbox": "hug msg inbox [--all]", "sent": "hug msg sent [--unread]", "who": "hug msg who", "name": "hug msg name NICK", "wakes": "hug msg wakes [--all] [--cancel ID]"}[cmd]
		what := map[string]string{"send": "TO and the text", "reply": "the message ID and the text", "read": "the message ID", "inbox": "nothing", "sent": "nothing", "who": "nothing", "name": "the name you choose", "wakes": "nothing"}[cmd]
		return nil, usage("hug msg "+cmd+" takes "+what+", got "+strconv.Itoa(len(pos))+" arguments", shape)
	}
	// The address is checked before who sends it: a #channel is refused
	// without looking for the caller.
	if cmd == "send" {
		if a := strings.TrimSpace(pos[0]); strings.HasPrefix(a, "#") {
			_, _, err := e.resolve(me{}, a)
			return nil, err
		}
	}
	c, err := e.cliCaller(cmd, args)
	if err != nil {
		return nil, err
	}
	return e.run(c, cmd, pos, sendArgs{Thread: one("thread"), Task: one("task"), Attach: vals["attach"], Base: e.Cwd, Unread: one("unread") == "true", At: one("at")}, one("all") == "true", one("cancel"))
}

// run is one command for verified caller c; when hug named c at this contact
// the reply says so, once.
func (e Env) run(c me, cmd string, pos []string, a sendArgs, all bool, cancel ...string) (Reply, error) {
	r, err := e.run1(c, cmd, pos, a, all, cancel...)
	if err == nil && r != nil && c.named != "" && cmd != "name" {
		r["named"] = c.named
	}
	return r, err
}

func (e Env) run1(c me, cmd string, pos []string, a sendArgs, all bool, cancel ...string) (Reply, error) {
	switch cmd {
	case "wakes":
		if len(cancel) > 0 && cancel[0] != "" {
			return e.cancelWake(c, cancel[0])
		}
		return e.wakes(c, all)
	case "send":
		a.To, a.Text = pos[0], pos[1]
		if multiAddress(a.To) {
			if a.At != "" {
				return nil, usage("--at takes one addressee: a wake is set for one name", `hug msg send NAME "text" --at +5m`)
			}
			return e.sendMany(c, a)
		}
		return e.send(c, a)
	case "reply":
		a.ReplyTo, a.Text = pos[0], pos[1]
		return e.send(c, a)
	case "inbox":
		return e.inbox(c, all)
	case "sent":
		return e.sent(c, a.Unread)
	case "read":
		return e.read(c, pos[0])
	case "who":
		return e.who(c)
	case "whoami":
		return e.whoami(c)
	case "name":
		return e.name(c, pos[0])
	}
	return nil, usage("unknown command "+cmd, "hug msg help")
}

// cliCaller is the session running hug msg: JCODE_SESSION_ID names it,
// and that is only a claim. It holds when the session's daemon (jcode's
// record: active_pids, else last_pid) is an ancestor of this process and
// the session is running hug msg now (an open tool call that does). With
// no jcode daemon above it, hug msg is a person at a terminal: the OS user
// in the folder hug runs in.
//
// cmd and args are the command, for a fix that runs it again.
func (e Env) cliCaller(cmd string, args []string) (me, error) {
	anc := e.ancestors(e.PID)
	again := commandLine("hug msg "+cmd, args)
	// The nearest harness above hug decides (grw097): an agy or pig shell
	// started from a jcode bash inherits that session's JCODE_SESSION_ID,
	// which names someone else.
	claim, _ := e.agyClaim()
	switch n := e.nearest(anc, claim.LSAddress, claim.Conversation); n.kind {
	case hAgy:
		ref, err := e.verifyAgy(n, runsHugMsg, "runs hug msg", "msg_"+cmd+" (hug's MCP tool, which runs outside agy's sandbox); or "+again+" again with BypassSandbox: true on its run_command")
		if err != nil {
			return me{}, err
		}
		return e.agentMe(ref)
	case hPig:
		ref, err := e.verifyPig(n, runsHugMsg)
		if err != nil {
			return me{}, err
		}
		return e.agentMe(ref)
	case hClaude, hCodex:
		ref, err := e.verifyCC(n)
		if err != nil {
			return me{}, err
		}
		return e.agentMe(ref)
	}
	sid := strings.TrimSpace(e.Getenv("JCODE_SESSION_ID"))
	// A Claude Code or Codex agent hug does not know is never the person
	// at the terminal (ykxvxk); nearer than a jcode daemon above it.
	if h := e.ccUnknown(sid == ""); h != "" {
		return me{}, refuseCCUnknown(h)
	}
	if sid == "" {
		daemons := daemonPIDs(e.JcodeHomes)
		for _, p := range anc {
			// A PiG session's shell (a pig started from a jcode session has
			// a daemon above it too) is refused as a PiG session (0971dm).
			if daemons[p] && !inPig(e.Getenv) {
				return me{}, refuse("hug msg runs under jcode daemon "+strconv.Itoa(p)+" but JCODE_SESSION_ID is not set, so hug cannot tell which session sends", "hug msg from your jcode session's bash tool, which sets JCODE_SESSION_ID")
			}
		}
		// An agent's variables with no agent hug verified above it: never
		// the person at the terminal (j2ks7d).
		if v := agentMarker(e.Getenv); v != "" {
			fix := "msg_" + cmd + " (hug's MCP tool) from your conversation; or " + again + " from its own shell (run_command; in agy's sandbox with BypassSandbox: true)"
			if f := pigFix(e.Getenv, again); f != "" {
				fix = f // a PiG session: its MCP tools are refused the same way (0971dm)
			}
			return me{}, refuse("this hug msg runs with "+v+" (an Antigravity or PiG agent's shell), but no agy or pig that hug can verify started it, so hug cannot tell who sends; it never sends as the person at the terminal", fix)
		}
		folder := canonical(e.Cwd)
		p, err := locate(folder)
		if err != nil {
			return me{}, refuse("cannot place "+folder+": "+err.Error(), "hug msg from a folder whose .muninn/client is readable")
		}
		user := e.Getenv("USER")
		if user == "" {
			user = e.Getenv("USERNAME")
		}
		if user == "" {
			user = "unknown"
		}
		return me{Party: Party{Name: user, Harness: hTerminal, Folder: folder, Repo: p.Repo, Client: p.Client}, at: p}, nil
	}
	s, ok := findSession(e.JcodeHomes, sid)
	if !ok {
		return me{}, refuse("JCODE_SESSION_ID names "+sid+", which no jcode home here has", "hug msg from your jcode session's bash tool, which sets JCODE_SESSION_ID")
	}
	ancestor := false
	for _, p := range anc {
		ancestor = ancestor || p == s.Owner
	}
	if s.Owner <= 0 || !ancestor {
		return me{}, refuse("JCODE_SESSION_ID names "+sid+", owned by jcode daemon "+strconv.Itoa(s.Owner)+", which did not start this hug msg", "hug msg from that session's own bash tool")
	}
	if !runsHugMsg(s.openCalls(e.Getenv)) {
		return me{}, refuse("JCODE_SESSION_ID names "+sid+", which is not running hug msg now (no open tool call of it does; jcode closes a bash call it moves to the background after 3s, so hug msg after a slow command looks like no call)",
			"hug msg as its own bash command in that session, not after a slow one")
	}
	return sessionCaller(s)
}

// agentMarkers are the variables an agent's shell carries: agy's
// run_command (agy 1.5.27) and pig's bash tool.
var agentMarkers = []string{"ANTIGRAVITY_CONVERSATION_ID", "ANTIGRAVITY_AGENT", "ANTIGRAVITY_LS_ADDRESS", "ANTIGRAVITY_CSRF_TOKEN",
	"ANTIGRAVITY_APP_DATA_DIR", "ANTIGRAVITY_AGENTAPI_EXE", "ANTIGRAVITY_SOURCE_METADATA", "ANTIGRAVITY_TRAJECTORY_ID",
	"ANTIGRAVITY_PROJECT_ID", "ANTIGRAVITY_LS_VERSION", "PI_SESSION_ID", "PI_SESSION_FILE"}

// agentMarker is the first agent variable set, as NAME=value ("" for
// none); a token's value is left out.
func agentMarker(getenv func(string) string) string {
	for _, k := range agentMarkers {
		v := strings.TrimSpace(getenv(k))
		if v == "" {
			continue
		}
		if k == "ANTIGRAVITY_CSRF_TOKEN" || len(v) > 80 {
			return k
		}
		return k + "=" + v
	}
	return ""
}

// commandLine is prefix with args, each single-quoted when a shell would
// split or expand it.
func commandLine(prefix string, args []string) string {
	out := prefix
	for _, a := range args {
		out += " " + shellquote.Word(shellquote.Current(), a)
	}
	return out
}

func sessionCaller(s session) (me, error) {
	pt, p, err := partyOf(s)
	if err != nil {
		return me{}, refuse("cannot place "+s.ID+"'s folder "+s.Folder+": "+err.Error(), "hug msg from a folder whose .muninn/client is readable")
	}
	return me{Party: pt, at: p, sess: &s}, nil
}

// Help is hug msg help.
const Help = `hug msg: messages between agent sessions on this machine (hug message is the same).

  hug msg send TO "text" [--thread ID] [--task ID] [--attach FILE] [--at TIME]
  hug msg send TO - < FILE     the text from stdin, or --file PATH instead of the text: the bytes
                        as they are, so backticks, $( ) and quotes in it are never run by
                        your shell (hug msg reply ID - and --file the same). Safe form:
                        hug msg send TO - <<'EOF' ... EOF
                        send to TO: a session NAME (its live session in your
                        repository, else the one live NAME in your client; two
                        are refused), board@coordinator (your board's
                        coordinator) or REPO@coordinator (repository REPO's, in
                        your client), always its session in that repository
                        several: a,b,c (names, no spaces) or board@team (every live
                        member of your board, REPO@team another's): one message each,
                        a refusal for one never stops the others (exit 1, each
                        refused one named with its fix)
                        a ROLE (architect, engineer, ...) of your board is its one live
                        member; none, or two (both named), is refused
  hug msg wakes [--all] [--cancel ID]
                        the wakes you set with send --at TIME (a time as 2026-12-26 09:00,
                        +5m, +2h or RFC 3339): not in the inbox until due; fired once,
                        by this machine, with how late it was. --all adds fired ones
  hug msg inbox [--all] the messages to you not yet read (--all: read ones too)
  hug msg sent [--unread]
                        your messages, the unread ones (oldest first), then the
                        rest: read, delivered, unread or nobody will read it
                        (its addressee's name went to a new member: a fix: line
                        sends the text to the task's holder); the last 20
  hug msg read ID       show message ID and mark it read
  hug msg reply ID "text"
                        answer message ID's sender, in its thread
  hug msg who           the live agents you can reach (jcode, Antigravity, PiG), and the
                        post office each uses
  hug msg whoami        you as hug verifies you: name, harness, role, board, coordinator,
                        your role's brief and the first steps (also: hug whoami)
  hug msg name NICK     name yourself, in an Antigravity conversation or a PiG session:
                        agents reach you by NICK; until you have one you cannot send

Who sends is what hug verifies, never a name you pass: your jcode session (the
one running hug msg, found through its daemon), your Antigravity conversation
(found through agy and its server) or your PiG session (through hug's PiG
extension), in the folder it works in, or, outside them, you at your terminal.
The nearest of them above hug msg decides. A message is one file, filed in one commit
in the narrowest post office both ends share, each a local git never pushed:
your repository (branch hug/messages), your client (beside .muninn/client), or
~/.hug/messages outside any client. Read marks are their own receipt files.
Clients are sealed: a message to another client is refused. A message is also
pushed to the addressee's live session at once; if that fails it waits, filed.
MCP: msg_send, msg_inbox, msg_read, msg_reply, msg_who and msg_name in hug mcp.
--json prints the result as JSON.
`

func printText(out io.Writer, r Reply) {
	if n, ok := r["named"].(string); ok {
		fmt.Fprintln(out, n)
	}
	if multi, _ := r["multi"].(bool); multi {
		printMulti(out, r)
		return
	}
	if ms, ok := r["messages"].([]Reply); ok {
		if len(ms) == 0 {
			fmt.Fprintln(out, "no messages")
		}
		for _, m := range ms {
			printMessage(out, m)
		}
	} else if ws, ok := r["wakes"].([]Reply); ok {
		printWakes(out, ws, r)
	} else if ss, ok := r["sent"].([]Reply); ok {
		if len(ss) == 0 {
			fmt.Fprintln(out, "no messages sent")
		}
		for _, s := range ss {
			fmt.Fprintf(out, "%-19s %-4s to %-10s %s  %s\n", s["state"], s["age"], s["to"], s["id"], s["text"])
			if f, _ := s["fix"].(string); f != "" {
				fmt.Fprintln(out, "  fix: "+f)
			}
		}
	} else if ss, ok := r["sessions"].([]Reply); ok {
		if len(ss) == 0 {
			fmt.Fprintln(out, "no live session you can reach")
		}
		for _, s := range ss {
			mark := ""
			if b, _ := s["coordinator"].(bool); b {
				mark = "  (coordinator)"
			}
			fmt.Fprintf(out, "%-12s %-11s %-7s %s  %s%s\n", s["name"], s["harness"], s["office"], s["session"], s["folder"], mark)
		}
		if c, _ := r["coordinator"].(string); c != "" {
			fmt.Fprintf(out, "the coordinator of this board is %s: hug msg send %s\n", c, c)
		}
	} else if _, ok := r["whoami"]; ok {
		printWhoami(out, r)
	} else if m, ok := r["message"].(Reply); ok {
		printMessage(out, m)
	} else if s, ok := r["message"].(string); ok {
		fmt.Fprintln(out, s)
	}
	if n, ok := r["note"].(string); ok {
		fmt.Fprintln(out, "note: "+n)
	}
	if f, ok := r["fix"].(string); ok {
		fmt.Fprintln(out, "fix: "+f)
	}
	if n, ok := r["next"].(string); ok {
		fmt.Fprintln(out, "next: "+n)
	}
}

func printMessage(out io.Writer, m Reply) {
	from, _ := m["from"].(map[string]any)
	read := ""
	if b, _ := m["read"].(bool); b {
		read = " (read)"
	}
	fmt.Fprintf(out, "%v  %v  from %v %v in %v [%v]%s\n", m["id"], m["at"], from["name"], from["session"], from["folder"], m["office"], read)
	for _, k := range []string{"thread", "reply_to", "task"} {
		if v, _ := m[k].(string); v != "" {
			fmt.Fprintf(out, "  %s: %s\n", k, v)
		}
	}
	if a, ok := m["attachments"].([]any); ok && len(a) > 0 {
		fmt.Fprintf(out, "  attachments: %v\n", a)
	}
	if w, _ := m["wake"].(string); w != "" {
		fmt.Fprintln(out, "  "+w)
	}
	for _, l := range strings.Split(fmt.Sprint(m["text"]), "\n") {
		fmt.Fprintln(out, "  "+l)
	}
}

// pigFix is the fix for a PiG session hug cannot verify, "" outside PiG
// (0971dm): hug knows a pig run by what hug's PiG extension says of it, so
// when that extension is not running in the pig (it stopped, or an older
// one is loaded), the session's shell and its MCP tools are refused alike,
// and each refusal sending the agent to the other was a loop. What works
// is loading the extension again in that pig, or starting the session
// again.
func pigFix(getenv func(string) string, retry string) string {
	if !inPig(getenv) {
		return ""
	}
	again := "pig --session YOUR_SESSION_ID"
	if id := strings.TrimSpace(getenv("PI_SESSION_ID")); id != "" {
		again = "pig --session " + id
	}
	return retry + ", once a person has typed /reload in this PiG session (it starts hug's PiG extension again) or started it again: " + again
}

// inPig: hug runs in a PiG session (its shell, or the hug mcp pig started).
func inPig(getenv func(string) string) bool {
	return getenv("PI_SESSION_ID") != "" || getenv("PI_SESSION_FILE") != "" || getenv("PI_CODING_AGENT") != ""
}

// withRole says in the receipt which role the address named and who holds it (y363q4).
func withRole(role string, to Party, r Reply) Reply {
	if role != "" {
		r["role"] = role
		r["message"] = role + " is " + to.Name + ": " + fmt.Sprint(r["message"])
	}
	return r
}
