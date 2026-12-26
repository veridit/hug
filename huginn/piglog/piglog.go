// Package piglog reads what PiG sessions spent, per hug task (fg2ngt).
//
// PiG logs every model call in its session files (one JSON Lines file per
// session, under <agent dir>/sessions/--<project path>--/): an assistant
// message's usage, and type=usage entries (cache_warm) for calls that are
// not messages. hug makes no estimate of its own: tokens and cost are
// pig's.
//
// A call counts for the task the session last touched via hug before it
// (finch's ruling on fg2ngt, msg rgqvqw): a touch is a hug task take,
// note, check, done or review, run as a command (bash) or as a task_*
// tool, whose result is not a refusal. Calls before a session's first
// touch are unattributed (Task ""), never dropped, so the spends of a
// file add up to the file's total. A session's count for a task ends at
// done, at give back and at the task's approval; the calls after are the
// session's own until its next take (29zwey, touched1 and WithEnds).
//
// It takes project folders, not a repository, so any project's sessions
// can be read (a4zj2d reuses it for cost per member).
package piglog

import (
	"bufio"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/veridit/hug/huginn/touch"
)

// Tokens is pig's usage of one or more calls: the fields pig's session
// format says readers use (input, output, cacheRead, cacheWrite,
// cost.total).
type Tokens struct {
	Input      int64   `json:"input"`
	Output     int64   `json:"output"`
	CacheRead  int64   `json:"cache_read"`
	CacheWrite int64   `json:"cache_write"`
	Cost       float64 `json:"cost"`
}

// Total is every token of t.
func (t Tokens) Total() int64 { return t.Input + t.Output + t.CacheRead + t.CacheWrite }

// Add adds u to t.
func (t *Tokens) Add(u Tokens) {
	t.Input += u.Input
	t.Output += u.Output
	t.CacheRead += u.CacheRead
	t.CacheWrite += u.CacheWrite
	t.Cost += u.Cost
}

// Spend is what one member spent with one model on one task. Task ""
// is the unattributed calls: made before the session touched any task.
type Spend struct {
	Task   string `json:"task"`
	Member string `json:"member"`
	Model  string `json:"model"`
	Calls  int    `json:"calls"`
	Tokens
}

