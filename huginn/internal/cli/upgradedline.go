package cli

import (
	"fmt"
	"os/exec"
	"strconv"
	"strings"
	"time"

	"github.com/veridit/hug/internal/gitbin"
)

// upgradedWindow is how long hug task next shows the newest upgrade commit.
const upgradedWindow = 24 * time.Hour

// upgradedLine is the board's newest "hug upgrade" commit as one line with
// its id, for 24 hours after it (8dmgp2: Seid's board was upgraded with
// nobody told). It reads git log only; there is no state to keep.
func (s *session) upgradedLine(now time.Time) string {
	out, e := exec.Command(gitbin.Path(), "-C", s.r.Dir, "log", "-1", "--grep=^hug upgrade", "--format=%h%x09%ct%x09%s").Output()
	if e != nil {
		return ""
	}
	p := strings.SplitN(strings.TrimSpace(string(out)), "\t", 3)
	if len(p) != 3 {
		return ""
	}
	at, e := strconv.ParseInt(p[1], 10, 64)
	if e != nil {
		return ""
	}
	age := now.Sub(time.Unix(at, 0))
	if age < 0 || age > upgradedWindow {
		return ""
	}
	return fmt.Sprintf("board upgraded %dh ago: %s (commit %s)", int(age.Hours()), p[2], p[0])
}
