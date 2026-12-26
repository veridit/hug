package piginbox

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"
)

// This file is the one place that says who a team member is and when a team
// member's session compacts (atbme8; snn616 uses TeamMember too). The
// extension's handlers call it, so a rule changes here and nowhere else.

// TeamMember reports the name this PiG session works under: HUG_USER, set by
// `hug team fork` and by whoever starts a member by hand (the same variable
// that makes the session hug msg's NAME). A session without it is not a team
// member: no hug rule for members applies to it.
func TeamMember(getenv func(string) string) (name string, ok bool) {
	name = strings.TrimSpace(getenv("HUG_USER"))
	return name, name != ""
}

// TeamRole is the role a member was started in (hug team fork sets
// HUG_TEAM_ROLE), "" for a member started by hand.
func TeamRole(getenv func(string) string) string { return strings.TrimSpace(getenv("HUG_TEAM_ROLE")) }

// TeamProject is the project a member works in (hug team fork sets
// HUG_TEAM_PROJECT to the name of the folder that holds .hug/team), "" when it
// has none. Two projects may have a member of the same name.
func TeamProject(getenv func(string) string) string {
	return strings.TrimSpace(getenv("HUG_TEAM_PROJECT"))
}

// DefaultCompactAt is the context size, in tokens, above which a team
// member's session compacts: at about 256k a call re-reads 256k at most, not
// the 600-980k a long session reached (ezjqqz: those calls were 78% of the
// cost; Jørgen 2026-12-10 14:33Z set 256k, 150k was the first guess).
const DefaultCompactAt = 256_000

// CompactSettings are the compaction thresholds in hug's settings file
// (config.json, key team.compact): a default, and the thresholds of single
// models, roles and members. 0 means never compact. A member's own number wins
// over its role's, that over its model's, that over the default.
type CompactSettings struct {
	Default *int           `json:"default,omitempty"`
	Models  map[string]int `json:"models,omitempty"`  // "provider/model" or the bare model id
	Roles   map[string]int `json:"roles,omitempty"`   // architect, engineer, mechanic
	Clear   *bool          `json:"clear,omitempty"`   // false: no clearing, pig summarizes as before (q5t0yh); default on
	Members map[string]int `json:"members,omitempty"` // a member's name (HUG_USER), or PROJECT/NAME (HUG_TEAM_PROJECT) to tell two projects' members apart
}

// SettingsPath is hug's settings file, config.json: HUG_HOME/config, else the
// user config folder's muninn folder. It is muninn's config.ConfigDir rule
// repeated: this package may import nothing from hug (the extension's module
// imports it), and a test in muninn/internal/config holds the two equal.
func SettingsPath(getenv func(string) string, userConfigDir, userHomeDir func() (string, error)) string {
	if h := getenv("HUG_HOME"); h != "" {
		return filepath.Join(h, "config", "config.json")
	}
	d, err := userConfigDir()
	if err != nil {
		home, _ := userHomeDir()
		d = filepath.Join(home, ".config")
	}
	return filepath.Join(d, "muninn", "config.json")
}

// LoadCompactSettings reads team.compact from the settings file at path. A
// missing file, or one without the key, gives the defaults; a broken file is an
// error, and the caller then uses the defaults: never "no compaction".
func LoadCompactSettings(path string) (CompactSettings, error) {
	b, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return CompactSettings{}, nil
	}
	if err != nil {
		return CompactSettings{}, err
	}
	var f struct {
		Team struct {
			Compact CompactSettings `json:"compact"`
		} `json:"team"`
	}
	if err := json.Unmarshal(b, &f); err != nil {
		return CompactSettings{}, err
	}
	return f.Team.Compact, nil
}

// Threshold is the token count above which this member's session compacts, and
// which setting decided it. HUG_COMPACT_AT, when it is a whole number >= 0,
// overrides every setting (for tests and one-off runs); else the member's
// number, then its role's, then the model's, then the default, then
// DefaultCompactAt. 0 never compacts. A negative number in a setting is ignored.
// model is "provider/model" or a bare id; either spelling in the settings matches.
func (s CompactSettings) Threshold(getenv func(string) string, member, role, model string) (tokens int, source string) {
	if v := strings.TrimSpace(getenv("HUG_COMPACT_AT")); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n >= 0 {
			return n, "HUG_COMPACT_AT"
		}
	}
	look := func(m map[string]int, keys ...string) (int, string, bool) {
		for _, k := range keys {
			if k == "" {
				continue
			}
			if n, ok := m[k]; ok && n >= 0 {
				return n, k, true
			}
		}
		return 0, "", false
	}
	bare := model
	if i := strings.LastIndex(model, "/"); i >= 0 {
		bare = model[i+1:]
	}
	if p := TeamProject(getenv); p != "" {
		if n, k, ok := look(s.Members, p+"/"+member); ok {
			return n, "member " + k
		}
	}
	if n, k, ok := look(s.Members, member); ok {
		return n, "member " + k
	}
	if n, k, ok := look(s.Roles, role); ok {
		return n, "role " + k
	}
	if n, k, ok := look(s.Models, model, bare); ok {
		return n, "model " + k
	}
	if s.Default != nil && *s.Default >= 0 {
		return *s.Default, "default"
	}
	return DefaultCompactAt, "built-in default"
}

