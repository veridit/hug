package task

import (
	"regexp"
	"strings"
)

// A QuestionPiece is a run of lines of a question that is read as one
// thing (88zt0k): hug tui draws each piece apart, and the dense-block rule
// leaves a code piece alone, so the two read a question the same way.
type QuestionPiece struct {
	Kind  string // "code", "table", "list", "blank" or "line"
	Lines []string
}

var listItem = regexp.MustCompile(`^\s*(?:[-*+]|\d+[.)])\s`)

// IsListItem says l starts a bulleted or numbered list item.
func IsListItem(l string) bool { return listItem.MatchString(l) }

// fenceOf is the marker (``` or ~~~) a line opens or closes a code block
// with, "" for any other line.
func fenceOf(l string) string {
	t := strings.TrimSpace(l)
	for _, f := range []string{"```", "~~~"} {
		if strings.HasPrefix(t, f) {
			return f
		}
	}
	return ""
}

// QuestionPieces splits a question: a fenced block (``` or ~~~, to its
// closing line or the end), a table (lines starting with "|"), a list (its
// items, bulleted or numbered, with the lines indented under each), a blank
// line, and every other line on its own.
func QuestionPieces(text string) []QuestionPiece {
	lines := strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n")
	var out []QuestionPiece
	for i := 0; i < len(lines); i++ {
		l := lines[i]
		j := i
		switch {
		case strings.TrimSpace(l) == "":
			out = append(out, QuestionPiece{"blank", []string{l}})
			continue
		case fenceOf(l) != "":
			f := fenceOf(l)
			for j+1 < len(lines) && fenceOf(lines[j+1]) != f {
				j++
			}
			if j+1 < len(lines) {
				j++ // the closing line
			}
			out = append(out, QuestionPiece{"code", lines[i : j+1]})
		case strings.HasPrefix(strings.TrimSpace(l), "|"):
			for j+1 < len(lines) && strings.HasPrefix(strings.TrimSpace(lines[j+1]), "|") {
				j++
			}
			out = append(out, QuestionPiece{"table", lines[i : j+1]})
		case listItem.MatchString(l):
			for j+1 < len(lines) {
				n := lines[j+1]
				if strings.TrimSpace(n) == "" || fenceOf(n) != "" || !listItem.MatchString(n) && !strings.HasPrefix(n, " ") && !strings.HasPrefix(n, "\t") {
					break
				}
				j++
			}
			out = append(out, QuestionPiece{"list", lines[i : j+1]})
		default:
			out = append(out, QuestionPiece{"line", []string{l}})
		}
		i = j
	}
	return out
}
