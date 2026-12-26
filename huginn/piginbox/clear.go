package piginbox

import (
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"unicode/utf8"
)

// q5t0yh. A team member's compaction clears old tool output first, with no
// model call: every tool result older than pig's own cut becomes a stub with
// its entry id, all user and assistant text, tool-call arguments and custom
// messages stay whole, and the earlier summary goes first, whole. Only when the
// result would still be over ClearLimitTokens does the handler give the
// compaction back to pig (nil), whose model summary then runs as before. Every
// failure gives it back too: a compaction is never cancelled and never empty.
//
// The event's keys are the ones a probe printed (session_before_compact):
// branchEntries (full entries with id), preparation{firstKeptEntryId,
// isSplitTurn, tokensBefore, previousSummary}, reason, customInstructions.

// ClearLimitTokens is the most the context may be after a clearing; above it
// pig's own summary runs. Twice a summary's size (zf0eq4 measured 45-53k for
// pig's).
const ClearLimitTokens = 75_000

// tokensPerChar is what a context of cleared text cost the provider, system
// prompt and tools included, per character as keptChars and the summary count
// them. Over the six sessions of zf0eq4, cut where pig cut them, the provider's
// count on the first call after clearing divided by those characters is 0.399
// to 0.474 (8c86db62 the highest). 0.46 is above five of the six and 3 percent
// under the sixth, so the estimate errs high for the sessions near the limit
// (e42ace2e 70.4k against 68.9k counted, e5d1bc54 70.7k against 66.0k). A rate
// from tokensBefore over all characters would be 0.26-0.34, because tool output
// costs less per character than prose, and would miss the two sessions that
// must fall back.
const tokensPerChar = 0.46

// ContextAfter is the estimated size, in tokens, of a context of chars
// characters of cleared summary and kept tail.
func ContextAfter(chars int) int { return int(float64(chars) * tokensPerChar) }

const stubPreview = 200

// CompactInput is what the handler reads from the event.
type CompactInput struct {
	FirstKept          string
	PreviousSummary    string
	TokensBefore       int
	Reason             string
	CustomInstructions string
	// SessionFile is the session's .jsonl, named in the summary so a cleared
	// result can be read back; empty when pig cannot say.
	SessionFile string
	// Older are the entries the summary stands for: from the previous
	// compaction's cut (what the model sees after its summary) to this cut.
	Older []map[string]any
	// Kept are the entries from the cut on, which pig keeps whole.
	Kept []map[string]any
}

// ParseCompactEvent reads a session_before_compact event as the SDK decodes
// it. An event it cannot read is an error, and the caller lets pig summarize.
func ParseCompactEvent(data map[string]any) (CompactInput, error) {
	var in CompactInput
	if data == nil {
		return in, errors.New("no event")
	}
	prep, _ := data["preparation"].(map[string]any)
	if prep == nil {
		return in, errors.New("no preparation in the event")
	}
	in.FirstKept, _ = prep["firstKeptEntryId"].(string)
	if in.FirstKept == "" {
		return in, errors.New("no firstKeptEntryId in the event")
	}
	in.PreviousSummary, _ = prep["previousSummary"].(string)
	if f, ok := prep["tokensBefore"].(float64); ok {
		in.TokensBefore = int(f)
	} else if n, ok := prep["tokensBefore"].(int); ok {
		in.TokensBefore = n
	}
	in.Reason, _ = data["reason"].(string)
	in.CustomInstructions, _ = data["customInstructions"].(string)
	list, ok := data["branchEntries"].([]any)
	if !ok {
		return in, errors.New("branchEntries is not a list")
	}
	var entries []map[string]any
	for _, x := range list {
		if m, ok := x.(map[string]any); ok {
			entries = append(entries, m)
		}
	}
	cut := -1
	for i, e := range entries {
		if e["id"] == in.FirstKept {
			cut = i
		}
	}
	if cut < 0 {
		return in, fmt.Errorf("the cut %s is not on the branch", in.FirstKept)
	}
	// The model's context after an earlier compaction is its summary, then the
	// entries from that compaction's own cut on: so that is where the text
	// this one stands for begins.
	start := 0
	for i := cut - 1; i >= 0; i-- {
		if entries[i]["type"] != "compaction" {
			continue
		}
		start = i + 1
		if id, _ := entries[i]["firstKeptEntryId"].(string); id != "" {
			for j, e := range entries[:i] {
				if e["id"] == id {
					start = j
				}
			}
		}
		if in.PreviousSummary == "" {
			in.PreviousSummary, _ = entries[i]["summary"].(string)
		}
		break
	}
	for _, e := range entries[start:cut] {
		if e["type"] != "compaction" {
			in.Older = append(in.Older, e)
		}
	}
	for _, e := range entries[cut:] {
		if e["type"] != "compaction" {
			in.Kept = append(in.Kept, e)
		}
	}
	return in, nil
}

