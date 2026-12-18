package cli

import (
	"encoding/json"
	"github.com/veridit/hug/huginn/piginbox"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// 9ahvgt, since fxd9xd the coordinator's next --mine (stale-owner left
// lint) on a board whose owners are
// jcode sessions shaped as on 2026-11-18: a reaped worker (Closed, hours
// ago, in this repository), a live one (Active, just now), a name taken
// with --as by a session told "You are NAME" (kestrel by calf), and a
// session of another repository with the same name that is live there.
func TestCoordinatorNextStaleOwnerSessions(t *testing.T) {
	t.Parallel()
	a := app(t)
	execute(t, a, "init")
	execute(t, a, "coordinator", "crab")
	jh := a.Env["JCODE_HOME"]
	sessions := filepath.Join(jh, "sessions")
	if err := os.MkdirAll(sessions, 0o700); err != nil {
		t.Fatal(err)
	}
	// jcode writes the folder as JSON: a Windows path's \ escaped.
	quote := func(s string) string { b, _ := json.Marshal(s); return string(b) }
	session := func(file, wd, status, title string, ago time.Duration) {
		t.Helper()
		name := strings.Split(file, "_")[1]
		body := `{"id":"` + strings.TrimSuffix(file, ".json") + `","title":"` + title + `","messages":[],"working_dir":` + quote(wd) + `,"short_name":"` + name + `","status":"` + status + `","last_pid":1}`
		p := filepath.Join(sessions, file)
		if err := os.WriteFile(p, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
		at := time.Now().Add(-ago)
		if err := os.Chtimes(p, at, at); err != nil {
			t.Fatal(err)
		}
	}
	session("session_nautilus_1794905151412_33a1.json", a.Cwd, "Closed", "You are vole, a worker", 6*time.Hour)
	session("session_macaque_1795000000000_aaaa.json", filepath.Join(a.Cwd, "sub"), "Active", "Role: engineer", time.Minute)
	session("session_calf_1794909717965_ba2b.json", a.Cwd, "Closed", "You are kestrel, a worker on hug", 5*time.Hour)
	session("session_wyvern_1795008787421_c706.json", "/elsewhere/statbus", "Active", "Statbus", time.Minute)
	session("session_wyvern_1794905939974_6ffa.json", a.Cwd, "Closed", "You are humpback", 4*time.Hour)
	ids := map[string]string{}
	for _, who := range []string{"nautilus", "macaque", "kestrel", "wyvern", "jhf"} {
		id := execute(t, a, "new", "Owned by "+who, "--goal", "G", "--purpose", "P", "--principle", "Q", "--accept", "C")["task"].(Reply)["id"].(string)
		model := "claude-opus-5-5"
		if who == "jhf" {
			model = "human"
		}
		execute(t, a, "take", id, "--as", who, "--model", model)
		ids[who] = id
	}
	r := execute(t, a, "next", "--mine", "--as", "crab")
	got := map[string]string{}
	rows, _ := r["gone_owners"].([]Reply)
	for _, x := range rows {
		got[x["id"].(string)] = x["line"].(string)
	}
	for _, who := range []string{"nautilus", "kestrel", "wyvern"} {
		if got[ids[who]] == "" {
			t.Errorf("%s's task %s not reported; findings %q", who, ids[who], got)
		}
	}
	for _, who := range []string{"macaque", "jhf"} {
		if p := got[ids[who]]; p != "" {
			t.Errorf("%s's task reported: %s", who, p)
		}
	}
	if p := got[ids["kestrel"]]; !strings.Contains(p, "(kestrel was session calf)") {
		t.Errorf("kestrel: %s", p)
	}
	// Another session's next --mine does not list them.
	if r := execute(t, a, "next", "--mine", "--as", "macaque"); r["gone_owners"] != nil {
		t.Errorf("macaque told of gone owners: %v", r["gone_owners"])
	}
}

// 9ahvgt check 3 (mizaru on txjkrm, 2026-11-18): take on a task whose
// owner is gone (the stale-owner test) is refused, as before, but the fix
// takes it over in one runnable line; a live owner's task keeps "hug task
// next". Running the fix makes the task the taker's.
func TestTakeFromGoneOwner(t *testing.T) {
	t.Parallel()
	a := app(t)
	execute(t, a, "init")
	sessions := filepath.Join(a.Env["JCODE_HOME"], "sessions")
	if err := os.MkdirAll(sessions, 0o700); err != nil {
		t.Fatal(err)
	}
	quote := func(s string) string { b, _ := json.Marshal(s); return string(b) }
	session := func(file, status string, ago time.Duration) {
		t.Helper()
		name := strings.Split(file, "_")[1]
		p := filepath.Join(sessions, file)
		body := `{"title":"x","messages":[],"working_dir":` + quote(a.Cwd) + `,"short_name":"` + name + `","status":"` + status + `"}`
		if err := os.WriteFile(p, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
		at := time.Now().Add(-ago)
		if err := os.Chtimes(p, at, at); err != nil {
			t.Fatal(err)
		}
	}
	session("session_nautilus_1794905151412_33a1.json", "Closed", 6*time.Hour)
	session("session_macaque_1795000000000_aaaa.json", "Active", time.Minute)
	ids := map[string]string{}
	for _, who := range []string{"nautilus", "macaque"} {
		id := execute(t, a, "new", "Owned by "+who, "--goal", "G", "--purpose", "P", "--principle", "Q", "--accept", "C")["task"].(Reply)["id"].(string)
		execute(t, a, "take", id, "--as", who, "--model", "claude-opus-5-5")
		ids[who] = id
	}
	gone, live := ids["nautilus"], ids["macaque"]
	code, out := runText(a, "take", gone, "--as", "mizaru", "--model", "claude-opus-5-5/high")
	want := "fix: hug task set " + gone + " --assignee mizaru && hug task take " + gone + " --as mizaru --model claude-opus-5-5/high\n"
	if code != 1 || !strings.Contains(out, "taken by nautilus ("+gone+")") || !strings.Contains(out, "no live session") || !strings.HasSuffix(out, want) {
		t.Fatalf("exit %d, want 1 ending %q:\n%s", code, want, out)
	}
	if code, out := runText(a, "take", live, "--as", "mizaru", "--model", "claude-opus-5-5"); code != 1 || !strings.HasSuffix(out, "fix: hug task next\n") {
		t.Fatalf("a live owner's task: exit %d\n%s", code, out)
	}
	// The fix runs: both commands, as written.
	execute(t, a, "set", gone, "--assignee", "mizaru")
	execute(t, a, "take", gone, "--as", "mizaru", "--model", "claude-opus-5-5/high")
	if f := taskFile(t, a, gone); !strings.Contains(f, `assignee: ["mizaru"]`) {
		t.Fatalf("after the fix:\n%s", f)
	}
}

// 03jf9f: a team member started by hug team run is a pig run (hug/runs/PID.json
// naming it by HUG_USER), not a jcode session. hug msg who lists it live, so the
// coordinator's next --mine must not say its owner "has had no live session".
func TestCoordinatorNextPigRunOwnerIsLive(t *testing.T) {
	t.Parallel()
	a := app(t)
	execute(t, a, "init")
	execute(t, a, "coordinator", "crab")
	sessions := filepath.Join(a.Env["JCODE_HOME"], "sessions")
	if err := os.MkdirAll(sessions, 0o700); err != nil {
		t.Fatal(err)
	}
	// One live jcode session in this repository, so the session list is known.
	wd, _ := json.Marshal(a.Cwd)
	jsession := func(name, status string, ago time.Duration) {
		file := "session_" + name + "_1795000000000_aaaa"
		body := `{"id":"` + file + `","title":"Role: engineer","messages":[],"working_dir":` + string(wd) + `,"short_name":"` + name + `","status":"` + status + `","last_pid":1}`
		p := filepath.Join(sessions, file+".json")
		if err := os.WriteFile(p, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
		at := time.Now().Add(-ago)
		_ = os.Chtimes(p, at, at)
	}
	jsession("macaque", "Active", time.Minute)
	// finch has a closed jcode session of his name from 6 hours ago (finch's E1)
	// and runs now as a pig run: the run wins.
	jsession("finch", "Closed", 6*time.Hour)
	pig := t.TempDir()
	a.PigAgentDirs = []string{pig}
	// finch: a live pig run (this test's pid) started with HUG_USER=finch.
	if _, err := piginbox.RegisterRun(pig, piginbox.Presence{PID: os.Getpid(), Session: "01a285fa", Name: "finch", Cwd: a.Cwd, Started: time.Now()}); err != nil {
		t.Fatal(err)
	}
	// wren: a live pig run of another repository with the same name.
	if _, err := piginbox.RegisterRun(pig, piginbox.Presence{PID: os.Getppid(), Session: "01a285fb", Name: "wren", Cwd: "/elsewhere/statbus", Started: time.Now()}); err != nil {
		t.Fatal(err)
	}
	ids := map[string]string{}
	for _, who := range []string{"finch", "heron", "wren"} {
		id := execute(t, a, "new", "Owned by "+who, "--goal", "G", "--purpose", "P", "--principle", "Q", "--accept", "C")["task"].(Reply)["id"].(string)
		execute(t, a, "take", id, "--as", who, "--model", "claude-opus-5-5")
		ids[who] = id
	}
	// Both have been doing for over StaleOwnerAfter.
	old := time.Now().Add(-48 * time.Hour).Format("2006-01-02T15:04")
	_ = filepath.WalkDir(filepath.Join(a.Cwd, ".hug", "tasks"), func(p string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil
		}
		b, _ := os.ReadFile(p)
		if i := strings.Index(string(b), "doing_since:"); i >= 0 {
			j := strings.IndexByte(string(b[i:]), '\n')
			nb := string(b[:i]) + "doing_since: " + old + string(b[i+j:])
			_ = os.WriteFile(p, []byte(nb), 0o600)
		}
		return nil
	})
	r := execute(t, a, "next", "--mine", "--as", "crab")
	got := map[string]string{}
	rows, _ := r["gone_owners"].([]Reply)
	for _, x := range rows {
		got[x["id"].(string)] = x["line"].(string)
	}
	if p := got[ids["finch"]]; p != "" {
		t.Errorf("finch runs under hug team run (a live pig run) but his task is reported: %s", p)
	}
	for _, who := range []string{"heron", "wren"} {
		if got[ids[who]] == "" {
			t.Errorf("%s has no session and no run here: his task must be reported; findings %q", who, got)
		}
	}
}
