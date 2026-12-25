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

// The poke (xkc80k, moved by pg9hn8 into hug team run's classifier), as
// jcode's todo policy pokes from todos: the task's checks are the todos. A
// member that hug team run finds stalled (silent, no wait pending) whose doing
// task is active with an own check open, a ticked check without its "check N:"
// note, or all own checks ticked and no review, or whose recorded wait is over,
// is sent a poke as its next turn. An unchanged state gets PokeCap pokes; a new
// note, tick or commit resets that. After the cap nothing is sent and hug team
// run tells the coordinator once (h31csj). The extension sends no poke: it only
// leaves the idle marker.

// PokeCap is how many pokes one unchanged state gets (crab's ruling on xkc80k).
const PokeCap = 2

// ReviewPokeCap is how many pokes for a missing review one state gets
// (33yvtg): the review is what the work waits for, so one more than the rest.
const ReviewPokeCap = 3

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
	ID       string `json:"id"`
	Stage    string `json:"stage"`
	Notes    string `json:"notes"`
	Worktree string `json:"worktree"`
	// ReviewCover and ReviewTip are what hug task ls says of the reviews
	// (33yvtg): covered, older or none, and the commit it asked about.
	ReviewCover string `json:"review_cover"`
	ReviewTip   string `json:"review_tip"`
	Acceptance  []struct {
		Text  string `json:"text"`
		State string `json:"state"`
	} `json:"acceptance"`
}

// End leaves the idle marker as MarkIdle does and returns the text to send
// the member as its next turn, "" for none. A busy end changes nothing. Under
// hug team run the extension only leaves the marker (pg9hn8): the poke itself
// is sent by the team run's classifier through Poke.
func (p *Poker) End(t TurnEnd) string {
	// Only under hug team run (the idle marker names the run): a person's own
	// pig with a doing task is never poked.
	if t.Busy || t.Path == "" {
		return ""
	}
	MarkIdle(t.Path, t.Member, false, t.Rows, t.Now)
	id := ActiveTask(t.Rows)
	for _, line := range splitLines(t.Rows) {
		var r pokeRow
		if id != "" && json.Unmarshal([]byte(line), &r) == nil && r.ID == id {
			text, _ := p.Poke([]byte(line), t.Head, "")
			return text
		}
	}
	p.mu.Lock()
	p.state, p.pokes = "", 0
	p.mu.Unlock()
	return ""
}

// Poke is the poke for one stalled doing task, row being its line of hug task
// ls --jsonl (pg9hn8: the classifier of hug team run decides it is stalled).
// An active task is poked for what is open (xkc80k); a task whose wait is
// over, though hug still records it, is poked with dead (what ended, "" for
// none). text "" with capped true: nothing more will be sent for this state,
// either PokeCap pokes were used or there is nothing to say, so the
// coordinator is told. text "" with capped false: not this poker's case.
func (p *Poker) Poke(row []byte, head, dead string) (text string, capped bool) {
	var r pokeRow
	if json.Unmarshal(row, &r) != nil || r.ID == "" {
		return "", false
	}
	reason := ""
	if dead == "" && r.Stage != "active" {
		return "", false
	}
	if dead == "" {
		reason = pokeReason(r)
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	if dead == "" && reason == "" {
		p.state, p.pokes = "", 0
		return "", true
	}
	sum := sha256.Sum256([]byte(r.ID + "\x00" + head + "\x00" + r.Notes + "\x00" + acceptanceKey(r)))
	if state := fmt.Sprintf("%x", sum); state != p.state {
		p.state, p.pokes = state, 0
	}
	limit := PokeCap
	if dead == "" && reviewPoke(r) {
		limit = ReviewPokeCap
	}
	if p.pokes >= limit {
		return "", true
	}
	p.pokes++
	if dead != "" {
		return fmt.Sprintf("hug: %s is still doing and its wait is over, but nothing woke you (poke %d of %d for this state): %s\n"+
			"Classify where you are as one of: progress (name the note, tick or commit it made), a verified wait (name the live handle: hug task wait %s --ci RUN, or --until DATE), or no progress. Then continue: hug task resume %s ends the recorded wait.",
			r.ID, p.pokes, limit, dead, r.ID, r.ID), false
	}
	return fmt.Sprintf("hug: your turn ended with %s still doing and no wait recorded (poke %d of %d for this state): %s\n"+
		"Classify your last turn as one of: progress (name the note, tick or commit it made), a verified wait (name the live handle: hug task wait %s --ci RUN, or --until DATE), or no progress. A restated status counts as no progress. Then continue.",
		r.ID, p.pokes, limit, reason, r.ID), false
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
	case own > 0 && settled == own && r.ReviewCover != "":
		return reviewReason(r)
	case own > 0 && settled == own:
		return "all your checks are ticked and the task is not in review.\nfix: hug task review " + r.ID + " --by NAME (the reviewer; hug task coordinator names the board's)"
	}
	return ""
}

// reviewPoke says the row's poke is about the review (33yvtg): its checks
// are all done and hug says what the reviews cover.
func reviewPoke(r pokeRow) bool {
	return r.ReviewCover == "none" || r.ReviewCover == "older"
}

// reviewReason is what a task whose checks are all ticked is told, from
// what hug says its reviews cover: the commit, the next command, and what the
// reviewer reads (the goal, the checks, the diff, the evidence).
func reviewReason(r pokeRow) string {
	tip := r.ReviewTip
	if len(tip) > 12 {
		tip = tip[:12]
	}
	at := ""
	if tip != "" {
		at = " (last commit " + tip + ")"
	}
	switch r.ReviewCover {
	case "covered":
		// done refuses an open check, so a check that is another party's
		// is asked of them instead.
		for i, a := range r.Acceptance {
			if a.State != "open" {
				continue
			}
			who := "NAME"
			if m := otherCheck.FindString(strings.TrimSpace(a.Text)); m != "" {
				who = strings.TrimSuffix(strings.TrimPrefix(m, "@"), ":")
			}
			return fmt.Sprintf("a review by another session covers the last commit%s; only check %d, %s's, is open, and hug task done refuses it.\nfix: hug task ask %s --to %s --check %d - (the question on stdin)", at, i+1, who, r.ID, who, i+1)
		}
		return "a review by another session covers the last commit" + at + ".\nfix: hug task done " + r.ID
	case "older":
		return "all your checks are ticked and a commit" + at + " is newer than the last review.\nfix: hug task review " + r.ID + " --by NAME (the reviewer; hug task coordinator names the board's); it reads hug task show " + r.ID + diffOf(r.ReviewTip)
	}
	return "all your checks are ticked and no review covers it" + at + ".\nfix: hug task review " + r.ID + " --by NAME (the reviewer; hug task coordinator names the board's); it reads hug task show " + r.ID + diffOf(r.ReviewTip)
}

// diffOf names the diff the reviewer reads: the commit the row has against
// main; none when the work has no commit of its own.
func diffOf(tip string) string {
	if tip == "" {
		return ""
	}
	return " and git diff origin/main..." + tip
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