// contentText is the text of a message's content (a string, or a list of
// blocks) and the images in it, each as its own stub.
func contentText(content any, id string) (text string, images []string) {
	switch c := content.(type) {
	case string:
		return c, nil
	case []any:
		var parts []string
		for _, x := range c {
			b, _ := x.(map[string]any)
			switch b["type"] {
			case "text":
				if s, _ := b["text"].(string); s != "" {
					parts = append(parts, s)
				}
			case "image":
				mime, _ := b["mimeType"].(string)
				data, _ := b["data"].(string)
				images = append(images, fmt.Sprintf("[image cleared: %s, %d bytes, entry %s]", mime, len(data), id))
			}
		}
		return strings.Join(parts, "\n"), images
	}
	return "", nil
}

func preview(s string) string {
	r := []rune(s)
	if len(r) > stubPreview {
		r = r[:stubPreview]
	}
	return strconv.Quote(string(r))
}

// RestoreType is the custom type of the restore message sent after a
// compaction (the extension's SendMessage).
const RestoreType = "hug.compacted"

// ClearSummary is the text that stands for in.Older, and the number of
// characters in.Kept will cost. It takes no model client: it cannot call one.
func ClearSummary(in CompactInput) (summary string, kept int, err error) {
	var out []string
	where := "the session file (the .jsonl of this session)"
	if in.SessionFile != "" {
		where = in.SessionFile
	}
	out = append(out, "[Mechanical compaction: tool output older than the kept tail is cleared (no model call). User and assistant text are whole. To read a cleared result back, take its entry id from the stub and grep it in "+where+": every entry is one line, grep '\"id\":\"ID\"' FILE.]", "")
	if strings.TrimSpace(in.PreviousSummary) != "" {
		out = append(out, in.PreviousSummary, "")
	}
	for _, e := range in.Older {
		id, _ := e["id"].(string)
		switch e["type"] {
		case "custom_message":
			if e["customType"] == RestoreType {
				continue // the restore this compaction sends replaces every earlier one
			}
			text, images := contentText(e["content"], id)
			out = append(out, "[context note] "+text)
			out = append(out, images...)
		case "branch_summary":
			if s, _ := e["summary"].(string); s != "" {
				out = append(out, "[branch summary] "+s)
			}
		case "message":
			m, _ := e["message"].(map[string]any)
			role, _ := m["role"].(string)
			switch role {
			case "assistant":
				blocks, _ := m["content"].([]any)
				for _, x := range blocks {
					b, _ := x.(map[string]any)
					switch b["type"] {
					case "text":
						if s, _ := b["text"].(string); strings.TrimSpace(s) != "" {
							out = append(out, "ASSISTANT: "+s)
						}
					case "toolCall":
						args, _ := json.Marshal(b["arguments"])
						out = append(out, fmt.Sprintf("TOOL CALL %v %s", b["name"], args))
					}
				}
			case "toolResult":
				text, images := contentText(m["content"], id)
				if text != "" || len(images) == 0 {
					out = append(out, fmt.Sprintf("TOOL RESULT %v [cleared: %d chars, entry %s] %s", m["toolName"], len([]rune(text)), id, preview(text)))
				}
				out = append(out, images...)
			default:
				text, images := contentText(m["content"], id)
				label := strings.ToUpper(role)
				if label == "" {
					label = "MESSAGE"
				}
				out = append(out, label+": "+text)
				out = append(out, images...)
			}
		}
	}
	return strings.Join(out, "\n"), keptChars(in.Kept), nil
}

// imageChars is what an image in the kept tail counts as, whatever its size:
// about 1.6k tokens at tokensPerChar, a typical screenshot, never its base64.
const imageChars = 4_000

// keptChars is what the entries cost the provider, counted as the rate was
// measured: the characters of user and assistant text, thinking text,
// tool-call names and arguments, tool-result text and custom messages. Not the
// JSON of the message: a thinking signature, the usage numbers and an image's
// base64 are not that text (5.2M characters of signature against 0.8M of text
// in this repo's last 40 sessions).
func keptChars(entries []map[string]any) int {
	n := 0
	for _, e := range entries {
		switch {
		case e["message"] != nil:
			m, _ := e["message"].(map[string]any)
			n += messageChars(m)
		case e["type"] == "custom_message":
			n += contentChars(e["content"])
		case e["type"] == "branch_summary":
			s, _ := e["summary"].(string)
			n += utf8.RuneCountInString(s)
		}
	}
	return n
}

func messageChars(m map[string]any) int {
	if m["role"] == "bashExecution" {
		c, _ := m["command"].(string)
		o, _ := m["output"].(string)
		return utf8.RuneCountInString(c) + utf8.RuneCountInString(o)
	}
	return contentChars(m["content"])
}

