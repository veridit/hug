package piginbox

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func env(m map[string]string) func(string) string { return func(k string) string { return m[k] } }

func TestTeamMemberAndRole(t *testing.T) {
	for _, c := range []struct {
		env  map[string]string
		name string
		ok   bool
	}{
		{map[string]string{"HUG_USER": "wren"}, "wren", true},
		{map[string]string{"HUG_USER": "  finch \n"}, "finch", true},
		{map[string]string{"HUG_USER": ""}, "", false},
		{map[string]string{"HUG_USER": "  "}, "", false},
		{map[string]string{}, "", false},
		{map[string]string{"PI_SESSION_ID": "s", "JCODE_SESSION_ID": "j"}, "", false},
	} {
		if name, ok := TeamMember(env(c.env)); name != c.name || ok != c.ok {
			t.Errorf("TeamMember(%v) = %q, %v; want %q, %v", c.env, name, ok, c.name, c.ok)
		}
	}
	if TeamRole(env(map[string]string{"HUG_TEAM_ROLE": " engineer "})) != "engineer" || TeamRole(env(nil)) != "" {
		t.Error("TeamRole")
	}
}

func ip(n int) *int { return &n }

// atbme8 check 3, one case per rule: the default, a model (both spellings), a role, a member,
// 0 for never, the precedence member > role > model > default, a bad number ignored, and
// HUG_COMPACT_AT over everything.
func TestThresholdFromSettings(t *testing.T) {
	s := CompactSettings{
		Default: ip(120000),
		Models:  map[string]int{"anthropic/claude-sonnet-5-5": 200000, "claude-opus-5-5": 300000, "deepseek/deepseek-v4-pro": 0},
		Roles:   map[string]int{"engineer": 90000, "mechanic": -5},
		Members: map[string]int{"wren": 60000, "medic": 0},
	}
	none := env(nil)
	for _, c := range []struct {
		name                string
		member, role, model string
		env                 map[string]string
		want                int
		source              string
	}{
		{"no settings at all is the built-in default", "", "", "", nil, DefaultCompactAt, "built-in default"},
		{"the default", "hugr", "", "unknown/model", nil, 120000, "default"},
		{"a model by provider/model", "hugr", "", "anthropic/claude-sonnet-5-5", nil, 200000, "model anthropic/claude-sonnet-5-5"},
		{"a model by bare id", "hugr", "", "anthropic/claude-opus-5-5", nil, 300000, "model claude-opus-5-5"},
		{"a model set to 0: never", "hugr", "", "deepseek/deepseek-v4-pro", nil, 0, "model deepseek/deepseek-v4-pro"},
		{"a role beats the model", "hugr", "engineer", "anthropic/claude-sonnet-5-5", nil, 90000, "role engineer"},
		{"a member beats the role", "wren", "engineer", "anthropic/claude-sonnet-5-5", nil, 60000, "member wren"},
		{"a member set to 0: never", "medic", "engineer", "anthropic/claude-sonnet-5-5", nil, 0, "member medic"},
		{"a negative number is ignored", "hugr", "mechanic", "x/y", nil, 120000, "default"},
		{"HUG_COMPACT_AT beats a member", "wren", "engineer", "x/y", map[string]string{"HUG_COMPACT_AT": "33000"}, 33000, "HUG_COMPACT_AT"},
		{"HUG_COMPACT_AT=0 beats a member", "wren", "", "", map[string]string{"HUG_COMPACT_AT": "0"}, 0, "HUG_COMPACT_AT"},
		{"HUG_COMPACT_AT that is no number is ignored", "wren", "", "", map[string]string{"HUG_COMPACT_AT": "lots"}, 60000, "member wren"},
	} {
		e := none
		if c.env != nil {
			e = env(c.env)
		}
		set := s
		if c.name == "no settings at all is the built-in default" {
			set = CompactSettings{}
		}
		if got, src := set.Threshold(e, c.member, c.role, c.model); got != c.want || src != c.source {
			t.Errorf("%s: %d (%s), want %d (%s)", c.name, got, src, c.want, c.source)
		}
	}
	if DefaultCompactAt != 256000 {
		t.Errorf("the built-in default is %d, want 256000", DefaultCompactAt)
	}
}

