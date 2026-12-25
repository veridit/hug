package msg

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// teamLiveRole is teamLiveFile with the role the run was started in.
func (w *world) teamLiveRole(name, repo, role string) {
	w.t.Helper()
	dir := filepath.Join(w.root, "data", "team", "live")
	must(w.t, os.MkdirAll(dir, 0o755))
	b, _ := json.Marshal(map[string]any{"pid": os.Getpid(), "role": role, "board": w.repoOffice(repo), "started": time.Now().UTC().Format(time.RFC3339)})
	must(w.t, os.WriteFile(filepath.Join(dir, name+".json"), b, 0o644))
}

// y363q4 check 1: send architect reaches the member that runs as architect on
// this board; a run of another board does not count.
func TestSendToARoleReachesItsHolder(t *testing.T) {
	w := newWorld(t)
	w.teamLiveRole("finch", w.repoA, "architect")
	w.teamLiveRole("wren", w.repoA, "engineer")
	w.teamLiveRole("zed", w.repoB, "architect") // another board
	r, code, out := w.cli(w.sessions["alice"], "send", "architect", "design question")
	if code != 0 || str(r, "to", "name") != "finch" {
		t.Fatalf("send architect: exit %d, to %q, want finch\n%s", code, str(r, "to", "name"), out)
	}
	// Check 2: the receipt names role and member.
	if str(r, "role") != "architect" || !strings.HasPrefix(str(r, "message"), "architect is finch: ") {
		t.Fatalf("the receipt does not name role and member: role %q, message %q", str(r, "role"), str(r, "message"))
	}
}

// Two holders of the role: refused, both named, nothing filed.
func TestSendToARoleWithTwoHoldersIsRefusedNamingBoth(t *testing.T) {
	w := newWorld(t)
	w.teamLiveRole("finch", w.repoA, "architect")
	w.teamLiveRole("lynx", w.repoA, "architect")
	before := w.commits(w.repoOffice(w.repoA))
	_, code, out := w.cli(w.sessions["alice"], "send", "architect", "who?")
	if code != 1 || !strings.Contains(out, "finch") || !strings.Contains(out, "lynx") || !strings.Contains(out, "hug msg send finch") {
		t.Fatalf("exit %d, want 1 naming finch and lynx with a send NAME fix\n%s", code, out)
	}
	if after := w.commits(w.repoOffice(w.repoA)); after != before {
		t.Fatalf("a message was filed: commits %d -> %d", before, after)
	}
}

// No holder: refused with the fix; the word is still a role, not a missing name.
func TestSendToARoleWithNoHolderIsRefused(t *testing.T) {
	w := newWorld(t)
	w.teamLiveRole("zed", w.repoB, "architect")
	_, code, out := w.cli(w.sessions["alice"], "send", "architect", "anyone?")
	if code != 1 || !strings.Contains(out, "no live architect") || !strings.Contains(out, "hug team ls") {
		t.Fatalf("exit %d, want 1: no live architect on this board, fix hug team ls\n%s", code, out)
	}
}

// A role in a list goes through the same one-recipient path, with the others.
func TestSendToARoleInAListAndTheTwoHolderRefusalIsPerRecipient(t *testing.T) {
	w := newWorld(t)
	w.jcodeDaemon()
	w.teamLiveRole("finch", w.repoA, "architect")
	w.teamLiveRole("lynx", w.repoA, "architect")
	w.teamLiveRole("wren", w.repoA, "engineer")
	r, code, out := w.cli(w.sessions["alice"], "send", "engineer,architect", "hi")
	if code != 1 || len(receipts(r, "sent")) != 1 || str(receipts(r, "sent")[0], "to", "name") != "wren" || len(receipts(r, "refused")) != 1 || str(receipts(r, "refused")[0], "to") != "architect" {
		t.Fatalf("exit %d: want wren sent and architect refused\n%s", code, out)
	}
}

// crab (xmyc5m): a live session that does not hold the role but is called like
// it: refused, both named with their ids, never picked silently.
func TestSendToARoleThatIsAlsoASessionNameIsRefusedNamingBoth(t *testing.T) {
	w := newWorld(t)
	w.jcodeDaemon()
	w.teamLiveRole("finch", w.repoA, "architect")
	other := w.addSession("architect", w.repoB, w.daemon)
	before := w.commits(w.clientOffice()) + w.commits(w.repoOffice(w.repoA))
	_, code, out := w.cli(w.sessions["alice"], "send", "architect", "which one?")
	if code != 1 || !strings.Contains(out, other) || !strings.Contains(out, "finch") || !strings.Contains(out, "hug msg send "+other) {
		t.Fatalf("exit %d, want 1 naming session %s and finch, with both fixes\n%s", code, other, out)
	}
	if after := w.commits(w.clientOffice()) + w.commits(w.repoOffice(w.repoA)); after != before {
		t.Fatalf("a message was filed")
	}
	// With no holder the live session of that name is still not picked silently.
	w2 := newWorld(t)
	w2.jcodeDaemon()
	other = w2.addSession("architect", w2.repoB, w2.daemon)
	_, code, out = w2.cli(w2.sessions["alice"], "send", "architect", "hi")
	if code != 1 || !strings.Contains(out, other) {
		t.Fatalf("no holder, one session named architect: exit %d, want 1 naming %s\n%s", code, other, out)
	}
}

// A member that is itself called like its role is the holder, not a second recipient.
func TestSendToARoleHeldByAMemberOfThatNameIsNotAConflict(t *testing.T) {
	w := newWorld(t)
	w.jcodeDaemon()
	holder := w.addSession("architect", w.repoA, w.daemon)
	w.teamLiveRole("architect", w.repoA, "architect")
	r, code, out := w.cli(w.sessions["alice"], "send", "architect", "hi")
	if code != 0 || str(r, "to", "session") != holder {
		t.Fatalf("exit %d, to %q, want the member's session %s\n%s", code, str(r, "to", "session"), holder, out)
	}
}
