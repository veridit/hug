// Package recall turns a user message into a short, labelled memory block
// for injection into an agent session.
package recall

import (
	"context"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/veridit/hug/muninn/internal/search"
	"github.com/veridit/hug/muninn/internal/store"
)

// Marker starts every injected block. Adapters use it to recognise (and never
// react to) muninn's own output, which prevents injection loops.
// 2026-11-10 (user): compact and positive, "AI memory" instead of a negative.
const Marker = "-- AI memory (muninn):"

// legacyMarkers are earlier block prefixes, still recognised so old blocks in
// transcripts never trigger recall.
var legacyMarkers = []string{"-- muninn recall:", "[muninn recall]"}

// MaxQueryBytes bounds the focused query (UTF-8 safe).
const MaxQueryBytes = 8 << 10

// Request is one recall call.
type Request struct {
	Session  string // harness session id, for per-session dedupe
	Harness  string
	Message  string // the user's latest message
	Scopes   []string
	ScopeFor func(store.Unit) (string, bool) `json:"-"`
	// DreamOpen counts dream items this session's binding could be handed.
	// When > 0 and the turn is a break, the block carries a one-line cue.
	DreamOpen func() int `json:"-"`
	// Board, when set, reads the task board and the session's recent tool
	// calls; a mismatch adds one line (qawmnb, boardcue.go).
	Board BoardSource `json:"-"`
}

// Hit is one recalled memory.
type Hit struct {
	SID    string  `json:"sid"`
	UnitID int64   `json:"id"`
	Key    string  `json:"key"`    // id within its source: mem_/imp_ for muninn, the jcode memory id, ...
	Source string  `json:"source"` // native | jcode | markdown
	Text   string  `json:"text"`
	Kind   string  `json:"kind"`
	Scope  string  `json:"scope"`
	Score  float64 `json:"score"`
	Why    string  `json:"why"`
	// Updated is when the memory was last written. Recall shows it: a memory
	// is a dated note of what was believed then, not documentation.
	Updated time.Time `json:"updated"`
}

// Response is the recall result. Block is empty when nothing passed the bar.
type Response struct {
	Hits    []Hit  `json:"hits"`
	Block   string `json:"block"`
	Elapsed string `json:"elapsed"`
	Skipped string `json:"skipped,omitempty"`
	Break   string `json:"break,omitempty"` // start | return | wrap-up
	// BoardKind names the board line added, if any (take, work, done, lint).
	BoardKind string `json:"board,omitempty"`
}

// Engine runs recall.
type Engine struct {
	DB       *store.DB
	Searcher *search.Searcher
	Options  search.Options
	// RelativeFloor drops hits below this fraction of the best hit (0 = off).
	RelativeFloor float64
	// MinSemantic is the cosine a hit needs for automatic injection when an
	// embedder is available (0 = off).
	MinSemantic float64
	// MinSemanticFull is the lower cosine accepted when every query word is
	// present in the memory (short exact queries embed less precisely).
	MinSemanticFull float64
	// SkipRecordsAbove > 0 leaves memories of type "record" (something that
	// happened) out of automatic recall for messages longer than this many
	// bytes. Agents still find them with memory_search. On 147 fresh
	// messages records were most of the noise on long ones (recall4).
	SkipRecordsAbove int
}

// IsOwnOutput reports whether text is (or quotes) a muninn injection.
func IsOwnOutput(text string) bool {
	if strings.Contains(text, Marker) {
		return true
	}
	for _, m := range legacyMarkers {
		if strings.Contains(text, m) {
			return true
		}
	}
	return false
}

// harnessNotices start messages the harness writes into the user turn
// (background-task results, swarm awaits, schedules, auto-continues). They
// are not the user asking anything, and their log text matches unrelated
// memories by vocabulary alone.
var harnessNotices = []string{
	"**Background task**", "🐝 **Swarm await", "[Scheduled task]", "[auto] ",
	"<system-reminder>",
}

// IsHarnessNotice reports whether msg is a harness-generated notice.
func IsHarnessNotice(msg string) bool {
	for _, p := range harnessNotices {
		if strings.HasPrefix(msg, p) {
			return true
		}
	}
	return strings.HasPrefix(msg, "You have ") && strings.Contains(msg, " incomplete todo")
}

