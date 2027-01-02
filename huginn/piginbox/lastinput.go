package piginbox

import (
	"bufio"
	"bytes"
	"encoding/json"
	"io"
	"os"
	"regexp"
	"strings"
)

// InputEntry is the customType of the session entry that keeps what the
// person typed last (j32bq9): pig's session file marks no source on a user
// message, so a typed text and a "hug msg from ..." look alike there. hug
// writes its own entry when the person sends something, and reads the last
// one back after a reload, a restart or a compaction. What was typed before
// this entry existed is not in the file as typed text and is not shown.
const InputEntry = "hug.lastinput"

// lastInputMax is the most of a typed text that is kept.
const lastInputMax = 1000

// LiveRoles reads `hug team ls` ("engineer  2 live: badger, sheep") and gives
// each live member's role.
func LiveRoles(out []byte) map[string]string {
	roles := map[string]string{}
	for _, line := range strings.Split(string(out), "\n") {
		head, list, ok := strings.Cut(line, " live: ")
		if !ok {
			continue
		}
		fields := strings.Fields(head)
		if len(fields) == 0 {
			continue
		}
		for _, n := range strings.Split(list, ",") {
			if n = strings.TrimSpace(n); n != "" {
				roles[n] = fields[0]
			}
		}
	}
	return roles
}

// MarkSelf puts style on the row that starts with this session's bar and on
// no other.
func MarkSelf(lines []string, style func(string) string) []string {
	out := make([]string, len(lines))
	for i, l := range lines {
		out[i] = l
		if strings.HasPrefix(l, selfBar) {
			out[i] = style(l)
		}
	}
	return out
}

// picturePath is the path of a pasted picture: pig puts it at the start of
// what the person sends ("/var/folders/.../pi-clipboard-ab12.png").
var picturePath = regexp.MustCompile(`(?i)(^|\s)(?:~|\.)?/\S*\.(?:png|jpe?g|gif|webp|bmp|heic)`)

// TypedInput is what the person typed, as the panel shows it, "" when the
// message is not his words: one an extension sent (hug's inbox), a slash
// command ("/team-panel", "/model x": a first word with no second "/"), or
// nothing. A picture's path becomes "[picture]", so that his words fill the
// line; the white space is one space.
func TypedInput(source, text string) string {
	if source == "extension" {
		return ""
	}
	first, _, _ := strings.Cut(strings.TrimSpace(text), " ")
	first, _, _ = strings.Cut(first, "\n")
	if strings.HasPrefix(first, "/") && !strings.Contains(first[1:], "/") && !picturePath.MatchString(first) {
		return ""
	}
	text = picturePath.ReplaceAllString(text, "${1}[picture]")
	text = Clean(text)
	if r := []rune(text); len(r) > lastInputMax {
		text = string(r[:lastInputMax])
	}
	return text
}

// LastInputLines is the panel's last row: "you: " and the person's last
// words, cut with "…". Two lines when the window is 40 rows high or more and
// the text needs them, else one. None for no text.
func LastInputLines(text string, width, height int) []string {
	text = Clean(text)
	if text == "" {
		return nil
	}
	const head = "you: "
	room := max(width-Cells(head), 1)
	if Cells(text) <= room {
		return []string{head + text}
	}
	if height < 40 {
		return []string{head + Truncate(text, room)}
	}
	// the first line breaks at the last space that fits, the second is cut
	n, cells, space := 0, 0, -1
	runes := []rune(text)
	for n < len(runes) && cells+runeCells(runes[n]) <= room {
		cells += runeCells(runes[n])
		if runes[n] == ' ' {
			space = n
		}
		n++
	}
	if space > 0 && n < len(runes) && runes[n] != ' ' {
		n = space
	}
	rest := strings.TrimSpace(string(runes[n:]))
	return []string{head + strings.TrimSpace(string(runes[:n])), strings.Repeat(" ", Cells(head)) + Truncate(rest, room)}
}

// PanelRowsWithInput is PanelRows with the person's last words above the
// rule (height is the window's, 0 when unknown).
func PanelRowsWithInput(rows []Row, self, role string, width, height int, input string) []string {
	out := PanelRows(rows, self, role, width)
	extra := LastInputLines(input, width, height)
	if len(extra) == 0 || len(out) == 0 {
		return out
	}
	rule := out[len(out)-1]
	return append(append(out[:len(out)-1:len(out)-1], extra...), rule)
}

// LastInputFromSession reads the text of the last hug.lastinput entry of a
// session file, "" when there is none or the file cannot be read. Lines of
// any length are skipped without holding them.
func LastInputFromSession(path string) string {
	f, err := os.Open(path)
	if err != nil {
		return ""
	}
	defer f.Close()
	r := bufio.NewReaderSize(f, 64*1024)
	mark := []byte(`"customType":"` + InputEntry + `"`)
	last := ""
	for {
		line, more, err := r.ReadLine()
		if len(line) > 0 && bytes.HasPrefix(line, []byte(`{"type":"custom"`)) && !more && bytes.Contains(line, mark) {
			var e struct {
				CustomType string `json:"customType"`
				Data       struct {
					Text string `json:"text"`
				} `json:"data"`
			}
			if json.Unmarshal(line, &e) == nil && e.CustomType == InputEntry {
				last = e.Data.Text
			}
		}
		for more && err == nil { // the rest of a long line
			_, more, err = r.ReadLine()
		}
		if err == io.EOF || err != nil {
			return last
		}
	}
}
