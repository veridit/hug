package cli

import (
	"strings"
	"testing"
)

// grw097, crab ruling (f): the PiG extension changes with this hug, so
// after a release hug apps reports the installed one stale. hug upgrade
// says so with fix: hug apps install (it never installs it itself), and
// says nothing when the extension is ok or pig is absent. hug setup's
// row is TestSetupPigExtensionRowStale (cmd/hug).
func TestUpgradeSaysPigExtensionStale(t *testing.T) {
	h := t.TempDir()
	t.Setenv("HOME", h)
	t.Setenv("USERPROFILE", h)
	t.Setenv("JCODE_HOME", "")
	a := app(t)
	a.Env["HOME"], a.Env["JCODE_HOME"] = h, ""
	a.MemUpgrade = func([]string) (int, string) { return 0, "memory: nothing to do\n" }
	execute(t, a, "init")
	status := "stale"
	a.PigExtension = func() (string, string) { return status, "an older hug's extension: /x/pig-extension/0f0f0f0f0f0f" }
	_, out := runText(a, "upgrade")
	if !strings.Contains(out, "hug's PiG extension") || !strings.Contains(out, "stale") || !strings.Contains(out, "fix: hug apps install") {
		t.Fatalf("hug upgrade with a stale PiG extension:\n%s\nwant a line saying it is stale with fix: hug apps install", out)
	}
	for _, st := range []string{"ok", "absent"} {
		status = st
		if _, out := runText(a, "upgrade"); strings.Contains(out, "PiG extension") {
			t.Errorf("hug upgrade with the PiG extension %s mentions it:\n%s", st, out)
		}
	}
}