// Truncate cuts s to at most n bytes on a rune boundary.
func Truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	for n > 0 && !utf8.RuneStart(s[n]) {
		n--
	}
	return s[:n]
}

// Recall searches, drops memories already injected this session, records the
// new injections, and renders the block.
// Reading runs as a recall starts on the store; tests mark it (jpt1cq: no
// child process may start after it).
var Reading = func() {}

func (e *Engine) Recall(ctx context.Context, r Request) (Response, error) {
	Reading()
	t0 := time.Now()
	msg := strings.TrimSpace(r.Message)
	if msg == "" {
		return Response{Skipped: "empty message"}, nil
	}
	if IsOwnOutput(msg) {
		return Response{Skipped: "own injection"}, nil
	}
	if IsHarnessNotice(msg) {
		// An autonomous stretch ("[auto] ...", "You have N incomplete
		// todos") has no user turns at all, yet that is where the board drifts
		// (qawmnb, the 2026-11-16 night). Recall stays off; the board check
		// runs, without lint (a notice is not a break).
		resp := Response{Skipped: "harness notice"}
		if r.Session != "" && r.Board != nil {
			if line, kind := e.BoardCue(r.Session, "", "", time.Now(), r.Board); line != "" {
				resp.Block, resp.BoardKind = Marker+" "+line, kind
			}
		}
		return resp, nil
	}
	o := e.Options
	if len(r.Scopes) > 0 {
		o.Scopes = r.Scopes
	}
	o.ScopeFor = r.ScopeFor
	results, err := e.Searcher.Search(ctx, Truncate(msg, MaxQueryBytes), o)
	if err != nil {
		return Response{}, err
	}
	// Semantic gate first (only when the query embedding actually succeeded;
	// if Ollama fails mid-session recall degrades to keyword-only instead of
	// dropping everything), then the relative floor against the best hit.
	if e.MinSemantic > 0 && len(results) > 0 && results[0].SemanticOn {
		kept := results[:0]
		for _, r := range results {
			if r.Semantic >= e.MinSemantic || (e.MinSemanticFull > 0 && r.Coverage >= 1 && r.Semantic >= e.MinSemanticFull) {
				kept = append(kept, r)
			}
		}
		results = kept
	}
	if e.SkipRecordsAbove > 0 && len(msg) > e.SkipRecordsAbove {
		kept := results[:0]
		for _, r := range results {
			if r.Unit.Type != "record" {
				kept = append(kept, r)
			}
		}
		results = kept
	}
	var hits []Hit
	// A memory whose stated condition has ended is left out of automatic
	// recall (ez50rb); memory_search still finds it, and a dream item asks an
	// agent to retire or keep it. Only an explicit holds filters: a recorded
	// branch alone never does. No condition, no change.
	kept := results[:0]
	for _, r := range results {
		if !e.holdsEnded(r.Unit, time.Now()) {
			kept = append(kept, r)
		}
	}
	results = kept
	// Retain the first-block argument for compatibility with Render callers.
	first := r.Session == "" || !e.sessionSeen(r.Session)
	for i, res := range results {
		if i > 0 && e.RelativeFloor > 0 && res.Total < e.RelativeFloor*results[0].Total {
			break // results are sorted by total
		}
		kind, gone := e.sourceKind(res.Unit.SourceID)
		if gone {
			continue
		}
		if r.Session != "" && e.injected(r.Session, res.Unit.ContentHash) {
			continue
		}
		hits = append(hits, Hit{SID: res.Unit.SID, UnitID: res.Unit.ID, Key: res.Unit.Key, Source: kind, Text: res.Unit.Body, Kind: res.Unit.Kind,
			Scope: res.Unit.Scope, Score: res.Total, Why: res.Explain(), Updated: res.Unit.Updated})
		if r.Session != "" {
			e.record(r.Session, res.Unit.ID, res.Unit.ContentHash, r.Harness)
		}
	}
	resp := Response{Hits: hits, Elapsed: time.Since(t0).Round(time.Millisecond).String()}
	resp.Block = Render(hits, first)
	if resp.Block == "" {
		// Nothing relevant to recall, but the message may itself be worth
		// keeping: say so once, briefly.
		if cue := SaveCue(msg); cue != "" {
			resp.Block = Marker + " " + cue
		}
	} else if cue := SaveCue(msg); cue != "" {
		resp.Block += "\n" + cue
	}
	if r.Session != "" {
		now := time.Now()
		resp.Break = e.noteTurn(r.Session, msg, now)
		if resp.Break != "" && r.DreamOpen != nil {
			if cue := e.dreamCue(r.Session, resp.Break, r.DreamOpen(), now); cue != "" {
				if resp.Block == "" {
					resp.Block = Marker + " " + cue
				} else {
					resp.Block += "\n" + cue
				}
			}
		}
		if r.Board != nil {
			if line, kind := e.BoardCue(r.Session, msg, resp.Break, now, r.Board); line != "" {
				resp.BoardKind = kind
				if resp.Block == "" {
					resp.Block = Marker + " " + line
				} else {
					resp.Block += "\n" + line
				}
			}
		}
	}
	return resp, nil
}

