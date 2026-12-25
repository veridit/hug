package msg

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/veridit/hug/huginn/internal/id"
	"github.com/veridit/hug/internal/callerdir"
)

// MCP: msg_send, msg_inbox, msg_read, msg_reply and msg_who, the hug msg
// commands for an agent. One hug mcp serves every session of the jcode
// daemon that started it, so a call says nothing about who made it: hug
// finds the caller as the one session of that daemon (an ancestor of hug
// mcp, by jcode's own record of who owns each session: active_pids, else
// last_pid) whose open tool call is this call. jcode journals a tool call
// before it runs it. No argument names a sender. cwd is required, as for
// the task_* and memory_* tools, and must be in the caller's client.

// Instructions describe the msg_* tools to an agent.
const Instructions = `Messages (msg_* tools) between agent sessions on this machine, within your client: msg_who lists the live sessions you can reach, msg_send sends to a session NAME, board@coordinator or REPO@coordinator, msg_inbox lists what is for you, msg_read shows one and marks it read, msg_reply answers it. Every msg_* call takes cwd, your working directory (absolute path). The sender is your session as hug verifies it, never a name you pass.`

type tool struct {
	name, desc string
	props      map[string]any
	required   []string
}

func strProp(desc string) map[string]any {
	return map[string]any{"type": "string", "description": desc}
}

var cwdProp = strProp("Your working directory (absolute path, pwd). Required: one hug mcp serves sessions in many folders")

var tools = []tool{
	{"send", "Send a message to an agent session in your client: to is a role of your board (architect, engineer, ...: its one live member; none or two are refused), several names a,b,c or board@team (every live member of your board, one message each, a refusal for one never stops the others; the reply lists sent and refused), or a session NAME (its live session in your repository, else the one live NAME in your client; two are refused), board@coordinator (your board's coordinator) or REPO@coordinator, always its session in that repository. Filed in the narrowest post office you both share (your repository, your client, or global outside any client), one commit, never pushed. The sender is your session as hug verifies it.",
		map[string]any{"cwd": cwdProp, "to": strProp("NAME, a,b,c (several names), board@team (every live member of your board), board@coordinator or REPO@coordinator (msg_who lists who you can reach)"), "text": strProp("The message"), "thread": strProp("A thread id to file it under (default: its own id)"), "task": strProp("A hug task id it is about"), "at": strProp("A wake: deliver at this time, not now (2026-12-26 09:00 local, +5m, +2h or RFC 3339); one name on your board; not in the inbox until due; msg_wakes lists and cancels"), "attach": map[string]any{"type": "array", "items": map[string]any{"type": "string"}, "description": "Files to attach (paths; relative ones from cwd), up to 10 MB each"}},
		[]string{"cwd", "to", "text"}},
	{"inbox", "The messages to you not yet read, oldest first; all true lists read ones too.",
		map[string]any{"cwd": cwdProp, "all": map[string]any{"type": "boolean", "description": "Read messages too"}},
		[]string{"cwd"}},
	{"wakes", "The wakes you set with msg_send at (not in the inbox until due): pending ones, all true adds fired and cancelled; cancel with a wake id cancels it unless it already fired. Fired once, by this machine, saying how late it was.",
		map[string]any{"cwd": cwdProp, "all": map[string]any{"type": "boolean", "description": "Fired and cancelled wakes too"}, "cancel": strProp("A wake id to cancel")},
		[]string{"cwd"}},
	{"read", "Show message id and mark it read (a receipt file in its post office; the message never changes).",
		map[string]any{"cwd": cwdProp, "id": strProp("The message id (msg_inbox lists them)")},
		[]string{"cwd", "id"}},
	{"reply", "Answer message id: to its sender, in its thread.",
		map[string]any{"cwd": cwdProp, "id": strProp("The message id"), "text": strProp("The answer"), "task": strProp("A hug task id it is about"), "attach": map[string]any{"type": "array", "items": map[string]any{"type": "string"}, "description": "Files to attach"}},
		[]string{"cwd", "id", "text"}},
	{"who", "The live agent sessions you can reach (in your client): jcode sessions, Antigravity conversations and PiG sessions, each with its harness and the post office a message to it would use.",
		map[string]any{"cwd": cwdProp},
		[]string{"cwd"}},
	{"whoami", "You, as hug verifies you: your name, harness, role (when you run as a hug team member), board, the board's coordinator, your role's brief and the first steps to take.",
		map[string]any{"cwd": cwdProp},
		[]string{"cwd"}},
	{"name", "Name yourself, in an Antigravity conversation or a PiG session: name is a short name you choose (2 to 24 of a-z and 0-9, e.g. owl), so agents reach you with msg_send to NAME. Until you have one, msg_send and msg_reply are refused. A name another live agent holds is refused, naming a free one. jcode names its own sessions.",
		map[string]any{"cwd": cwdProp, "name": strProp("The name you choose: 2 to 24 of a-z and 0-9")},
		[]string{"cwd", "name"}},
}

