package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// sessionWriter writes jcode session files into a's JCODE_HOME, as
// TestLintStaleOwnerSessions does.
func sessionWriter(t *testing.T, a *App) func(file, status string, ago time.Duration) {
	t.Helper()
	sessions := filepath.Join(a.Env["JCODE_HOME"], "sessions")
	if err := os.MkdirAll(sessions, 0o700); err != nil {
		t.Fatal(err)
	}
	quote := func(s string) string { b, _ := json.Marshal(s); return string(b) }
	return func(file, status string, ago time.Duration) {
		t.Helper()
		name := strings.Split(file, "_")[1]
		body := `{"id":"` + strings.TrimSuffix(file, ".json") + `","title":"worker","messages":[],"working_dir":` + quote(a.Cwd) + `,"short_name":"` + name + `","status":"` + status + `","last_pid":1}`
		p := filepath.Join(sessions, file)
		if err := os.WriteFile(p, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
		at := time.Now().Add(-ago)
		if err := os.Chtimes(p, at, at); err != nil {
			t.Fatal(err)
		}
	}
}

// yf39ya check 4: hug task sync gives a doing task whose worker's session
// ended to the live coordinator, stage kept, with one History line; lint
// never says it (stale-owner left lint, fxd9xd): the coordinator's
// next --mine names the gone owner's task with the step hug task sync. A
// live worker's task, a person's, a name no session knows, and every task
// when the coordinator has gone too, stay where they are.
func TestGoneWorkerHandsToCoordinator(t *testing.T) {
	t.Parallel()
	a := app(t)
	execute(t, a, "init")
	execute(t, a, "people", "add", "jhf", "jorgen@veridit.no", "--name", "Jørgen H. Fjeld")
	execute(t, a, "coordinator", "crab")
	session := sessionWriter(t, a)
	session("session_orca_1794905151412_33a1.json", "Closed", 3*time.Hour)
	session("session_seal_1795000000000_aaaa.json", "Active", time.Minute)
	session("session_crab_1795000000001_bbbb.json", "Active", time.Minute)
	ids := map[string]string{}
	for _, who := range []string{"orca", "seal", "jhf"} {
		ids[who] = newTicket(t, a, "Owned by "+who)
		model := "claude-opus-5-5"
		if who == "jhf" {
			model = "human"
		}
		execute(t, a, "take", ids[who], "--as", who, "--model", model)
	}
	execute(t, a, "wait", ids["orca"], "CI run 7", "--as", "orca")

	// The coordinator's next names it and does not write; the step is the
	// sync. Lint has no stale-owner code.
	before := taskFile(t, a, ids["orca"])
	r := execute(t, a, "next", "--mine", "--as", "crab")
	rows, _ := r["gone_owners"].([]Reply)
	if len(rows) != 1 || rows[0]["id"] != ids["orca"] || r["next"] != "hug task sync" || !strings.Contains(r["message"].(string), "owner orca of "+ids["orca"]+" has had no live session") {
		t.Fatalf("crab's next before the sync: %v", r)
	}
	if taskFile(t, a, ids["orca"]) != before {
		t.Fatal("next wrote the task")
	}
	if _, out := runText(a, "lint", "--code", "stale-owner"); !strings.Contains(out, "unknown code stale-owner") {
		t.Fatalf("lint still knows stale-owner:\n%s", out)
	}

	r = execute(t, a, "sync")
	if hs, _ := r["handovers"].([]string); len(hs) != 1 || !strings.Contains(hs[0], ids["orca"]+": handed to crab: orca's session ended (closed ") {
		t.Fatalf("sync handovers %v", r["handovers"])
	}
	tk := stateOf(t, a, ids["orca"])
	if strings.Join(tk.Assignee, ",") != "crab" || tk.Stage != "waiting" || tk.Fields["waiting_on"] != "CI run 7" {
		t.Fatalf("orca's task: assignee %v stage %s fields %v", tk.Assignee, tk.Stage, tk.Fields)
	}
	if f := taskFile(t, a, ids["orca"]); strings.Count(f, "handed to crab: orca's session ended") != 1 {
		t.Fatalf("History:\n%s", f)
	}
	for _, who := range []string{"seal", "jhf"} {
		if tk := stateOf(t, a, ids[who]); strings.Join(tk.Assignee, ",") != who {
			t.Fatalf("%s's task moved to %v", who, tk.Assignee)
		}
	}
	if _, out := runText(a, "next", "--mine", "--as", "crab"); strings.Contains(out, "no live session") {
		t.Fatalf("gone owners after the handover:\n%s", out)
	}
	// Again: nothing new.
	if r := execute(t, a, "sync"); r["handovers"] != nil {
		t.Fatalf("second sync handed over %v", r["handovers"])
	}

	// The coordinator gone too: nothing is handed over; its next names
	// seal's task with the old fix, take the assignee.
	session("session_crab_1795000000001_bbbb.json", "Closed", 2*time.Hour)
	session("session_seal_1795000000000_aaaa.json", "Closed", 2*time.Hour)
	if r := execute(t, a, "sync"); r["handovers"] != nil {
		t.Fatalf("handed to a gone coordinator: %v", r["handovers"])
	}
	got := map[string]string{}
	rows, _ = execute(t, a, "next", "--mine", "--as", "crab")["gone_owners"].([]Reply)
	for _, r := range rows {
		got[r["id"].(string)] = r["fix"].(string)
	}
	if got[ids["seal"]] != "hug task set "+ids["seal"]+" --assignee NAME" {
		t.Fatalf("seal's task with a gone coordinator: %+v", got)
	}
}

// yf39ya check 4, the background pass: a write that nudges a pass is
// enough; the pass hands the gone worker's task to the coordinator and
// pushes it, with no hug task sync run by anyone.
func TestBackgroundPassHandsOver(t *testing.T) {
	t.Parallel()
	a, b, _ := clones(t)
	jh := filepath.Join(filepath.Dir(a.Cwd), ".jcode-a")
	a.Env["JCODE_HOME"] = jh
	session := sessionWriter(t, a)
	session("session_orca_1794905151412_33a1.json", "Closed", 3*time.Hour)
	session("session_crab_1795000000001_bbbb.json", "Active", time.Minute)
	execute(t, a, "coordinator", "crab")
	x := newTicket(t, a, "Orca's")
	execute(t, a, "take", x, "--as", "orca", "--model", "m")
	settled(t, a)
	// The pass child reads JCODE_HOME from its own environment.
	a.Sync.Env = append(a.Sync.Env, "JCODE_HOME="+jh, "HOME="+filepath.Join(filepath.Dir(a.Cwd), ".no-home"))
	execute(t, a, "note", x, "nudge a pass")
	settled(t, a)
	execute(t, b, "sync")
	settled(t, b)
	if tk := stateOf(t, b, x); strings.Join(tk.Assignee, ",") != "crab" {
		t.Fatalf("after the background pass, on the other clone: assignee %v\n%s", tk.Assignee, taskFile(t, b, x))
	}
}

// 7q13bz check 3 through the command: orca's only session is closed and
// old, but a hug team run file DATA/team/live/orca.json of this board has a
// running pid: hug task sync hands nothing over and next --mine names no
// gone owner; the same file of another board changes nothing.
func TestTeamLiveFileKeepsATaskWithItsMember(t *testing.T) {
	t.Parallel()
	a := app(t)
	execute(t, a, "init")
	execute(t, a, "coordinator", "crab")
	session := sessionWriter(t, a)
	session("session_orca_1794905151412_33a1.json", "Closed", 3*time.Hour)
	session("session_crab_1795000000001_bbbb.json", "Active", time.Minute)
	id := newTicket(t, a, "Owned by orca")
	execute(t, a, "take", id, "--as", "orca", "--model", "claude-opus-5-5")
	data := t.TempDir()
	a.Env["HUG_HOME"] = data
	live := filepath.Join(data, "data", "team", "live")
	os.MkdirAll(live, 0o755)
	write := func(board string) {
		b, _ := json.Marshal(map[string]any{"pid": os.Getpid(), "role": "engineer", "board": board, "started": time.Now().UTC().Format(time.RFC3339)})
		if err := os.WriteFile(filepath.Join(live, "orca.json"), b, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("/another/board/.git")
	if r := execute(t, a, "sync"); len(r["handovers"].([]string)) != 1 {
		t.Fatalf("a file of another board: handovers %v, want orca's task handed over", r["handovers"])
	}
	execute(t, a, "set", id, "--assignee", "orca")
	// The path as git says it, which is what hug team run writes: on Windows
	// the temp folder has two spellings.
	write(git(t, a.Cwd, "rev-parse", "--path-format=absolute", "--git-common-dir"))
	if r := execute(t, a, "sync"); r["handovers"] != nil {
		t.Fatalf("a live member's task handed over: %v", r["handovers"])
	}
	if tk := stateOf(t, a, id); strings.Join(tk.Assignee, ",") != "orca" {
		t.Fatalf("assignee %v", tk.Assignee)
	}
}
