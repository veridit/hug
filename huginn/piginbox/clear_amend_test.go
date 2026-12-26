package piginbox

import (
	"strconv"
	"strings"
	"testing"
	"unicode/utf8"
)

// q5t0yh, crab's review of e7c3a9437: points 1, 3, 4, 5.

func typedCustomE(id, typ, text string) map[string]any {
	return map[string]any{"id": id, "type": "custom_message", "customType": typ, "content": text}
}

// Point 1: the kept tail is counted by what the 0.4 tokens per character was
// measured on (user and assistant text, tool-call arguments, tool-result
// text), not by the JSON of each message: a thinking signature, the usage
// numbers and an image's base64 are not that text. An image costs a fixed
// imageChars, never its length.
func TestKeptTailCountsTextNotSignaturesOrImages(t *testing.T) {
	t.Parallel()
	signed := map[string]any{"id": "sig1", "type": "message", "message": map[string]any{
		"role": "assistant",
		"content": []any{
			map[string]any{"type": "thinking", "thinking": "short thought", "thinkingSignature": strings.Repeat("S", 50000)},
			map[string]any{"type": "text", "text": "answer"},
		},
		"usage": map[string]any{"input": 1, "output": 2, "cost": map[string]any{"total": 0.5}},
	}}
	big := map[string]any{"id": "img1", "type": "message", "message": map[string]any{"role": "toolResult", "toolName": "read",
		"content": []any{map[string]any{"type": "image", "mimeType": "image/png", "data": strings.Repeat("Q", 600000)}}}}
	tail := append(dialogue("tail", 10, 8000), signed, big) // 80k chars of text
	entries := append(dialogue("old", 5, 10000), tail...)
	if got, text := keptChars([]map[string]any{signed}), len("short thought")+len("answer"); got != text {
		t.Errorf("a signed thinking block counts %d chars, want its text only (%d)", got, text)
	}
	if got := keptChars([]map[string]any{big}); got != imageChars {
		t.Errorf("an image counts %d chars, want the fixed %d", got, imageChars)
	}
	res, out := BeforeCompact(eventOf(t, entries, "tail0u", "", 130000, nil), env(teamEnv), CompactSettings{})
	if res == nil || out.Status != "cleared" {
		t.Fatalf("a tail with a 50k signature and a 600k image: outcome %+v, want cleared", out)
	}
}

// Point 3: the restore message of an earlier compaction is replaced by the new
// one; it must not ride into the summary with its old stage and old next
// command. A hug.recall note stays.
func TestOlderRestoresAreDroppedFromTheSummary(t *testing.T) {
	t.Parallel()
	entries := []map[string]any{
		userE("u1", "ruling one"),
		typedCustomE("m1", "hug.compacted", "OLDRESTORE stage: active next: hug task check X 1"),
		typedCustomE("m2", "hug.recall", "RECALLNOTE stays"),
		asstE("a2", "tail text", ""),
	}
	res, out := BeforeCompact(eventOf(t, entries, "a2", "", 90000, nil), env(teamEnv), CompactSettings{})
	if out.Status != "cleared" {
		t.Fatalf("outcome %+v", out)
	}
	s, _ := compactionOf(t, res)["summary"].(string)
	if strings.Contains(s, "OLDRESTORE") {
		t.Error("an earlier restore is in the summary: each compaction would carry all before it")
	}
	if !strings.Contains(s, "RECALLNOTE stays") || !strings.Contains(s, "ruling one") {
		t.Errorf("summary lost a recall note or a ruling:\n%s", s)
	}
}