// sourceKind is the kind of a source and whether it is a memory file that is
// gone: a pass does not stat every memory file (bkeg94), so a file removed by
// hand stays indexed until the next walk, and is not shown meanwhile.
func (e *Engine) sourceKind(id int64) (kind string, gone bool) {
	return search.SourceKind(e.DB, id)
}

// sessionSeen reports whether this session has already been shown a block.
func (e *Engine) sessionSeen(session string) bool {
	var one int
	return e.DB.QueryRow(`SELECT 1 FROM injections WHERE session=? LIMIT 1`, session).Scan(&one) == nil
}

func (e *Engine) injected(session, hash string) bool {
	var one int
	return e.DB.QueryRow(`SELECT 1 FROM injections WHERE session=? AND content_hash=?`, session, hash).Scan(&one) == nil
}

func (e *Engine) record(session string, unitID int64, hash, harness string) {
	e.DB.Exec(`INSERT OR IGNORE INTO injections(session, unit_id, content_hash, harness, at_ns) VALUES(?,?,?,?,?)`,
		session, unitID, hash, harness, time.Now().UnixNano())
}

// Render formats hits as a labelled block, or "" when there are none.
//
// Every block carries identical provenance and management guidance. The full
// argument is retained for callers that previously distinguished first blocks.
func Render(hits []Hit, full bool) string {
	if len(hits) == 0 {
		return ""
	}
	var b strings.Builder
	fmt.Fprintf(&b, "%s not the user; newer wins; verify. Fix: memory_forget <id>, memory_remember\n", Marker)
	b.WriteString(":.Memory .date@0:Day .id@1:Unique .note@2:Markdown\n")
	for _, h := range hits {
		text := Truncate(strings.Join(strings.Fields(h.Text), " "), 1200)
		text = strings.ReplaceAll(text, "\\", "\\\\")
		text = strings.ReplaceAll(text, "`", "\\`")
		fmt.Fprintf(&b, ".0:%s .1:%s .2:`%s`\n", date(h.Updated), ref(h), text)
	}
	return strings.TrimRight(b.String(), "\n")
}

func date(t time.Time) string {
	if t.IsZero() || t.Year() < 2000 {
		return ""
	}
	return t.Format("2006-01-02")
}

func ref(h Hit) string {
	if h.SID != "" {
		return h.SID
	}
	switch h.Source {
	case "native":
		return h.Key
	case "jcode":
		return "jcode:" + h.Key
	case "":
		return fmt.Sprintf("#%d", h.UnitID)
	}
	return h.Source + ":" + h.Key
}

// Prefetch starts the embedding of the prompt Recall will search for, so it
// runs beside the index pass. It passes the gates Recall passes before it
// searches (a blank prompt, hug's own output, a harness notice) and sends
// the text Recall sends (truncated to MaxQueryBytes): no prompt reaches an
// embedder that Recall would not have sent. stop ends it and waits; call it
// when the hook ends, however it ends.
func (e *Engine) Prefetch(ctx context.Context, r Request) (stop func()) {
	msg := strings.TrimSpace(r.Message)
	if msg == "" || IsOwnOutput(msg) || IsHarnessNotice(msg) || e.Searcher == nil {
		return func() {}
	}
	o := e.Options
	if len(r.Scopes) > 0 {
		o.Scopes = r.Scopes
	}
	return e.Searcher.PrefetchQuery(ctx, Truncate(msg, MaxQueryBytes), o)
}
