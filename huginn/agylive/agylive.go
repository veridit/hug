// Package agylive is how hug reaches a live Antigravity conversation
// (sqrsna; agy CLI, IDE and app, 1.5.25). It depends only on the standard
// library, so hug task (huginn) and hug mem's hook (muninn) share it.
//
// What agy gives whom (probed on agy 1.5.25, sqrsna design note): a shell
// the agent runs (run_command) gets ANTIGRAVITY_CONVERSATION_ID,
// ANTIGRAVITY_LS_ADDRESS (host:port of the conversation's Language Server),
// ANTIGRAVITY_CSRF_TOKEN and ANTIGRAVITY_AGENTAPI_EXE; a hook process gets
// ANTIGRAVITY_CONVERSATION_ID only, and hug mcp none. So a hug command run
// in an agy shell binds the conversation to its server, and the hook binds
// names to it. Under base (<hug data dir>/antigravity), folders 0700, files
// 0600:
//
//	live/<conversationId>.json      the Binding (holds the CSRF token)
//	inbox/<conversationId>/ITEM.json what hug handed to it, until received
//	hinted/<conversationId>         the agy pid the bind hint was said in (once per run)
//
// The token is in live/ and in the environment of the one agentapi
// process hug starts, nowhere else: no error, reason or receipt holds it.
package agylive

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"syscall"
	"time"
)

// Binding is one Antigravity conversation as hug knows it.
type Binding struct {
	Conversation string    `json:"conversationId"`
	Names        []string  `json:"names,omitempty"`
	LSAddress    string    `json:"lsAddress,omitempty"`
	CSRFToken    string    `json:"csrfToken,omitempty"`
	AgentAPI     string    `json:"agentapiExe,omitempty"`
	AppDataDir   string    `json:"appDataDir,omitempty"`
	// What hug's hook saw (grw097): the agy process running the
	// conversation (the hook's parent), its transcript and its folder.
	AgyPID     int       `json:"agyPid,omitempty"`
	Transcript string    `json:"transcriptPath,omitempty"`
	Cwd        string    `json:"cwd,omitempty"`
	Updated    time.Time `json:"updatedAt"`
}

// Seen records what hug's hook in conversation conv knows of it: the agy
// process running it (the hook's parent), its transcript and its folder
// (grw097). It writes nothing when nothing changed. When another agy runs
// the conversation than the one hug saw (a resume), the server hug knows
// was the quit agy's, on a port of its own: Seen forgets it, and the next
// hug command in the conversation's shell binds the new one (j2ks7d).
func Seen(base, conv string, agyPID int, transcript, cwd string) error {
	if !ValidID(conv) {
		return badID(conv)
	}
	cur, had := Load(base, conv)
	if had && cur.AgyPID == agyPID && cur.Transcript == transcript && cur.Cwd == cwd {
		return nil
	}
	if cur.AgyPID > 0 && cur.AgyPID != agyPID {
		cur.LSAddress, cur.CSRFToken = "", ""
	}
	cur.Conversation = conv
	cur.AgyPID, cur.Transcript, cur.Cwd = agyPID, transcript, cwd
	cur.Updated = time.Now().UTC()
	out, _ := json.Marshal(cur)
	return writePrivate(liveFile(base, conv), out)
}

// All are every conversation hug has a binding for, the newest first.
func All(base string) []Binding {
	ents, err := os.ReadDir(filepath.Join(base, "live"))
	if err != nil {
		return nil
	}
	var out []Binding
	for _, e := range ents {
		conv, ok := strings.CutSuffix(e.Name(), ".json")
		if !ok || strings.HasPrefix(e.Name(), ".") {
			continue
		}
		if b, ok := Load(base, conv); ok {
			out = append(out, b)
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Updated.After(out[j].Updated) })
	return out
}

// Rename makes nick conv's only hug msg name among its names: old, a
// name hug msg gave it before, is taken out (grw097). Names from hug task
// (--as, HUG_USER) stay.
func Rename(base, conv, old, nick string) error {
	b, ok := Load(base, conv)
	if !ok {
		b = Binding{Conversation: conv}
	}
	old, nick = normName(old), normName(nick)
	var names []string
	for _, n := range b.Names {
		if n != old || old == nick {
			names = append(names, n)
		}
	}
	b.Names = names
	if err := writeBinding(base, b); err != nil {
		return err
	}
	return Bind(base, Binding{Conversation: conv}, nick)
}