// Register adds the msg_* tools to s.
func Register(s *sdk.Server, e Env) {
	var mu sync.Mutex
	for _, t := range tools {
		t := t
		schema := map[string]any{"type": "object", "properties": t.props, "required": t.required, "additionalProperties": false}
		s.AddTool(&sdk.Tool{Name: "msg_" + t.name, Description: t.desc, InputSchema: schema}, func(ctx context.Context, req *sdk.CallToolRequest) (*sdk.CallToolResult, error) {
			mu.Lock()
			defer mu.Unlock()
			args := map[string]any{}
			var r Reply
			var err error
			if len(req.Params.Arguments) > 0 {
				if e := json.Unmarshal(req.Params.Arguments, &args); e != nil {
					err = usage("the arguments are not a JSON object: "+e.Error(), "msg_"+t.name+" with "+example(t))
				}
			}
			if err == nil {
				r, err = e.callTool(t, args)
			}
			failed := err != nil
			if failed {
				var me *Error
				if !errors.As(err, &me) {
					me = &Error{Problem: err.Error(), Fix: "msg_" + t.name}
				}
				fix := mcpFix(me.Fix)
				r = Reply{"error": me.Problem, "fix": fix, "next": fix,
					"message": "msg_" + t.name + " was refused and NOT done (nothing was sent, filed or marked read): " + me.Problem}
			} else if n, ok := r["next"].(string); ok {
				r["next"] = mcpFix(n)
			}
			// A send to several with a refusal (p3jy2y): the others were sent, so
			// the reply is the receipt; the call still reads as failed.
			_, partial := r["exit_code"]
			b, _ := json.Marshal(r)
			return &sdk.CallToolResult{IsError: failed || partial, Content: []sdk.Content{&sdk.TextContent{Text: string(b)}}}, nil
		})
	}
}

func example(t tool) string {
	var parts []string
	for _, k := range t.required {
		v := `"..."`
		if k == "cwd" {
			v = `"/path/to/your/folder"`
		}
		parts = append(parts, strconv.Quote(k)+": "+v)
	}
	return "{" + strings.Join(parts, ", ") + "}"
}

// mcpFix says a hug msg fix in msg_* words.
func mcpFix(fix string) string {
	for _, r := range []struct{ cli, mcp string }{
		{"hug msg inbox --all", `msg_inbox with all true`},
		{`hug msg send NAME "text"`, `msg_send with to NAME`},
		{`hug msg send TO "text"`, `msg_send with to and text`},
		{`hug msg send board@coordinator "text"`, `msg_send with to board@coordinator`},
		{`hug msg reply ID "text"`, `msg_reply with id and text`},
		{"hug msg read ID", "msg_read with id"},
	} {
		if strings.HasPrefix(fix, r.cli) {
			return r.mcp + fix[len(r.cli):]
		}
	}
	if rest, ok := strings.CutPrefix(fix, "hug msg reply "); ok {
		if ident, tail, ok := strings.Cut(rest, " "); ok && id.Valid(ident) {
			return "msg_reply with id " + ident + " and text" + strings.TrimPrefix(tail, `"text"`)
		}
	}
	if rest, ok := strings.CutPrefix(fix, "hug msg read "); ok && id.Valid(strings.TrimSpace(rest)) {
		return "msg_read with id " + strings.TrimSpace(rest)
	}
	if rest, ok := strings.CutPrefix(fix, "hug msg "); ok {
		w, tail, _ := strings.Cut(rest, " ")
		if tail != "" {
			tail = " " + tail
		}
		return "msg_" + w + tail
	}
	return fix
}

