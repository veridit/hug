package piginbox

import (
	"encoding/json"
	"fmt"
	"strings"
	"sync"
	"time"
	"unicode"
)

// The team heading and the member's own widget (r7pveh). Pure text: the
// extension hands the lines to pig's SetWidget at events (load, a run's start
// and end), never on a timer, so an elapsed time is as old as the last event.

// Row is one member's line: the task it is doing, how many of its checks are
// ticked, the first open check, and what it waits on.
type Row struct {
	Name, Task  string
	Title       string // the task's title, one clean line
	Done, Total int
	Check       string    // the first open check, "" when none is open
	Wait        string    // "asked jhf: the question", "waiting on a CI run", "" when it works
	Since       time.Time // when the wait began, to the minute; zero when unknown
}

// BoardRows reads `hug task ls --state doing --jsonl` and gives, for each
// assignee, the row of the first task it holds. since is read in loc (the
// board writes local time). A wait's elapsed time comes only from asked.since
// and waiting.since, never from wait_since (backlog age) or a file time.
func BoardRows(out []byte, loc *time.Location) map[string]Row {
	rows := map[string]Row{}
	type pick struct {
		rank  int
		doing string
	}
	chosen := map[string]pick{}
	for _, line := range strings.Split(string(out), "\n") {
		var r struct {
			ID         string   `json:"id"`
			Title      string   `json:"title"`
			Assignee   []string `json:"assignee"`
			Acceptance []struct {
				State string `json:"state"`
				Text  string `json:"text"`
			} `json:"acceptance"`
			Asked *struct {
				For   string `json:"for"`
				What  string `json:"what"`
				Since string `json:"since"`
			} `json:"asked"`
			Waiting *struct {
				On    string `json:"on"`
				Since string `json:"since"`
			} `json:"waiting"`
			Review *struct {
				By    string `json:"by"`
				Since string `json:"since"`
			} `json:"review"`
			Landing string            `json:"landing"`
			Stage   string            `json:"stage"`
			Fields  map[string]string `json:"fields"`
		}
		if json.Unmarshal([]byte(line), &r) != nil || r.ID == "" {
			continue
		}
		row, landing := Row{Task: r.ID, Title: Clean(r.Title)}, false
		for _, a := range r.Acceptance {
			if a.State == "struck" {
				continue
			}
			row.Total++
			if a.State == "ticked" {
				row.Done++
			} else if row.Check == "" {
				row.Check = a.Text
			}
		}
		// The stage alone says which wait counts: stage objects can coexist
		// (a stale asked beside an active stage).
		var since string
		switch r.Stage {
		case "review":
			row.Wait = "in review"
			if r.Review != nil {
				if r.Review.By != "" {
					row.Wait += " by " + r.Review.By
				}
				since = r.Review.Since
			}
		case "asked":
			row.Wait = "asked"
			if q := r.Asked; q != nil {
				if q.For != "" {
					row.Wait += " " + q.For
				}
				if q.What != "" {
					row.Wait += ": " + q.What
				}
				since = q.Since
			}
		case "waiting":
			row.Wait = "waiting"
			if w := r.Waiting; w != nil {
				if w.On != "" {
					row.Wait += " on " + w.On
				}
				since = w.Since
			}
		case "active", "landing":
			// An approved task that no land note names yet shows its SHA in
			// place of the current check (kwfnsj).
			if l := []rune(Clean(r.Landing)); len(l) > 0 {
				row.Check = "landing " + string(l[:min(len(l), 9)])
				landing = true
			}
		}
		if t, err := time.ParseInLocation("2006-01-02T15:04", since, loc); err == nil {
			row.Since = t
		}
		// A member with several doing tasks shows the one it works on: active,
		// then one waiting to land, review, waiting, asked; of two alike, the one taken last.
		rank, known := map[string]int{"active": 0, "review": 2, "waiting": 3, "asked": 4}[r.Stage]
		if !known {
			rank = 5
		}
		if landing {
			rank = 1 // below an ordinary active task, above the rest
		}
		doing := r.Fields["doing_since"]
		for _, who := range r.Assignee {
			if c, held := chosen[who]; held && (c.rank < rank || c.rank == rank && c.doing >= doing) {
				continue
			}
			chosen[who] = pick{rank, doing}
			row.Name = who
			rows[who] = row
		}
	}
	return rows
}