// CompactInstructions steer the summary a team member's compaction writes:
// what a member needs to go on is the task's own state, not the conversation.
const CompactInstructions = "This is a hug team member's session. Keep, exactly: the task id(s) and what each task's notes say is done and open; the branch, worktree path and every SHA and CI run id; commands that failed and their output lines; the next step. Drop exploration that led nowhere and long tool output."

// Compactor decides, at the end of each agent run, whether to start a
// compaction, and never starts a second while one runs.
type Compactor struct {
	mu      sync.Mutex
	running bool
}

// WillRetry is the agent_end event's willRetry field: pig runs again by itself.
func WillRetry(data map[string]any) bool {
	b, _ := data["willRetry"].(bool)
	return b
}

// AgentEnd starts a compaction when tokens (the context size after the run, nil
// when unknown, as right after a compaction) is over at (0: never) and none is
// running. busy says work follows this agent_end (the event's willRetry, or
// queued messages, as hug's inbox steers into a busy session): agent_end is not
// the end of the work (pig's cli-integration.md), a compaction started now
// would start together with that next run, so nothing starts and the next end
// decides. start receives the function to call when the compaction ended,
// either way. It reports whether it started one.
func (c *Compactor) AgentEnd(tokens *int, at int, busy bool, start func(done func())) bool {
	if busy || at <= 0 || tokens == nil || *tokens <= at {
		return false
	}
	c.mu.Lock()
	if c.running {
		c.mu.Unlock()
		return false
	}
	c.running = true
	c.mu.Unlock()
	start(func() {
		c.mu.Lock()
		c.running = false
		c.mu.Unlock()
	})
	return true
}

// AfterMarks remembers which sessions just compacted, so the log gets the
// context size that is left once a run has measured it.
type AfterMarks struct {
	mu sync.Mutex
	m  map[string]bool
	// fresh: a model call started after the compaction completed.
	fresh map[string]bool
}

// Mark says session sid just compacted.
func (a *AfterMarks) Mark(sid string) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.m == nil {
		a.m = map[string]bool{}
	}
	a.m[sid] = true
	delete(a.fresh, sid)
}

// Take reports, once, that sid compacted and its context is now known. An end
// with unknown tokens (counts can be null after a compaction) leaves the mark.
func (a *AfterMarks) Take(sid string, tokens *int) bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	if tokens == nil || !a.m[sid] {
		return false
	}
	delete(a.m, sid)
	delete(a.fresh, sid)
	return true
}

// TurnStart says a model call of session sid starts now. After a compaction
// has completed, the first such call is the first that carries the new context.
func (a *AfterMarks) TurnStart(sid string) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.m[sid] {
		if a.fresh == nil {
			a.fresh = map[string]bool{}
		}
		a.fresh[sid] = true
	}
}

// Usable is the context size tokens when it can be trusted. Only a model call
// that started after a compaction says how big the context is now: until
// then the size in the session is that of a call sent with the old context
// (e4wde3: 262248 right after a compaction from 257916), and it is unknown (nil).
func (a *AfterMarks) Usable(sid string, tokens *int) *int {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.m[sid] && !a.fresh[sid] {
		return nil
	}
	return tokens
}

// CompactNotice is the one line a member is told after a compaction: its
// context was cut, and is small now (e4wde3 check 3, so it does not stop as
// full). The size afterwards is unknown until the next call, so it is not
// said. status is the compaction's outcome: only "done" tells (ok true); a
// failed or aborted compaction changed nothing.
func CompactNotice(status string, before *int) (text string, ok bool) {
	if status != "done" {
		return "", false
	}
	was := ""
	if before != nil {
		was = " (it was " + strconv.Itoa(*before) + " tokens)"
	}
	return "hug: your context was compacted" + was + " and is small now; go on with your work.", true
}

// DoingIDs reads the output of `hug task ls --state doing --jsonl` and returns
// every id, comma-separated: the log names all the tasks a member holds, not
// the first row.
func DoingIDs(out []byte) string {
	var ids []string
	for _, line := range strings.Split(string(out), "\n") {
		var row struct {
			ID string `json:"id"`
		}
		if json.Unmarshal([]byte(line), &row) == nil && row.ID != "" {
			ids = append(ids, row.ID)
		}
	}
	return strings.Join(ids, ",")
}