func writeBinding(base string, b Binding) error {
	if !ValidID(b.Conversation) {
		return badID(b.Conversation)
	}
	b.Updated = time.Now().UTC()
	out, _ := json.Marshal(b)
	return writePrivate(liveFile(base, b.Conversation), out)
}

// Bound reports whether hug knows b's Language Server.
func (b Binding) Bound() bool { return b.LSAddress != "" && b.CSRFToken != "" }

// ValidID reports whether conv can be a conversation id hug keeps a file
// for: letters, digits and '-', 1 to 128 of them (agy's are UUIDs).
func ValidID(conv string) bool {
	if conv == "" || len(conv) > 128 {
		return false
	}
	for _, r := range conv {
		if !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '-') {
			return false
		}
	}
	return true
}

func badID(conv string) error {
	return fmt.Errorf("conversation id %q is not an Antigravity id (letters, digits and -)", conv)
}

// FromEnv is the conversation and its server as an agy shell's
// environment says (getenv), ok when all three of
// ANTIGRAVITY_CONVERSATION_ID, _LS_ADDRESS and _CSRF_TOKEN are set and the
// id is valid.
func FromEnv(getenv func(string) string) (b Binding, ok bool) {
	b = Binding{
		Conversation: strings.TrimSpace(getenv("ANTIGRAVITY_CONVERSATION_ID")),
		LSAddress:    strings.TrimSpace(getenv("ANTIGRAVITY_LS_ADDRESS")),
		CSRFToken:    strings.TrimSpace(getenv("ANTIGRAVITY_CSRF_TOKEN")),
		AgentAPI:     strings.TrimSpace(getenv("ANTIGRAVITY_AGENTAPI_EXE")),
		AppDataDir:   strings.TrimSpace(getenv("ANTIGRAVITY_APP_DATA_DIR")),
	}
	if !ValidID(b.Conversation) || !b.Bound() {
		return Binding{}, false
	}
	return b, true
}

func liveFile(base, conv string) string { return filepath.Join(base, "live", conv+".json") }

// normName is a name as bindings keep it: trimmed, lower case, no "@".
func normName(n string) string {
	return strings.ToLower(strings.TrimPrefix(strings.TrimSpace(n), "@"))
}

// Bind records b (its server, when set) and adds names to it, keeping the
// names already there. It writes nothing when nothing changes.
func Bind(base string, b Binding, names ...string) error {
	if !ValidID(b.Conversation) {
		return badID(b.Conversation)
	}
	cur, had := Load(base, b.Conversation)
	next := cur
	next.Conversation = b.Conversation
	if b.Bound() {
		next.LSAddress, next.CSRFToken = b.LSAddress, b.CSRFToken
		if b.AgentAPI != "" {
			next.AgentAPI = b.AgentAPI
		}
		if b.AppDataDir != "" {
			next.AppDataDir = b.AppDataDir
		}
	}
	for _, n := range names {
		n = normName(n)
		if n == "" || strings.ContainsAny(n, " \t\n") {
			continue
		}
		known := false
		for _, m := range next.Names {
			known = known || m == n
		}
		if !known {
			next.Names = append(next.Names, n)
		}
	}
	if had && next.LSAddress == cur.LSAddress && next.CSRFToken == cur.CSRFToken && next.AgentAPI == cur.AgentAPI && next.AppDataDir == cur.AppDataDir && len(next.Names) == len(cur.Names) {
		return nil
	}
	next.Updated = time.Now().UTC()
	out, _ := json.Marshal(next)
	return writePrivate(liveFile(base, b.Conversation), out)
}

// Load is conv's binding.
func Load(base, conv string) (Binding, bool) {
	if !ValidID(conv) {
		return Binding{}, false
	}
	data, err := os.ReadFile(liveFile(base, conv))
	if err != nil {
		return Binding{}, false
	}
	var b Binding
	if json.Unmarshal(data, &b) != nil || b.Conversation != conv {
		return Binding{}, false
	}
	return b, true
}

// Named are the conversations bound to name, the newest first.
func Named(base, name string) []Binding {
	name = normName(name)
	ents, err := os.ReadDir(filepath.Join(base, "live"))
	if err != nil || name == "" {
		return nil
	}
	var out []Binding
	for _, e := range ents {
		conv, ok := strings.CutSuffix(e.Name(), ".json")
		if !ok || strings.HasPrefix(e.Name(), ".") {
			continue
		}
		b, ok := Load(base, conv)
		if !ok {
			continue
		}
		for _, n := range b.Names {
			if n == name {
				out = append(out, b)
				break
			}
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Updated.After(out[j].Updated) })
	return out
}

