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

var handoverMark = lazy(`^- (\d{4}-\d\d-\d\dT\d\d:\d\d(?:Z|[+-]\d\d:\d\d)?) handover (read )?by (\S+)\s*$`)

// UnreadHandover is the task holding the newest "handover by" line of
// coordinator, over the tasks of root in any state, when nothing has shown it.
// Stamps have minutes, so the order of lines decides where it can: on the
// handover's own task a read line after it shows it, one before it (even with
// an equal stamp) does not; a read line on another task shows it only when
// stamped later. An equal stamp counts as unread: shown twice is harmless,
// never shown is not. A handover without the line (written before 9er4ew) is
// not found.
func UnreadHandover(root, coordinator string) (id string, ok bool, err error) {
	type seen struct {
		id       string
		handed   string // stamp of the file's last handover line, "" none
		readLate bool   // a read line follows that line in the file
		read     string // newest read stamp in the file
	}
	var files []seen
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
		f := seen{id: doc.Task.ID}
		for _, l := range doc.historyLines() {
			m := handoverMark().FindStringSubmatch(strings.TrimRight(l, "\r\n"))
			if m != nil {
				m[1] = NormStamp(m[1])
			}
			switch {
			case m == nil:
			case m[2] != "":
				f.readLate = true
				if m[1] > f.read {
					f.read = m[1]
				}
			case strings.EqualFold(m[3], coordinator):
				f.handed, f.readLate = m[1], false
			}
		}
		files = append(files, f)
		return nil
	})
	if err != nil {
		return "", false, err
	}
	newest := ""
	for _, f := range files {
		if f.handed > newest {
			newest = f.handed
		}
	}
	if newest == "" {
		return "", false, nil
	}
	for _, f := range files {
		if f.handed != newest || f.readLate {
			continue
		}
		shown := false
		for _, o := range files {
			if o.id != f.id && o.read > newest {
				shown = true
			}
		}
		if !shown {
			return f.id, true, nil
		}
	}
	return "", false, nil
}
