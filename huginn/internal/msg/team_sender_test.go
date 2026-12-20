package msg

import (
	"encoding/json"
	"strings"
	"testing"
)

// 9dks0z: hug team run tells the coordinator as the member, in-process:
// the stored message names the member (harness team), never the OS user.
func TestSendAsMemberNamesTheMember(t *testing.T) {
	w := newWorld(t)
	setCoordinator(t, w.repoA, "alfred")
	r, err := w.env(w.repoA).SendAsMember("wren2", w.worktreeA, "board@coordinator", "wren2's session ended")
	if err != nil {
		t.Fatal(err)
	}
	var m Message
	if err := json.Unmarshal([]byte(w.show(w.repoOffice(w.repoA), "msg/"+r["id"].(string)+".json")), &m); err != nil {
		t.Fatal(err)
	}
	if m.From.Name != "wren2" || m.From.Harness != "team" || m.From.Folder != canonical(w.worktreeA) {
		t.Errorf("stored sender = %+v, want name wren2, harness team, folder %s", m.From, canonical(w.worktreeA))
	}
	if m.To.Session != w.sessions["alfred"] {
		t.Errorf("addressee = %+v, want alfred's session %s", m.To, w.sessions["alfred"])
	}
	if got := pushText(m); !strings.HasPrefix(got, "hug msg from wren2 (team, ") {
		t.Errorf("pushText = %q, want it to start 'hug msg from wren2 (team, '", got)
	}
}

// 9dks0z: a reply to a team message lands in the member's own inbox: the
// pig run named wren2 in the same repository, and no other name.
func TestTeamMessageIsMineForTheMember(t *testing.T) {
	to := Party{Name: "wren2", Harness: "team", Repo: "/r"}
	m := Message{To: to}
	var e Env
	if !e.mine(me{Party: Party{Name: "wren2", Harness: hPig, Session: "s1", Repo: "/r"}}, m) {
		t.Error("wren2's pig session does not see the reply")
	}
	for _, c := range []Party{{Name: "wren3", Harness: hPig, Session: "s2", Repo: "/r"}, {Name: "wren2", Harness: hPig, Session: "s3", Repo: "/other"}, {Name: "wren2", Harness: hTerminal, Repo: "/r"}} {
		if e.mine(me{Party: c}, m) {
			t.Errorf("%+v sees a reply meant for wren2 in /r", c)
		}
	}
}

// h31csj: hug team run wakes a member that waited on a CI run with a message
// from "ci" (harness team), addressed to the member by name: the member's
// session gets it, and the line says hug spoke, not the member or a person.
func TestSendAsCINamesCIAndReachesTheMember(t *testing.T) {
	w := newWorld(t)
	setCoordinator(t, w.repoA, "alfred")
	r, err := w.env(w.repoA).SendAsMember("ci", w.worktreeA, "alfred", "hug: CI run 777 finished")
	if err != nil {
		t.Fatal(err)
	}
	var m Message
	if err := json.Unmarshal([]byte(w.show(w.repoOffice(w.repoA), "msg/"+r["id"].(string)+".json")), &m); err != nil {
		t.Fatal(err)
	}
	if m.From.Name != "ci" || m.From.Harness != "team" || m.To.Session != w.sessions["alfred"] {
		t.Errorf("stored = from %+v to %+v; want from ci (team) to alfred's session %s", m.From, m.To, w.sessions["alfred"])
	}
	if got := pushText(m); !strings.HasPrefix(got, "hug msg from ci (team, ") {
		t.Errorf("pushText = %q", got)
	}
}
