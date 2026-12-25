package team

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// 3cxk52: the foreman is a pig member of the foreman role. Table of cases:
//  1 role text: the built-in foreman text alone (no common.md), {owner} from
//    [people], then the project's own foreman.md after it
//  2 start: no --task; the start message is the foreman's own, no take, no worktree
//  3 done in the session restarts nothing
//  4 four doing tasks: no poke
//  5 a review unanswered for 10 minutes: one poke naming the oldest and the command
//  6 the same state again: no second poke; answered: none; a new state: one again
//  7 a second foreman while another live session answers to the coordinator's name: refused
//  8 the release script's message (scripts/test-land.sh)

func foremanRepo(t *testing.T, r *rig, toml string) string {
	t.Helper()
	repo := t.TempDir()
	os.MkdirAll(filepath.Join(repo, ".git"), 0o755)
	os.WriteFile(filepath.Join(repo, "hug.toml"), []byte(toml), 0o644)
	r.c.Cwd = repo
	return repo
}

const foremanToml = "[board]\ncoordinator = \"crab\"\n\n[people.jorgen]\nname = \"Jørgen H. Fjeld\"\nemail = [\"j@x.no\"]\n"

func TestForemanTextAloneWithTheOwnerAndTheProjectsAddition(t *testing.T) {
	r := newRig(t)
	repo := foremanRepo(t, r, foremanToml)
	if !r.c.hasRole("foreman") {
		t.Fatal("foreman is not a role")
	}
	common, text, err := r.c.texts("foreman")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(text, "FOREMAN of this board") || !strings.Contains(text, "Jørgen H. Fjeld") || strings.Contains(text, "{owner}") {
		t.Errorf("the foreman text lacks its role line or the owner:\n%s", text)
	}
	if strings.Contains(text, "crab") {
		t.Errorf("the built-in text names crab:\n%s", text)
	}
	if strings.TrimSpace(common) != "" {
		t.Errorf("the foreman's base holds common.md, which speaks to a member about its foreman:\n%s", common)
	}
	os.MkdirAll(filepath.Join(repo, ".hug", "team"), 0o755)
	os.WriteFile(filepath.Join(repo, ".hug", "team", "foreman.md"), []byte("RELEASE: scripts/release --next\n"), 0o644)
	_, both, err := r.c.texts("foreman")
	if err != nil {
		t.Fatal(err)
	}
	i, j := strings.Index(both, "FOREMAN of this board"), strings.Index(both, "RELEASE: scripts/release --next")
	if i < 0 || j < i {
		t.Errorf("the project's foreman.md must come after the built-in text, not replace it:\n%s", both)
	}
	// With no person on the board the text still reads.
	r2 := newRig(t)
	foremanRepo(t, r2, "[board]\ncoordinator = \"crab\"\n")
	if _, t2, _ := r2.c.texts("foreman"); strings.Contains(t2, "{owner}") || strings.Contains(t2, "owner, ,") {
		t.Errorf("no people: %s", t2)
	}
}

func TestForemanBaseIsBuiltFromTheForemanTextAlone(t *testing.T) {
	r := newRig(t)
	foremanRepo(t, r, foremanToml)
	if err := r.c.Run("foreman"); err != nil {
		t.Fatal(err)
	}
	b := strings.Join(r.builds(), "\n")
	_, common, _, _ := r.c.rawTexts("engineer")
	if !strings.Contains(b, "FOREMAN of this board") || strings.Contains(b, strings.TrimSpace(strings.SplitN(common, "\n", 2)[0])) {
		t.Errorf("the foreman's base:\n%s", b)
	}
}

func TestForemanStartsWithoutATaskAndItsOwnStartMessage(t *testing.T) {
	r := newRig(t)
	foremanRepo(t, r, foremanToml)
	if err := r.c.Run("foreman"); err != nil {
		t.Fatal(err)
	}
	if len(r.exec) != 1 {
		t.Fatalf("%d forks, want 1", len(r.exec))
	}
	s := strings.Join(r.exec[0], " ")
	if !strings.Contains(s, "hug task requests; hug msg inbox; hug task plan; then drive the first thing that waits on you.") ||
		strings.Contains(s, "hug task take") || strings.Contains(s, "worktree") || strings.Contains(s, "Your task") {
		t.Errorf("the foreman's start message:\n%s", s)
	}
}

func TestForemanDoneInItsSessionRestartsNothing(t *testing.T) {
	r := newRig(t)
	foremanRepo(t, r, foremanToml)
	rec := r.c.Exec
	r.c.Exec = func(p string, a []string, d string, env []string) error {
		rec(p, a, d, env)
		if len(r.exec) > 1 {
			return nil
		}
		// hug task done in the session: whatever marker it leaves
		os.MkdirAll(filepath.Dir(r.c.MarkerPath()), 0o755)
		os.WriteFile(r.c.MarkerPath(), []byte(`{"member":"wren","task":"abc123","at":"2030-01-02T03:04:05Z"}`+"\n"), 0o644)
		return nil
	}
	if err := r.c.Run("foreman"); err != nil {
		t.Fatal(err)
	}
	if len(r.exec) != 1 {
		t.Errorf("%d forks, want 1: done restarted the foreman", len(r.exec))
	}
	if env := envOf(r.envs[0], "HUG_TEAM_RESTART"); len(env) != 0 {
		t.Errorf("the foreman's pig is told where to leave a restart marker: %v", env)
	}
}