func contentChars(content any) int {
	switch c := content.(type) {
	case string:
		return utf8.RuneCountInString(c)
	case []any:
		n := 0
		for _, x := range c {
			b, _ := x.(map[string]any)
			switch b["type"] {
			case "text":
				s, _ := b["text"].(string)
				n += utf8.RuneCountInString(s)
			case "thinking":
				s, _ := b["thinking"].(string)
				n += utf8.RuneCountInString(s)
			case "image":
				n += imageChars
			case "toolCall":
				name, _ := b["name"].(string)
				args, _ := json.Marshal(b["arguments"])
				n += utf8.RuneCountInString(name) + utf8.RuneCount(args)
			}
		}
		return n
	}
	return 0
}

// ClearOutcome says what the handler did, for the compaction log: Status is
// "cleared" or "fallback", and a fallback names why, so a handler that always
// fails is not read as one that works.
type ClearOutcome struct{ Status, Reason string }

// BeforeCompact answers a session_before_compact event: the compaction object
// (clearing, no model call), or nil, which leaves pig's own summary to run.
func BeforeCompact(data map[string]any, getenv func(string) string, s CompactSettings) (any, ClearOutcome) {
	return BeforeCompactFrom(data, getenv, s, "")
}

// BeforeCompactFrom is BeforeCompact for a session whose file is known.
func BeforeCompactFrom(data map[string]any, getenv func(string) string, s CompactSettings, sessionFile string) (any, ClearOutcome) {
	return decide(data, getenv, s, func(in CompactInput) (string, int, error) {
		in.SessionFile = sessionFile
		return ClearSummary(in)
	})
}

func decide(data map[string]any, getenv func(string) string, s CompactSettings, build func(CompactInput) (string, int, error)) (res any, out ClearOutcome) {
	fallback := func(why string) (any, ClearOutcome) { return nil, ClearOutcome{Status: "fallback", Reason: why} }
	defer func() {
		if r := recover(); r != nil {
			res, out = fallback(fmt.Sprintf("error: panic: %v", r))
		}
	}()
	if _, ok := TeamMember(getenv); !ok {
		return fallback("not a team member")
	}
	if !s.ClearOn() {
		return fallback("off")
	}
	in, err := ParseCompactEvent(data)
	if err != nil {
		return fallback("error: " + err.Error())
	}
	if in.CustomInstructions != "" && in.CustomInstructions != CompactInstructions {
		return fallback("own instructions")
	}
	summary, kept, err := build(in)
	if err != nil {
		return fallback("error: " + err.Error())
	}
	if strings.TrimSpace(summary) == "" {
		return fallback("error: empty summary")
	}
	if ContextAfter(utf8.RuneCountInString(summary)+kept) > ClearLimitTokens {
		return fallback("over the limit")
	}
	return map[string]any{"compaction": map[string]any{
		"summary":          summary,
		"firstKeptEntryId": in.FirstKept,
		"tokensBefore":     in.TokensBefore,
		"details":          map[string]any{"readFiles": []string{}, "modifiedFiles": []string{}},
	}}, ClearOutcome{Status: "cleared"}
}

// ClearOn reports whether clearing is on (team.compact.clear, default on).
func (s CompactSettings) ClearOn() bool { return s.Clear == nil || *s.Clear }

// --- the restore ---

// RestoreMaxChars bounds the restore message (about 6k tokens).
const RestoreMaxChars = 24_000

// notesTailChars is how much of a task's notes the restore holds: the newest
// about two notes of 1.5k tokens each. Notes have no delimiter in the task
// file, so it is a tail of characters, started at a line.
const notesTailChars = 12_000

const foremanReadChars = 4_000

// BoardReader runs `hug ARGS` in the member's folder.
type BoardReader func(args ...string) ([]byte, error)

// RestoreText is the one message a member gets after a compaction: the notice,
// and what the board says about its task (a foreman: about the board), read
// with no model call. A board that cannot be read is said, with the command
// that reads it; the text is never empty.
func RestoreText(read func(args ...string) ([]byte, error), member, role, known string, before *int) string {
	notice, _ := CompactNotice("done", before)
	var b strings.Builder
	b.WriteString(notice + "\n")
	if role == "foreman" {
		foremanRestore(&b, read)
	} else {
		memberRestore(&b, read, member, known)
	}
	text := b.String()
	if r := []rune(text); len(r) > RestoreMaxChars {
		text = string(r[:RestoreMaxChars])
		if i := strings.LastIndex(text, "\n"); i > 0 {
			text = text[:i+1]
		}
		text += "(cut here: read the rest: hug task ls --state doing --mine, then hug task show ID)\n"
	}
	return text
}