// Point 4: counted and cut in runes, never in the middle of a letter; a notes
// tail without a line break says it is cut.
func TestCutsAreInRunes(t *testing.T) {
	t.Parallel()
	if got := cutChars(strings.Repeat("æ", 100), 10, "cmd"); !utf8.ValidString(got) || !strings.HasPrefix(got, strings.Repeat("æ", 10)+"\n") {
		t.Errorf("cutChars = %q, want ten whole letters then the cut line", got)
	}
	emoji := strings.Repeat("😀", 13000) // one line of 13000 runes, 52000 bytes
	b := board{
		doingLs:                   `{"id":"q5t0yh"}` + "\n",
		"task show q5t0yh --json": showJSON("q5t0yh", "T", []string{"a", "b"}, []string{emoji}),
	}
	got := RestoreText(b.read, "panda", "engineer", "", nil)
	if !utf8.ValidString(got) {
		t.Error("the restore holds a letter cut in two")
	}
	if strings.Contains(got, "newest notes, whole") || !strings.Contains(got, "older notes cut") {
		t.Errorf("a notes tail cut inside a line calls itself whole:\n%.400s", got)
	}
	if n := utf8.RuneCountInString(got); n > RestoreMaxChars+200 {
		t.Errorf("restore is %d runes, over %d", n, RestoreMaxChars)
	}
	many := board{doingLs: `{"id":"aaaaaa"}` + "\n" + `{"id":"bbbbbb"}` + "\n" + `{"id":"cccccc"}` + "\n"}
	for _, id := range []string{"aaaaaa", "bbbbbb", "cccccc"} {
		many["task show "+id+" --json"] = showJSON(id, "T", []string{"a", "b"}, []string{"x\n" + strings.Repeat("😀", 11000)})
	}
	got = RestoreText(many.read, "panda", "engineer", "", nil)
	if !utf8.ValidString(got) || !strings.Contains(got, "cut here") || utf8.RuneCountInString(got) > RestoreMaxChars+200 {
		t.Errorf("a restore over the limit: valid %v, %d runes, cut line %v", utf8.ValidString(got), utf8.RuneCountInString(got), strings.Contains(got, "cut here"))
	}
	// The limit counts letters, not bytes: 14000 'æ' (28000 bytes) are under it.
	lim := board{doingLs: `{"id":"aaaaaa"}` + "\n", "task show aaaaaa --json": showJSON("aaaaaa", "T", []string{"a", "b"}, []string{"x\n" + strings.Repeat("æ", 11000)})}
	if got := RestoreText(lim.read, "panda", "engineer", "", nil); strings.Contains(got, "cut here") {
		t.Error("a restore of 11000 letters (22000 bytes) was cut: the limit counted bytes")
	}
}

// Point 5: the summary's first line says how a cleared result is read back.
func TestSummaryNamesHowToReadAClearedResult(t *testing.T) {
	t.Parallel()
	entries := []map[string]any{userE("u1", "hi"), toolE("t1", "bash", "body"), asstE("a2", "tail", "")}
	res, _ := BeforeCompactFrom(eventOf(t, entries, "a2", "EARLIER", 90000, nil), env(teamEnv), CompactSettings{}, "/s/abc.jsonl")
	s, _ := compactionOf(t, res)["summary"].(string)
	first := strings.SplitN(s, "\n", 2)[0]
	for _, want := range []string{"/s/abc.jsonl", "entry id", `"id":"ID"`} {
		if !strings.Contains(first, want) {
			t.Errorf("first line lacks %q: %s", want, first)
		}
	}
	res, _ = BeforeCompact(eventOf(t, entries, "a2", "", 90000, nil), env(teamEnv), CompactSettings{})
	s, _ = compactionOf(t, res)["summary"].(string)
	if first := strings.SplitN(s, "\n", 2)[0]; !strings.Contains(first, "session file") || !strings.Contains(first, "entry id") {
		t.Errorf("with no path known the first line must still say where to look: %s", first)
	}
}

var _ = strconv.Itoa

// crab's last point: the foreman's inbox lists oldest first, so a long one is
// cut at the old end: the newest messages stay.
func TestForemanInboxKeepsTheNewestMessages(t *testing.T) {
	t.Parallel()
	inbox := "OLDEST message\n" + strings.Repeat("filler line\n", 1000) + "NEWEST message"
	b := board{doingLs: "", "task plan": "PLAN FIRST\n" + strings.Repeat("p\n", 5000) + "PLAN LAST", "task requests": "", "msg inbox": inbox, "msg wakes": ""}
	got := RestoreText(b.read, "crab", "foreman", "", nil)
	if !strings.Contains(got, "NEWEST message") || strings.Contains(got, "OLDEST message") || !strings.Contains(got, "read the rest: hug msg inbox") {
		t.Errorf("inbox cut at the wrong end or not marked:\n%.1500s", got)
	}
	if !strings.Contains(got, "PLAN FIRST") || strings.Contains(got, "PLAN LAST") {
		t.Error("the plan must still keep its head")
	}
}
