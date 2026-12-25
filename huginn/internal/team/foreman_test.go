package team

import (
	"errors"
	"os"
	"path/filepath"
	"regexp"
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

// writeBoardToml writes the board's hug.toml where hug keeps it, in the task
// branch's checkout, never in the project's root (49ckmt: the tests wrote it
// in the root and passed, while no real board was read).
func writeBoardToml(t *testing.T, repo, toml string) {
	t.Helper()
	dir := filepath.Join(repo, ".hug", "tasks")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "hug.toml"), []byte(toml), 0o644); err != nil {
		t.Fatal(err)
	}
}

func foremanRepo(t *testing.T, r *rig, toml string) string {
	t.Helper()
	repo := t.TempDir()
	os.MkdirAll(filepath.Join(repo, ".git"), 0o755)
	writeBoardToml(t, repo, toml)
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

// Crab's design: refuse only when this foreman would run AS the coordinator's
// name while a live session has it. Another name is a trial and starts.
func liveCrab(t *testing.T, dirs *[]string) {
	t.Helper()
	old := LiveSessions
	t.Cleanup(func() { LiveSessions = old })
	LiveSessions = func(name, dir string) ([]string, error) {
		if dirs != nil {
			*dirs = append(*dirs, dir)
		}
		if name == "crab" {
			return []string{"jcode session fox on /Users/x/hug"}, nil
		}
		return nil, nil
	}
}

func TestATrialForemanUnderAnotherNameStartsAndSaysWhoGetsTheRequests(t *testing.T) {
	r := newRig(t)
	foremanRepo(t, r, foremanToml)
	liveCrab(t, nil)
	r.c.Name = "wren"
	if err := r.c.Run("foreman"); err != nil || len(r.exec) != 1 {
		t.Fatalf("err %v, forks %d: a trial under another name must start", err, len(r.exec))
	}
	if !strings.Contains(r.out.String(), "wren is not the coordinator (crab is): reviews and requests still go to crab; hug task coordinator wren moves the role") {
		t.Errorf("the trial line is missing:\n%s", r.out.String())
	}
}

func TestForemanWithNoNameTakesTheCoordinatorsName(t *testing.T) {
	r := newRig(t)
	foremanRepo(t, r, foremanToml)
	r.c.Name = ""
	if err := r.c.Run("foreman"); err != nil || len(r.exec) != 1 {
		t.Fatalf("err %v, forks %d", err, len(r.exec))
	}
	if got := envOf(r.envs[0], "HUG_USER"); len(got) != 1 || got[0] != "HUG_USER=crab" {
		t.Errorf("HUG_USER %v, want crab: hug team run foreman is the whole start command", got)
	}
	if strings.Contains(r.out.String(), "is not the coordinator") {
		t.Errorf("the coordinator itself got the trial line:\n%s", r.out.String())
	}
}

func TestForemanWithNoNameAndTheCoordinatorLiveIsRefusedWithACommandThatStarts(t *testing.T) {
	r := newRig(t)
	foremanRepo(t, r, foremanToml)
	liveCrab(t, nil)
	r.c.Name = ""
	err := r.c.Run("foreman")
	if err == nil || !strings.Contains(err.Error(), "jcode session fox") || len(r.exec) != 0 {
		t.Fatalf("err %v, forks %d: want a refusal naming the live session", err, len(r.exec))
	}
	m := regexp.MustCompile(`hug team run foreman --name ([a-z]+)`).FindStringSubmatch(err.Error())
	if m == nil {
		t.Fatalf("the fix line has no command with a real name: %v", err)
	}
	r.c.Name = m[1]
	if err := r.c.Run("foreman"); err != nil || len(r.exec) != 1 {
		t.Errorf("the command of the fix line (--name %s) does not start: %v, forks %d", m[1], err, len(r.exec))
	}
}

func TestOnlyTheForemanRoleAsksWhoIsLiveAndItPassesItsFolder(t *testing.T) {
	var dirs []string
	liveCrab(t, &dirs)
	r2 := newRig(t)
	foremanRepo(t, r2, foremanToml)
	if err := r2.c.Run("engineer"); err != nil || len(dirs) != 0 {
		t.Errorf("an engineer: err %v, asked %v", err, dirs)
	}
	r := newRig(t)
	repo := foremanRepo(t, r, foremanToml)
	r.c.Name = "" // as the coordinator: the one case that asks who is live
	r.c.Run("foreman")
	if len(dirs) != 1 || dirs[0] != repo {
		t.Errorf("LiveSessions asked with %v, want this board's folder %s", dirs, repo)
	}
}

// An error reading what waits is no news: the state stands, so one failed read
// does not give a second poke for the same state.
func TestAFailedReadOfWhatWaitsDoesNotGiveASecondPoke(t *testing.T) {
	r := foremanLiveRig(t)
	waits := []Waiting{{Kind: "review", ID: "oldest", Command: "hug task answer oldest", Since: r.now.Add(-time.Hour)}}
	var fail bool
	ForemanWaits = func(name, dir string) ([]Waiting, error) {
		if fail {
			return nil, errors.New("hug task: busy")
		}
		return waits, nil
	}
	r.c.Exec = func(p string, a []string, d string, env []string) error {
		r.writeLog(activeRow, r.now.Add(-time.Hour))
		r.step()
		fail = true
		r.now = r.now.Add(time.Hour)
		r.step()
		fail = false
		r.now = r.now.Add(time.Hour)
		r.step()
		if len(r.pokes) != 1 {
			t.Errorf("pokes %d, want 1 for one unchanged state: %q", len(r.pokes), r.pokes)
		}
		waits = nil // answered: cleared, a later one is new
		r.now = r.now.Add(time.Hour)
		r.step()
		waits = []Waiting{{Kind: "review", ID: "oldest", Command: "hug task answer oldest", Since: r.now.Add(-time.Hour)}}
		r.now = r.now.Add(time.Hour)
		r.step()
		if len(r.pokes) != 2 {
			t.Errorf("pokes %d, want 2: the same item back after being answered is a new state", len(r.pokes))
		}
		return nil
	}
	if err := r.c.Run("foreman"); err != nil {
		t.Fatal(err)
	}
}

func TestTheBuiltInForemanTextNamesNoProjectsReleaseScript(t *testing.T) {
	r := newRig(t)
	foremanRepo(t, r, foremanToml)
	_, text, _ := r.c.texts("foreman")
	if strings.Contains(text, "scripts/release") || strings.Contains(text, "RELEASE_LOG") {
		t.Errorf("the built-in text names this project's release script:\n%s", text)
	}
	if !strings.Contains(text, "A release: as this project's own text says, detached the same way; if it does not message you at its end, set a timed wake.") {
		t.Errorf("the release sentence is missing:\n%s", text)
	}
}

// The help says what the code does (crab, review two). Not the changelog:
// scripts/release deletes every fragment, a test that reads one is red on
// main from the release commit on.
func TestTeamHelpDescribesTheForemanAsBuilt(t *testing.T) {
	for _, want := range []string{"hug team run foreman", "coordinator's name", "--name OTHER", "trial"} {
		if !strings.Contains(help, want) {
			t.Errorf("hug team help lacks %q", want)
		}
	}
	if strings.Contains(help, "foreman --name NAME") {
		t.Errorf("hug team help still describes round one (--name NAME is needed)")
	}
}

// ygjs8g: hug team ls counts the board's coordinator when it runs in another
// harness (crab in jcode has no live file): 'foreman 0 live' beside a running
// crab was wrong, and the picker reads the same lookup.
func TestLsCountsTheCoordinatorRunningInAnotherHarness(t *testing.T) {
	r := newRig(t)
	foremanRepo(t, r, foremanToml)
	liveCrab(t, nil)
	if err := r.c.Ls(); err != nil {
		t.Fatal(err)
	}
	if want := "foreman  1 live: crab (jcode session fox on /Users/x/hug)\n"; !strings.Contains(r.out.String(), want) {
		t.Errorf("want the line %q in:\n%s", want, r.out.String())
	}
	// Nobody live under the coordinator's name: the row says 0.
	LiveSessions = func(string, string) ([]string, error) { return nil, nil }
	r.out.Reset()
	if err := r.c.Ls(); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(r.out.String(), "foreman  0 live\n") {
		t.Errorf("no live coordinator, want 'foreman  0 live':\n%s", r.out.String())
	}
}
