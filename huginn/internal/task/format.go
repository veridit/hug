package task

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// Format is the newest task format this hug writes (mmfw71). hug.toml says
// format = N: the newest format any hug has written the board in. Layout
// moves files (hug upgrade does it); Format is what a task file may
// contain, and rises with any change an older hug would misread or drop
// (a front-matter key, a section). A hug whose Format is lower than the
// board's writes nothing to it; a board below this hug's Format is raised
// by the first write. TestFormatFingerprintGate fails when what task files
// may contain changes without a bump here. A board without the key is
// format 0.
const Format = 1

// formatFingerprint is what TestFormatFingerprintGate computes at Format.
const formatFingerprint = "7da97bdb8e88a875"

const kindFormatNewer = "this board's task format is newer than this hug"

// FormatOf reads the format from hug.toml's text ("" is 0).
func FormatOf(text string) (int, error) {
	section := ""
	for _, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "[") {
			section = line
			continue
		}
		key, value, ok := strings.Cut(line, "=")
		if section != "" || !ok || strings.TrimSpace(key) != "format" {
			continue
		}
		n, e := strconv.Atoi(scalar(value))
		if e != nil || n < 0 {
			return 0, &Error{Kind: "invalid", Field: "format", Value: strings.TrimSpace(value),
				Fix: fmt.Sprintf("set format = %d in %s on the task branch, or brew upgrade veridit/tap/hug if a newer hug wrote it", Format, ConfigName)}
		}
		return n, nil
	}
	return 0, nil
}

// WithFormat returns hug.toml text with the top-level format set to n.
func WithFormat(text string, n int) string { return withKey(text, "format", n) }

// boardConfig finds the hug.toml of the board a task file at path belongs
// to: the nearest one up to three folders above it (C/ID.md in the board).
func boardConfig(path string) (string, bool) {
	dir := filepath.Dir(path)
	for range 3 {
		c := filepath.Join(dir, ConfigName)
		if st, e := os.Stat(c); e == nil && !st.IsDir() {
			return c, true
		}
		dir = filepath.Dir(dir)
	}
	return "", false
}

// guardFormat runs before a write to path: a board in a newer format is
// refused; one in an older format is raised, so it is written once.
func guardFormat(path string) error {
	if filepath.Base(path) == ConfigName || !strings.HasSuffix(path, ".md") {
		return nil
	}
	config, ok := boardConfig(path)
	if !ok {
		return nil
	}
	b, e := os.ReadFile(config)
	if e != nil {
		return nil // unreadable: not this write's business
	}
	n, e := FormatOf(string(b))
	if e != nil {
		return e
	}
	switch {
	case n > Format:
		return &Error{Kind: kindFormatNewer,
			Value: fmt.Sprintf("the board has format %d (%s), this hug writes format %d; it writes nothing to it", n, ConfigName, Format),
			Fix:   "brew upgrade veridit/tap/hug, then R in hug tui"}
	case n < Format:
		return AtomicWrite(config, []byte(WithFormat(string(b), Format)))
	}
	return nil
}
