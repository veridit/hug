package task

import (
	"fmt"
	"math/rand"
	"os"
	"strconv"
	"strings"
	"testing"
)

// checkWord is the check's own word, also after hug task promote wrapped its text.
func checkWord(text string) string {
	if i := strings.Index(text, " is done ("); i > 0 {
		text = strings.TrimSuffix(text[i+len(" is done ("):], ")")
	}
	return strings.Fields(strings.Trim(text, "~"))[0]
}

// Random moves, ticks, strikes, promotes, additions and questions on two sides: after the merge every check is there
// once, each tick and strike sits on its own check, and each question asks about the check it was asked about.
// fuzzSeeds is 250; HUG_FUZZ_SEEDS=5000 runs more, once, locally.
func fuzzSeeds() int64 {
	if n, e := strconv.Atoi(os.Getenv("HUG_FUZZ_SEEDS")); e == nil && n > 0 {
		return int64(n)
	}
	return 250
}

func fuzzChecks(t *testing.T, promote bool) {
	words := []string{"alpha", "bravo", "charlie", "delta", "echo"}
	fails := 0
	for seed := int64(0); seed < fuzzSeeds() && fails < 6; seed++ {
		r := rand.New(rand.NewSource(seed))
		s, id := moveStore(t, words...)
		path, base := crabFile(t, s, id)
		var log []string
		ticked, struck, asked := map[string]bool{}, map[string]bool{}, map[string]string{}
		promoted := map[string]bool{} // ticked here and promoted there is one value on two sides: the board wins, the rest is a note
		all := map[string]bool{}
		for _, w := range words {
			all[w] = true
		}
		side := func(name string) string {
			if e := os.WriteFile(path, []byte(base), 0o644); e != nil {
				t.Fatal(e)
			}
			for i := 0; i < 1+r.Intn(3); i++ {
				tk, _ := readTask(t, s, id)
				n := 1 + r.Intn(len(tk.Acceptance))
				w := checkWord(tk.Acceptance[n-1].Text)
				switch op := r.Intn(7); {
				case op <= 2:
					to := 1 + r.Intn(len(tk.Acceptance))
					if _, e := s.MoveCheck(id, n, to, w); e != nil {
						t.Fatal(e)
					}
					log = append(log, fmt.Sprintf("%s move %s %d->%d", name, w, n, to))
				case op == 3:
					if _, e := s.Check(id, n); e == nil {
						ticked[w] = true
						log = append(log, name+" tick "+w)
					}
				case op == 4 && promote:
					if _, e := s.Promote(id, n); e == nil {
						promoted[w] = true
						log = append(log, name+" promote "+w)
					}
				case op == 4:
					if _, e := s.Strike(id, n, "not needed here", "crab", false); e == nil {
						struck[w] = true
						log = append(log, name+" strike "+w)
					}
				case op == 5:
					nw := fmt.Sprintf("new%s%d", name, i)
					if _, e := s.SetText(id, nil, []string{nw}); e != nil {
						t.Fatal(e)
					}
					all[nw] = true
					log = append(log, name+" add "+nw)
				default:
					q := fmt.Sprintf("Q%s%d about %s?", name, i, w)
					if _, e := s.Ask(id, Question{What: q, For: "jhf", Check: n}, "crab"); e == nil {
						asked[q] = w
						log = append(log, name+" ask "+w)
					}
				}
			}
			_, raw := crabFile(t, s, id)
			return raw
		}
		ours, theirs := side("ours"), side("theirs")
		out, _, e := MergeTask(id[:1]+"/"+id+".md", []byte(base), []byte(ours), []byte(theirs), MergeSide{})
		if e != nil {
			t.Fatal(e)
		}
		tk := Parse(id+".md", out).Task
		var bad []string
		seen := map[string]int{}
		for _, a := range tk.Acceptance {
			w := checkWord(a.Text)
			seen[w]++
			if ticked[w] && !struck[w] && !promoted[w] && !a.Checked {
				bad = append(bad, "tick lost on "+w)
			}
			if a.Checked && !ticked[w] {
				bad = append(bad, "tick on the wrong check "+w)
			}
			if a.Struck && !struck[w] {
				bad = append(bad, "strike on the wrong check "+w)
			}
		}
		for w := range all {
			if seen[w] != 1 {
				bad = append(bad, fmt.Sprintf("%s is there %d times", w, seen[w]))
			}
		}
		for _, q := range tk.Questions {
			w, ok := asked[q.Text]
			if !ok || !q.Open() {
				continue
			}
			if q.Check < 1 || q.Check > len(tk.Acceptance) || checkWord(tk.Acceptance[q.Check-1].Text) != w {
				bad = append(bad, fmt.Sprintf("%q points at check %d", q.Text, q.Check))
			}
		}
		if len(bad) > 0 {
			fails++
			t.Errorf("seed %d: %s\n  ops: %s\n  got: %s", seed, strings.Join(bad, "; "), strings.Join(log, " | "), texts(tk))
		}
	}
}

func TestMergeFuzzChecks(t *testing.T)        { fuzzChecks(t, false) }
func TestMergeFuzzChecksPromote(t *testing.T) { fuzzChecks(t, true) }
