package names

import (
	"strings"
	"testing"

	"github.com/mattn/go-runewidth"
	"github.com/veridit/hug/huginn/piginbox"
)

// r7pveh check 4: every name in List has one Unicode symbol, no two names share
// one, and the symbol is a single code point (no ZWJ sequence, no variation
// selector, no colour-only distinction), so it is one or two cells wide in any
// terminal. Machine ids (the names themselves) are never changed.
func TestEveryNameHasItsOwnIcon(t *testing.T) {
	seen := map[string]string{}
	for _, n := range List {
		ic, ok := piginbox.Icons[n]
		if !ok || ic == "" {
			t.Errorf("%q has no icon\nfix: add it to piginbox.Icons (huginn/piginbox/icons.go)", n)
			continue
		}
		if other, dup := seen[ic]; dup {
			t.Errorf("%q and %q share the icon %s", n, other, ic)
		}
		seen[ic] = n
		if r := []rune(ic); len(r) != 1 {
			t.Errorf("%q: icon %q is %d code points; one symbol only (no ZWJ, no variation selector)", n, ic, len(r))
		}
	}
	for n := range piginbox.Icons {
		found := false
		for _, m := range List {
			found = found || m == n
		}
		if !found {
			t.Errorf("piginbox.Icons has %q, which is not in names.List", n)
		}
	}
}

// piginbox may import nothing from hug, so it has its own cell count: it must
// agree with go-runewidth for every icon.
func TestIconCellsAgreeWithRunewidth(t *testing.T) {
	for _, n := range List {
		ic := piginbox.Icons[n]
		if got, want := piginbox.Cells(ic), runewidth.StringWidth(ic); got != want {
			t.Errorf("%q icon %s: piginbox.Cells=%d, runewidth=%d", n, ic, got, want)
		}
		if w := piginbox.Cells(ic); w < 1 || w > 2 {
			t.Errorf("%q icon %s: %d cells", n, ic, w)
		}
	}
	if strings.Count(piginbox.Icon("nobody-by-that-name"), "") < 2 {
		t.Errorf("an unlisted name (a person) has no fallback icon")
	}
}
