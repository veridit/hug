package cli

import (
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/veridit/hug/huginn/internal/task"
)

// DenseLine is the longest line of a question to a person, outside a code
// block (88zt0k): past it the question reads as one grey block on a screen.
const DenseLine = 400

// denseOptions is a line that holds its options inside the sentence: (a)
// before (b), or (1) before (2).
var denseOptions = regexp.MustCompile(`\(a\).*\(b\)|\(1\).*\(2\)`)

// denseLine is the length of the first line of text that is a dense
// block, and whether it holds options inline; 0 when none is. Lines in a
// code block (``` or ~~~) are code and never dense.
func denseLine(text string) (n int, options bool) {
	for _, p := range task.QuestionPieces(text) {
		if p.Kind == "code" {
			continue
		}
		for _, l := range p.Lines {
			c := utf8.RuneCountInString(l)
			if c > DenseLine {
				return c, false
			}
			if c > DenseLine/2 && denseOptions.MatchString(l) {
				return c, true
			}
		}
	}
	return 0, false
}

// questionLayout is the example a refusal prints: the form that reads at a
// glance. Pasted whole, it is a question hug takes.
const questionLayout = "The question, in one sentence?\n\nThe example, in a code block:\n\n```\nwhat to look at\n```\n\n- **(a)** the first option\n- **(b)** the second option\n\nI recommend **(a)**: why.\n"

// denseQuestion refuses a question to a person that is one dense block:
// nothing is written, the text shows the layout, and the last line is the
// command that takes it (88zt0k). cmd is "ask" or "design", flag "--to" or
// "--for". A question to anyone who is not on the board's people is an
// agent's and is never refused.
func (s *session) denseQuestion(cmd, id, flag, to, text string, keep []string) error {
	people, _ := task.People(s.r.Dir)
	p, ok := task.PersonMatch(people, to)
	if !ok {
		return nil
	}
	n, options := denseLine(text)
	if n == 0 {
		return nil
	}
	what := "a line of " + strconv.Itoa(n) + " characters (the limit is " + strconv.Itoa(DenseLine) + ")"
	if options {
		what = "a line of " + strconv.Itoa(n) + " characters with its options (a) (b) inside the sentence"
	}
	opens := "hug task " + cmd + " " + id + " " + flag + " " + p.Short + " " + strings.Join(append(keep, "- <<'Q'"), " ")
	return &UsageError{
		Problem: "hug task " + cmd + ": that question to " + p.Short + " is one dense block: " + what + ". Nothing was saved. Lay it out: the question in one sentence, the example in a code block, one option per line, the recommendation last:",
		Under:   append(append([]string{"", opens}, strings.Split(strings.TrimRight(questionLayout, "\n"), "\n")...), "Q", ""),
		Fix:     "lay it out as above and ask with: " + opens,
	}
}

// keptFlags are the flags the asker gave besides the text, as the opening
// command of the fix must repeat them: the question stays on its check, its
// picture, its day (88zt0k). names are the ones the command takes.
func keptFlags(f flags, names ...string) []string {
	var out []string
	for _, n := range names {
		if !f.has(n) {
			continue
		}
		v := f.get(n)
		switch n {
		case "top":
			out = append(out, "--top")
		default:
			out = append(out, "--"+n, shellWord(v))
		}
	}
	return out
}

var plainWord = regexp.MustCompile(`^[A-Za-z0-9_./:@%+=,-]+$`)

// shellWord is v as one shell word: bare when it needs no quoting, else in
// single quotes.
func shellWord(v string) string {
	if plainWord.MatchString(v) {
		return v
	}
	return "'" + strings.ReplaceAll(v, "'", `'\''`) + "'"
}
