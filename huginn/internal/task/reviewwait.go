package task

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// A review waiting on its reviewer is a request like any other (s6cvz0):
// 6rb08b sat in crab's review for 10 h, its one notice scrolled away, and
// hug task requests said "no open requests". The review stays what it was,
// the stage "in review by NAME since T" (review_by, review_since): nothing
// is copied, so nothing drifts. Listing reads it from there; the reminder
// count is the one new thing written, as History lines
// "- STAMP review N reminder K of 3".

const (
	// ReviewRemindEvery is how long a review waits before it is sent
	// again, and between one reminder and the next.
	ReviewRemindEvery = 2 * time.Hour
	// ReviewRemindMax is how many times a review is sent again in all.
	ReviewRemindMax = 3
)

// ReviewWait is a review waiting on its reviewer, read from the stage.
type ReviewWait struct {
	By    string `json:"by"`
	Since string `json:"since"`
	// Age is how long it has waited: "45m", "3h 5m", "1d 2h"; "" when its
	// stamp does not read.
	Age string `json:"age,omitempty"`
	// Reminders is how many times it was sent again.
	Reminders int `json:"reminders"`
}

// ReviewWaiting is the review t waits in, as of now; false when t is not in
// review or names nobody to review it.
func ReviewWaiting(t Task, now time.Time) (ReviewWait, bool) {
	by := strings.TrimSpace(t.Fields["review_by"])
	if by == "" {
		return ReviewWait{}, false
	}
	w := ReviewWait{By: by, Since: strings.TrimSpace(t.Fields["review_since"]), Reminders: t.ReviewReminded}
	if at, ok := parseStamp(w.Since, now); ok {
		w.Age = ageText(now.Sub(at))
	}
	return w, true
}

// parseStamp reads a History or field stamp ("2006-01-02T15:04", in the
// board clock's zone) as a time.
func parseStamp(s string, now time.Time) (time.Time, bool) {
	t, err := time.ParseInLocation("2006-01-02T15:04", strings.TrimSpace(s), now.Location())
	return t, err == nil
}

// ageText is d as "45m", "3h 5m" or "1d 2h".
func ageText(d time.Duration) string {
	if d < 0 {
		d = 0
	}
	m := int(d / time.Minute)
	switch {
	case m < 60:
		return fmt.Sprintf("%dm", m)
	case m < 24*60:
		return fmt.Sprintf("%dh %dm", m/60, m%60)
	}
	return fmt.Sprintf("%dd %dh", m/(24*60), m%(24*60)/60)
}

var reminderLine = regexp.MustCompile(`^- (\S+) review (\d+) reminder (\d+) of \d+$`)

// reviewReminders is how many reminders History holds for review n, and the
// stamp of the newest ("" for none).
func reviewReminders(history []string, n int) (count int, last string) {
	for _, l := range history {
		if m := reminderLine.FindStringSubmatch(strings.TrimRight(l, "\r\n")); m != nil && m[2] == strconv.Itoa(n) {
			count, last = count+1, m[1]
		}
	}
	return count, last
}

// RemindReview records that the review on ref is sent again now, for name:
// the reviewer (review_by) or a member holding the task, whose watcher is
// alive and waiting on it (crab, s6cvz0 AMEND: a reviewer in a jcode
// session runs no team run, so the waiting side wakes it); and returns which reminder it is (1..ReviewRemindMax); 0 when none
// is due: the task is in review by nobody, or name is neither its reviewer nor has held it, the review is younger than
// ReviewRemindEvery (counted from the notice, then from the last
// reminder), or it was sent again ReviewRemindMax times already. The count
// is written before the message goes, so a failed delivery is still a
// reminder used: bounded, never a loop. hug's own write.
func (s *Store) RemindReview(ref, name string) (int, error) {
	d, _, e := s.load(ref)
	if e != nil {
		return 0, e
	}
	now := Now()
	if !SameName(d.Task.Fields["review_by"], name) && !Holds(d.Task, name) {
		return 0, nil
	}
	n := reviewCount(d.historyLines())
	if n == 0 {
		return 0, nil
	}
	count, last := reviewReminders(d.historyLines(), n)
	if count >= ReviewRemindMax {
		return 0, nil
	}
	if last == "" {
		last = d.Task.Fields["review_since"]
	}
	at, ok := parseStamp(last, now)
	if !ok || now.Sub(at) < ReviewRemindEvery {
		return 0, nil
	}
	d.History(stamp() + " review " + strconv.Itoa(n) + " reminder " + strconv.Itoa(count+1) + " of " + strconv.Itoa(ReviewRemindMax))
	s.quiet = true
	defer func() { s.quiet = false }()
	if _, e = s.finish(d, true); e != nil {
		return 0, e
	}
	return count + 1, nil
}

// Holds reports whether name holds t now (an assignee) or ever did (held_by):
// 6rb08b's assignee was crab after a handover while hippo, who waited on
// the review, had held it (crab's AMEND, s6cvz0).
func Holds(t Task, name string) bool {
	if IsAssignee(t, name) {
		return true
	}
	for _, h := range t.HeldBy {
		if SameName(h, name) {
			return true
		}
	}
	return false
}
