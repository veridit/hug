package piginbox

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// q5t0yh: a team member's compaction clears old tool output first (no model
// call), falls back to pig's summary when that leaves too much, and tells the
// member its task from the board. The event's keys are the ones the probe
// printed (session_before_compact: branchEntries, preparation{firstKeptEntryId,
// isSplitTurn, tokensBefore, previousSummary}, reason, customInstructions).

func userE(id, text string) map[string]any {
	return map[string]any{"id": id, "type": "message", "message": map[string]any{"role": "user", "content": []any{map[string]any{"type": "text", "text": text}}}}
}

func asstE(id, text, cmd string) map[string]any {
	c := []any{map[string]any{"type": "text", "text": text}}
	if cmd != "" {
		c = append(c, map[string]any{"type": "toolCall", "id": "c" + id, "name": "bash", "arguments": map[string]any{"command": cmd}})
	}
	return map[string]any{"id": id, "type": "message", "message": map[string]any{"role": "assistant", "content": c}}
}

func toolE(id, name, body string) map[string]any {
	return map[string]any{"id": id, "type": "message", "message": map[string]any{"role": "toolResult", "toolName": name, "content": []any{map[string]any{"type": "text", "text": body}}}}
}

func imageE(id string) map[string]any {
	return map[string]any{"id": id, "type": "message", "message": map[string]any{"role": "toolResult", "toolName": "read", "content": []any{map[string]any{"type": "image", "mimeType": "image/png", "data": strings.Repeat("QUJD", 5000)}}}}
}

func customE(id, text string) map[string]any {
	return map[string]any{"id": id, "type": "custom_message", "customType": "hug.x", "content": text}
}

// eventOf is a session_before_compact event as the SDK hands it over: decoded
// from JSON, so numbers are float64 and lists are []any.
func eventOf(t testing.TB, entries []map[string]any, firstKept, prev string, before int, more map[string]any) map[string]any {
	t.Helper()
	prep := map[string]any{"firstKeptEntryId": firstKept, "isSplitTurn": false, "tokensBefore": before, "turnPrefixMessages": []any{}}
	if prev != "" {
		prep["previousSummary"] = prev
	}
	ev := map[string]any{"type": "session_before_compact", "reason": "threshold", "willRetry": false, "branchEntries": entries, "preparation": prep}
	for k, v := range more {
		ev[k] = v
	}
	b, err := json.Marshal(ev)
	if err != nil {
		t.Fatal(err)
	}
	var out map[string]any
	if err := json.Unmarshal(b, &out); err != nil {
		t.Fatal(err)
	}
	return out
}

var teamEnv = map[string]string{"HUG_USER": "panda", "HUG_TEAM_ROLE": "engineer"}

func compactionOf(t *testing.T, res any) map[string]any {
	t.Helper()
	m, ok := res.(map[string]any)
	if !ok {
		t.Fatalf("result = %#v, want the compaction object", res)
	}
	c, ok := m["compaction"].(map[string]any)
	if !ok {
		t.Fatalf("result has no compaction: %#v", m)
	}
	return c
}