// Clean makes s one line of printable text: a control, format or line-break
// character (newline, tab, ESC, bidi marks) becomes a space, runs of spaces
// become one. Everything a widget, title or status shows from the board, the
// environment or the model passes through it.
func Clean(s string) string {
	var b strings.Builder
	space := true
	for _, r := range s {
		if unicode.IsControl(r) || unicode.Is(unicode.Cf, r) && r != 0xFE0F || r == 0x2028 || r == 0x2029 || unicode.IsSpace(r) {
			if !space {
				b.WriteByte(' ')
			}
			space = true
			continue
		}
		b.WriteRune(r)
		space = false
	}
	return strings.TrimRight(b.String(), " ")
}

// WhoLine is "ICON NAME · ROLE", the tab title and the footer status.
func WhoLine(name, role string) string {
	name, role = Clean(name), Clean(role)
	who := Icon(name) + " " + name
	if role != "" {
		who += " · " + role
	}
	return who
}

// Coalescer runs a refresh off the caller's path, one at a time. A request that
// arrives while one runs is not dropped and does not queue behind others: the
// latest waits and runs when the running one ends, so the end of a run is drawn
// even when the start's refresh was slow.
type Coalescer[T any] struct {
	run     func(T)
	mu      sync.Mutex
	running bool
	pending *T
}

// NewCoalescer makes a Coalescer that calls run.
func NewCoalescer[T any](run func(T)) *Coalescer[T] { return &Coalescer[T]{run: run} }

// Do asks for a refresh with req.
func (c *Coalescer[T]) Do(req T) {
	c.mu.Lock()
	if c.running {
		c.pending = &req
		c.mu.Unlock()
		return
	}
	c.running = true
	c.mu.Unlock()
	go func() {
		for {
			c.run(req)
			c.mu.Lock()
			if c.pending == nil {
				c.running = false
				c.mu.Unlock()
				return
			}
			req, c.pending = *c.pending, nil
			c.mu.Unlock()
		}
	}()
}

// Elapsed is a wait's age as 13m, 2h 5m or 1d 2h.
func Elapsed(d time.Duration) string {
	m := int(d / time.Minute)
	switch {
	case m >= 24*60:
		return fmt.Sprintf("%dd %dh", m/(24*60), m/60%24)
	case m >= 60:
		return fmt.Sprintf("%dh %dm", m/60, m%60)
	}
	return fmt.Sprintf("%dm", m)
}

// wide are the code points drawn two cells wide (East Asian wide and the emoji
// that default to emoji presentation). piginbox imports nothing from hug, so
// the table is here; TestIconCellsAgreeWithRunewidth holds it to go-runewidth.
var wide = [][2]rune{{0x1100, 0x115F}, {0x2E80, 0xA4CF}, {0xAC00, 0xD7A3}, {0xF900, 0xFAFF}, {0xFE30, 0xFE6F}, {0xFF00, 0xFF60}, {0xFFE0, 0xFFE6},
	{0x231A, 0x231B}, {0x2329, 0x232A}, {0x23E9, 0x23EC}, {0x23F0, 0x23F0}, {0x23F3, 0x23F3}, {0x25FD, 0x25FE}, {0x2614, 0x2615}, {0x2648, 0x2653}, {0x267F, 0x267F}, {0x2693, 0x2693}, {0x26A1, 0x26A1}, {0x26AA, 0x26AB}, {0x26BD, 0x26BE}, {0x26C4, 0x26C5}, {0x26CE, 0x26CE}, {0x26D4, 0x26D4}, {0x26EA, 0x26EA}, {0x26F2, 0x26F3}, {0x26F5, 0x26F5}, {0x26FA, 0x26FA}, {0x26FD, 0x26FD}, {0x2705, 0x2705}, {0x270A, 0x270B}, {0x2728, 0x2728}, {0x274C, 0x274C}, {0x274E, 0x274E}, {0x2753, 0x2755}, {0x2757, 0x2757}, {0x2795, 0x2797}, {0x27B0, 0x27B0}, {0x27BF, 0x27BF}, {0x2B1B, 0x2B1C}, {0x2B50, 0x2B50}, {0x2B55, 0x2B55},
	{0x1F004, 0x1F004}, {0x1F0CF, 0x1F0CF}, {0x1F18E, 0x1F18E}, {0x1F191, 0x1F19A}, {0x1F200, 0x1F202}, {0x1F210, 0x1F23B}, {0x1F240, 0x1F248}, {0x1F250, 0x1F251}, {0x1F260, 0x1F265}, {0x1F300, 0x1F320}, {0x1F32D, 0x1F335}, {0x1F337, 0x1F37C}, {0x1F37E, 0x1F393}, {0x1F3A0, 0x1F3CA}, {0x1F3CF, 0x1F3D3}, {0x1F3E0, 0x1F3F0}, {0x1F3F4, 0x1F3F4}, {0x1F3F8, 0x1F43E}, {0x1F440, 0x1F440}, {0x1F442, 0x1F4FC}, {0x1F4FF, 0x1F53D}, {0x1F54B, 0x1F54E}, {0x1F550, 0x1F567}, {0x1F57A, 0x1F57A}, {0x1F595, 0x1F596}, {0x1F5A4, 0x1F5A4}, {0x1F5FB, 0x1F64F}, {0x1F680, 0x1F6C5}, {0x1F6CC, 0x1F6CC}, {0x1F6D0, 0x1F6D2}, {0x1F6D5, 0x1F6D7}, {0x1F6DC, 0x1F6DF}, {0x1F6EB, 0x1F6EC}, {0x1F6F4, 0x1F6FC}, {0x1F7E0, 0x1F7EB}, {0x1F7F0, 0x1F7F0}, {0x1F90C, 0x1F93A}, {0x1F93C, 0x1F945}, {0x1F947, 0x1F9FF}, {0x1FA70, 0x1FA7C}, {0x1FA80, 0x1FA88}, {0x1FA90, 0x1FABD}, {0x1FABF, 0x1FAC5}, {0x1FACE, 0x1FADB}, {0x1FAE0, 0x1FAE8}, {0x1FAF0, 0x1FAF8}, {0x20000, 0x3FFFD}}

