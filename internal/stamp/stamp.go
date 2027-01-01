// Package stamp is the time on a hug board: one writer (UTC with a Z), one
// reader, and the zone of the machine now (ss51aj). huginn and muninn both
// use it.
package stamp

import (
	"os"
	"strings"
	"sync"
	"time"
)

// ss51aj: a stamp on the board is one moment in every time zone. stamp()
// writes UTC with a Z to the minute; ParseStamp is the one reader, for that,
// for RFC 3339 with an offset, and for the old zoneless minute, which reads
// in the zone the machine has now (Zone).

// Layout is the form hug writes a stamp in.
const Layout = "2006-01-02T15:04Z"

// LocaltimeLink is where the machine says its zone (a link into zoneinfo);
// tests point it elsewhere.
var LocaltimeLink = "/etc/localtime"

var zoneCache struct {
	sync.Mutex
	key string // the TZ text or link text the location was read from
	loc *time.Location
}

// Zone is the time zone of the machine now. Go reads its own local zone
// once, at the start of the process, so a hug team run, mcp or tui that
// lives through a trip keeps the old one; Zone reads TZ, else the link
// /etc/localtime, at each call (cached by what it read) and falls back to
// time.Local where neither names a zone (Windows: not tested there).
func Zone() *time.Location {
	key := "TZ=" + os.Getenv("TZ")
	name := os.Getenv("TZ")
	if name == "" {
		link, err := os.Readlink(LocaltimeLink)
		if err != nil {
			return time.Local
		}
		key = "link=" + link
		name = link
		if i := strings.LastIndex(link, "zoneinfo/"); i >= 0 {
			name = link[i+len("zoneinfo/"):]
		}
	}
	zoneCache.Lock()
	defer zoneCache.Unlock()
	if zoneCache.loc != nil && zoneCache.key == key {
		return zoneCache.loc
	}
	name = strings.TrimPrefix(name, ":")
	loc, err := time.LoadLocation(name)
	if err != nil || name == "" {
		return time.Local
	}
	zoneCache.key, zoneCache.loc = key, loc
	return loc
}

// Parse reads a stamp as hug writes it: UTC with a Z (to the minute or
// the second), RFC 3339 with an offset, or the old zoneless minute, read in
// Zone().
func Parse(stamp string) (time.Time, bool) {
	stamp = strings.Trim(strings.TrimSpace(stamp), `"'`)
	for _, layout := range []string{Layout, time.RFC3339, "2006-01-02T15:04Z07:00"} {
		if at, e := time.Parse(layout, stamp); e == nil {
			return at, true
		}
	}
	if at, e := time.ParseInLocation("2006-01-02T15:04", stamp, Zone()); e == nil {
		return at, true
	}
	return time.Time{}, false
}

// Text is the stamp a moment is written as.
func Text(at time.Time) string { return at.UTC().Format(Layout) }

// Local is a stamp shown as "YYYY-MM-DD HH:MM" in Zone(); one that does
// not read is shown as written, with the T a space.
func Local(s string) string {
	if at, ok := Parse(s); ok {
		return at.In(Zone()).Format("2006-01-02 15:04")
	}
	return strings.Replace(strings.TrimSpace(s), "T", " ", 1)
}

// Norm is a stamp in the written form (UTC, a Z), so that two of them
// compared as text are compared as moments; one that does not read stays as
// it is.
func Norm(s string) string {
	if at, ok := Parse(s); ok {
		return Text(at)
	}
	return s
}

// Cmp compares two stamps: -1, 0 or 1.
//
// Two stamps that read are compared as moments, so an old zoneless stamp
// beside a new one with a Z is ordered right; one that does not read is
// compared as text, as before.
func Cmp(a, b string) int {
	x, okx := Parse(a)
	y, oky := Parse(b)
	if !okx || !oky {
		return strings.Compare(a, b)
	}
	switch {
	case x.Before(y):
		return -1
	case x.After(y):
		return 1
	}
	return 0
}

// Before says whether stamp a is an earlier moment than stamp b.
func Before(a, b string) bool { return Cmp(a, b) < 0 }
