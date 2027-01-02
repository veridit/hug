package task

import (
	"regexp"
	"strconv"
	"strings"

	"github.com/veridit/hug/huginn/internal/land"
)

// The review record (33yvtg, step A). A review used to be free text in
// History that hug parses for APPROVE or AMEND and a SHA; who the reviewing
// session was, its model and whether it shared the author's context were
// not written anywhere. hug now appends one line per review to "## Reviews"
// when a review is answered, and one line per working session to
// "## Sessions" the first time a session writes as a holder of the task:
//
//	## Reviews
//	- 2026-12-25T17:50 review 3 by sheep: approve 3cb797fad, findings 0, model claude-opus-5-6/high, session pig:019b2c, context separate
//
//	## Sessions
//	- 2026-12-25T17:40 session pig:019b2c by panda from pig:019a77
//
// Nobody types session, model or context: hug reads them from the process.
// Both sections are append only, so two clones merge them like History.

// ReviewsSection and SessionsSection are the headings the records live under.
const (
	ReviewsSection  = "Reviews"
	SessionsSection = "Sessions"
)

// Context says whether a review was made in a context apart from the work.
const (
	ContextSeparate = "separate"
	ContextSame     = "same"
	ContextUnknown  = "unknown"
)

// RunSession is the agent session or person a command runs as, as hug read it
// from the process: ID is HARNESS:ID ("pig:019b2c", "jcode:session_...",
// "person:NAME"); Ancestors are the sessions it was forked from, nearest
// first (only pig shows them); Person says it is a person, whose review is
// always in a context apart from the work.
type RunSession struct {
	ID        string
	Ancestors []string
	Person    bool
}

// ReviewRecord is one line of the Reviews section.
type ReviewRecord struct {
	N        int    `json:"n"`
	At       string `json:"at"`
	By       string `json:"by"`
	Verdict  string `json:"verdict"` // approve, amend or comment
	SHA      string `json:"sha"`     // the commit reviewed, "none"
	Findings string `json:"findings"`
	Model    string `json:"model"`
	Session  string `json:"session"`
	Context  string `json:"context"`
}

// WorkSession is one line of the Sessions section: a session that wrote to
// the task as one of its holders.
type WorkSession struct {
	At        string   `json:"at"`
	Session   string   `json:"session"`
	By        string   `json:"by"`
	Ancestors []string `json:"ancestors,omitempty"`
}

var (
	reviewRecordLine = lazy(`^- (\S+) review (\d+) by (\S+): (approve|amend|comment) (\S+), findings (\S+), model (\S+), session (\S+), context (separate|same|unknown)$`)
	workSessionLine  = lazy(`^- (\S+) session (\S+) by (\S+?)(?: from (\S+))?$`)
	findingsWord     = lazy(`(?i)\b(\d+) findings?\b`)
	hexWord          = regexp.MustCompile(`^[0-9a-f]{7,40}$`)
)

func (d *Document) sectionLinesOf(name string) []string {
	s, ok := d.sections[name]
	if !ok {
		return nil
	}
	return d.lines[s[0]+1 : s[1]]
}

// parseReviews reads the lines of a Reviews section.
func parseReviews(lines []string) []ReviewRecord {
	var out []ReviewRecord
	for _, l := range lines {
		m := reviewRecordLine().FindStringSubmatch(strings.TrimRight(l, "\r\n"))
		if m == nil {
			continue
		}
		n, _ := strconv.Atoi(m[2])
		out = append(out, ReviewRecord{N: n, At: m[1], By: m[3], Verdict: m[4], SHA: m[5], Findings: m[6], Model: m[7], Session: m[8], Context: m[9]})
	}
	return out
}

// parseSessions reads the lines of a Sessions section.
func parseSessions(lines []string) []WorkSession {
	var out []WorkSession
	for _, l := range lines {
		m := workSessionLine().FindStringSubmatch(strings.TrimRight(l, "\r\n"))
		if m == nil {
			continue
		}
		w := WorkSession{At: m[1], Session: m[2], By: m[3]}
		if m[4] != "" {
			w.Ancestors = strings.Split(m[4], ",")
		}
		out = append(out, w)
	}
	return out
}

// ContextOf is the context a review by reviewer was made in, given the
// sessions that worked on the task: unknown when hug has no session for the
// reviewer (ok false), same when it is one of them or was forked from one,
// else separate. A person's review is always separate.
func ContextOf(workers []WorkSession, reviewer RunSession, ok bool) string {
	if !ok || reviewer.ID == "" {
		return ContextUnknown
	}
	for _, w := range workers {
		if w.Session == reviewer.ID {
			return ContextSame
		}
		for _, a := range reviewer.Ancestors {
			if a == w.Session {
				return ContextSame
			}
		}
	}
	return ContextSeparate
}

