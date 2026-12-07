package main

import (
	"os"
	"strings"
	"testing"
)

// TestMsgCommand: hug msg and hug message are one command (Jørgen
// 2026-12-04); hug help lists it; its help names only hug; a refusal ends
// with a fix: line naming hug msg.
func TestMsgCommand(t *testing.T) {
	t.Setenv("HUG_NO_EMBED", "1")
	t.Chdir(t.TempDir())
	run2 := func(args ...string) (int, string) {
		var code int
		var errOut string
		out := capture(t, &os.Stdout, func() {
			errOut = capture(t, &os.Stderr, func() { code = run("hug", args) })
		})
		return code, out + errOut
	}
	_, top := run2("help")
	if !strings.Contains(top, "hug msg") {
		t.Errorf("hug help does not list hug msg:\n%s", top)
	}
	for _, name := range []string{"msg", "message"} {
		code, out := run2(name, "help")
		if code != 0 || !strings.Contains(out, "hug msg send TO") || !strings.Contains(out, "inbox") || !strings.Contains(out, "who") {
			t.Errorf("hug %s help: exit %d\n%s", name, code, out)
		}
		code, out = run2(name, "send", "#general", "hi")
		if code == 0 || !strings.Contains(out, "\nfix: hug msg") {
			t.Errorf("hug %s send #general: exit %d, want a refusal with a fix: hug msg line\n%s", name, code, out)
		}
	}
}
