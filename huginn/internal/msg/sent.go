package msg

import (
	"encoding/json"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/veridit/hug/huginn/internal/task"
	"github.com/veridit/hug/huginn/piginbox"
)

// hug msg sent (zksqhy): the caller's own messages with what became of
// each, read from the receipts inbox and read already file: a read
// receipt, a delivered receipt (a push), or none. No new state.

const (
	stateRead      = "read"
	stateDelivered = "delivered"
	stateUnread    = "unread"
	stateNobody    = "nobody will read it"
	sentLimit      = 20
)

// sentBy reports whether message m was sent by caller c: by its session, at
// a terminal by its user.
func sentBy(c me, m Message) bool {
	if c.Session != "" {
		return m.From.Session == c.Session && m.From.Harness == c.Harness
	}
	return m.From.Harness == hTerminal && m.From.Name == c.Name
}

// nobodyReads reports whether m, not read, can never be: it went to a PiG
// session that is over, and hug team run has since given its name to a new
// member (az7zxy: forEarlierHolder, the rule inbox already uses).
func (e Env) nobodyReads(m Message) bool {
	if p, ok := piginbox.RunOf(e.PigDirs, m.To.Session); ok && !p.ExtensionGone {
		return false
	}
	return e.forEarlierHolder(me{Party: m.To}, m)
}

// taskHolder is the first assignee of task id on repository gitdir's task
// branch, "" when there is none.
func taskHolder(gitdir, id string) string {
	if gitdir == "" || len(id) < 2 {
		return ""
	}
	path := id[:1] + "/" + id + ".md"
	for _, r := range []string{"refs/heads/hug/tasks", "refs/remotes/origin/hug/tasks"} {
		if b, err := gitDir(gitdir, nil, nil, "cat-file", "blob", r+":"+path); err == nil {
			if d := task.Parse(path, []byte(b)); len(d.Task.Assignee) > 0 {
				return strings.ToLower(d.Task.Assignee[0])
			}
			return ""
		}
	}
	return ""
}

// sentFix is the command that sends m's text again to someone who will read
// it: the member who holds its task, else the board's coordinator.
func sentFix(c me, m Message) string {
	if h := taskHolder(c.at.GitDir, m.Task); h != "" && m.Task != "" {
		return commandLine("hug msg send "+h, []string{m.Text, "--task", m.Task})
	}
	return commandLine("hug msg send board@coordinator", []string{m.Text})
}

func age(d time.Duration) string {
	switch {
	case d < time.Minute:
		return strconv.Itoa(int(d.Seconds())) + "s"
	case d < time.Hour:
		return strconv.Itoa(int(d.Minutes())) + "m"
	case d < 48*time.Hour:
		return strconv.Itoa(int(d.Hours())) + "h"
	}
	return strconv.Itoa(int(d.Hours()/24)) + "d"
}

// firstWords is the first line of text, cut at 60 characters.
func firstWords(text string) string {
	l, _, _ := strings.Cut(strings.TrimSpace(text), "\n")
	if r := []rune(l); len(r) > 60 {
		return string(r[:60]) + "..."
	}
	return l
}

// sent lists c's messages: the unread ones (and those nobody will read)
// oldest first, then the rest newest first, the last sentLimit of them;
// unreadOnly leaves out the read ones (delivered is not read).
func (e Env) sent(c me, unreadOnly bool) (Reply, error) {
	type item struct {
		m     Message
		state string
	}
	var open, done []item
	for _, o := range e.offices(c.at) {
		files := o.readAll("msg")
		if len(files) == 0 {
			continue
		}
		read, delivered := map[string]bool{}, map[string]bool{}
		paths := map[string]bool{}
		for _, p := range o.list("receipt") {
			paths[p] = true
			parts := strings.Split(p, "/")
			if len(parts) != 3 {
				continue
			}
			switch {
			case strings.HasPrefix(parts[2], "read-"):
				read[parts[1]] = true
			case strings.HasPrefix(parts[2], "delivered-"):
				delivered[parts[1]] = true
			}
		}
		var ms []Message
		for _, b := range files {
			var m Message
			if json.Unmarshal(b, &m) == nil && m.ID != "" && sentBy(c, m) {
				ms = append(ms, m)
			}
		}
		wr := wakeReceipts(o, ms, paths)
		for _, m := range ms {
			if e.hidden(m, wr[m.ID]) {
				continue
			}
			switch {
			case read[m.ID]:
				done = append(done, item{m, stateRead})
			case e.nobodyReads(m):
				open = append(open, item{m, stateNobody})
			case delivered[m.ID]:
				done = append(done, item{m, stateDelivered})
			default:
				open = append(open, item{m, stateUnread})
			}
		}
	}
	older := func(a, b Message) bool { return a.At < b.At || a.At == b.At && a.ID < b.ID } // stamps: text order (messages are RFC 3339 UTC)
	sort.SliceStable(open, func(i, j int) bool { return older(open[i].m, open[j].m) })
	sort.SliceStable(done, func(i, j int) bool { return older(done[j].m, done[i].m) })
	all := open
	for _, it := range done {
		if !unreadOnly || it.state != stateRead {
			all = append(all, it)
		}
	}
	if len(all) > sentLimit {
		all = all[:sentLimit]
	}
	now := e.Now()
	out := []Reply{}
	for _, it := range all {
		to := it.m.To.Name
		if to == "" {
			to = it.m.To.Session
		}
		r := Reply{"id": it.m.ID, "state": it.state, "to": to, "at": it.m.At, "text": firstWords(it.m.Text), "task": it.m.Task}
		if at, err := time.Parse(time.RFC3339, it.m.At); err == nil {
			r["age"] = age(now.Sub(at))
		} else {
			r["age"] = "?"
		}
		if it.state == stateNobody {
			r["fix"] = sentFix(c, it.m)
		}
		out = append(out, r)
	}
	next := "hug msg send NAME \"text\""
	if len(open) > 0 {
		next = "hug msg sent --unread"
	}
	return Reply{"for": c.Party, "sent": out, "unread": len(open), "next": next}, nil
}