const fourDoing = `{"id":"aaaaaa","state":"doing","stage":"active","notes":"","acceptance":[{"text":"x","state":"open"}]}
{"id":"bbbbbb","state":"doing","stage":"active","notes":"","acceptance":[{"text":"x","state":"open"}]}
{"id":"cccccc","state":"doing","stage":"active","notes":"","acceptance":[{"text":"x","state":"open"}]}
{"id":"dddddd","state":"doing","stage":"active","notes":"","acceptance":[{"text":"x","state":"open"}]}
`

func foremanLiveRig(t *testing.T) *liveRig {
	r := newLiveRig(t)
	foremanRepo(t, r.rig, foremanToml)
	r.c.Task = ""
	r.waits = nil // no CI wait: this rig is about what waits on the foreman
	oldW := ForemanWaits
	t.Cleanup(func() { ForemanWaits = oldW })
	ForemanWaits = func(name, dir string) ([]Waiting, error) { return nil, nil }
	return r
}

func TestForemanIsNotPokedAboutItsDoingTasks(t *testing.T) {
	r := foremanLiveRig(t)
	r.rows = fourDoing
	r.c.Exec = func(p string, a []string, d string, env []string) error {
		r.writeLog(activeRow, r.now.Add(-3*time.Hour))
		r.step()
		r.now = r.now.Add(time.Hour)
		r.step()
		return nil
	}
	if err := r.c.Run("foreman"); err != nil {
		t.Fatal(err)
	}
	if len(r.pokes) != 0 || len(r.notices()) != 0 {
		t.Errorf("pokes %q, notices %q: a foreman holds tasks it does not work on", r.pokes, r.notices())
	}
}

func TestForemanIsPokedOnceForAReviewUnansweredForTenMinutes(t *testing.T) {
	r := foremanLiveRig(t)
	since := r.now.Add(-11 * time.Minute)
	waits := []Waiting{
		{Kind: "review", ID: "newest", Command: `hug task answer newest "APPROVE FULL-SHA ..."`, Since: since.Add(5 * time.Minute)},
		{Kind: "review", ID: "oldest", Command: `hug task answer oldest "APPROVE FULL-SHA ..."`, Since: since},
	}
	ForemanWaits = func(name, dir string) ([]Waiting, error) { return waits, nil }
	r.c.Exec = func(p string, a []string, d string, env []string) error {
		r.writeLog(activeRow, r.now.Add(-9*time.Minute)) // silent 9 minutes: too soon
		r.step()
		if len(r.pokes) != 0 {
			t.Errorf("poked after 9 minutes: %q", r.pokes)
		}
		r.writeLog(activeRow, r.now.Add(-11*time.Minute))
		r.now = r.now.Add(time.Minute)
		r.step()
		if len(r.pokes) != 1 || !strings.Contains(r.pokes[0], "oldest") || strings.Contains(r.pokes[0], "newest") || !strings.Contains(r.pokes[0], `hug task answer oldest`) {
			t.Errorf("pokes %q, want one naming the oldest and its command", r.pokes)
		}
		r.now = r.now.Add(time.Hour)
		r.step()
		if len(r.pokes) != 1 {
			t.Errorf("the same state was poked again: %q", r.pokes)
		}
		waits = waits[:1] // the oldest is answered: a new state, the next one is named
		r.now = r.now.Add(11 * time.Minute)
		r.step()
		if len(r.pokes) != 2 || !strings.Contains(r.pokes[1], "newest") {
			t.Errorf("pokes %q, want a second naming the next waiting one", r.pokes)
		}
		waits = nil
		r.now = r.now.Add(time.Hour)
		r.step()
		if len(r.pokes) != 2 {
			t.Errorf("nothing waits, yet poked: %q", r.pokes)
		}
		return nil
	}
	if err := r.c.Run("foreman"); err != nil {
		t.Fatal(err)
	}
}

func TestASecondForemanIsRefusedNamingTheLiveSession(t *testing.T) {
	r := newRig(t)
	foremanRepo(t, r, foremanToml)
	old := LiveSessions
	defer func() { LiveSessions = old }()
	LiveSessions = func(name, dir string) ([]string, error) {
		if name == "crab" {
			return []string{"jcode session fox on /Users/x/hug"}, nil
		}
		return nil, nil
	}
	r.c.Name = "wren"
	err := r.c.Run("foreman")
	if err == nil || !strings.Contains(err.Error(), "jcode session fox") || !strings.Contains(err.Error(), "--name") || !strings.Contains(err.Error(), "hug task coordinator wren") || len(r.exec) != 0 {
		t.Errorf("err %v, forks %d: want a refusal naming that session and both ways out", err, len(r.exec))
	}
	LiveSessions = func(name, dir string) ([]string, error) { return nil, nil }
	if err := r.c.Run("foreman"); err != nil || len(r.exec) != 1 {
		t.Errorf("no live coordinator session: err %v, forks %d", err, len(r.exec))
	}
	// Other roles are not asked.
	LiveSessions = func(name, dir string) ([]string, error) { return []string{"fox"}, nil }
	r2 := newRig(t)
	foremanRepo(t, r2, foremanToml)
	if err := r2.c.Run("engineer"); err != nil {
		t.Errorf("an engineer was refused: %v", err)
	}
}
