package task

import (
	"crypto/sha256"
	"encoding/hex"
	"strings"
)

// The "## Tasks: hug" section hug setup puts into a project's AGENTS.md
// changes from release to release. A project that has not run hug setup since
// keeps an older one, with fewer rules (4gzfyc: seid's agent ignored a
// person's request relayed in command output because its section had no word
// about them). The hook tells such a session once, so it needs to know which
// texts hug has shipped: not what today's text is (a project may edit its
// section, and that is its own business) but which texts are old ones.

// SectionOf is the "## Tasks: hug" section of text, heading included, up to
// the next "## " heading, trimmed. ok is false when there is none.
func SectionOf(text string) (string, bool) {
	text = strings.ReplaceAll(text, "\r\n", "\n")
	i := strings.Index(text, "## Tasks: hug")
	if i < 0 || (i > 0 && text[i-1] != '\n') {
		return "", false
	}
	rest := text[i:]
	if j := strings.Index(rest, "\n## "); j >= 0 {
		rest = rest[:j]
	}
	return strings.TrimSpace(rest), true
}

// SectionHash is the hash of a section as ShippedSectionHashes holds them:
// line endings LF, no trailing space on a line, no blank edges.
func SectionHash(section string) string {
	lines := strings.Split(strings.ReplaceAll(section, "\r\n", "\n"), "\n")
	for i, l := range lines {
		lines[i] = strings.TrimRight(l, " \t")
	}
	sum := sha256.Sum256([]byte(strings.TrimSpace(strings.Join(lines, "\n"))))
	return hex.EncodeToString(sum[:])
}

// OlderSection says whether section is a text an earlier hug shipped and
// today's is not: the project has not run hug setup since. A section equal to
// today's, or one the project edited, is not older.
func OlderSection(section string) bool {
	h := SectionHash(section)
	n := len(ShippedSectionHashes)
	for i, s := range ShippedSectionHashes {
		if s == h {
			return i != n-1 && h != ShippedSectionHashes[n-1]
		}
	}
	return false
}