func runeCells(r rune) int {
	switch {
	case r >= 0x300 && r <= 0x36F, r >= 0x200B && r <= 0x200F, r >= 0xFE00 && r <= 0xFE0F:
		return 0
	}
	for _, w := range wide {
		if r >= w[0] && r <= w[1] {
			return 2
		}
	}
	return 1
}

// Cells is the width of s in terminal cells.
func Cells(s string) int {
	n := 0
	for _, r := range s {
		n += runeCells(r)
	}
	return n
}

// Truncate cuts s to at most w cells, ending in "…" when it cut.
func Truncate(s string, w int) string {
	if w <= 0 {
		return ""
	}
	if Cells(s) <= w {
		return s
	}
	n, out := 0, []rune{}
	for _, r := range s {
		c := runeCells(r)
		if n+c > w-1 {
			break
		}
		n += c
		out = append(out, r)
	}
	return string(out) + "…"
}

func pad(s string, w int) string {
	if n := Cells(s); n < w {
		return s + strings.Repeat(" ", w-n)
	}
	return s
}

func dots(done, total int) string {
	if total == 0 {
		return ""
	}
	if total > 8 {
		return fmt.Sprintf("%d/%d", done, total)
	}
	return strings.Repeat("●", done) + strings.Repeat("○", total-done)
}

// waitText is the wait's line: the reason, then how long ("" elapsed when the
// board gave no time), the reason cut first to fit w cells.
func waitText(r Row, now time.Time, w int) string {
	tail := ""
	if !r.Since.IsZero() && !now.Before(r.Since) {
		tail = " · " + Elapsed(now.Sub(r.Since))
	}
	reason := Truncate(r.Wait, w-2-Cells(tail))
	if reason == "" {
		return "◷ " + strings.TrimPrefix(tail, " · ")
	}
	return "◷ " + reason + tail
}

// TeamLines is the heading the coordinator sees: "team · N live", then one
// row per member in fixed columns (icon, name, task id, check dots, the first
// open check, cut first when the width is short); a member that waits has an
// indented line with the reason and how long. nil when no member is live.
func TeamLines(rows []Row, width int, now time.Time) []string {
	if len(rows) == 0 {
		return nil
	}
	rows = append([]Row(nil), rows...)
	for i, r := range rows {
		rows[i].Name, rows[i].Task, rows[i].Check, rows[i].Wait = Clean(r.Name), Clean(r.Task), Clean(r.Check), Clean(r.Wait)
	}
	var nameW, idW, dotW int
	for _, r := range rows {
		nameW, idW, dotW = max(nameW, Cells(r.Name)), max(idW, Cells(r.Task)), max(dotW, Cells(dots(r.Done, r.Total)))
	}
	out := []string{Truncate(fmt.Sprintf("team · %d live", len(rows)), width)}
	for _, r := range rows {
		head := pad(Icon(r.Name), 2) + " " + pad(r.Name, nameW) + "  "
		text := r.Check
		switch {
		case r.Task == "":
			text = "no task"
		case text != "":
		case r.Total == 0:
			text = "no checks"
		default:
			text = "all checks ticked"
		}
		head += pad(r.Task, idW) + " " + pad(dots(r.Done, r.Total), dotW) + " "
		out = append(out, strings.TrimRight(Truncate(head+Truncate(text, max(width-Cells(head), 1)), width), " "))
		if r.Wait != "" {
			out = append(out, Truncate("   "+waitText(r, now, width-3), width))
		}
	}
	return out
}