// Unbind forgets conv's server (it is gone: refused) or, with all, the
// whole conversation (not found, or archived).
func Unbind(base, conv string, all bool) {
	if !ValidID(conv) {
		return
	}
	if all {
		os.Remove(liveFile(base, conv))
		return
	}
	b, ok := Load(base, conv)
	if !ok || !b.Bound() {
		return
	}
	b.LSAddress, b.CSRFToken = "", ""
	b.Updated = time.Now().UTC()
	out, _ := json.Marshal(b)
	writePrivate(liveFile(base, conv), out)
}

// Liveness is what the conversation's Language Server said.
type Liveness struct {
	Live     bool
	RunState string // RUN_STATE_IDLE, RUN_STATE_RUNNING, ...
	Reason   string // why not live, for a receipt; never holds the token
	Gone     bool   // the server or conversation is gone: forget it
	All      bool   // with Gone: the conversation itself (not found, archived)
	// Blocked: this process may not connect to the server at all (the OS
	// refused the dial: EPERM, EACCES), as in agy's sandbox (j2ks7d). Says
	// nothing about the server.
	Blocked bool
}

// Dial dials a Language Server; nil is a plain TCP dial.
type Dial func(ctx context.Context, network, addr string) (net.Conn, error)

// Check asks b's Language Server for its conversation
// (ConversationService/GetConversation): live when it answers 200 for the
// same id, not archived.
func Check(ctx context.Context, b Binding, timeout time.Duration) Liveness {
	return CheckDial(ctx, b, timeout, nil)
}