// reviewVerdict reads what a review answer says: the verdict, the commit
// it names ("none" for no commit) and the findings it counts ("unknown"
// when the first line gives no count: hug counts nothing itself).
func reviewVerdict(text string) (verdict, sha, findings string) {
	text = strings.TrimSpace(text)
	first, _, _ := strings.Cut(text, "\n")
	verdict, sha, findings = "comment", "none", "unknown"
	if s, ok := land.ApprovedSHA(text); ok {
		verdict = "approve"
		if s != "" {
			sha = s
		}
	} else if asksChanges(text) {
		verdict = "amend"
		for _, w := range strings.Fields(first)[1:] {
			if w = strings.ToLower(strings.Trim(w, "(),.;:")); hexWord.MatchString(w) {
				sha = w
				break
			}
		}
	} else if Approves(text) {
		verdict = "approve"
	}
	if m := findingsWord().FindStringSubmatch(first); m != nil {
		findings = m[1]
	}
	return verdict, sha, findings
}

func word(s string) string {
	if s = strings.Join(strings.Fields(s), "_"); s == "" {
		return "unknown"
	}
	return s
}

// recordReview appends the review line for the answer text by by, and
// reports the context it recorded. sess, ok is the answering session as hug
// read it (ok false: none found).
func recordReview(d *Document, text, by, model string, sess RunSession, ok bool) string {
	ctx := ContextOf(d.Task.Sessions, sess, ok)
	verdict, sha, findings := reviewVerdict(text)
	id := "unknown"
	if ok && sess.ID != "" {
		id = sess.ID
	}
	d.appendToSection(ReviewsSection, "- "+stamp()+" review "+strconv.Itoa(len(d.Task.Reviews)+1)+" by "+word(by)+": "+verdict+" "+sha+", findings "+findings+", model "+word(model)+", session "+id+", context "+ctx+d.newline)
	d.Task.Reviews = parseReviews(d.sectionLinesOf(ReviewsSection))
	return ctx
}

// sessionRecorded says whether session id already wrote as a holder of t.
func sessionRecorded(t Task, id string) bool {
	for _, w := range t.Sessions {
		if w.Session == id {
			return true
		}
	}
	return false
}

// withAncestors is sess with the sessions it was forked from, when the
// Store can read them and sess has none yet.
func (s *Store) withAncestors(sess RunSession) RunSession {
	if s.AncestorsOf != nil && len(sess.Ancestors) == 0 && sess.ID != "" {
		sess.Ancestors = s.AncestorsOf(sess.ID)
	}
	return sess
}

// markSession records the session that writes as a holder of the task,
// once per session. It writes nothing for anyone else, for a task that is
// not doing, or when hug finds no session.
func markSession(d *Document, actor string, sess RunSession, ok bool) {
	if !ok || sess.ID == "" || sess.Person || d.Task.State != "doing" {
		return
	}
	for _, w := range d.Task.Sessions {
		if w.Session == sess.ID {
			return
		}
	}
	line := "- " + stamp() + " session " + sess.ID + " by " + word(actor)
	if len(sess.Ancestors) > 0 {
		line += " from " + strings.Join(sess.Ancestors, ",")
	}
	d.appendToSection(SessionsSection, line+d.newline)
	d.Task.Sessions = parseSessions(d.sectionLinesOf(SessionsSection))
}

// Counting is the review that covers the task's last commit, if there is
// one: the newest record, which must approve, in a context apart from the
// work, by a name that never held the task, naming tip or a commit that
// contains it (contains(a, b): a is an ancestor of b; hug asks git). An old
// APPROVE with no record counts by the same rules, except the context,
// which it never recorded (legacy). When tip is "" (work with no commit) a
// review counts when it was made at or after since, a stamp.
func Counting(t Task, tip string, contains func(ancestor, descendant string) bool, since string) (ReviewRecord, bool) {
	covers := func(sha string) bool {
		if tip == "" {
			return true
		}
		return sha != "" && sha != "none" && (sha == tip || strings.HasPrefix(tip, sha) || strings.HasPrefix(sha, tip) || contains != nil && contains(tip, sha))
	}
	// With a record the context decides who may review: only the name that
	// holds the task now is refused, a name that held it once comes back in
	// a fresh session (a member restarted, a coordinator who held most
	// tasks). An old APPROVE has no context, so every name that ever held
	// the task is refused.
	holds := func(by string, old bool) bool {
		for _, a := range t.Assignee {
			if SameName(a, by) {
				return true
			}
		}
		for _, h := range t.HeldBy {
			if old && SameName(h, by) {
				return true
			}
		}
		return false
	}
	by, at, sha := t.ApprovedBy, t.ApprovedAt, t.ApprovedSHA
	if by == "" && t.Approval != nil {
		by, at = t.Approval.By, t.Approval.At
	}
	if n := len(t.Reviews); n > 0 {
		r := t.Reviews[n-1]
		if r.Verdict == "approve" && r.Context == ContextSeparate && !holds(r.By, false) && covers(r.SHA) && (tip != "" || StampCmp(r.At, since) >= 0) {
			return r, true
		}
		if StampCmp(r.At, at) >= 0 {
			return ReviewRecord{}, false // the newest answer is the record's
		}
	}
	if by == "" || holds(by, true) || !covers(sha) || (tip == "" && StampBefore(at, since)) {
		return ReviewRecord{}, false
	}
	if sha == "" {
		sha = "none"
	}
	return ReviewRecord{At: at, By: by, Verdict: "approve", SHA: sha, Findings: "unknown", Model: "unknown", Session: "unknown", Context: ContextUnknown}, true
}