// Changed without restart: the file is read each time; a change shows at the next read.
func TestSettingsAreReadEachTime(t *testing.T) {
	dir := t.TempDir()
	path := SettingsPath(env(map[string]string{"HUG_HOME": dir}), nil, nil)
	if path != filepath.Join(dir, "config", "config.json") {
		t.Fatalf("path %s", path)
	}
	read := func() int {
		s, err := LoadCompactSettings(path)
		if err != nil {
			t.Fatal(err)
		}
		n, _ := s.Threshold(env(nil), "wren", "", "")
		return n
	}
	if got := read(); got != DefaultCompactAt {
		t.Fatalf("no file: %d, want the built-in default", got)
	}
	os.MkdirAll(filepath.Dir(path), 0o755)
	write := func(body string) {
		if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write(`{"embedder": "auto", "team": {"compact": {"members": {"wren": 70000}}}}`)
	if got := read(); got != 70000 {
		t.Fatalf("with the member: %d, want 70000", got)
	}
	write(`{"team": {"compact": {"members": {"wren": 0}}}}`)
	if got := read(); got != 0 {
		t.Fatalf("after changing it to 0: %d, want 0 (never)", got)
	}
	write(`{"embedder": "auto"}`)
	if got := read(); got != DefaultCompactAt {
		t.Fatalf("without the key: %d, want the built-in default", got)
	}
	write(`{broken`)
	if _, err := LoadCompactSettings(path); err == nil {
		t.Fatal("a broken file is no error")
	}
}

func TestSettingsPathFallsBackToTheUserConfigFolder(t *testing.T) {
	cfg := func() (string, error) { return "/home/u/.cfg", nil }
	if got := SettingsPath(env(nil), cfg, nil); got != filepath.Join("/home/u/.cfg", "muninn", "config.json") {
		t.Fatalf("got %s", got)
	}
	noCfg := func() (string, error) { return "", errors.New("no config dir") }
	home := func() (string, error) { return "/home/u", nil }
	if got := SettingsPath(env(nil), noCfg, home); got != filepath.Join("/home/u", ".config", "muninn", "config.json") {
		t.Fatalf("got %s", got)
	}
}

func ptr(n int) *int { return &n }

// The decision at the end of a run: over the threshold starts one compaction; at or
// under it, unknown tokens (just after a compaction) or a threshold of 0 starts none; and
// while one runs no second starts, until its done is called.
func TestCompactorDecides(t *testing.T) {
	var done func()
	starts := 0
	start := func(d func()) { starts++; done = d }

	c := &Compactor{}
	for name, tokens := range map[string]*int{"at the threshold": ptr(150000), "under": ptr(100), "unknown": nil} {
		if c.AgentEnd(tokens, 150000, start) {
			t.Errorf("%s: started a compaction", name)
		}
	}
	if starts != 0 {
		t.Fatalf("%d starts before the threshold", starts)
	}
	if !c.AgentEnd(ptr(150001), 150000, start) || starts != 1 {
		t.Fatalf("over the threshold: starts = %d, want 1", starts)
	}
	if c.AgentEnd(ptr(400000), 150000, start) || starts != 1 {
		t.Fatalf("a second compaction started while one runs (starts %d)", starts)
	}
	done()
	if !c.AgentEnd(ptr(400000), 150000, start) || starts != 2 {
		t.Fatalf("after done, over the threshold: starts = %d, want 2", starts)
	}
	done()
	// The threshold is an argument of each call, so a changed setting applies at once.
	if c.AgentEnd(ptr(400000), 500000, start) || starts != 2 {
		t.Fatal("a raised threshold still compacted")
	}
	if c.AgentEnd(ptr(900000), 0, start) || starts != 2 {
		t.Fatal("a threshold of 0 compacted")
	}
}

// atbme8 check 4: every compaction is a line in the log with who, where, and the tokens.
func TestCompactionLog(t *testing.T) {
	dir := t.TempDir()
	if err := AppendCompactEvent(dir, CompactEvent{Status: "started", Member: "wren", Role: "engineer", Model: "anthropic/claude-sonnet-5-5", Task: "snn616", Session: "s1", Threshold: 150000, Source: "default", Before: ip(171234)}); err != nil {
		t.Fatal(err)
	}
	if err := AppendCompactEvent(dir, CompactEvent{Status: "after", Member: "wren", Session: "s1", Threshold: 150000, After: ip(21456)}); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(CompactLogPath(dir))
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(string(b)), "\n")
	if len(lines) != 2 {
		t.Fatalf("%d lines:\n%s", len(lines), b)
	}
	var first, second CompactEvent
	json.Unmarshal([]byte(lines[0]), &first)
	json.Unmarshal([]byte(lines[1]), &second)
	if first.Member != "wren" || first.Role != "engineer" || first.Model != "anthropic/claude-sonnet-5-5" || first.Task != "snn616" || first.Before == nil || *first.Before != 171234 || first.Threshold != 150000 || first.Time.IsZero() || first.Status != "started" {
		t.Fatalf("first line: %+v", first)
	}
	if second.After == nil || *second.After != 21456 || second.Status != "after" || second.Session != "s1" {
		t.Fatalf("second line: %+v", second)
	}
	if filepath.Base(CompactLogPath(dir)) != "compactions.jsonl" || filepath.Base(filepath.Dir(CompactLogPath(dir))) != "hug" {
		t.Fatalf("log path %s", CompactLogPath(dir))
	}
}

// a4zj2d P4: the same member name in two projects does not collide:
// "PROJECT/NAME" wins over "NAME", and the project comes from HUG_TEAM_PROJECT.
func TestThresholdProjectKey(t *testing.T) {
	s := CompactSettings{Members: map[string]int{"heron": 100, "seid-lang/heron": 200}}
	env := func(m map[string]string) func(string) string { return func(k string) string { return m[k] } }
	if got, src := s.Threshold(env(map[string]string{"HUG_TEAM_PROJECT": "seid-lang"}), "heron", "", ""); got != 200 || src != "member seid-lang/heron" {
		t.Errorf("in seid-lang: %d %q, want 200 member seid-lang/heron", got, src)
	}
	if got, src := s.Threshold(env(map[string]string{"HUG_TEAM_PROJECT": "hug"}), "heron", "", ""); got != 100 || src != "member heron" {
		t.Errorf("in hug: %d %q, want 100 member heron", got, src)
	}
	if got, src := s.Threshold(env(nil), "heron", "", ""); got != 100 || src != "member heron" {
		t.Errorf("no project: %d %q, want 100 member heron", got, src)
	}
}

func TestTeamProject(t *testing.T) {
	if got := TeamProject(func(k string) string { return map[string]string{"HUG_TEAM_PROJECT": " seid-lang "}[k] }); got != "seid-lang" {
		t.Errorf("TeamProject = %q", got)
	}
}
