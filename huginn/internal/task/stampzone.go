package task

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

// StampLayout is the form hug writes a stamp in.
const StampLayout = "2006-01-02T15:04Z"

// localtimeLink is where the machine says its zone (a link into zoneinfo);
// tests point it elsewhere.
var localtimeLink = "/etc/localtime"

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
		link, err := os.Readlink(localtimeLink)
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

// ParseStamp reads a stamp as hug writes it: UTC with a Z (to the minute or
// the second), RFC 3339 with an offset, or the old zoneless minute, read in
// Zone().
func ParseStamp(stamp string) (time.Time, bool) {
	stamp = strings.Trim(strings.TrimSpace(stamp), `"'`)
	for _, layout := range []string{StampLayout, time.RFC3339, "2006-01-02T15:04Z07:00"} {
		if at, e := time.Parse(layout, stamp); e == nil {
			return at, true
		}
	}
	if at, e := time.ParseInLocation("2006-01-02T15:04", stamp, Zone()); e == nil {
		return at, true
	}
	return time.Time{}, false
}

// StampText is the stamp a moment is written as.
func StampText(at time.Time) string { return at.UTC().Format(StampLayout) }

// StampLocal is a stamp shown as "YYYY-MM-DD HH:MM" in Zone(); one that does
// not read is shown as written, with the T a space.
func StampLocal(s string) string {
	if at, ok := ParseStamp(s); ok {
		return at.In(Zone()).Format("2006-01-02 15:04")
	}
	return strings.Replace(strings.TrimSpace(s), "T", " ", 1)
}

// NormStamp is a stamp in the written form (UTC, a Z), so that two of them
// compared as text are compared as moments; one that does not read stays as
// it is.
func NormStamp(s string) string {
	if at, ok := ParseStamp(s); ok {
		return StampText(at)
	}
	return s
}

// StampCmp compares two stamps: -1, 0 or 1.
func StampCmp(a, b string) int { return strings.Compare(a, b) }

// StampBefore says whether stamp a is an earlier moment than stamp b.
func StampBefore(a, b string) bool { return StampCmp(a, b) < 0 }