func foremanRestore(b *strings.Builder, read func(args ...string) ([]byte, error)) {
	b.WriteString("You work from the board; this is what it says now (read, not remembered):\n")
	for _, c := range [][]string{{"task", "plan"}, {"task", "requests"}, {"msg", "inbox"}, {"msg", "wakes"}} {
		cmd := "hug " + strings.Join(c, " ")
		out, err := read(c...)
		if err != nil {
			b.WriteString("\n" + cmd + ": hug could not read it (" + oneLine(err.Error()) + "): run: " + cmd + "\n")
			continue
		}
		body := strings.TrimRight(string(out), "\n")
		if c[0] == "msg" && c[1] == "inbox" {
			body = cutHead(body, foremanReadChars, cmd) // the inbox lists oldest first: the newest messages are at the end
		} else {
			body = cutChars(body, foremanReadChars, cmd)
		}
		fmt.Fprintf(b, "\n%s:\n%s\n", cmd, body)
	}
}

func memberRestore(b *strings.Builder, read func(args ...string) ([]byte, error), member, known string) {
	out, err := read("task", "ls", "--state", "doing", "--mine", "--as", member, "--jsonl")
	if err != nil {
		b.WriteString("hug could not read the board (" + oneLine(err.Error()) + "): run: hug task ls --state doing --mine, then hug task show ID\n")
		if known != "" {
			b.WriteString("The tasks this session held before: " + known + "\n")
		}
		return
	}
	ids := strings.Split(DoingIDs(out), ",")
	if len(ids) == 1 && ids[0] == "" {
		b.WriteString("The board says no task is doing for " + member + ": run: hug task next\n")
		return
	}
	for _, id := range ids {
		taskRestore(b, read, id)
	}
}

func taskRestore(b *strings.Builder, read func(args ...string) ([]byte, error), id string) {
	out, err := read("task", "show", id, "--json")
	if err != nil {
		b.WriteString("\ntask " + id + ": hug could not read it (" + oneLine(err.Error()) + "): run: hug task show " + id + "\n")
		return
	}
	var v struct {
		Next string `json:"next"`
		Task struct {
			ID, Title, Stage, State, Branch, Worktree, Notes string
			Acceptance                                       []struct {
				Checked bool
				Text    string
			}
			Fields map[string]any
		}
	}
	if err := json.Unmarshal(out, &v); err != nil {
		b.WriteString("\ntask " + id + ": hug answered something this session cannot read: run: hug task show " + id + "\n")
		return
	}
	t := v.Task
	fmt.Fprintf(b, "\ntask %s: %s\n  stage: %s (%s), branch %s, worktree %s\n", id, t.Title, t.Stage, t.State, t.Branch, t.Worktree)
	var keys []string
	for k := range t.Fields {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var fs []string
	for _, k := range keys {
		fs = append(fs, fmt.Sprintf("%s=%v", k, t.Fields[k]))
	}
	if len(fs) > 0 {
		b.WriteString("  recorded: " + strings.Join(fs, ", ") + "\n")
	}
	open := 0
	for i, a := range t.Acceptance {
		if !a.Checked {
			if open == 0 {
				b.WriteString("  unticked checks:\n")
			}
			open++
			fmt.Fprintf(b, "    %d. [ ] %s\n", i+1, a.Text)
		}
	}
	if open == 0 {
		b.WriteString("  every check is ticked\n")
	}
	if v.Next != "" {
		b.WriteString("  next: " + v.Next + "\n")
	}
	notes := t.Notes
	cut, midLine := false, false
	if r := []rune(notes); len(r) > notesTailChars {
		notes = string(r[len(r)-notesTailChars:])
		if i := strings.Index(notes, "\n"); i >= 0 {
			notes = notes[i+1:]
		} else {
			midLine = true // no line break to cut at: the tail starts inside a line
		}
		cut = true
	}
	if strings.TrimSpace(notes) != "" {
		head := "  newest notes, whole:\n"
		if cut {
			head = "  newest notes (older ones cut):\n"
			if midLine {
				head = "  newest notes (older ones cut, the first line starts mid-line):\n"
			}
		}
		b.WriteString(head + indent(strings.TrimRight(notes, "\n")) + "\n")
		if cut {
			b.WriteString("  (older notes cut) read the rest: hug task show " + id + "\n")
		}
	}
}

func indent(s string) string { return "    " + strings.ReplaceAll(s, "\n", "\n    ") }

func oneLine(s string) string { return strings.Join(strings.Fields(s), " ") }

func cutChars(s string, n int, cmd string) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n]) + "\n(cut) read the rest: " + cmd
}

// cutHead keeps the last n characters (whole runes), after a note that the
// first part is cut.
func cutHead(s string, n int, cmd string) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return "(older cut) read the rest: " + cmd + "\n" + string(r[len(r)-n:])
}
