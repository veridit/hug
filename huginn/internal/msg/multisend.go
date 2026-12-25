package msg

import (
	"context"
	"fmt"
	"io"
	"path/filepath"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/veridit/hug/huginn/internal/harness"
)

// p3jy2y: hug msg send a,b,c "text" and hug msg send board@team "text".
// Each address goes through the ordinary send, so each recipient has its own
// resolution, its own message and its own receipt; a refusal is that
// recipient's, and the others are still sent.

// multiAddress says whether to names more than one addressee: a comma list,
// or the whole board (board@team, REPO@team).
func multiAddress(to string) bool {
	if strings.Contains(to, ",") {
		return true
	}
	_, ok := teamBoard(to)
	return ok
}

// teamBoard is REPO ("board" for the sender's own) of an address REPO@team.
func teamBoard(addr string) (string, bool) {
	left, right, ok := strings.Cut(strings.TrimSpace(addr), "@")
	if !ok || !strings.EqualFold(right, "team") {
		return "", false
	}
	return left, true
}

// liveMembers are the names with a live team file of the board at gitdir: a
// running hug team run, a member that is just starting included (h98fb0), in
// order.
func (e Env) liveMembers(gitdir string) []string {
	if gitdir == "" || e.AgentsDir == "" {
		return nil
	}
	now := time.Now()
	if e.Now != nil {
		now = e.Now()
	}
	l := harness.AddTeamLive(nil, filepath.Dir(e.AgentsDir), gitdir, now)
	if l == nil {
		return nil
	}
	var names []string
	for n := range l.Names {
		names = append(names, n)
	}
	sort.Strings(names)
	return names
}

// sendMany sends a.Text to each address of a.To.
func (e Env) sendMany(c me, a sendArgs) (Reply, error) {
	var elems []string
	for _, el := range strings.Split(a.To, ",") {
		el = strings.TrimSpace(el)
		if el == "" {
			return nil, usage("the address "+strconv.Quote(a.To)+" has an empty name between its commas", `hug msg send a,b,c "text" (names, no empty element)`)
		}
		elems = append(elems, el)
	}
	type target struct{ addr, label string }
	var targets []target
	var refused []Reply
	unplaced := 0 // addresses refused before they named a recipient
	seen := map[string]bool{}
	var twice []string
	add := func(addr, label string) {
		k := strings.ToLower(addr)
		if seen[k] {
			twice = append(twice, label)
			return
		}
		seen[k] = true
		targets = append(targets, target{addr, label})
	}
	refuseOne := func(to string, err error) {
		me, ok := err.(*Error)
		if !ok {
			me = &Error{Problem: err.Error(), Fix: "hug msg who"}
		}
		refused = append(refused, Reply{"to": to, "error": me.Problem, "fix": me.Fix})
	}
	for _, el := range elems {
		left, isTeam := teamBoard(el)
		if !isTeam {
			add(el, el)
			continue
		}
		gitdir, label, err := e.board(c, left)
		if err != nil {
			refuseOne(el, err)
			unplaced++
			continue
		}
		// The live team files of the board, and its coordinator, who is
		// part of the team and usually a session with no team file (crab).
		var members []string
		seenM := map[string]bool{}
		names := e.liveMembers(gitdir)
		if coord := strings.ToLower(coordinatorOf(gitdir)); coord != "" {
			names = append(names, coord)
		}
		for _, n := range names {
			if !strings.EqualFold(n, c.Name) && !seenM[n] {
				seenM[n] = true
				members = append(members, n)
			}
		}
		if len(members) == 0 {
			refuseOne(el, refuse("no live member on "+label+" (no hug team run of it is running, and you are not counted)", "hug team ls"))
			unplaced++
			continue
		}
		for _, n := range members {
			addr := n
			if left != "board" && left != "" {
				addr = n + "@" + left
			}
			add(addr, n)
		}
	}
	// Resolve every address first, then file what resolved together: one commit
	// per post office for the messages, one for their receipts (crab, 6a3thy).
	var outs []*outgoing
	dup := map[string]bool{}
	dupResolved := 0
	var labels []string
	for _, t := range targets {
		one := a
		one.To = t.addr
		o, err := e.prepareSend(c, one)
		if err != nil {
			refuseOne(t.label, err)
			continue
		}
		// "Once" is per recipient, not per address (crab): the same session or
		// starting member reached by two addresses gets one message.
		rk := o.to.Session
		if rk == "" {
			rk = "team:" + o.to.Name
		}
		if dup[rk] {
			twice = append(twice, t.label)
			dupResolved++
			continue
		}
		dup[rk] = true
		outs, labels = append(outs, o), append(labels, t.label)
	}
	groups := map[string][]int{}
	var order []string
	for i, o := range outs {
		k := officeKey(o.office)
		if _, ok := groups[k]; !ok {
			order = append(order, k)
		}
		groups[k] = append(groups[k], i)
	}
	filed := make([]bool, len(outs))
	for _, k := range order {
		files := map[string][]byte{}
		var who []string
		for _, i := range groups[k] {
			for p, b := range outs[i].files {
				files[p] = b
			}
			who = append(who, outs[i].to.Name)
		}
		o := outs[groups[k][0]]
		subject := o.subject
		if len(who) > 1 {
			subject = "hug msg " + o.c.Name + " to " + strings.Join(who, ", ")
		}
		if err := o.office.add(subject, files); err != nil {
			for _, i := range groups[k] {
				refuseOne(labels[i], refuse("could not file the message: "+err.Error(), "hug msg send again; hug msg who shows who you can reach"))
			}
			continue
		}
		for _, i := range groups[k] {
			filed[i] = true
		}
	}
	sk := &sink{batch: true}
	var sent []Reply
	for i, o := range outs {
		if filed[i] {
			sent = append(sent, e.finishSend(o, sk))
		}
	}
	if err := sk.flush(); err != nil {
		refused = append(refused, Reply{"to": "receipts", "error": "could not file the delivery receipts: " + err.Error(), "fix": "hug msg sent (shows what was read)"})
	}
	total := len(targets) + unplaced - dupResolved
	msg := "sent " + strconv.Itoa(len(sent)) + " of " + strconv.Itoa(total)
	if len(twice) > 0 {
		msg += " (" + strings.Join(twice, ", ") + " twice: sent once)"
	}
	r := Reply{"multi": true, "sent": sent, "refused": refused, "message": msg, "next": "hug msg sent"}
	if len(refused) > 0 {
		r["exit_code"] = 1
	}
	return r, nil
}

