package stamp

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

// The shapes /etc/localtime takes: macOS's own link, Linux's, a relative
// one, a bare name, and a plain file (a copied zone file or none).
func TestZoneReadsTheRealLinkShapes(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Windows has no /etc/localtime link: Zone is time.Local there (CI run 53209768139)")
	}
	t.Setenv("TZ", "")
	dir := t.TempDir()
	link := filepath.Join(dir, "localtime")
	old := LocaltimeLink
	LocaltimeLink = link
	t.Cleanup(func() { LocaltimeLink = old })
	for _, c := range []struct{ name, target, want string }{
		{"macOS", "/var/db/timezone/zoneinfo/Europe/Oslo", "Europe/Oslo"},
		{"Linux UTC", "/usr/share/zoneinfo/UTC", "UTC"},
		{"relative", "../usr/share/zoneinfo/Europe/Oslo", "Europe/Oslo"},
		{"no zoneinfo/", "America/New_York", "America/New_York"},
		{"Asia", "/usr/share/zoneinfo/Asia/Tokyo", "Asia/Tokyo"},
	} {
		os.Remove(link)
		if err := os.Symlink(c.target, link); err != nil {
			t.Fatal(err)
		}
		if got := Zone().String(); got != c.want {
			t.Errorf("%s: link to %s gives zone %q, want %q", c.name, c.target, got, c.want)
		}
	}
	// A plain file is no link: the process's own zone, time.Local.
	os.Remove(link)
	if err := os.WriteFile(link, []byte("TZif2"), 0o644); err != nil {
		t.Fatal(err)
	}
	if Zone() != time.Local {
		t.Errorf("a plain file gives %q, want time.Local", Zone())
	}
	// A link to a zone that does not exist, and a missing link, too.
	os.Remove(link)
	os.Symlink("/usr/share/zoneinfo/Nowhere/Land", link)
	if Zone() != time.Local {
		t.Errorf("an unknown zone gives %q, want time.Local", Zone())
	}
	os.Remove(link)
	if Zone() != time.Local {
		t.Errorf("no link gives %q, want time.Local", Zone())
	}
}

func TestZoneTZWinsAndIsLooseAboutItsColon(t *testing.T) {
	t.Setenv("TZ", ":Europe/Oslo")
	if got := Zone().String(); got != "Europe/Oslo" {
		t.Errorf("TZ=:Europe/Oslo gives %q", got)
	}
	t.Setenv("TZ", "Asia/Tokyo")
	if got := Zone().String(); got != "Asia/Tokyo" {
		t.Errorf("TZ=Asia/Tokyo gives %q", got)
	}
}
