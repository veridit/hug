package run

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/veridit/hug/muninn/internal/app"
	"github.com/veridit/hug/muninn/internal/config"
	"github.com/veridit/hug/muninn/internal/scopetest"
)

// hookEnd runs the session_end hook for session id in home and returns the
// error of the command and the one audit row it left.
func hookEnd(t *testing.T, f *scopetest.Fixture, home, id string, args ...string) (error, app.AuditRun) {
	t.Helper()
	t.Chdir(f.Cwd)
	t.Setenv("JCODE_HOME", home)
	t.Setenv("JCODE_HOOK_SESSION_ID", id)
	t.Setenv("JCODE_HOOK_EVENT", "session_end")
	c := captureCmd()
	c.SetArgs(append([]string{"--hook"}, args...))
	cerr := c.Execute()
	l := captureCmd()
	var out bytes.Buffer
	l.SetOut(&out)
	l.SetArgs([]string{"log", "--session", id, "--json"})
	if err := l.Execute(); err != nil {
		t.Fatal(err)
	}
	var runs []app.AuditRun
	if err := json.Unmarshal(out.Bytes(), &runs); err != nil || len(runs) != 1 {
		t.Fatalf("audit rows for %s: %v %s", id, err, out.String())
	}
	return cerr, runs[0]
}

func snapshotHome(t *testing.T) string {
	home := filepath.Join(t.TempDir(), "secret-project", ".jcode")
	if err := os.MkdirAll(filepath.Join(home, "sessions"), 0o700); err != nil {
		t.Fatal(err)
	}
	return home
}

// 0m8tsb: a session that ended with nothing saved has no snapshot. That is
// nothing to capture: a skipped row with its own reason, no error.
func TestSessionEndWithNoSavedSessionIsASkippedRow(t *testing.T) {
	f := scopetest.New(t)
	home := snapshotHome(t)
	cerr, row := hookEnd(t, f, home, "session_ant_1_aa")
	if cerr != nil || row.Error != "" || row.ErrorClass != "" || row.Report.Skipped != "no saved session" {
		t.Fatalf("err %v, row error %q class %q skipped %q; want a skipped row 'no saved session'", cerr, row.Error, row.ErrorClass, row.Report.Skipped)
	}
	log, _ := os.ReadFile(filepath.Join(config.DataDir(), "hook.log"))
	if !strings.Contains(string(log), "skipped=no saved session") || strings.Contains(string(log), "capture failed") {
		t.Fatalf("hook.log: %s", log)
	}
}

// An empty snapshot is a different, clean skip: counted apart.
func TestSessionEndWithAnEmptySnapshotIsNotTheSameSkip(t *testing.T) {
	f := scopetest.New(t)
	home := snapshotHome(t)
	data, _ := json.Marshal(map[string]any{"working_dir": f.ClientCwd, "messages": []any{}})
	os.WriteFile(filepath.Join(home, "sessions", "session_bee_1_aa.json"), data, 0o600)
	cerr, row := hookEnd(t, f, home, "session_bee_1_aa")
	if cerr != nil || row.Error != "" || row.Report.Skipped == "no saved session" {
		t.Fatalf("err %v, error %q, skipped %q; an empty snapshot is not 'no saved session'", cerr, row.Error, row.Report.Skipped)
	}
}

// A broken snapshot is still an error, and the row says what failed and what
// to run, not 'details withheld'.
func TestBrokenSnapshotNamesWhatFailedAndAFix(t *testing.T) {
	f := scopetest.New(t)
	home := snapshotHome(t)
	os.WriteFile(filepath.Join(home, "sessions", "session_cat_1_aa.json"), []byte("{"), 0o600)
	_, row := hookEnd(t, f, home, "session_cat_1_aa")
	if row.ErrorClass == "" || strings.Contains(row.Error, "withheld") || !strings.Contains(row.Error, "invalid jcode session snapshot") ||
		!strings.Contains(row.Error, "\nfix: hug mem capture --harness jcode --jcode-home "+home+" --session session_cat_1_aa") {
		t.Fatalf("class %q error %q", row.ErrorClass, row.Error)
	}
}

// An unreadable snapshot names the operation and the reason, never a path
// below the home.
func TestUnreadableSnapshotNamesNoPath(t *testing.T) {
	if runtime.GOOS == "windows" || os.Geteuid() == 0 {
		t.Skip("file modes do not stop this user")
	}
	f := scopetest.New(t)
	home := snapshotHome(t)
	p := filepath.Join(home, "sessions", "session_dog_1_aa.json")
	os.WriteFile(p, []byte("{}"), 0o000)
	_, row := hookEnd(t, f, home, "session_dog_1_aa")
	if !strings.Contains(row.Error, "open: permission denied") || strings.Contains(row.Error, p) || strings.Contains(row.Error, "secret-project/.jcode/sessions") || !strings.Contains(row.Error, "\nfix: hug mem capture") {
		t.Fatalf("error %q", row.Error)
	}
}

// By hand a missing session is still an error: the person named it.
func TestManualCaptureOfAMissingSessionStillFails(t *testing.T) {
	f := scopetest.New(t)
	t.Chdir(f.Cwd)
	home := snapshotHome(t)
	c := captureCmd()
	c.SetArgs([]string{"--harness", "jcode", "--jcode-home", home, "--session", "session_eel_1_aa"})
	if err := c.Execute(); err == nil || !strings.Contains(err.Error(), "no such file") {
		t.Fatalf("manual capture of a missing session: %v", err)
	}
}

// A home with a space or a quote gives a fix line a shell can run.
func TestFixLineQuotesAHomeWithASpace(t *testing.T) {
	for home, want := range map[string]string{
		"/x/My Projects/.jcode": "--jcode-home '/x/My Projects/.jcode' --session s",
		"/x/it's/.jcode":        "--jcode-home '/x/it'\\''s/.jcode' --session s",
		"/x/plain/.jcode":       "--jcode-home /x/plain/.jcode --session s",
	} {
		if got := captureFix("jcode", home, "s"); !strings.HasSuffix(got, want) {
			t.Errorf("home %q: %q; want it to end %q", home, got, want)
		}
	}
}

// A path with spaces leaves nothing of itself in the row, the home and the
// data folder come out as <home> and <data>, and the cut keeps whole runes.
func TestWhatFailedHidesPathsWithSpaces(t *testing.T) {
	home := "/Users/x/My Projects/a b/.jcode"
	data := config.DataDir()
	got := whatFailed(errors.New("open "+home+"/sessions/s.json and "+data+"/muninn.db and /other dir/z/y.db failed"), home)
	for _, bad := range []string{"My Projects", "a b", "sessions", "other dir", data} {
		if strings.Contains(got, bad) {
			t.Errorf("%q holds %q", got, bad)
		}
	}
	if !strings.Contains(got, "<home>") || !strings.Contains(got, "<data>") {
		t.Errorf("%q lacks <home> or <data>", got)
	}
	long := whatFailed(errors.New(strings.Repeat("é", 300)), home)
	if !utf8.ValidString(long) || utf8.RuneCountInString(long) != 200 {
		t.Errorf("cut: %d runes, valid %v", utf8.RuneCountInString(long), utf8.ValidString(long))
	}
}