// SessionDir is where pig keeps the sessions of folder under agentDir:
// the path with its separators replaced, wrapped in "--".
func SessionDir(agentDir, folder string) string {
	p := strings.TrimLeft(filepath.Clean(folder), `/\`)
	p = strings.NewReplacer("/", "-", `\`, "-", ":", "-").Replace(p)
	return filepath.Join(agentDir, "sessions", "--"+p+"--")
}

// Files are the session files of folders under agentDirs, each once.
func Files(agentDirs, folders []string) []string {
	var out []string
	for _, a := range agentDirs {
		out = append(out, files(a, folders)...)
	}
	return out
}

func files(agentDir string, folders []string) []string {
	var out []string
	seen := map[string]bool{}
	for _, f := range folders {
		d := SessionDir(agentDir, f)
		if seen[d] {
			continue
		}
		seen[d] = true
		es, err := os.ReadDir(d)
		if err != nil {
			continue
		}
		for _, e := range es {
			if !e.IsDir() && strings.HasSuffix(e.Name(), ".jsonl") {
				out = append(out, filepath.Join(d, e.Name()))
			}
		}
	}
	sort.Strings(out)
	return out
}

// CacheFile is where Folders keeps how far it read each session file of
// agentDir, beside hug's other PiG files (piginbox).
func CacheFile(agentDir string) string {
	return filepath.Join(agentDir, "hug", "cost", "sessions.json")
}

// cacheVersion changes when what a state holds or means changes.
const cacheVersion = 4

type cache struct {
	Version int               `json:"version"`
	Files   map[string]*state `json:"files"`
}

// Folders reads the sessions of folders under agentDirs: the spends of
// every file, merged. Each file is read on from where the last read
// stopped (CacheFile); a file that cannot be read is skipped.
func Folders(agentDirs, folders []string) []Spend { return FoldersWith(agentDirs, folders, nil) }

// FoldersWith is Folders where a session that has touches (g7db6z: what hug
// recorded, found by the session id or the session file) is read from them
// and not from command text. load gives the touches from a time on; it is
// called once, and only when a file has to be read (a new or a grown one).
func FoldersWith(agentDirs, folders []string, load func(from time.Time) []touch.Touch) []Spend {
	var all []Spend
	for _, a := range agentDirs {
		all = append(all, folder(a, folders, load)...)
	}
	return Merge(all)
}

// Static is a load func over touches already in hand.
func Static(ts []touch.Touch) func(time.Time) []touch.Touch {
	return func(time.Time) []touch.Touch { return ts }
}

// touchIndex finds a session file's touches by its id or its path, one map
// lookup each, in time order.
type touchIndex struct {
	byID, byFile map[string][]touch.Touch
}

func newTouchIndex(ts []touch.Touch) touchIndex {
	x := touchIndex{byID: map[string][]touch.Touch{}, byFile: map[string][]touch.Touch{}}
	for _, t := range ts {
		// One map each, never both: a PiG touch has an id and a file.
		if t.Session != "" {
			x.byID[t.Session] = append(x.byID[t.Session], t)
		} else if t.SessionFile != "" {
			x.byFile[t.SessionFile] = append(x.byFile[t.SessionFile], t)
		}
	}
	return x
}

func fileSessionID(f string) string {
	id := strings.TrimSuffix(filepath.Base(f), ".jsonl")
	if i := strings.LastIndex(id, "_"); i >= 0 {
		id = id[i+1:]
	}
	return id
}

// of are the touches of file f, each once, in time order: those with its
// session id, and those with only its path.
func (x touchIndex) of(f string) []touch.Touch {
	out := append(append([]touch.Touch(nil), x.byID[fileSessionID(f)]...), x.byFile[f]...)
	sort.SliceStable(out, func(i, j int) bool { return out[i].At.Before(out[j].At) })
	return out
}

// startOf is when the session in file f began: the stamp pig puts in its
// name (2026-12-25T04-53-30-142Z_ID.jsonl), else the file's own time.
func startOf(f string, fi os.FileInfo) time.Time {
	name := filepath.Base(f)
	if len(name) >= 19 {
		if t, err := time.Parse("2006-01-02T15-04-05", name[:19]); err == nil {
			return t
		}
	}
	return fi.ModTime()
}

func folder(agentDir string, folders []string, load func(time.Time) []touch.Touch) []Spend {
	fs := files(agentDir, folders)
	if len(fs) == 0 {
		return nil
	}
	c := cache{}
	if b, err := os.ReadFile(CacheFile(agentDir)); err == nil {
		_ = json.Unmarshal(b, &c)
	}
	if c.Version != cacheVersion || c.Files == nil {
		c = cache{Version: cacheVersion, Files: map[string]*state{}}
	}
	// Only a file that has to be read needs touches, and only from when its
	// session began: an unchanged cached file is not opened, nor are the
	// touch months before it read.
	var from time.Time
	need := false
	for _, f := range fs {
		fi, err := os.Stat(f)
		if err != nil {
			continue
		}
		if st := c.Files[f]; st == nil || fi.Size() != st.Offset {
			if t := startOf(f, fi); !need || t.Before(from) {
				from = t
			}
			need = true
		}
	}
	var idx touchIndex
	if need && load != nil {
		idx = newTouchIndex(WithEnds(load(from.Add(-time.Hour))))
	}
	changed := false
	var all []Spend
	for _, f := range fs {
		st, rest, moved, err := readOn(f, c.Files[f], idx.of(f))
		if err != nil {
			continue
		}
		if moved {
			c.Files[f], changed = st, true
		}
		all = append(all, st.with(rest).spends()...)
	}
	if changed {
		if b, err := json.Marshal(c); err == nil {
			_ = writeAtomic(CacheFile(agentDir), b)
		}
	}
	return all
}

// readOn reads file f on from st (nil: from the start). A file shorter
// than st's offset was not appended to, so it is read again whole.
func readOn(f string, st *state, mine []touch.Touch) (next *state, rest []byte, moved bool, err error) {
	fi, err := os.Stat(f)
	if err != nil {
		return nil, nil, false, err
	}
	if st != nil && fi.Size() == st.Offset {
		return st, nil, false, nil // unchanged: not opened
	}
	// A state read with other touches than these is read again from the start.
	if st == nil || fi.Size() < st.Offset || !st.usable(mine) {
		st = &state{}
	}
	if fi.Size() == st.Offset {
		return st, nil, false, nil
	}
	h, err := os.Open(f)
	if err != nil {
		return nil, nil, false, err
	}
	defer h.Close()
	if _, err := h.Seek(st.Offset, io.SeekStart); err != nil {
		return nil, nil, false, err
	}
	n := st.clone()
	n.tch, n.TchN, n.TchAt = mine, len(mine), time.Time{}
	if len(mine) > 0 {
		n.TchAt = mine[len(mine)-1].At
	}
	rest, err = n.feed(h)
	if err != nil {
		return nil, nil, false, err
	}
	return n, rest, n.Offset != st.Offset, nil
}

func writeAtomic(path string, b []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	t, err := os.CreateTemp(filepath.Dir(path), ".sessions-*.json")
	if err != nil {
		return err
	}
	_, werr := t.Write(b)
	cerr := t.Close()
	if werr == nil {
		werr = cerr
	}
	if werr == nil {
		werr = os.Rename(t.Name(), path)
	}
	if werr != nil {
		os.Remove(t.Name())
	}
	return werr
}

// ReadFile reads one pig session file.
func ReadFile(path string) ([]Spend, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return Read(f)
}

type usage struct {
	Input      int64 `json:"input"`
	Output     int64 `json:"output"`
	CacheRead  int64 `json:"cacheRead"`
	CacheWrite int64 `json:"cacheWrite"`
	Cost       struct {
		Total float64 `json:"total"`
	} `json:"cost"`
}

func (u *usage) tokens() Tokens {
	return Tokens{Input: u.Input, Output: u.Output, CacheRead: u.CacheRead, CacheWrite: u.CacheWrite, Cost: u.Cost.Total}
}

type block struct {
	Type      string          `json:"type"`
	ID        string          `json:"id"`
	Name      string          `json:"name"`
	Arguments json.RawMessage `json:"arguments"`
	Text      string          `json:"text"`
}

type entry struct {
	Timestamp     string `json:"timestamp"`
	ParentSession string `json:"parentSession"`
	Type          string `json:"type"`
	ID            string `json:"id"`
	Name          string `json:"name"`    // session_info
	ModelID       string `json:"modelId"` // model_change
	Model         string `json:"model"`   // usage
	Usage         *usage `json:"usage"`   // usage, compaction, branch_summary
	Message       *struct {
		Role       string          `json:"role"`
		Model      string          `json:"model"`
		Usage      *usage          `json:"usage"`
		Content    json.RawMessage `json:"content"`
		ToolCallID string          `json:"toolCallId"`
	} `json:"message"`
}

// The touches in a command's text: the CLI, and task_* tools called from
// code (codemode). Ids are hug's six-letter ids.
var (
	cliTouch  = regexp.MustCompile(`(?:^|[;&|()\n])[ \t]*(?:(?:if|then|do|else|elif|while|until|time|!|\{)[ \t]+)*(?:(?:env|nice(?:[ \t]+-n[ \t]*-?[0-9]+)?|timeout(?:[ \t]+-[a-zA-Z-]+(?:=[^ \t;|&\n]+|[ \t]+[A-Z0-9.]+[smhd]?)?)*[ \t]+[0-9.]+[smhd]?|[A-Za-z_][A-Za-z_0-9]*=(?:\$\([^\x01\n]*\x01|[^ \t;|&\n])*)[ \t]+)*(?:[^ \t;|&\n]*/)?hug[ \t]+task[ \t]+(?:take|note|check|done|review)\s+([a-z0-9]{6})\b`)
	codeTouch = regexp.MustCompile(`task_(take|done|update)\s*\(\s*\{([^}]*)\}`)
	codeID    = regexp.MustCompile(`\bid\s*:\s*["'` + "`" + `]([a-z0-9]{6})["'` + "`" + `]`)
	codeNote  = regexp.MustCompile(`\baction\s*:\s*["'` + "`" + `](?:note|check|review)["'` + "`" + `]`)
	whoUser   = regexp.MustCompile(`\bHUG_USER=([A-Za-z0-9_-]+)`)
	whoAs     = regexp.MustCompile(`\bhug\s+task\s+\S+.*?\s--as[ =]([A-Za-z0-9_-]+)`)
)

// touches are the task ids a tool call touches, in order.
func touches(b block) []string {
	var args map[string]any
	_ = json.Unmarshal(b.Arguments, &args)
	var ids []string
	// A task_* tool called directly (its name may carry a server prefix).
	name := b.Name
	if i := strings.LastIndex(name, "task_"); i >= 0 {
		name = name[i:]
	}
	if id, _ := args["id"].(string); id != "" {
		action, _ := args["action"].(string)
		if name == "task_take" || name == "task_done" || name == "task_update" && (action == "note" || action == "check" || action == "review") {
			ids = append(ids, id)
		}
	}
	for _, k := range []string{"command", "code"} {
		s, _ := args[k].(string)
		if s == "" {
			continue
		}
		if k == "command" {
			ids = append(ids, shellTouches(s)...)
			continue
		}
		// codemode: task_* calls, and a string literal passed as a bash
		// command, which is read as a shell command; nothing else in the
		// code is (finch's review of 56481f37, M1). In code order.
		type at struct {
			i   int
			ids []string
		}
		var found []at
		for _, m := range codeTouch.FindAllStringSubmatchIndex(s, -1) {
			obj := s[m[4]:m[5]]
			id := codeID.FindStringSubmatch(obj)
			if id != nil && (s[m[2]:m[3]] != "update" || codeNote.MatchString(obj)) {
				found = append(found, at{m[0], []string{id[1]}})
			}
		}
		for _, lit := range bashLiterals(s) {
			if t := shellTouches(lit.text); len(t) > 0 {
				found = append(found, at{lit.at, t})
			}
		}
		sort.SliceStable(found, func(i, j int) bool { return found[i].i < found[j].i })
		for _, f := range found {
			ids = append(ids, f.ids...)
		}
	}
	return ids
}

// structuredTouches are the touches of a call that is a tool name and
// arguments, not text: a task_* tool called directly, or from codemode. The
// MCP server is another process and records no session on its touches
// (g7db6z), so these stay read from the log after a session's first touch.
func structuredTouches(b block) []string {
	var args map[string]any
	_ = json.Unmarshal(b.Arguments, &args)
	var ids []string
	name := b.Name
	if i := strings.LastIndex(name, "task_"); i >= 0 {
		name = name[i:]
	}
	if id, _ := args["id"].(string); id != "" {
		action, _ := args["action"].(string)
		if name == "task_take" || name == "task_done" || name == "task_update" && (action == "note" || action == "check" || action == "review") {
			ids = append(ids, id)
		}
	}
	if code, _ := args["code"].(string); code != "" {
		for _, m := range codeTouch.FindAllStringSubmatchIndex(code, -1) {
			obj := code[m[4]:m[5]]
			if id := codeID.FindStringSubmatch(obj); id != nil && (code[m[2]:m[3]] != "update" || codeNote.MatchString(obj)) {
				ids = append(ids, id[1])
			}
		}
	}
	return ids
}

// who is the member name a tool call gives: HUG_USER=NAME or --as NAME.
func who(b block) string {
	var args map[string]any
	_ = json.Unmarshal(b.Arguments, &args)
	for _, k := range []string{"command", "code"} {
		s, _ := args[k].(string)
		if m := whoUser.FindStringSubmatch(s); m != nil {
			return m[1]
		}
		if m := whoAs.FindStringSubmatch(s); m != nil {
			return m[1]
		}
	}
	return ""
}

// shellTouches are the task ids a shell command touches, in order.
func shellTouches(cmd string) []string {
	var ids []string
	for _, m := range cliTouch.FindAllStringSubmatch(shellCommands(cmd), -1) {
		ids = append(ids, m[1])
	}
	return ids
}

type literal struct {
	at   int
	text string
}

// bashLiterals are the string literals given as command: in code (codemode's
// tools.bash({command: ...}), the key bare or quoted), unescaped. Strings
// and comments are skipped, so a command: inside another literal or a
// comment is not one (finch's re-review of 2fc85e49, S2). A template
// literal's ${...} stays as written, so it reads as a word.
func bashLiterals(code string) []literal {
	var out []literal
	for i := 0; i < len(code); {
		c := code[i]
		switch {
		case strings.HasPrefix(code[i:], "//"):
			n := strings.IndexByte(code[i:], '\n')
			if n < 0 {
				return out
			}
			i += n
		case strings.HasPrefix(code[i:], "/*"):
			n := strings.Index(code[i+2:], "*/")
			if n < 0 {
				return out
			}
			i += n + 4
		case c == '/' && regexStart(code[:i]):
			// A regex literal: skipped like a string (S4).
			j := i + 1
			for class := false; j < len(code) && code[j] != '\n'; j++ {
				if code[j] == '\\' {
					j++
					continue
				}
				if code[j] == '[' {
					class = true
				} else if code[j] == ']' {
					class = false
				} else if code[j] == '/' && !class {
					break
				}
			}
			i = j + 1
		case c == '"' || c == '\'' || c == '`':
			key, end := jsString(code, i)
			if v, ok := commandValue(code, end); ok && key == "command" {
				text, e := jsString(code, v)
				out = append(out, literal{i, text})
				end = e
			}
			i = end
		case isIdent(c) && (i == 0 || !isIdent(code[i-1])):
			j := i
			for j < len(code) && isIdent(code[j]) {
				j++
			}
			if v, ok := commandValue(code, j); ok && code[i:j] == "command" {
				text, e := jsString(code, v)
				out = append(out, literal{i, text})
				j = e
			}
			i = j
		default:
			i++
		}
	}
	return out
}

// regexStart says a / after before opens a regex literal: the last
// non-space letter is one after which a value starts, not a division.
func regexStart(before string) bool {
	t := strings.TrimRight(before, " \t\n")
	if t == "" || strings.ContainsRune("(,=:[!&|?{};+-*%<>~^", rune(t[len(t)-1])) {
		return true
	}
	w := len(t)
	for w > 0 && isIdent(t[w-1]) {
		w--
	}
	switch t[w:] {
	case "return", "typeof", "case", "in", "of", "delete", "void", "throw", "new", "yield", "await":
		return true
	}
	return false
}

func isIdent(c byte) bool {
	return c == '_' || c == '$' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9'
}

// commandValue is where a string value starts after a key that ends at i:
// a colon, then a quote.
func commandValue(code string, i int) (int, bool) {
	i += len(code[i:]) - len(strings.TrimLeft(code[i:], " \t\n"))
	if i >= len(code) || code[i] != ':' {
		return 0, false
	}
	i++
	i += len(code[i:]) - len(strings.TrimLeft(code[i:], " \t\n"))
	if i >= len(code) || !strings.ContainsRune("\"'`", rune(code[i])) {
		return 0, false
	}
	return i, true
}

// jsString reads the literal that opens at i, unescaped, and where it ends.
func jsString(code string, i int) (string, int) {
	q := code[i]
	var b strings.Builder
	for i++; i < len(code); i++ {
		c := code[i]
		if c == '\\' && i+1 < len(code) {
			i++
			switch code[i] {
			case 'n':
				b.WriteByte('\n')
			case 't':
				b.WriteByte('\t')
			default:
				b.WriteByte(code[i])
			}
			continue
		}
		if c == q {
			return b.String(), i + 1
		}
		b.WriteByte(c)
	}
	return b.String(), len(code)
}

var (
	exitCode   = regexp.MustCompile(`"exit_code"\s*:\s*(-?[0-9]+)`)
	notTaking  = regexp.MustCompile(`(?:^|\n|\\n|")[ \t]*not taking ([a-z0-9]{6})\b`)
	resultLine = regexp.MustCompile(`\n|\\n`)
)

// refusedIDs are the tasks a result says hug refused: a "not taking ID"
// line, also inside a JSON string (codemode's result). A take refused beside
// a note that worked drops only the take (finch's review of 56481f37, S3).
func refusedIDs(text string) map[string]bool {
	out := map[string]bool{}
	for _, m := range notTaking.FindAllStringSubmatch(text, -1) {
		out[m[1]] = true
	}
	return out
}

// refused says a tool result is hug refusing: an exit_code that is not 0
// (an MCP reply, or codemode returning what bash gave; 0 is a success,
// finch's re-review of 2fc85e49, M1), a JSON error, or output with a fix:
// line and no next: line (hug ends a refusal with fix: and a success with
// next:), also inside a JSON string.
func refused(text string) bool {
	fix, next := false, false
	for _, l := range resultLine.Split(text, -1) {
		l = strings.TrimLeft(l, " \t\"{")
		l = strings.TrimPrefix(l, `output":"`)
		fix = fix || strings.HasPrefix(l, "fix:")
		next = next || strings.HasPrefix(l, "next:")
	}
	// A non-zero exit code is a refusal unless hug's next: line says a hug
	// command worked beside it (a grep that found nothing; finch's
	// re-review of 2d10f10f, S3); a refused take beside it is dropped by
	// refusedIDs. All 0 is not enough: hug piped through tail exits 0, so
	// fix: without next: still decides (re-review of 8b476285, case d).
	for _, m := range exitCode.FindAllStringSubmatch(text, -1) {
		if m[1] != "0" && !next {
			return true
		}
	}
	// hug --json prints a refusal as one JSON object, the whole output.
	if t := strings.TrimSpace(text); strings.HasPrefix(t, "{") {
		var r struct {
			Error string `json:"error"`
		}
		if json.Unmarshal([]byte(t), &r) == nil && r.Error != "" {
			return true
		}
	}
	return fix && !next
}

func resultText(raw json.RawMessage) string {
	var s string
	if json.Unmarshal(raw, &s) == nil {
		return s
	}
	var bs []block
	_ = json.Unmarshal(raw, &bs)
	var b strings.Builder
	for _, x := range bs {
		if x.Type == "text" {
			b.WriteString(x.Text)
			b.WriteString("\n")
		}
	}
	return b.String()
}

// Read reads one pig session's entries, in file order.
func Read(r io.Reader) ([]Spend, error) { return ReadWith(r, nil) }

// ReadWith is Read for a session with touches (g7db6z), in time order: a
// call is the task of the last touch at or before it. A command's text is
// read as a touch only before the first touch (a log from before hug
// recorded them reads as it did).
func ReadWith(r io.Reader, ts []touch.Touch) ([]Spend, error) {
	st := state{tch: WithEnds(ts), filter: true}
	rest, err := st.feed(r)
	if err != nil {
		return nil, err
	}
	return st.with(rest).spends(), nil
}

// state is a session read up to Offset: enough to go on from there when
// pig appends (it never rewrites a session file), so a cached file is read
// only from where the last read stopped.
type state struct {
	ForkedAt time.Time           `json:"forked_at,omitzero"`
	Offset   int64               `json:"offset"`
	Task     string              `json:"task"`
	Member   string              `json:"member"`
	Model    string              `json:"model"`
	Session  string              `json:"session"`
	Fallback string              `json:"fallback"`
	Pending  map[string][]string `json:"pending,omitempty"`   // tool call id -> its touches
	Sums     []Spend             `json:"sums"`                // Member "" until spends
	PendingS map[string][]string `json:"pending_s,omitempty"` // the structured ones of Pending

	// Touches (g7db6z) are append-only. A cached state keeps how many it
	// used and the last one's time, and how far in time it read: it goes on
	// while the touches it used are still the first TchN and every new one
	// is later than what was read (usable).
	Closed map[string]string `json:"closed,omitempty"` // tasks whose count ended for this session (29zwey)
	Ti     int               `json:"ti,omitempty"`     // tch[:Ti] have taken effect
	TchN   int               `json:"tch_n,omitempty"`  // touches used
	TchAt  time.Time         `json:"tch_at,omitzero"`  // the time of the last one used
	ReadTo time.Time         `json:"read_to,omitzero"` // the latest call time read

	tch    []touch.Touch // the session's touches, in time order; not cached
	filter bool          // tch holds other sessions' touches too (ReadWith)
}

// usable says whether a state read with touches before can go on with mine.
func (st *state) usable(mine []touch.Touch) bool {
	if st.TchN == 0 || len(mine) == 0 {
		return st.TchN == 0 && len(mine) == 0
	}
	if len(mine) < st.TchN || !mine[st.TchN-1].At.Equal(st.TchAt) {
		return false
	}
	for _, t := range mine[st.TchN:] {
		if t.At.Before(st.ReadTo) {
			return false
		}
	}
	return true
}

// follow takes the touches at or before stamp into effect.
func (st *state) follow(stamp string) {
	if len(st.tch) == 0 {
		return
	}
	at, err := time.Parse(time.RFC3339Nano, stamp)
	if err != nil {
		return
	}
	for st.Ti < len(st.tch) && !st.tch[st.Ti].At.After(at) {
		st.touched1(st.tch[st.Ti])
		st.Ti++
	}
}

// touched1 takes one touch into effect (29zwey): a take, or any touch of a
// task not ended, is the task the next calls are for; done, give back and
// the approval end the count for that task, and the calls after them are the
// session's own (Task "") until it takes a task again. A note on a task
// already ended does not bring its count back; a take does. A review request
// and a wait end nothing: after an AMEND the session works on the task before
// it touches it, and that is the task's cost.
func (st *state) touched1(t touch.Touch) {
	end := func(kind string) {
		if st.Closed == nil {
			st.Closed = map[string]string{}
		}
		if st.Closed[t.Task] != "ended" { // done and give back stay closed until a take
			st.Closed[t.Task] = kind
		}
		st.Task = ""
	}
	switch t.Cmd {
	case "done", "giveback":
		end("ended")
	case "approve", "approved": // the approver's own count ends too
		end("approved")
	case "take":
		delete(st.Closed, t.Task)
		st.Task = t.Task
	case "reopen":
		// A land that went red, an AMEND: the task is worked on again without
		// a take. It stops being closed; it is the current task only if the
		// session has taken no other since.
		if st.Closed[t.Task] == "approved" {
			delete(st.Closed, t.Task)
			if st.Task == "" {
				st.Task = t.Task
			}
		}
	case "review":
		// The holder asking for a new review has worked on it: open again.
		if st.Closed[t.Task] == "approved" {
			delete(st.Closed, t.Task)
		}
		fallthrough
	default:
		if st.Closed[t.Task] != "" {
			st.Task = ""
		} else {
			st.Task = t.Task
		}
	}
}

// touched says whether a touch precedes stamp: the text is read no more.
func (st *state) touched(stamp string) bool {
	if len(st.tch) == 0 {
		return false
	}
	at, err := time.Parse(time.RFC3339Nano, stamp)
	return err == nil && !st.tch[0].At.After(at)
}

// Replay copied history for attribution, but bill only calls from this fork.
// Missing timestamps are not evidence of a copy.
func (st *state) add(stamp, model string, u *usage) {
	st.follow(stamp)
	if at, err := time.Parse(time.RFC3339Nano, stamp); err == nil && at.After(st.ReadTo) {
		st.ReadTo = at
	}
	if !st.ForkedAt.IsZero() {
		if at, err := time.Parse(time.RFC3339Nano, stamp); err == nil && at.Before(st.ForkedAt) {
			return
		}
	}
	if model == "" {
		model = st.Model
	}
	for i := range st.Sums {
		s := &st.Sums[i]
		if s.Task == st.Task && s.Member == st.Member && s.Model == model {
			s.Calls++
			s.Tokens.Add(u.tokens())
			return
		}
	}
	st.Sums = append(st.Sums, Spend{Task: st.Task, Member: st.Member, Model: model, Calls: 1, Tokens: u.tokens()})
}

func (st *state) entry(line []byte) {
	var e entry
	if json.Unmarshal(line, &e) != nil {
		return
	}
	switch e.Type {
	case "session":
		st.Session = e.ID
		// Touches of another session (ReadWith is given them all) are none of this one's.
		if st.filter {
			kept := st.tch[:0:0]
			for _, t := range st.tch {
				if t.Session == e.ID || t.SessionFile != "" {
					kept = append(kept, t)
				}
			}
			st.tch = kept
		}
		if e.ParentSession != "" {
			st.ForkedAt, _ = time.Parse(time.RFC3339Nano, e.Timestamp)
		}
	case "session_info":
		st.Member = strings.TrimSpace(e.Name)
	case "model_change":
		st.Model = e.ModelID
	case "message":
		m := e.Message
		if m == nil {
			return
		}
		switch m.Role {
		case "assistant":
			if m.Model != "" {
				st.Model = m.Model
			}
			if m.Usage != nil {
				st.add(e.Timestamp, m.Model, m.Usage)
			}
			var bs []block
			_ = json.Unmarshal(m.Content, &bs)
			for _, b := range bs {
				if b.Type != "toolCall" {
					continue
				}
				if ids := touches(b); len(ids) > 0 {
					if st.Pending == nil {
						st.Pending = map[string][]string{}
					}
					st.Pending[b.ID] = ids
					if sids := structuredTouches(b); len(sids) > 0 {
						if st.PendingS == nil {
							st.PendingS = map[string][]string{}
						}
						st.PendingS[b.ID] = sids
					}
				}
				if st.Fallback == "" {
					st.Fallback = who(b)
				}
			}
		case "toolResult":
			// A touch takes effect when hug's answer is in: the call
			// that runs it is still the old task's.
			if ids, ok := st.Pending[m.ToolCallID]; ok {
				st.follow(e.Timestamp) // the touches before this result come first
				delete(st.Pending, m.ToolCallID)
				// Once the session has touches, a command's text is read no more;
				// a tool name and arguments still are (structuredTouches).
				if st.touched(e.Timestamp) {
					ids = st.PendingS[m.ToolCallID]
				}
				delete(st.PendingS, m.ToolCallID)
				text := resultText(m.Content)
				if !refused(text) {
					no := refusedIDs(text)
					for i := len(ids) - 1; i >= 0; i-- {
						if !no[ids[i]] {
							st.Task = ids[i]
							break
						}
					}
				}
			}
		}
	default:
		// usage (cache_warm, any kind), and the summary usage a
		// compaction or branch summary may carry.
		if e.Usage != nil {
			st.add(e.Timestamp, e.Model, e.Usage)
		}
	}
}

// feed reads r's whole lines from st.Offset on and moves st.Offset past
// them. A last line without its newline is not read (pig may still be
// writing it): it is returned, for a look that is not kept.
func (st *state) feed(r io.Reader) (rest []byte, err error) {
	br := bufio.NewReaderSize(r, 1<<20)
	for {
		line, err := br.ReadBytes('\n')
		if err == io.EOF {
			return line, nil
		}
		if err != nil {
			return nil, err
		}
		st.Offset += int64(len(line))
		st.entry(line)
	}
}

// clone is a copy of st that shares nothing it changes.
func (st *state) clone() *state {
	c := *st
	c.Sums = append([]Spend(nil), st.Sums...)
	c.Pending = make(map[string][]string, len(st.Pending))
	for k, v := range st.Pending {
		c.Pending[k] = v
	}
	if st.Closed != nil {
		c.Closed = make(map[string]string, len(st.Closed))
		for k, v := range st.Closed {
			c.Closed[k] = v
		}
	}
	c.PendingS = make(map[string][]string, len(st.PendingS))
	for k, v := range st.PendingS {
		c.PendingS[k] = v
	}
	return &c
}

// with is st with rest read too, st unchanged.
func (st *state) with(rest []byte) *state {
	if len(rest) == 0 {
		return st
	}
	c := st.clone()
	c.entry(rest)
	return c
}

// spends are st's sums with the session's member where pig had no name.
func (st *state) spends() []Spend {
	fallback := st.Fallback
	if fallback == "" && st.Session != "" {
		fallback = "pig " + short(st.Session)
	}
	out := make([]Spend, 0, len(st.Sums))
	for _, s := range st.Sums {
		if s.Member == "" {
			s.Member = fallback
		}
		out = append(out, s)
	}
	return Merge(out)
}

func short(id string) string {
	if len(id) > 13 {
		return id[:13]
	}
	return id
}

// Merge sums spends with the same task, member and model, ordered by
// task, then cost, highest first.
func Merge(in []Spend) []Spend {
	type key struct{ task, member, model string }
	sums := map[key]*Spend{}
	var out []Spend
	for _, s := range in {
		k := key{s.Task, s.Member, s.Model}
		if t := sums[k]; t != nil {
			t.Calls += s.Calls
			t.Tokens.Add(s.Tokens)
			continue
		}
		c := s
		sums[k] = &c
	}
	for _, s := range sums {
		out = append(out, *s)
	}
	sort.Slice(out, func(i, j int) bool {
		a, b := out[i], out[j]
		if a.Task != b.Task {
			return a.Task < b.Task
		}
		if a.Cost != b.Cost {
			return a.Cost > b.Cost
		}
		if a.Member != b.Member {
			return a.Member < b.Member
		}
		return a.Model < b.Model
	})
	return out
}

// Of are the spends of task id.
func Of(all []Spend, id string) []Spend {
	var out []Spend
	for _, s := range all {
		if s.Task == id {
			out = append(out, s)
		}
	}
	return out
}

// Sum is the total of spends.
func Sum(spends []Spend) (calls int, t Tokens) {
	for _, s := range spends {
		calls += s.Calls
		t.Add(s.Tokens)
	}
	return calls, t
}

// Ancestors are the sessions the pig session id was forked from, nearest
// first (33yvtg): the first line of a session file names its parent file
// (parentSession), and so up, at most 8 steps. files are the session files
// (Files). A session with no file or no parent has none.
func Ancestors(files []string, id string) []string {
	byID := map[string]string{}
	for _, f := range files {
		byID[fileSessionID(f)] = f
	}
	var out []string
	for i := 0; i < 8; i++ {
		f, ok := byID[id]
		if !ok {
			break
		}
		parent := headerParent(f)
		if parent == "" {
			break
		}
		id = fileSessionID(filepath.Base(parent))
		out = append(out, id)
	}
	return out
}

// headerParent is the parentSession of session file f's first line.
func headerParent(f string) string {
	fh, err := os.Open(f)
	if err != nil {
		return ""
	}
	defer fh.Close()
	line, _ := bufio.NewReader(fh).ReadBytes('\n')
	var h entry
	if json.Unmarshal(line, &h) != nil {
		return ""
	}
	return h.ParentSession
}

// WithEnds is ts, in time order, with what an approval makes of the count
// (29zwey): an "approve" touch (the answer that approves a task) is followed
// by an "approved" touch for every other session whose current task it names,
// so those sessions' later calls are no longer the task's cost (the approver's
// own count ends by the touch itself). An answer that does not approve, on a
// task so ended, opens it again for those sessions ("reopen": a land that
// went red, an AMEND), unless they have taken another task since. Nothing
// else changes.
func WithEnds(ts []touch.Touch) []touch.Touch {
	approves := false
	for _, t := range ts {
		approves = approves || t.Cmd == "approve"
	}
	if !approves {
		return ts
	}
	type cur struct {
		task, file, member string
	}
	now := map[string]cur{}              // session -> its current task
	ended := map[string]map[string]cur{} // task -> sessions the approval ended
	var out []touch.Touch
	for _, t := range ts {
		out = append(out, t)
		switch t.Cmd {
		case "approve":
			if ended[t.Task] == nil {
				ended[t.Task] = map[string]cur{}
			}
			for sess, c := range now {
				if sess != t.Session && c.task == t.Task {
					out = append(out, touch.Touch{At: t.At, Session: sess, SessionFile: c.file, Member: c.member, Task: t.Task, Cmd: "approved"})
					now[sess] = cur{file: c.file, member: c.member}
					ended[t.Task][sess] = c
				}
			}
			if t.Session != "" {
				now[t.Session] = cur{file: t.SessionFile, member: t.Member}
			}
			continue
		case "answer":
			sessions := ended[t.Task]
			delete(ended, t.Task)
			names := make([]string, 0, len(sessions))
			for sess := range sessions {
				names = append(names, sess)
			}
			sort.Strings(names)
			for _, sess := range names {
				c := sessions[sess]
				out = append(out, touch.Touch{At: t.At, Session: sess, SessionFile: c.file, Member: c.member, Task: t.Task, Cmd: "reopen"})
				if now[sess].task == "" {
					now[sess] = cur{task: t.Task, file: c.file, member: c.member}
				}
			}
		}
		if t.Session == "" {
			continue
		}
		switch t.Cmd {
		case "done", "giveback":
			now[t.Session] = cur{file: t.SessionFile, member: t.Member}
		default:
			now[t.Session] = cur{task: t.Task, file: t.SessionFile, member: t.Member}
		}
	}
	return out
}
