package harness

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

// y70rra check 2: hug mem install puts a PreToolUse hook (matcher Bash,
// `hug mem hook claude-guard` or codex-guard) beside the recall hook, once;
// uninstall takes it off and leaves the person's own hooks.
func TestInstallAddsPreToolUseGuard(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	hug := "/opt/homebrew/bin/hug"
	for _, c := range []struct {
		name, file string
		install    func(string, bool, bool) (InstallResult, error)
	}{
		{"claude", filepath.Join(home, ".claude", "settings.json"), InstallClaude},
		{"codex", filepath.Join(home, ".codex", "hooks.json"), InstallCodex},
	} {
		os.MkdirAll(filepath.Dir(c.file), 0o700)
		mine := `{"hooks":{"PreToolUse":[{"matcher":"Edit","hooks":[{"type":"command","command":"~/bin/mine.sh"}]}]}}`
		os.WriteFile(c.file, []byte(mine), 0o600)
		guards := func() (n int, group map[string]any, others int) {
			b, _ := os.ReadFile(c.file)
			var doc struct {
				Hooks map[string][]map[string]any `json:"hooks"`
			}
			if err := json.Unmarshal(b, &doc); err != nil {
				t.Fatalf("%s: %v\n%s", c.name, err, b)
			}
			for _, g := range doc.Hooks["PreToolUse"] {
				hs, _ := g["hooks"].([]any)
				if len(hs) == 1 && hs[0].(map[string]any)["command"] == hug+" mem hook "+c.name+"-guard" {
					n, group = n+1, g
				} else {
					others++
				}
			}
			return
		}
		if _, err := c.install(hug, true, false); err != nil {
			t.Fatal(err)
		}
		n, g, others := guards()
		if n != 1 || g["matcher"] != "Bash" || others != 1 {
			t.Fatalf("%s after install: %d guard groups (matcher %v), %d other PreToolUse groups, want 1 guard with matcher Bash and the person's own kept", c.name, n, g["matcher"], others)
		}
		if r, _ := c.install(hug, true, false); r.Changed {
			t.Errorf("%s: second install changed %v", c.name, r)
		}
		if n, _, _ := guards(); n != 1 {
			t.Errorf("%s: %d guard groups after a second install, want 1", c.name, n)
		}
		if _, err := c.install(hug, false, false); err != nil {
			t.Fatal(err)
		}
		if n, _, others := guards(); n != 0 || others != 1 {
			t.Errorf("%s after uninstall: %d guard groups, %d other, want 0 and the person's own kept", c.name, n, others)
		}
	}
}
