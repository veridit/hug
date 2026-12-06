package harness

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// 1n8qd7: the daemon that owns a session is jcode's active_pids marker,
// else the last_pid at the end of the session file (crab's 146 MB file
// has it 5 KB from the end), else none.
func TestOwnerPID(t *testing.T) {
	if !ownerSupported {
		t.Skip("no owner lookup on this system")
	}
	home := t.TempDir()
	os.MkdirAll(filepath.Join(home, "sessions"), 0o700)
	sid := "session_crab_1_ab"
	if got := OwnerPID(home, sid); got != 0 {
		t.Fatalf("no record: %d", got)
	}
	// A big transcript first, last_pid after it, as jcode writes it; an
	// older last_pid inside a message is not the one.
	body := `{"id":"` + sid + `","messages":[{"text":"\"last_pid\": 1"}` + strings.Repeat(`,{"text":"x"}`, 20000) + `],"short_name":"crab","last_pid": 95335,"saved":false}`
	os.WriteFile(filepath.Join(home, "sessions", sid+".json"), []byte(body), 0o600)
	if got := OwnerPID(home, sid); got != 95335 {
		t.Fatalf("last_pid: %d", got)
	}
	os.MkdirAll(filepath.Join(home, "active_pids"), 0o700)
	os.WriteFile(filepath.Join(home, "active_pids", sid), []byte("4242"), 0o644)
	if got := OwnerPID(home, sid); got != 4242 {
		t.Fatalf("active_pids: %d", got)
	}
}