// Check 1: every older tool result is a stub with its entry id; user and
// assistant text, tool-call arguments and custom messages stay whole; the
// entries from pig's own cut on are not in the summary (pig keeps them); the
// earlier summary goes first; no model call (the handler has none to call).
func TestClearKeepsTextAndStubsOldToolResults(t *testing.T) {
	t.Parallel()
	longCmd := "echo " + strings.Repeat("arg ", 900) // a tool-call argument of 3.6k chars: never capped
	body := "FIRST200:" + strings.Repeat("x", 4982) + "ENDOFBODY"
	entries := []map[string]any{
		userE("u1", "RULING from Jorgen: the switch is config.json team.compact.clear"),
		asstE("a1", "I decided: default on, because of the blind result.", longCmd),
		toolE("t1", "bash", body),
		customE("m1", "crab says: amend 2 is a MUST"),
		imageE("i1"),
		asstE("a2", "TAILMARK assistant text after the cut", ""),
		toolE("t2", "bash", "TAILMARK tool body"),
	}
	res, out := BeforeCompact(eventOf(t, entries, "a2", "EARLIER SUMMARY: rule R1 holds", 150000, nil), env(teamEnv), CompactSettings{})
	if out.Status != "cleared" {
		t.Fatalf("outcome = %+v, want cleared", out)
	}
	c := compactionOf(t, res)
	s, _ := c["summary"].(string)
	for _, want := range []string{
		"RULING from Jorgen: the switch is config.json team.compact.clear",
		"I decided: default on, because of the blind result.",
		longCmd,
		"crab says: amend 2 is a MUST",
		"[cleared: 5000 chars, entry t1]",
		"FIRST200:",
		"[image cleared: image/png, 20000 bytes, entry i1]",
	} {
		if !strings.Contains(s, want) {
			t.Errorf("summary lacks %q", want)
		}
	}
	if strings.Contains(s, "ENDOFBODY") || strings.Contains(s, strings.Repeat("x", 300)) || strings.Contains(s, "QUJDQUJD") {
		t.Error("summary holds a tool result body or image data beyond the stub")
	}
	if strings.Contains(s, "TAILMARK") {
		t.Error("summary holds entries from the cut on: pig keeps those whole")
	}
	if !strings.HasPrefix(s, "EARLIER SUMMARY: rule R1 holds") && strings.Index(s, "EARLIER SUMMARY") > strings.Index(s, "RULING from Jorgen") {
		t.Error("the earlier summary must come first")
	}
	if !strings.Contains(s, "EARLIER SUMMARY: rule R1 holds") {
		t.Error("the earlier summary is lost")
	}
	if c["firstKeptEntryId"] != "a2" {
		t.Errorf("firstKeptEntryId = %v, want pig's own cut a2", c["firstKeptEntryId"])
	}
	if n, _ := c["tokensBefore"].(int); n != 150000 {
		t.Errorf("tokensBefore = %v, want 150000", c["tokensBefore"])
	}
}

// Check 2: the six sessions of zf0eq4, cut where pig cut them (the Acomp
// forks): summary chars and kept-tail chars as ClearSummary counts them (run
// over the real session files, see the note on the task), and the context the
// provider counted on the first call after clearing. The limit must fall back
// for 8c86db62 and cf201a7a and for no other, and the estimate must not sit
// more than 10 percent under what the provider counted.
func TestLimitFallsBackAtTheMeasuredNumbers(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		sid                 string
		summary, tail, real int
	}{
		{"2e5b7c2c", 31897, 71070, 44405},
		{"5077cee5", 27008, 83172, 43962},
		{"e42ace2e", 71874, 81167, 68954},
		{"8c86db62", 121339, 79342, 95201},
		{"cf201a7a", 124724, 78324, 89103},
		{"e5d1bc54", 73146, 80557, 66027},
	} {
		est := ContextAfter(c.summary + c.tail)
		if over, want := est > ClearLimitTokens, c.real > ClearLimitTokens; over != want {
			t.Errorf("%s: estimate %d (provider counted %d): over the limit = %v, want %v", c.sid, est, c.real, over, want)
		}
		if float64(est) < 0.9*float64(c.real) {
			t.Errorf("%s: estimate %d is more than 10%% under the provider's %d", c.sid, est, c.real)
		}
	}
}

func dialogue(prefix string, n, chars int) []map[string]any {
	var out []map[string]any
	for i := 0; i < n; i++ {
		id := prefix + strconv.Itoa(i)
		out = append(out, userE(id+"u", strings.Repeat("u", chars/2)), asstE(id+"a", strings.Repeat("a", chars/2), ""))
	}
	return out
}

func TestOverLimitFallsBackToPigSummary(t *testing.T) {
	t.Parallel()
	tail := dialogue("tail", 10, 8000) // 80k chars kept by pig
	small := append(dialogue("old", 8, 10000), tail...)
	big := append(dialogue("old", 30, 10000), tail...)
	res, out := BeforeCompact(eventOf(t, small, "tail0u", "", 90000, nil), env(teamEnv), CompactSettings{})
	if out.Status != "cleared" || res == nil {
		t.Fatalf("80k chars of older dialogue: outcome %+v, want cleared", out)
	}
	res, out = BeforeCompact(eventOf(t, big, "tail0u", "", 190000, nil), env(teamEnv), CompactSettings{})
	if res != nil || out.Status != "fallback" || out.Reason != "over the limit" {
		t.Fatalf("300k chars of older dialogue: result %v outcome %+v, want nil (pig's summary) and 'over the limit'", res, out)
	}
}

