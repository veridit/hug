package task

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// Review starts by itself (5yh7hr, Jørgen 2026-11-26: the worker ticks the
// ticket's checks, asks for review, and the coordinator hears that one
// event). The same shape as after-release asking (afterrelease.go
// personChecks), one step earlier: when the agent doing a task ticks its
// last own check (every open check left is a person's, or none), hug
// moves the task to doing/review with review_by the board's coordinator
// (hug.toml [board] coordinator), and the CLI hands the coordinator's live
// session one line (Deliver, kind review). Earlier ticks do nothing. The
// reviewer is never the worker: a task the coordinator is doing does not
// enter review by itself. done stays the reviewer's step: an approval is
// ship it, then done (erv680).

// ReviewWhy is the reason the move into review records in History.
func ReviewWhy(who string) string {
	return "review: " + receiptName(who) + " ticked the last own check"
}

// ReviewDue reports whether who's tick on t hands t to review, and to
// whom (the coordinator): t is doing and active, not approved, with no
// open question; who is its assignee and not the coordinator, and the
// coordinator does not do it too; every open check is another party's (a person in
// hug.toml [people], or onlyOthersOpen) or none is open.
func ReviewDue(t Task, people []Person, who, coordinator string) (string, bool) {
	coordinator = strings.TrimSpace(coordinator)
	if coordinator == "" || t.State != "doing" || (t.Stage != "" && t.Stage != "active") {
		return "", false
	}
	if len(t.Acceptance) == 0 || t.Approval != nil || HasOpenQuestion(t) {
		return "", false
	}
	if !IsAssignee(t, who) || SameName(who, coordinator) || IsAssignee(t, coordinator) {
		return "", false
	}
	if !onlyOthersOpen(t, people, who, coordinator) {
		return "", false
	}
	return coordinator, true
}

// partyMark opens a check on who does it: "@crab: ..." (0bye3z).
var partyMark = lazy(`^\s*@([\p{L}\p{N}][\p{L}\p{N}._-]*):\s`)

// CheckMark is the name a check's text opens on as its party mark
// ("@crab: Go's race detector passes" -> "crab"); "" with no mark. A mark
// decides who does the check before any prose rule (onlyOthersOpen,
// firstPersonCheck).
func CheckMark(text string) string {
	if m := partyMark().FindStringSubmatch(text); m != nil {
		return m[1]
	}
	return ""
}

// onlyOthersOpen: every open check of t is another party's, or none is
// open. A check with a party mark (CheckMark) is who it names: who's own
// when it names who, another party's otherwise; the rest by prose. Another
// party's is a check that addresses a person (people), or
// has no owner mark and opens on another party by name (2k8hqd: cahk58's
// "Seid's coordinator hands a task over ..." named nobody in [people], so
// it counted as the member's own and review never started): the
// coordinator doing something ("crab reads ..."), or a plain capitalised
// word's possessive ("Seid's coordinator ..."). A code name ("TestRetry's
// output", "CI's jobs") is not a party and stays own.
func onlyOthersOpen(t Task, people []Person, who, coordinator string) bool {
	for _, a := range t.Acceptance {
		if a.Settled() {
			continue
		}
		if m := CheckMark(a.Text); m != "" {
			if SameName(m, who) {
				return false
			}
			continue
		}
		if _, is := AddressesPerson(people, a.Text, len(t.Acceptance)); is || namesOtherParty(a.Text, coordinator) {
			continue
		}
		return false
	}
	return true
}

// possessiveName opens a check on a plain name's possessive: one capital,
// then lower case only ("Seid's"), so TestRetry's and CI's do not match.
var possessiveName = lazy(`^\p{Lu}\p{Ll}+['’]s\s`)

// namesOtherParty reports whether a check's text opens on another party
// (see onlyOthersOpen).
func namesOtherParty(text, coordinator string) bool {
	rest := text[len(leadThe().FindString(text)):]
	if possessiveName().MatchString(rest) {
		return true
	}
	if w, tail, ok := strings.Cut(rest, " "); ok && SameName(w, coordinator) {
		r, _ := utf8.DecodeRuneInString(strings.TrimSpace(tail))
		return unicode.IsLower(r)
	}
	return false
}

// SameName reports whether a and b name the same agent or person: case,
// spaces and a leading @ aside; two empty names are not the same.
func SameName(a, b string) bool {
	a = strings.TrimPrefix(strings.TrimSpace(a), "@")
	b = strings.TrimPrefix(strings.TrimSpace(b), "@")
	return a != "" && strings.EqualFold(a, b)
}

