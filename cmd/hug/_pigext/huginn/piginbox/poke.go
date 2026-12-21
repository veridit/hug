package piginbox

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
)

// The turn-end poke (xkc80k), as jcode's todo policy pokes from todos: the
// task's checks are the todos. At a turn end that nothing follows, a member
// whose doing task is active (a recorded wait, question or review is a
// blocker, never a poke) with an own check open, a ticked check without its
// "check N:" note, or all own checks ticked and no review, is sent a poke as
// its next turn. An unchanged state gets PokeCap pokes; a new note, tick or
// commit resets that. After the cap nothing is sent, the idle marker of that
// end stands, and hug team run tells the coordinator once (h31csj).

// PokeCap is how many pokes one unchanged state gets (crab's ruling on xkc80k).
const PokeCap = 2

// Poker decides, at each turn end of a team member, whether hug pokes it on.
// It lives as long as the session: its count is the session's own.
type Poker struct {
	mu    sync.Mutex
	state string
	pokes int
}

// TurnEnd is what the extension knows at an agent_end.
type TurnEnd struct {
	Path   string // the idle marker (HUG_TEAM_IDLE), "" for none
	Member string
	Busy   bool   // work follows this end: a retry or a queued message
	Rows   []byte // hug task ls --state doing --mine --jsonl
	Head   string // the worktree's HEAD, "" when unknown
	Now    time.Time
}

type pokeRow struct {
	ID         string `json:"id"`
	Stage      string `json:"stage"`
	Notes      string `json:"notes"`
	Worktree   string `json:"worktree"`
	Acceptance []struct {
		Text  string `json:"text"`
		State string `json:"state"`
	} `json:"acceptance"`
}

// End leaves the idle marker as MarkIdle does and returns the text to send
// the member as its next turn, "" for none. A busy end changes nothing.
func (p *Poker) End(t TurnEnd) string {
	// Only under hug team run (the idle marker names the run): a person's own
	// pig with a doing task is never poked.
	if t.Busy || t.Path == "" {
		return ""
	}
	MarkIdle(t.Path, t.Member, false, t.Rows, t.Now)
	p.mu.Lock()
	defer p.mu.Unlock()
	row, ok := activeRow(t.Rows)
	if !ok {
		p.state, p.pokes = "", 0
		return ""
	}
	reason := pokeReason(row)
	if reason == "" {
		p.state, p.pokes = "", 0
		return ""
	}
	sum := sha256.Sum256([]byte(row.ID + "\x00" + t.Head + "\x00" + row.Notes + "\x00" + acceptanceKey(row)))
	if state := fmt.Sprintf("%x", sum); state != p.state {
		p.state, p.pokes = state, 0
	}
	if p.pokes >= PokeCap {
		return ""
	}
	p.pokes++
	return fmt.Sprintf("hug: your turn ended with %s still doing and no wait recorded (poke %d of %d for this state): %s\n"+
		"Classify your last turn as one of: progress (name the note, tick or commit it made), a verified wait (name the live handle: hug task wait %s --ci RUN, or --until DATE), or no progress. A restated status counts as no progress. Then continue.",
		row.ID, p.pokes, PokeCap, reason, row.ID)
}

// activeRow is the first doing task in rows whose stage is active.
func activeRow(rows []byte) (pokeRow, bool) {
	id := ActiveTask(rows)
	if id == "" {
		return pokeRow{}, false
	}
	for _, line := range splitLines(rows) {
		var r pokeRow
		if json.Unmarshal([]byte(line), &r) == nil && r.ID == id {
			return r, true
		}
	}
	return pokeRow{}, false
}

func acceptanceKey(r pokeRow) string {
	var b strings.Builder
	for _, a := range r.Acceptance {
		b.WriteString(a.State + "|" + a.Text + "\n")
	}
	return b.String()
}

// evidenceNote is the line hug task check ID N "evidence" notes.
var evidenceNote = regexp.MustCompile(`(?m)^check (\d+):`)

// otherCheck: a check another party does opens with "@NAME:".
var otherCheck = regexp.MustCompile(`^@[^\s:]+:`)

// pokeReason says what is left, "" when nothing is: no own check at all, or
// every own check ticked with its evidence and the task already in review.
func pokeReason(r pokeRow) string {
	var open, bare []string
	own, settled := 0, 0
	evidenced := map[int]bool{}
	for _, m := range evidenceNote.FindAllStringSubmatch(r.Notes, -1) {
		n, _ := strconv.Atoi(m[1])
		evidenced[n] = true
	}
	for i, a := range r.Acceptance {
		if otherCheck.MatchString(strings.TrimSpace(a.Text)) {
			continue
		}
		own++
		n := i + 1
		switch a.State {
		case "open":
			open = append(open, fmt.Sprintf("check %d: %s", n, a.Text))
		case "ticked":
			settled++
			if !evidenced[n] {
				bare = append(bare, fmt.Sprintf("check %d", n))
			}
		default:
			settled++
		}
	}
	switch {
	case len(open) > 0:
		return "open: " + strings.Join(open, "; ") + `.` + "\nfix: hug task check " + r.ID + ` N "evidence" when it holds, or hug task note ` + r.ID + ` "what is open"`
	case len(bare) > 0:
		return strings.Join(bare, ", ") + " ticked without evidence.\nfix: hug task note " + r.ID + ` "check N: the command and what it printed"`
	case own > 0 && settled == own:
		return "all your checks are ticked and the task is not in review.\nfix: hug task review " + r.ID + " --by NAME (the reviewer; hug task coordinator names the board's)"
	}
	return ""
}

// TaskHead is the head that says whether the member committed: the tip of
// the branch named by the active task (refs/heads/ID, seen from cwd, which
// shares refs with the member's worktree), else HEAD of the row's worktree,
// else of cwd. "" when git cannot say. The pig runs in the project folder, not
// in the member's worktree, so cwd's own HEAD would never move.
func TaskHead(cwd string, rows []byte) string {
	row, ok := activeRow(rows)
	if !ok {
		return gitOut(cwd, "rev-parse", "HEAD")
	}
	if h := gitOut(cwd, "rev-parse", "--verify", "-q", "refs/heads/"+row.ID); h != "" {
		return h
	}
	if row.Worktree != "" {
		if h := gitOut(row.Worktree, "rev-parse", "HEAD"); h != "" {
			return h
		}
	}
	return gitOut(cwd, "rev-parse", "HEAD")
}

func gitOut(dir string, args ...string) string {
	c, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	cmd := exec.CommandContext(c, "git", args...)
	cmd.Dir = dir
	out, err := cmd.Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}