// Check 4: three compactions in a row. The branch grows; every round's cut is
// pig's (the last 80k chars); a cleared round's summary is the next round's
// previousSummary; a fallback round's summary is pig's, 8k chars here.
func TestThreeCompactionsStayUnderLimit(t *testing.T) {
	t.Parallel()
	var branch []map[string]any
	prev, fallbacks := "", 0
	for round := 1; round <= 3; round++ {
		branch = append(branch, dialogue("r"+strconv.Itoa(round)+"x", 6, 10000)...) // 60k chars of new dialogue
		cut, tailChars := len(branch), 0
		for cut > 0 && tailChars < 80000 {
			cut--
			tailChars += len(strings.Repeat("a", 5000))
		}
		for cut > 0 && !isUser(branch[cut]) {
			cut--
		}
		first := branch[cut]["id"].(string)
		res, out := BeforeCompact(eventOf(t, branch, first, prev, 200000, nil), env(teamEnv), CompactSettings{})
		var summary string
		if res == nil {
			if out.Reason != "over the limit" {
				t.Fatalf("round %d: fell back for %q, want 'over the limit'", round, out.Reason)
			}
			fallbacks++
			summary = strings.Repeat("s", 8000)
		} else {
			summary, _ = compactionOf(t, res)["summary"].(string)
		}
		kept := keptChars(branch[cut:])
		if after := ContextAfter(len(summary) + kept); after > ClearLimitTokens {
			t.Errorf("round %d: %d tokens after, over %d", round, after, ClearLimitTokens)
		}
		branch = append(branch, map[string]any{"id": "c" + strconv.Itoa(round), "type": "compaction", "summary": summary, "firstKeptEntryId": first})
		prev = summary
		// The restore the member is sent after every compaction (24k chars): an
		// entry of the next round, kept or cleared.
		branch = append(branch, typedCustomE("restore"+strconv.Itoa(round), "hug.compacted", strings.Repeat("r", RestoreMaxChars)))
	}
	if fallbacks == 0 {
		t.Error("three rounds of 60k new chars never fell back: the text that is never cleared would grow without limit")
	}
}

// Failure is never an empty compaction and never none: a bad event, a builder
// that errors or panics, an empty summary, the switch off, a person's own pig,
// someone's own instructions all give nil (pig summarizes) with the reason.
func TestHandlerFailureFallsBack(t *testing.T) {
	t.Parallel()
	entries := []map[string]any{userE("u1", "hi"), asstE("a1", "yes", ""), userE("u2", "more")}
	good := func() map[string]any { return eventOf(t, entries, "u2", "", 1000, nil) }
	ok := func(CompactInput) (string, int, error) { return "summary", 10, nil }
	off := false
	for _, c := range []struct {
		name   string
		data   map[string]any
		member string
		set    CompactSettings
		build  func(CompactInput) (string, int, error)
		reason string
	}{
		{"nil event", nil, "panda", CompactSettings{}, ok, "error: no event"},
		{"garbled branch", map[string]any{"branchEntries": "x", "preparation": map[string]any{"firstKeptEntryId": "u2"}}, "panda", CompactSettings{}, ok, "error:"},
		{"no cut", eventOf(t, entries, "", "", 1000, nil), "panda", CompactSettings{}, ok, "error:"},
		{"cut not on the branch", eventOf(t, entries, "zzz", "", 1000, nil), "panda", CompactSettings{}, ok, "error:"},
		{"builder error", good(), "panda", CompactSettings{}, func(CompactInput) (string, int, error) { return "", 0, errors.New("boom") }, "error: boom"},
		{"builder panic", good(), "panda", CompactSettings{}, func(CompactInput) (string, int, error) { panic("kaboom") }, "error: panic: kaboom"},
		{"empty summary", good(), "panda", CompactSettings{}, func(CompactInput) (string, int, error) { return "  ", 0, nil }, "error: empty summary"},
		{"switch off", good(), "panda", CompactSettings{Clear: &off}, ok, "off"},
		{"not a team member", good(), "", CompactSettings{}, ok, "not a team member"},
		{"own instructions", eventOf(t, entries, "u2", "", 1000, map[string]any{"customInstructions": "focus on the parser"}), "panda", CompactSettings{}, ok, "own instructions"},
	} {
		res, out := decide(c.data, env(map[string]string{"HUG_USER": c.member}), c.set, c.build)
		if res != nil {
			t.Errorf("%s: result %v, want nil", c.name, res)
		}
		if out.Status != "fallback" || !strings.HasPrefix(out.Reason, c.reason) {
			t.Errorf("%s: outcome %+v, want fallback with reason %q", c.name, out, c.reason)
		}
	}
	// hug's own instructions and none at all are team compactions.
	for _, more := range []map[string]any{nil, {"customInstructions": CompactInstructions}} {
		if res, out := decide(eventOf(t, entries, "u2", "", 1000, more), env(teamEnv), CompactSettings{}, ok); res == nil || out.Status != "cleared" {
			t.Errorf("customInstructions %v: outcome %+v, want cleared", more, out)
		}
	}
}