// printMulti is the text receipt of a send to several: the count, a line per
// message sent, and per recipient refused its problem and its fix.
func printMulti(out io.Writer, r Reply) {
	fmt.Fprintln(out, r["message"])
	sent, _ := r["sent"].([]Reply)
	for _, s := range sent {
		fmt.Fprintln(out, "  "+fmt.Sprint(s["message"]))
	}
	refused, _ := r["refused"].([]Reply)
	for _, f := range refused {
		fmt.Fprintln(out, "refused "+fmt.Sprint(f["to"])+": "+strings.ReplaceAll(fmt.Sprint(f["error"]), "\n", "; "))
		fmt.Fprintln(out, "  fix: "+fmt.Sprint(f["fix"]))
	}
	if n, ok := r["note"].(string); ok {
		fmt.Fprintln(out, "note: "+n)
	}
	if n, ok := r["next"].(string); ok {
		fmt.Fprintln(out, "next: "+n)
	}
}

// roleHolder is, when addr is a role of the sender's board (a built-in role or
// one of the project's ROLE.md), that role and the one live member of the
// board running as it, never the sender (y363q4). "" for an address that is
// not a role. No holder, or two, is refused: a session that is really called
// like a role is reached by its session id.
func (e Env) roleHolder(c me, addr string) (role, holder string, err error) {
	addr = strings.ToLower(strings.TrimSpace(addr))
	if addr == "" || strings.ContainsAny(addr, "@,#") || c.at.GitDir == "" || e.AgentsDir == "" {
		return "", "", nil
	}
	live := harness.TeamLive(filepath.Dir(e.AgentsDir), c.at.GitDir)
	known := false
	for _, r := range e.teamConfig(repoOf(c.at.GitDir)).RoleNames() {
		known = known || r == addr
	}
	for _, m := range live {
		known = known || m.Role == addr
	}
	if !known {
		return "", "", nil
	}
	var holders []string
	for _, m := range live {
		if m.Role == addr && !strings.EqualFold(m.Name, c.Name) {
			holders = append(holders, m.Name)
		}
	}
	sort.Strings(holders)
	// A live session that does not hold the role but is called like it: two
	// recipients, so refused and both named, never picked silently (crab).
	var other, ids []string
	if !slices.Contains(holders, addr) {
		if s, ok := e.liveJcode(addr); ok {
			other, ids = append(other, "jcode session "+s.ID+inFolder(s.Folder)), append(ids, s.ID)
		}
		if ag, ok := e.agentNamed(context.Background(), addr); ok && e.agentLive(context.Background(), ag) {
			other, ids = append(other, harnessLabel(ag.Harness)+" "+ag.ID+inFolder(ag.Folder)), append(ids, ag.ID)
		}
	}
	if len(other) > 0 {
		who := "no live holder"
		fix := ""
		if len(holders) > 0 {
			who = "held by " + strings.Join(holders, " and ")
			fix = `hug msg send ` + holders[0] + ` "text" (the role's holder), or `
		}
		return "", "", refuse(addr+" is a role of this board ("+who+") and also the name of "+strings.Join(other, " and ")+"; nothing was sent",
			fix+`hug msg send `+ids[0]+` "text" (that session, by its id)`)
	}
	switch len(holders) {
	case 0:
		return "", "", refuse("no live "+addr+" on this board (no hug team run as "+addr+" is running, you are not counted); nothing was sent", "hug team ls")
	case 1:
		return addr, holders[0], nil
	}
	return "", "", refuse(addr+" has "+strconv.Itoa(len(holders))+" live holders on this board: "+strings.Join(holders, " and ")+"; nothing was sent",
		`hug msg send `+holders[0]+` "text" (or to one of the others by its name)`)
}