// CheckDial is Check, dialling the server with dial.
func CheckDial(ctx context.Context, b Binding, timeout time.Duration, dial Dial) Liveness {
	if !b.Bound() {
		return Liveness{Reason: "not bound: no hug command has run in that conversation's shell yet, so hug does not know its Antigravity server"}
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	body, _ := json.Marshal(map[string]string{"conversationId": b.Conversation})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, "http://"+b.LSAddress+"/product.v1.ConversationService/GetConversation", bytes.NewReader(body))
	if err != nil {
		return Liveness{Reason: "its Antigravity server address " + b.LSAddress + " is not usable"}
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Connect-Protocol-Version", "1")
	req.Header.Set("x-antigravity-csrf-token", b.CSRFToken)
	client := &http.Client{}
	if dial != nil {
		client.Transport = &http.Transport{DialContext: dial}
	}
	resp, err := client.Do(req)
	if err != nil {
		if errors.Is(err, syscall.EPERM) || errors.Is(err, syscall.EACCES) {
			return Liveness{Reason: "this process may not connect to its Antigravity server at " + b.LSAddress + ": " + scrub(err.Error(), b.CSRFToken), Blocked: true}
		}
		if errors.Is(err, syscall.ECONNREFUSED) || strings.Contains(err.Error(), "connection refused") {
			return Liveness{Reason: "its Antigravity server at " + b.LSAddress + " refused the connection (agy has quit)", Gone: true}
		}
		return Liveness{Reason: "its Antigravity server at " + b.LSAddress + " did not answer: " + scrub(err.Error(), b.CSRFToken)}
	}
	defer resp.Body.Close()
	data, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	switch resp.StatusCode {
	case http.StatusOK:
	case http.StatusUnauthorized, http.StatusForbidden:
		return Liveness{Reason: "its Antigravity server at " + b.LSAddress + " refused hug's token (a new agy session: it binds again at the next hug command in its shell)", Gone: true}
	case http.StatusNotFound:
		return Liveness{Reason: "conversation not found on its Antigravity server at " + b.LSAddress, Gone: true, All: true}
	default:
		return Liveness{Reason: fmt.Sprintf("its Antigravity server at %s answered HTTP %d", b.LSAddress, resp.StatusCode)}
	}
	var c struct {
		ID          string `json:"id"`
		Annotations struct {
			Archived bool `json:"archived"`
		} `json:"annotations"`
		State struct {
			RunState string `json:"runState"`
		} `json:"state"`
	}
	if json.Unmarshal(data, &c) != nil || c.ID != b.Conversation {
		return Liveness{Reason: "its Antigravity server at " + b.LSAddress + " answered for another conversation"}
	}
	if c.Annotations.Archived {
		return Liveness{Reason: "the conversation is archived", Gone: true, All: true}
	}
	return Liveness{Live: true, RunState: c.State.RunState}
}

// scrub takes token out of s.
func scrub(s, token string) string {
	if token == "" {
		return s
	}
	return strings.ReplaceAll(s, token, "[token]")
}

// Send hands message to b's conversation through `agy agentapi
// send-message`, with the server and token in that process's environment
// only. nil once agy says it sent it to that id. agentapi exits 0 on its
// own errors, so its JSON decides.
func Send(ctx context.Context, b Binding, title, message string) error {
	exe := b.AgentAPI
	if exe == "" {
		if p, err := exec.LookPath("agy"); err == nil {
			exe = p
		} else {
			return errors.New("no agy to send with (ANTIGRAVITY_AGENTAPI_EXE was not set, and agy is not on PATH)")
		}
	}
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	args := []string{"agentapi", "send-message"}
	if title != "" {
		args = append(args, "--title="+title)
	}
	args = append(args, b.Conversation, message)
	cmd := exec.CommandContext(ctx, exe, args...)
	var env []string
	for _, kv := range os.Environ() {
		if !strings.HasPrefix(kv, "ANTIGRAVITY_") {
			env = append(env, kv)
		}
	}
	cmd.Env = append(env, "ANTIGRAVITY_LS_ADDRESS="+b.LSAddress, "ANTIGRAVITY_CSRF_TOKEN="+b.CSRFToken)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	var r struct {
		Response struct {
			SendMessage *struct {
				RecipientID string `json:"recipientId"`
			} `json:"sendMessage"`
		} `json:"response"`
		Error string `json:"error"`
	}
	jerr := json.Unmarshal(bytes.TrimSpace(out), &r)
	switch {
	case jerr == nil && r.Error != "":
		return errors.New("agy agentapi send-message: " + scrub(oneLine(r.Error), b.CSRFToken))
	case err != nil:
		why := strings.TrimSpace(stderr.String())
		if why == "" {
			why = err.Error()
		}
		return errors.New("agy agentapi send-message: " + scrub(oneLine(why), b.CSRFToken))
	case jerr != nil || r.Response.SendMessage == nil:
		return errors.New("agy agentapi send-message gave no sendMessage answer")
	case r.Response.SendMessage.RecipientID != b.Conversation:
		return errors.New("agy agentapi send-message sent to " + r.Response.SendMessage.RecipientID + ", not " + b.Conversation)
	}
	return nil
}

func oneLine(s string) string { return strings.Join(strings.Fields(s), " ") }

// Deliver hands message to the one live conversation bound to name that
// works in the board's repository (in, given the folder hug's hook saw:
// 1kgdex, 85a5ht's rule): found is false when none is bound to name. Every
// conversation of the name in the repository counts; one is live only
// when its server answers for it (Check) before the send; two live there
// are refused, never guessed; one in another repository is never asked.
// item is staged in its inbox as file first and taken out again when the
// send fails. A conversation the server says is gone is forgotten
// (refused: its server; not found or archived: the conversation).
func Deliver(ctx context.Context, base, name, file, message string, item any, in func(cwd string) bool) (found bool, conv, via, reason string) {
	bs := Named(base, name)
	if len(bs) == 0 {
		return false, "", "", ""
	}
	var live, elsewhere []Binding
	state := map[string]string{}
	for _, b := range bs {
		if !in(b.Cwd) {
			elsewhere = append(elsewhere, b)
			continue
		}
		l := Check(ctx, b, 3*time.Second)
		if !l.Live {
			if l.Gone {
				Unbind(base, b.Conversation, l.All)
			}
			if reason == "" {
				reason = name + "'s Antigravity conversation " + b.Conversation + ": " + l.Reason
			}
			continue
		}
		live = append(live, b)
		state[b.Conversation] = l.RunState
	}
	if len(live) > 1 {
		var ids []string
		for _, b := range live {
			ids = append(ids, b.Conversation)
		}
		return true, "", "", "two live Antigravity conversations named " + name + " in the board's repository (" + strings.Join(ids, ", ") + "): hug cannot tell which, so neither got it"
	}
	if len(live) == 1 {
		b := live[0]
		who := name + "'s Antigravity conversation " + b.Conversation
		if err := Stage(base, b.Conversation, file, item); err != nil {
			return true, "", "", "cannot write " + who + "'s hug inbox: " + err.Error()
		}
		if err := Send(ctx, b, "hug", message); err != nil {
			os.Remove(filepath.Join(InboxDir(base, b.Conversation), safeFile(file)+".json"))
			return true, "", "", who + ": " + err.Error()
		}
		return true, b.Conversation, "Antigravity LS at " + b.LSAddress + " (" + state[b.Conversation] + ")", ""
	}
	if len(elsewhere) > 0 {
		var at []string
		for _, b := range elsewhere {
			f := b.Cwd
			if f == "" {
				f = "a folder hug's hook did not record"
			}
			at = append(at, b.Conversation+" in "+f)
		}
		why := name + "'s Antigravity conversation " + strings.Join(at, ", ") + " works in another repository, which never gets the board's items"
		if reason == "" {
			reason = why
		} else {
			reason += "; " + why
		}
	}
	return true, "", "", reason
}

// InboxDir is conv's inbox.
func InboxDir(base, conv string) string {
	if !ValidID(conv) {
		return filepath.Join(base, "inbox", "_")
	}
	return filepath.Join(base, "inbox", conv)
}

func safeFile(s string) string {
	return strings.Map(func(r rune) rune {
		if r == '/' || r == '\\' || r == '.' || r == 0 {
			return '_'
		}
		return r
	}, s)
}

// Stage writes item into conv's inbox as file.json.
func Stage(base, conv, file string, item any) error {
	if !ValidID(conv) {
		return badID(conv)
	}
	b, err := json.Marshal(item)
	if err != nil {
		return err
	}
	return writePrivate(filepath.Join(InboxDir(base, conv), safeFile(file)+".json"), b)
}

// Inbox lists what hug delivered to conv and waits to see received: each
// file's bytes, keyed by its path.
func Inbox(base, conv string) map[string][]byte {
	if !ValidID(conv) {
		return nil
	}
	dir := InboxDir(base, conv)
	ents, err := os.ReadDir(dir)
	if err != nil || len(ents) == 0 {
		return nil
	}
	out := map[string][]byte{}
	for _, e := range ents {
		if strings.HasPrefix(e.Name(), ".") || !strings.HasSuffix(e.Name(), ".json") {
			continue
		}
		p := filepath.Join(dir, e.Name())
		if b, err := os.ReadFile(p); err == nil {
			out[p] = b
		}
	}
	return out
}

// HintedRun reports whether conv was told how to bind in the agy run pid
// (the process Seen records), and marks it told. A resumed conversation
// runs in a new agy with a server of its own (8bmevh), so it is told once
// per run, not once for ever.
func HintedRun(base, conv string, pid int) bool {
	if !ValidID(conv) {
		return true
	}
	p := filepath.Join(base, "hinted", conv)
	want := strconv.Itoa(pid)
	if b, err := os.ReadFile(p); err == nil && strings.TrimSpace(string(b)) == want {
		return true
	}
	writePrivate(p, []byte(want))
	return false
}

// TranscriptHas reports which tokens a step agy wrote to the conversation
// holds: SYSTEM_MESSAGE or USER_INPUT, never the model's own words
// (PLANNER_RESPONSE) or a tool's output (GENERIC). It reads the last 8 MB
// of the transcript (transcriptPath in a hook's payload).
func TranscriptHas(path string, tokens []string) map[string]bool {
	seen := map[string]bool{}
	f, err := os.Open(path)
	if err != nil || len(tokens) == 0 {
		return seen
	}
	defer f.Close()
	const tail = 8 << 20
	if fi, err := f.Stat(); err == nil && fi.Size() > tail {
		f.Seek(fi.Size()-tail, io.SeekStart)
	}
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 0, 1<<20), 64<<20)
	for sc.Scan() {
		line := sc.Bytes()
		hit := false
		for _, t := range tokens {
			if !seen[t] && bytes.Contains(line, []byte(t)) {
				hit = true
			}
		}
		if !hit {
			continue
		}
		var s struct {
			Type    string `json:"type"`
			Content string `json:"content"`
		}
		if json.Unmarshal(line, &s) != nil || (s.Type != "SYSTEM_MESSAGE" && s.Type != "USER_INPUT") {
			continue
		}
		for _, t := range tokens {
			if strings.Contains(s.Content, t) {
				seen[t] = true
			}
		}
	}
	return seen
}

// writePrivate writes b to f (0600) through a dot file beside it, making
// f's folders 0700.
func writePrivate(f string, b []byte) error {
	dir := filepath.Dir(f)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	tmp := filepath.Join(dir, "."+filepath.Base(f)+".tmp")
	if err := os.WriteFile(tmp, b, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, f)
}