func isUser(e map[string]any) bool {
	m, _ := e["message"].(map[string]any)
	return m != nil && m["role"] == "user"
}

func TestClearSettingParses(t *testing.T) {
	t.Parallel()
	p := filepath.Join(t.TempDir(), "config.json")
	if err := os.WriteFile(p, []byte(`{"team":{"compact":{"default":200000,"clear":false}}}`), 0o644); err != nil {
		t.Fatal(err)
	}
	s, err := LoadCompactSettings(p)
	if err != nil || s.ClearOn() {
		t.Fatalf("clear:false: err %v, ClearOn %v, want off", err, s.ClearOn())
	}
	if !(CompactSettings{}).ClearOn() {
		t.Error("default must be on")
	}
}

// --- the restore (check 3) ---

type board map[string]string

func (b board) read(args ...string) ([]byte, error) {
	if out, ok := b[strings.Join(args, " ")]; ok {
		return []byte(out), nil
	}
	return nil, errors.New("hug: no such command in the fixture: " + strings.Join(args, " "))
}

// Notes have no delimiter in the task file (hug task note appends lines), so the
// restore takes the newest NotesTailChars chars of them, from a line start.
func showJSON(id, title string, checks []string, notes []string) string {
	var acc []map[string]any
	for i, c := range checks {
		acc = append(acc, map[string]any{"checked": i == 0, "text": c})
	}
	b, _ := json.Marshal(map[string]any{"next": "hug task check " + id + " 2", "task": map[string]any{
		"id": id, "title": title, "stage": "active", "state": "doing", "branch": "q5t0yh", "worktree": "/w/" + id,
		"acceptance": acc, "notes": strings.Join(notes, "\n"), "fields": map[string]any{"doing_since": "2026-12-25T23:51"},
	}})
	return string(b)
}

const doingLs = "task ls --state doing --mine --as panda --jsonl"

func TestRestoreFromBoard(t *testing.T) {
	t.Parallel()
	b := board{
		doingLs:                   `{"id":"q5t0yh"}` + "\n" + `{"id":"zzzzzz"}` + "\n",
		"task show q5t0yh --json": showJSON("q5t0yh", "Compaction clears first", []string{"Test: stubs", "Test: limit", "Live: a member goes on"}, []string{"NOTE ONE old", "OLDER " + strings.Repeat("f", 13000), "NOTE TWO ruling: no scan of SHAs", "NOTE THREE the stage and END3"}),
		"task show zzzzzz --json": showJSON("zzzzzz", "Other task", []string{"Done one", "Only open one"}, []string{"other note"}),
	}
	before := 213906
	got := RestoreText(b.read, "panda", "engineer", "", &before)
	for _, want := range []string{
		"hug: your context was compacted (it was 213906 tokens) and is small now",
		"q5t0yh", "Compaction clears first", "stage: active", "branch q5t0yh", "worktree /w/q5t0yh",
		"2. [ ] Test: limit", "3. [ ] Live: a member goes on",
		"next: hug task check q5t0yh 2",
		"END3", "NOTE TWO ruling: no scan of SHAs", "read the rest: hug task show q5t0yh",
		"zzzzzz", "2. [ ] Only open one",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("restore lacks %q:\n%s", want, got)
		}
	}
	if strings.Contains(got, "NOTE ONE") || strings.Contains(got, "1. [ ] Test: stubs") || strings.Contains(got, "ffffffff") {
		t.Errorf("restore holds more than the unticked checks and the newest 12000 chars of notes, cut at a line:\n%.600s", got)
	}
	if n := len(got); n > RestoreMaxChars {
		t.Errorf("restore is %d chars, over %d", n, RestoreMaxChars)
	}
}

