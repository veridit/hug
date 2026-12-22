package cli

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
	"testing"
	"time"
)

var questionHeads = regexp.MustCompile(`(?m)^- \S+ question \d+ by `)

// askedIDs is ls --asked as "ID#N" in the order it lists them, with each
// row's text and time.
func askedIDs(t *testing.T, a *App) (order []string, rows map[string]map[string]any) {
	t.Helper()
	code, out, serr := runJSON(a, "ls", "--asked", "--json")
	var r struct {
		Asked []map[string]any `json:"asked"`
	}
	if e := json.Unmarshal([]byte(out), &r); e != nil || code != 0 {
		t.Fatalf("ls --asked --json: exit %d %v\n%s\n%s", code, e, out, serr)
	}
	rows = map[string]map[string]any{}
	for _, q := range r.Asked {
		k := fmt.Sprintf("%s#%d", q["id"], int(q["n"].(float64)))
		order = append(order, k)
		rows[k] = q
	}
	return order, rows
}

func askOrder(t *testing.T, a *App, args ...string) {
	t.Helper()
	code, out := runText(a, append([]string{"ask", "order", "--to", "jhf"}, args...)...)
	if code != 0 {
		t.Errorf("ask order %v: exit %d\n%s", args, code, out)
	}
}

// s789h7 check 1: three open questions put in an order list in that order
// in ls --asked; their texts, times and numbers are unchanged and no
// question is added.
func TestAskOrderPutsQuestionsInTheAgentsOrder(t *testing.T) {
	a, ids := askedFixture(t)
	A, B := ids["A"], ids["B"]
	before, rowsBefore := askedIDs(t, a)
	if want := []string{B + "#1", A + "#1", A + "#2"}; strings.Join(before, " ") != strings.Join(want, " ") {
		t.Fatalf("oldest first before any order: %v, want %v", before, want)
	}
	askOrder(t, a, A+"#2", B+"#1", A+"#1")
	after, rowsAfter := askedIDs(t, a)
	if want := []string{A + "#2", B + "#1", A + "#1"}; strings.Join(after, " ") != strings.Join(want, " ") {
		t.Fatalf("ls --asked after the order: %v, want %v", after, want)
	}
	for k, q := range rowsBefore {
		n := rowsAfter[k]
		if n == nil || n["question"] != q["question"] || n["at"] != q["at"] || n["since"] != q["since"] || n["by"] != q["by"] {
			t.Errorf("%s changed: before %v, after %v", k, q, n)
		}
	}
	if len(rowsAfter) != 3 {
		t.Errorf("%d questions after the order, want the same 3", len(rowsAfter))
	}
	// No question was written: the task files hold the same number of heads.
	for _, id := range []string{A, B} {
		if n := len(questionHeads.FindAllString(taskFile(t, a, id), -1)); n != map[string]int{A: 2, B: 1}[id] {
			t.Errorf("task %s file holds %d question heads after the order", id, n)
		}
	}
}

// s789h7 check 3: a new question is placed as it is asked (--top), and a
// task's own questions follow the order.
func TestAskTopPlacesTheNewQuestionFirst(t *testing.T) {
	a, ids := askedFixture(t)
	A, B := ids["A"], ids["B"]
	pinClock(t, time.Date(2026, 1, 5, 9, 30, 0, 0, time.Local))
	execute(t, a, "ask", B, "--to", "jhf", "--top", "Quick: may B skip the lint?", "--as", "piglet")
	got, _ := askedIDs(t, a)
	if want := []string{B + "#2", B + "#1", A + "#1", A + "#2"}; strings.Join(got, " ") != strings.Join(want, " ") {
		t.Fatalf("--top: %v, want %v", got, want)
	}
	execute(t, a, "ask", A, "--to", "jhf", "Last, as asked, with no --top?", "--as", "nautilus")
	got, _ = askedIDs(t, a)
	if got[len(got)-1] != A+"#3" || got[0] != B+"#2" {
		t.Fatalf("a question asked without --top is not last, or the top one moved: %v", got)
	}
	askOrder(t, a, A+"#3", A+"#1")
	got, _ = askedIDs(t, a)
	if want := []string{B + "#2", B + "#1", A + "#3", A + "#2", A + "#1"}; strings.Join(got, " ") != strings.Join(want, " ") {
		t.Fatalf("A's questions follow the order: %v, want %v", got, want)
	}
}