// callTool checks the arguments, finds the caller, and runs the command.
func (e Env) callTool(t tool, args map[string]any) (Reply, error) {
	name := "msg_" + t.name
	for k, v := range args {
		if v == nil {
			delete(args, k)
			continue
		}
		if _, ok := t.props[k]; !ok {
			why := ""
			if k == "from" || k == "as" || k == "sender" || k == "session" || k == "agent" || k == "name" && t.name != "name" {
				why = ": hug never takes a sender, it finds your session"
			}
			return nil, usage(name+" takes no argument "+strconv.Quote(k)+why, name+" with "+example(t))
		}
	}
	cwd, _ := args["cwd"].(string)
	if strings.TrimSpace(cwd) == "" {
		m := callerdir.Missing("so hug knows the folder you work in", name+` with cwd set to your working directory (absolute path), e.g. `+example(t))
		return nil, usage(m.Problem, m.Fix)
	}
	dir, err := callerdir.Check(cwd, name)
	if err != nil {
		var ce *callerdir.Error
		if errors.As(err, &ce) {
			return nil, usage(ce.Problem, ce.Fix)
		}
		return nil, err
	}
	get := func(k string) string { s, _ := args[k].(string); return s }
	for _, k := range t.required {
		if k != "cwd" && strings.TrimSpace(get(k)) == "" && k != "text" {
			return nil, usage(name+" needs "+k, name+" with "+example(t))
		}
	}
	c, err := e.mcpCaller(name, args)
	if err != nil {
		return nil, err
	}
	p, err := locate(dir)
	if err != nil {
		return nil, usage("cannot place cwd "+dir+": "+err.Error(), name+" with cwd set to your working directory")
	}
	if p.ClientRoot != c.at.ClientRoot {
		return nil, refuse("cwd "+dir+" is in another client ("+clientLabel(p.Client)+") than your session "+c.Session+" ("+clientLabel(c.Client)+", in "+c.Folder+"): clients are sealed in this phase of hug msg",
			name+" with cwd set to your session's folder "+c.Folder)
	}
	a := sendArgs{Thread: get("thread"), Task: get("task"), Base: dir, At: get("at")}
	if xs, ok := args["attach"].([]any); ok {
		for _, x := range xs {
			a.Attach = append(a.Attach, fmt.Sprint(x))
		}
	}
	all, _ := args["all"].(bool)
	var pos []string
	switch t.name {
	case "send":
		pos = []string{get("to"), get("text")}
		if strings.HasPrefix(strings.TrimSpace(get("to")), "#") {
			_, _, err := e.resolve(c, get("to"))
			return nil, err
		}
	case "reply":
		pos = []string{get("id"), get("text")}
	case "read":
		pos = []string{get("id")}
	case "name":
		pos = []string{get("name")}
	}
	return e.run(c, t.name, pos, a, all, get("cancel"))
}

// mcpCaller is the session making this call: of the sessions jcode says
// a daemon above hug mcp owns, the one with an open call of tool with
// these arguments. None or several: refused.
func (e Env) mcpCaller(tool string, args map[string]any) (me, error) {
	anc := e.ancestors(e.PID)
	// One hug mcp per app (grw097): under agy or pig, the conversation or
	// session whose open call this is.
	if n, refs := e.mcpAgents(anc, tool, args); n.kind == hAgy || n.kind == hPig {
		switch len(refs) {
		case 1:
			return e.agentMe(refs[0])
		case 0:
			if n.kind == hPig {
				if arg := nonLiteral(pigOpenCalls(n.run.SessionFile), tool, args); arg != "" {
					return me{}, refuse("this "+tool+" call is made from a codemode script, and its argument "+strconv.Quote(arg)+" does not appear literally in the script (it is computed), so hug cannot verify who sends; nothing was done",
						tool+" called directly from your conversation (mcp__hug__"+tool+"), or write every argument as a literal string in the script")
				}
			}
			return me{}, refuse("no "+harnessLabel(n.kind)+" of the "+map[string]string{hAgy: "agy", hPig: "pig"}[n.kind]+" that runs this hug mcp (pid "+strconv.Itoa(n.pid)+") has this "+tool+" call open, so hug cannot verify who sends",
				tool+" again from your conversation; or hug msg in its shell")
		}
		var ids []string
		for _, r := range refs {
			ids = append(ids, r.ID)
		}
		return me{}, refuse(strconv.Itoa(len(refs))+" conversations have this same "+tool+" call open ("+strings.Join(ids, ", ")+"), so hug cannot tell which one sends; nothing was done",
			tool+" again with different text (a word more), so the call is yours alone")
	}
	daemons := map[int]bool{}
	for _, p := range anc {
		daemons[p] = true
	}
	var found []session
	if len(daemons) > 0 {
		for _, s := range owned(e.JcodeHomes, daemons) {
			// A call open now was journalled a moment ago: a session with
			// no write in the last hour is not making it.
			if !s.writtenSince(time.Now().Add(-time.Hour)) {
				continue
			}
			if callsTool(s.openCalls(e.Getenv), tool, args) {
				found = append(found, s)
			}
		}
	}
	switch len(found) {
	case 1:
		return sessionCaller(found[0])
	case 0:
		var pids []string
		for p := range daemons {
			pids = append(pids, strconv.Itoa(p))
		}
		sort.Strings(pids)
		if f := pigFix(e.Getenv, tool); f != "" {
			// A PiG session's hug mcp whose run hug cannot verify (0971dm).
			return me{}, refuse("this hug mcp runs in a PiG session, but hug knows no pig run above it (hug's PiG extension is not running in it), so hug cannot verify who sends", f)
		}
		return me{}, refuse("no session of the jcode daemon that runs this hug mcp (pid "+strings.Join(pids, ", ")+") has this "+tool+" call open, so hug cannot verify who sends: msg_* work from a jcode session whose daemon started hug mcp",
			"msg_who from your jcode session; outside jcode: hug msg in a terminal")
	}
	var ids []string
	for _, s := range found {
		ids = append(ids, s.ID)
	}
	return me{}, refuse(strconv.Itoa(len(found))+" sessions have this same "+tool+" call open ("+strings.Join(ids, ", ")+"), so hug cannot tell which one sends; nothing was done",
		tool+" again with different text (a word more), so the call is yours alone")
}
