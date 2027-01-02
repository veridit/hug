package piginbox

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"github.com/veridit/hug/internal/stamp"
)

// The extension's copy of Zone answers as internal/stamp.Zone does, for the
// same link shapes and TZ.
func TestZoneIsTheSameAsStampZone(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Windows has no /etc/localtime link: Zone is time.Local there (CI run 53209768139)")
	}
	t.Setenv("TZ", "")
	dir := t.TempDir()
	link := filepath.Join(dir, "localtime")
	old := stamp.LocaltimeLink
	stamp.LocaltimeLink = link
	t.Cleanup(func() { stamp.LocaltimeLink = old })
	for _, target := range []string{"/var/db/timezone/zoneinfo/Europe/Oslo", "/usr/share/zoneinfo/UTC", "../usr/share/zoneinfo/Asia/Tokyo", "America/New_York", "/usr/share/zoneinfo/Nowhere/Land"} {
		os.Remove(link)
		os.Symlink(target, link)
		if a, b := zoneAt(link), stamp.Zone(); a.String() != b.String() {
			t.Errorf("link to %s: piginbox %q, stamp %q", target, a, b)
		}
	}
	os.Remove(link)
	if zoneAt(link) != time.Local || stamp.Zone() != time.Local {
		t.Error("no link: both are time.Local")
	}
	t.Setenv("TZ", ":Europe/Oslo")
	if Zone().String() != "Europe/Oslo" || stamp.Zone().String() != "Europe/Oslo" {
		t.Error("TZ with a colon: both read Europe/Oslo")
	}
	t.Setenv("TZ", "Asia/Tokyo")
	if Zone().String() != "Asia/Tokyo" || stamp.Zone().String() != "Asia/Tokyo" {
		t.Error("TZ wins in both")
	}
}