// s789h7 check 7 (crab ruling 1): ordering some questions moves only
// those, within the places they held; others stay put, a new one is last,
// answering one keeps the order of the rest.
func TestAskOrderMovesOnlyTheNamedQuestions(t *testing.T) {
	a, ids := askedFixture(t)
	A, B := ids["A"], ids["B"]
	// Places now: B#1, A#1, A#2. Naming B#1 and A#2 swaps those two places;
	// A#1, nobody named, keeps the middle.
	askOrder(t, a, A+"#2", B+"#1")
	got, _ := askedIDs(t, a)
	if want := []string{A + "#2", A + "#1", B + "#1"}; strings.Join(got, " ") != strings.Join(want, " ") {
		t.Fatalf("after naming A#2 B#1: %v, want %v", got, want)
	}
	pinClock(t, time.Date(2026, 1, 5, 9, 30, 0, 0, time.Local))
	execute(t, a, "ask", ids["D"], "--to", "jhf", "A newer one, from piglet?", "--as", "piglet")
	got, _ = askedIDs(t, a)
	if want := []string{A + "#2", A + "#1", B + "#1", ids["D"] + "#2"}; strings.Join(got, " ") != strings.Join(want, " ") {
		t.Fatalf("a new question comes last: %v, want %v", got, want)
	}
	execute(t, a, "answer", A, "1", "yes", "--as", "jhf")
	got, _ = askedIDs(t, a)
	if want := []string{A + "#2", B + "#1", ids["D"] + "#2"}; strings.Join(got, " ") != strings.Join(want, " ") {
		t.Fatalf("answering one keeps the order of the rest: %v, want %v", got, want)
	}
	// A question to someone else, or one already answered, is refused.
	if code, out := runText(a, "ask", "order", "--to", "jhf", B+"#1", B+"#1"); code == 0 || !strings.Contains(out, "named twice") || !strings.Contains(out, "fix:") {
		t.Errorf("ask order naming B#1 twice: exit %d, want a refusal with a fix:\n%s", code, out)
	}
	// Putting them back in their own places leaves no place written.
	askOrder(t, a, B+"#1", A+"#2")
	if f := taskFile(t, a, B) + taskFile(t, a, A); strings.Contains(f, "place ") {
		t.Errorf("questions back in their own places still carry a place part:\n%s", f)
	}
	for _, bad := range []string{ids["C"] + "#1", A + "#1", ids["D"] + "#1"} {
		if code, out := runText(a, "ask", "order", "--to", "jhf", bad, B+"#1"); code == 0 || !strings.Contains(out, "fix:") {
			t.Errorf("ask order naming %s: exit %d, want a refusal with a fix:\n%s", bad, code, out)
		}
	}
}

// s789h7 ruling 2: agents ask in bursts and a stamp is a minute, so the
// order holds for questions asked in the same minute: ties go by task id,
// then number, and an order among them sticks.
func TestAskOrderHoldsWithinOneMinute(t *testing.T) {
	a := app(t)
	a.Env["HUG_USER"] = "jhf"
	execute(t, a, "init")
	var ids []string
	for _, n := range []string{"X", "Y", "Z"} {
		ids = append(ids, execute(t, a, "new", "Task "+n, "--goal", "g", "--purpose", "p", "--principle", "q", "--accept", "c")["task"].(Reply)["id"].(string))
	}
	pinClock(t, time.Date(2026, 1, 5, 9, 30, 0, 0, time.Local))
	for _, id := range []string{ids[2], ids[0], ids[1]} {
		execute(t, a, "ask", id, "--to", "jhf", "Same minute?", "--as", "piglet")
	}
	sorted := append([]string(nil), ids...)
	for i := range sorted {
		sorted[i] += "#1"
	}
	got, _ := askedIDs(t, a)
	for i := range got {
		for j := i + 1; j < len(got); j++ {
			if got[i] > got[j] {
				t.Fatalf("a tie in the minute is not by task id: %v", got)
			}
		}
	}
	want := []string{got[2], got[0], got[1]}
	askOrder(t, a, want...)
	if again, _ := askedIDs(t, a); strings.Join(again, " ") != strings.Join(want, " ") {
		t.Fatalf("an order inside one minute did not hold: %v, want %v", again, want)
	}
}
