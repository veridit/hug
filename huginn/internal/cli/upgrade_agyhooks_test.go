package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/veridit/hug/internal/agyhooks"
	"github.com/veridit/hug/internal/hugconf"
)

// sqrsna check 1: hug upgrade --apply --machine refreshes hug's hook in
// Antigravity's hooks.json only when it is there and stale (6g9cec's
// PreInvocation-only entry), with a backup, every other key kept; a
// machine without it is left without it (hug apps install adds it), and a
// preview changes nothing.
func TestUpgradeMachineRefreshesStaleAgyHooks(t *testing.T) {
	h := t.TempDir()
	t.Setenv("HOME", h)
	t.Setenv("USERPROFILE", h)
	t.Setenv("JCODE_HOME", "")
	hooks := agyhooks.Path(h)
	a := app(t)
	a.Env["HOME"], a.Env["JCODE_HOME"] = h, ""
	a.MemUpgrade = func([]string) (int, string) { return 0, "memory: nothing to do\n" }
	execute(t, a, "init")

	// Antigravity set up, hug's hook not there (missing): upgrade leaves
	// it missing; hug apps install is what adds it.
	os.MkdirAll(filepath.Dir(hooks), 0o700)
	if code, out := runText(a, "upgrade", "--apply", "--machine"); code != 0 {
		t.Fatalf("upgrade with no hooks.json: %d\n%s", code, out)
	}
	if _, err := os.Stat(hooks); !os.IsNotExist(err) {
		t.Fatalf("upgrade created %s: %v", hooks, err)
	}

	// 6g9cec's entry: PreInvocation only, beside someone else's hook.
	cmd := hugconf.HookCommand(hugconf.HugPath(), "antigravity")
	old := map[string]any{
		"lint": map[string]any{"PreInvocation": []any{map[string]any{"type": "command", "command": "./lint.sh"}}},
		"hug":  map[string]any{"PreInvocation": []any{map[string]any{"type": "command", "command": cmd, "timeout": 15}}},
	}
	b, _ := json.MarshalIndent(old, "", "  ")
	os.MkdirAll(filepath.Dir(hooks), 0o700)
	os.WriteFile(hooks, b, 0o600)
	if st, _ := agyhooks.Inspect(hooks, hugconf.HugPath()); st != "stale" {
		t.Fatalf("6g9cec's entry is %s, want stale", st)
	}
	code, out := runText(a, "upgrade")
	if after, _ := os.ReadFile(hooks); string(after) != string(b) {
		t.Fatalf("the preview changed hooks.json:\n%s", after)
	}
	if !strings.Contains(out, "would: hug's Antigravity hook in "+hooks) {
		t.Fatalf("preview (exit %d) does not name the hook refresh:\n%s", code, out)
	}
	if code, out = runText(a, "upgrade", "--apply", "--machine"); code != 0 || !strings.Contains(out, "hug's Antigravity hook in "+hooks+" runs this hug on every event (backup hooks.json.bak-") {
		t.Fatalf("upgrade --apply --machine: %d\n%s", code, out)
	}
	if st, d := agyhooks.Inspect(hooks, hugconf.HugPath()); st != "ok" {
		t.Fatalf("after the upgrade: %s %s", st, d)
	}
	var doc map[string]any
	nb, _ := os.ReadFile(hooks)
	json.Unmarshal(nb, &doc)
	if lint, _ := json.Marshal(doc["lint"]); string(lint) != `{"PreInvocation":[{"command":"./lint.sh","type":"command"}]}` {
		t.Fatalf("the upgrade changed another hook: %s", lint)
	}
	baks, _ := filepath.Glob(hooks + ".bak-*")
	if len(baks) != 1 {
		t.Fatalf("backups %v, want one", baks)
	}
	// Fresh: a second upgrade changes nothing.
	runText(a, "upgrade", "--apply", "--machine")
	if again, _ := os.ReadFile(hooks); string(again) != string(nb) {
		t.Fatal("a second upgrade rewrote hooks.json")
	}
}
