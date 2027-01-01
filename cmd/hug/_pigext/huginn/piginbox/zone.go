package piginbox

import (
	"os"
	"strings"
	"sync"
	"time"
)

// Zone is the time zone of the machine now (ss51aj). Go reads its own local
// zone once, so a pig session that lives through a trip would read a board's
// old zoneless stamps in the old zone; this reads TZ, else the link
// /etc/localtime, at each call. It is a copy of internal/stamp.Zone for the
// extension (which is its own module and cannot import it); a test holds the
// two to the same answers.
func Zone() *time.Location { return zoneAt("/etc/localtime") }

var zoneCache struct {
	sync.Mutex
	key string
	loc *time.Location
}

func zoneAt(linkPath string) *time.Location {
	key, name := "TZ="+os.Getenv("TZ"), os.Getenv("TZ")
	if name == "" {
		link, err := os.Readlink(linkPath)
		if err != nil {
			return time.Local
		}
		key, name = "link="+link, link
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
