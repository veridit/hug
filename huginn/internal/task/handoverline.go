package task

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
)

// 9er4ew: a handover leaves one History line, "STAMP handover by NAME"; the
// start of a foreman that was shown it leaves "STAMP handover read by NAME".
// A note carries neither author nor time, History does.

// NoteHandover is Note that also leaves the History line "handover by BY".
func (s *Store) NoteHandover(ref, text, by string) (Result, error) {
	d, _, e := s.load(ref)
	if e != nil {
		return Result{}, e
	}
	d.Note(text)
	d.History(stamp() + " handover by " + strings.TrimSpace(by))
	return s.finish(d, true)
}

// MarkHandoverRead leaves the History line "handover read by BY".
func (s *Store) MarkHandoverRead(ref, by string) (Result, error) {
	d, _, e := s.load(ref)
	if e != nil {
		return Result{}, e
	}
	d.History(stamp() + " handover read by " + strings.TrimSpace(by))
	return s.finish(d, true)
}

var handoverMark = lazy(`^- (\d{4}-\d\d-\d\dT\d\d:\d\d) handover (read )?by (\S+)\s*$`)

// UnreadHandover is the task holding the newest "handover by" line of
// coordinator, over the tasks of root in any state, when no "handover read by"
// line (anyone's, on any task) is stamped at or after it. A handover without
// the line (written before 9er4ew) is not found.
func UnreadHandover(root, coordinator string) (id string, ok bool, err error) {
	var handed, read string // newest stamps; they compare as text
	err = filepath.WalkDir(root, func(path string, d os.DirEntry, e error) error {
		if e != nil {
			return e
		}
		if d.IsDir() {
			if strings.HasPrefix(d.Name(), ".") && path != root {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(path, ".md") || d.Type()&os.ModeSymlink != 0 {
			return nil
		}
		b, e := os.ReadFile(path)
		if e != nil || !bytes.Contains(b, []byte(" handover ")) {
			return e
		}
		doc := Parse(path, b)
		for _, l := range doc.historyLines() {
			m := handoverMark().FindStringSubmatch(strings.TrimRight(l, "\r\n"))
			switch {
			case m == nil:
			case m[2] != "":
				if m[1] > read {
					read = m[1]
				}
			case strings.EqualFold(m[3], coordinator) && m[1] >= handed:
				handed, id = m[1], doc.Task.ID
			}
		}
		return nil
	})
	if err != nil || handed == "" || read >= handed {
		return "", false, err
	}
	return id, true, nil
}