// IsAssignee reports whether who is one of t's assignees.
func IsAssignee(t Task, who string) bool {
	for _, a := range t.Assignee {
		if SameName(a, who) {
			return true
		}
	}
	return false
}

// StartReview runs after who ticked a check on id (the CLI and MCP check,
// the TUI's Space), after AfterTick: when the tick hands the task to
// review (ReviewDue), it moves it to doing/review with review_by the
// coordinator and returns that name; "" when nothing moved. A shipped
// task is past review: the release step (AfterTick) owns it.
func (s *Store) StartReview(id, who string) (string, error) {
	d, ts, e := s.load(id)
	if e != nil || releaseOf(d) != "" {
		return "", nil
	}
	people, _ := People(s.Root)
	coord, _ := Coordinator(s.Root)
	by, ok := ReviewDue(d.Task, people, who, coord)
	if !ok {
		return "", nil
	}
	set := map[string]string{"review_by": by, "review_since": stamp()}
	if e = applyMove(d, ts, move{state: "doing", stage: "review", set: set, clear: []string{"review_show"}, why: ReviewWhy(who)}); e != nil {
		return "", e
	}
	if _, e = s.finish(d, true); e != nil {
		return "", e
	}
	return by, nil
}

// ParkedReviewLine ends the History line of a review asked of a waiting
// task (33yvtg): its stage stays waiting, so it is no move into review.
const ParkedReviewLine = "doing/waiting -> doing/waiting (review, parked)"

// ReviewTyped says whether the newest review of d was asked by a command
// (hug task review), not by the tick of the last own check.
func (d *Document) ReviewTyped() bool {
	h := d.historyLines()
	for i := len(h) - 1; i >= 0; i-- {
		l := strings.TrimRight(h[i], "\r\n")
		if strings.HasSuffix(l, ParkedReviewLine) {
			return true
		}
		if m := moveLine().FindStringSubmatch(l); m != nil && m[1] == "doing" && m[2] == "review" {
			return !strings.Contains(l, "ticked the last own check")
		}
	}
	return false
}

// reviewCount is how many moves into doing/review History holds: review N
// is the Nth, the item hug hands to its reviewer (Deliver, kind review).
func reviewCount(history []string) int {
	n := 0
	for _, l := range history {
		if strings.HasSuffix(strings.TrimRight(l, "\r\n"), ParkedReviewLine) {
			n++
			continue
		}
		if m := moveLine().FindStringSubmatch(strings.TrimRight(l, "\r\n")); m != nil && m[1] == "doing" && m[2] == "review" {
			n++
		}
	}
	return n
}

// NewestItem is the item a write on d just made (task.NewestItem), and
// the newest review for "review".
func (d *Document) NewestItem(kind string) (Item, bool) {
	if kind == "review" {
		if n := reviewCount(d.historyLines()); n > 0 && ownHolds(d.Task, "review") {
			return Item{Kind: "review", N: n, Typed: d.ReviewTyped()}, true
		}
		return Item{}, false
	}
	return NewestItem(d.Task, kind)
}

// OwedTo reports whether item on d is still owed to name's session (a
// pending delivery waiting for name's next session, bbxdd7). One recipient
// per item (anrxa8, Jørgen 2026-12-07 15:31Z: the relevant agent gets it,
// and if none, the coordinator): once any session took it (a "delivered
// to" or "acknowledged by" line, whoever's), it is owed to nobody else,
// so the agent doing the task does not get at its next start what the
// coordinator already has, and with both waiting the first session to
// start takes it. A request or answer is owed while still open; a review
// to its reviewer while the task is still in that review.
func (d *Document) OwedTo(item Item, name string) bool {
	if !hasItem(d, item) {
		return false
	}
	if GotBy(d.historyLines(), item) != "" {
		return false
	}
	r, _ := d.ItemReceipt(item)
	if item.Kind == "review" {
		return item.N == reviewCount(d.historyLines()) && ownHolds(d.Task, "review") && SameName(d.Task.Fields["review_by"], name)
	}
	return r.State == ReceiptPending
}

// GotBy is who received item, from History: the first session it was
// delivered to, or that acknowledged it; "" while nobody has (anrxa8).
func GotBy(history []string, item Item) string {
	for _, l := range history {
		m := receiptLine().FindStringSubmatch(strings.TrimRight(l, "\r\n"))
		if m == nil || m[2] != item.Name() {
			continue
		}
		if m[3] == "delivered to" || m[3] == "acknowledged by" {
			return m[4]
		}
	}
	return ""
}