func TestRestoreBoardUnreadable(t *testing.T) {
	t.Parallel()
	got := RestoreText(board{}.read, "panda", "engineer", "q5t0yh,abc123", nil)
	for _, want := range []string{"hug could not read the board", "no such command in the fixture", "hug task ls --state doing --mine", "hug task show ID", "q5t0yh,abc123", "your context was compacted"} {
		if !strings.Contains(got, want) {
			t.Errorf("unreadable-board text lacks %q:\n%s", want, got)
		}
	}
	// A board that says nothing is doing is said, not left empty.
	got = RestoreText(board{doingLs: ""}.read, "panda", "engineer", "", nil)
	if !strings.Contains(got, "no task is doing for panda") || !strings.Contains(got, "hug task next") {
		t.Errorf("empty board text:\n%s", got)
	}
}

// The foreman holds many doing tasks and works from the board: plan, requests,
// unread messages and the wakes, not every task's notes. A read that fails is
// named, the others still come.
func TestRestoreForeman(t *testing.T) {
	t.Parallel()
	var asked []string
	b := board{
		doingLs:                   `{"id":"aaaaaa"}` + "\n" + `{"id":"bbbbbb"}` + "\n" + `{"id":"cccccc"}` + "\n",
		"task plan":               "1. aaaaaa first\n2. bbbbbb second\n",
		"task requests":           "REQUEST: split check 3\n",
		"msg inbox":               "MSG j43ndn from panda\n",
		"msg wakes":               "WAKE 09:00 land\n",
		"task show aaaaaa --json": "SHOULD NOT BE READ",
	}
	read := func(args ...string) ([]byte, error) {
		asked = append(asked, strings.Join(args, " "))
		return b.read(args...)
	}
	got := RestoreText(read, "crab", "foreman", "", nil)
	for _, want := range []string{"1. aaaaaa first", "REQUEST: split check 3", "MSG j43ndn from panda", "WAKE 09:00 land"} {
		if !strings.Contains(got, want) {
			t.Errorf("foreman restore lacks %q:\n%s", want, got)
		}
	}
	for _, a := range asked {
		if strings.HasPrefix(a, "task show") {
			t.Errorf("the foreman restore read %q: it must not read every task's notes", a)
		}
	}
	delete(b, "msg wakes")
	got = RestoreText(read, "crab", "foreman", "", nil)
	if !strings.Contains(got, "could not read") || !strings.Contains(got, "hug msg wakes") || !strings.Contains(got, "REQUEST: split check 3") {
		t.Errorf("a failed read must be named and the others kept:\n%s", got)
	}
}

// The extension is built against pig's SDK, which this package cannot build,
// so its wiring is read as text: both hooks are registered, one restore message
// goes out of session_compact (and is the only SendMessage), the handler logs
// why it fell back, and nothing but the probe ever cancels.
func TestExtensionWiresTheCompactionHandlers(t *testing.T) {
	t.Parallel()
	b, err := os.ReadFile(filepath.Join("..", "..", "pig", "hug", "extension.go"))
	if err != nil {
		t.Fatal(err)
	}
	src := string(b)
	for _, want := range []string{"sdk.EventSessionBeforeCompact", "sdk.EventSessionCompact,", "piginbox.BeforeCompactFrom(", "piginbox.RestoreText(", "Why:"} {
		if !strings.Contains(src, want) {
			t.Errorf("extension.go lacks %s", want)
		}
	}
	if strings.Contains(src, `"cancel"`) {
		t.Error(`extension.go returns {"cancel": true}: a compaction must never be cancelled`)
	}
	if n := strings.Count(src, "ctx.SendMessage("); n != 1 {
		t.Fatalf("ctx.SendMessage appears %d times, want 1 (the restore, which holds the notice)", n)
	}
	at := strings.Index(src, "ctx.SendMessage(")
	call := src[at : at+strings.Index(src[at:], "\n")]
	if !strings.Contains(call, "TriggerTurn: sdk.Bool(false)") {
		t.Errorf("the restore must not start a turn: %q", call)
	}
	if h := strings.Index(src, "sdk.EventSessionCompact,"); h < 0 || at < h {
		t.Errorf("the restore is not sent inside the session_compact handler (handler at %d, SendMessage at %d)", h, at)
	}
}