// CompactEvent is one line of the compaction log
// (<PiG agent folder>/hug/compactions.jsonl): what ran, for whom, and the
// context before and after.
type CompactEvent struct {
	Time      time.Time `json:"time"`
	Status    string    `json:"status"` // started, done, failed, after, handler
	Member    string    `json:"member"`
	Role      string    `json:"role,omitempty"`
	Project   string    `json:"project,omitempty"`
	Model     string    `json:"model,omitempty"`
	Task      string    `json:"task,omitempty"` // every task the member is doing, comma-separated, when hug could say
	Session   string    `json:"session,omitempty"`
	Threshold int       `json:"threshold"`
	Source    string    `json:"source,omitempty"` // which setting set the threshold
	Before    *int      `json:"tokens_before,omitempty"`
	After     *int      `json:"tokens_after,omitempty"`
	Error     string    `json:"error,omitempty"`
	Handler   string    `json:"handler,omitempty"` // status "handler": cleared (no model call) or fallback (pig summarizes)
	Why       string    `json:"why,omitempty"`     // a fallback's reason: over the limit, off, not a team member, own instructions, error: ...
}

// CompactLogPath is the log's file under the PiG agent folder.
func CompactLogPath(agentDir string) string {
	return filepath.Join(agentDir, "hug", "compactions.jsonl")
}

var logMu sync.Mutex

// AppendCompactEvent writes one line to the log; a write that fails is returned
// and the caller ignores it: the log must never stop a compaction.
func AppendCompactEvent(agentDir string, e CompactEvent) error {
	logMu.Lock()
	defer logMu.Unlock()
	p := CompactLogPath(agentDir)
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return err
	}
	f, err := os.OpenFile(p, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	defer f.Close()
	if e.Time.IsZero() {
		e.Time = time.Now()
	}
	b, err := json.Marshal(e)
	if err != nil {
		return err
	}
	_, err = f.Write(append(b, '\n'))
	return err
}

// BoardRoot is the folder at or above cwd that holds a hug board
// (.hug/tasks), "" when there is none.
func BoardRoot(cwd string) string {
	for d := cwd; d != ""; {
		if fi, err := os.Stat(filepath.Join(d, ".hug", "tasks")); err == nil && fi.IsDir() {
			return d
		}
		up := filepath.Dir(d)
		if up == d {
			break
		}
		d = up
	}
	return ""
}

// Shown is the name a pig session's hug widget, title and status carry, and
// whether it is a team member. A member (HUG_USER) shows its own name; a
// session started by hand shows the name hug gave its session: the record in
// dataDir/agents of harness pig whose id is the session (sid, else the one in
// the run's file runs/PID.json), only inside a hug board (board is
// BoardRoot's answer). Nothing is kept: a rename (hug msg name) shows at the
// next look. Showing is drawing only: the rules that belong to members follow
// TeamMember, not this.
func Shown(getenv func(string) string, agentDir, dataDir string, pid int, sid, board string) (name string, member bool) {
	if n, ok := TeamMember(getenv); ok {
		return n, true
	}
	if board == "" {
		return "", false
	}
	run := readRun(agentDir, pid)
	if n := strings.TrimSpace(run.Name); n != "" {
		return n, false
	}
	if sid == "" {
		sid = run.Session
	}
	return AgentName(dataDir, sid), false
}

func readRun(agentDir string, pid int) Presence {
	var p Presence
	if b, err := os.ReadFile(filepath.Join(runsDir(agentDir), strconv.Itoa(pid)+".json")); err == nil {
		json.Unmarshal(b, &p)
	}
	return p
}

// DataDir is hug's data folder: datadir.Dir's rule repeated (this package
// may import nothing from hug); a test in huginn/agents holds the two equal.
func DataDir(getenv func(string) string, userHomeDir func() (string, error)) string {
	if h := getenv("HUG_HOME"); h != "" {
		return filepath.Join(h, "data")
	}
	if x := getenv("XDG_DATA_HOME"); x != "" {
		return filepath.Join(x, "muninn")
	}
	home := getenv("HOME")
	if home == "" {
		home, _ = userHomeDir()
	}
	switch runtime.GOOS {
	case "darwin":
		return filepath.Join(home, "Library", "Application Support", "muninn")
	case "windows":
		if a := getenv("LOCALAPPDATA"); a != "" {
			return filepath.Join(a, "muninn")
		}
	}
	return filepath.Join(home, ".local", "share", "muninn")
}

// AgentName is the name hug gave PiG session sid: the record of harness pig
// with that id in dataDir/agents (huginn/agents' file shape, held equal by a
// test there), "" when there is none. The newest record wins. One read of
// the small files; the caller does it once per run, not per event.
func AgentName(dataDir, sid string) string {
	if sid == "" {
		return ""
	}
	ents, err := os.ReadDir(filepath.Join(dataDir, "agents"))
	if err != nil {
		return ""
	}
	var best, at string
	for _, e := range ents {
		if !strings.HasSuffix(e.Name(), ".json") {
			continue
		}
		b, err := os.ReadFile(filepath.Join(dataDir, "agents", e.Name()))
		if err != nil {
			continue
		}
		var a struct {
			Name    string `json:"name"`
			Harness string `json:"harness"`
			ID      string `json:"id"`
			At      string `json:"at"`
		}
		if json.Unmarshal(b, &a) != nil || a.Harness != "pig" || a.ID != sid || a.Name == "" {
			continue
		}
		if best == "" || a.At > at { // RFC 3339 UTC sorts as text
			best, at = a.Name, a.At
		}
	}
	return best
}