func tokenCount(n int) string {
	switch {
	case n >= 1_000_000:
		return fmt.Sprintf("%.1fM", float64(n)/1e6)
	case n >= 1000:
		return fmt.Sprintf("%dk", (n+500)/1000)
	}
	return fmt.Sprint(n)
}

// SelfInfo is what a member's own widget says.
type SelfInfo struct {
	Name, Role, Model string
	// Project is set for a session that is not a team member: with no task
	// its widget is the one line name and project.
	Project string
	Row     Row
	Now     time.Time
	Tokens  *int // context tokens in use, nil when pig cannot say
	Window  int  // the model's context window, 0 when unknown
}

// SelfLines is the member's own widget: who it is, then its task, dots, the
// first open check (or its wait) and the context as used/window. nil for a
// session that is not a team member. Context is not a provider quota.
func SelfLines(in SelfInfo, width int) []string {
	if in.Name == "" {
		if in.Project == "" {
			return nil
		}
		// A new session in a board, not named yet (hug names it at its
		// first message): one line without a name.
		line := "hug · " + Clean(in.Model[strings.LastIndex(in.Model, "/")+1:]) + " · " + Clean(in.Project)
		if in.Tokens != nil && in.Window > 0 {
			line += " · ctx " + tokenCount(*in.Tokens) + "/" + tokenCount(in.Window)
		}
		return []string{Truncate(line, width)}
	}
	in.Name, in.Role, in.Model = Clean(in.Name), Clean(in.Role), Clean(in.Model)
	in.Row.Task, in.Row.Check, in.Row.Wait = Clean(in.Row.Task), Clean(in.Row.Check), Clean(in.Row.Wait)
	model := in.Model
	if i := strings.LastIndex(model, "/"); i >= 0 {
		model = model[i+1:]
	}
	head := Icon(in.Name) + " " + in.Name
	for _, p := range []string{in.Role, model} {
		if p != "" {
			head += " · " + p
		}
	}
	ctx := ""
	if in.Tokens != nil && in.Window > 0 {
		ctx = " · ctx " + tokenCount(*in.Tokens) + "/" + tokenCount(in.Window)
	}
	r := in.Row
	if r.Task == "" && in.Project != "" {
		return []string{Truncate(head+" · "+Clean(in.Project)+ctx, width)}
	}
	if r.Task == "" {
		return []string{Truncate(head, width), Truncate("no task taken"+ctx, width)}
	}
	text := r.Check
	line := r.Task + " " + dots(r.Done, r.Total) + " "
	room := max(width-Cells(line)-Cells(ctx), 1)
	switch {
	case r.Wait != "":
		text = waitText(r, in.Now, room) // the reason is cut, never its elapsed time
	case text != "":
	case r.Total == 0:
		text = "no checks"
	default:
		text = "all checks ticked"
	}
	if r.Wait != "" {
		return []string{Truncate(head, width), Truncate(line+text+ctx, width)}
	}
	return []string{Truncate(head, width), Truncate(line+Truncate(text, room)+ctx, width)}
}

// LiveNames reads `hug team ls` ("engineer  2 live: phoenix, shark") and gives
// the live members' names in print order.
func LiveNames(out []byte) []string {
	var names []string
	for _, line := range strings.Split(string(out), "\n") {
		if _, list, ok := strings.Cut(line, " live: "); ok {
			for _, n := range strings.Split(list, ",") {
				if n = strings.TrimSpace(n); n != "" {
					names = append(names, n)
				}
			}
		}
	}
	return names
}

// CoordinatorName reads `hug task coordinator --json`: "" when there is none.
func CoordinatorName(out []byte) string {
	var r struct {
		Coordinator string `json:"coordinator"`
	}
	if json.Unmarshal(out, &r) != nil {
		return ""
	}
	return r.Coordinator
}
