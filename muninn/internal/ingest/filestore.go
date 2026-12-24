package ingest

import (
	"bytes"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strings"

	"github.com/veridit/hug/internal/flock"
	"github.com/veridit/hug/internal/sharefile"
	"github.com/veridit/hug/muninn/internal/shortid"
)

// FileStore keeps one memory per file: Root/<2 chars of shortid.Full(ID)>/<ID>.md
// (fr2205). The folder is a hash of the ID, so a memory never moves when it
// is edited. Not wired to any caller yet.
//
// A file is "---\n", a JSON object with one field per line (every field but
// content), "\n---\n", then the content verbatim: no newline is added or
// removed, so CRLF, a missing final newline and "---" lines in the content
// survive. The first "\n}\n---\n" ends the front matter: no JSON line holds a
// newline, so no content can move it.
type FileStore struct{ Root string }

// beforeRename runs inside Write, after the temp file is written and before
// the rename; tests stop a writer there.
var beforeRename = func(string) {}

var idPattern = regexp.MustCompile(`^[A-Za-z0-9_-]+$`)

// Path is where the memory with this id lives. An id outside [A-Za-z0-9_-]+ is refused.
func (s FileStore) Path(id string) (string, error) {
	if !idPattern.MatchString(id) {
		return "", fmt.Errorf("memory id %q is not [A-Za-z0-9_-]+ and cannot be a file name\nfix: hug mem remember makes ids itself; do not edit ids by hand", id)
	}
	return filepath.Join(s.Root, shortid.Full(id)[:2], id+".md"), nil
}

// knownKeys are the JSON keys of NativeMemory; any other key in a file is
// kept as written by a hug that knows more.
var knownKeys = func() map[string]bool {
	out := map[string]bool{}
	t := reflect.TypeOf(NativeMemory{})
	for i := 0; i < t.NumField(); i++ {
		name := strings.Split(t.Field(i).Tag.Get("json"), ",")[0]
		if name != "" && name != "-" {
			out[name] = true
		}
	}
	return out
}()

type field struct {
	key string
	raw json.RawMessage
}

// orderedFields splits a JSON object into its fields in order.
func orderedFields(b []byte) ([]field, error) {
	dec := json.NewDecoder(bytes.NewReader(b))
	if tok, err := dec.Token(); err != nil || tok != json.Delim('{') {
		return nil, errors.New("front matter is not a JSON object")
	}
	var out []field
	for dec.More() {
		tok, err := dec.Token()
		if err != nil {
			return nil, err
		}
		var raw json.RawMessage
		if err := dec.Decode(&raw); err != nil {
			return nil, err
		}
		out = append(out, field{tok.(string), raw})
	}
	return out, nil
}

const fence = "\n}\n---\n"

// parseFile returns the memory in b and the fields this version does not know.
func parseFile(b []byte) (NativeMemory, []field, error) {
	const open = "---\n{\n"
	var m NativeMemory
	if !bytes.HasPrefix(b, []byte(open)) {
		return m, nil, errors.New("not a memory file: it does not start with ---")
	}
	end := bytes.Index(b, []byte(fence))
	if end < 0 {
		return m, nil, errors.New("not a memory file: front matter is not closed by ---")
	}
	head := b[len("---\n") : end+len("\n}")]
	if err := json.Unmarshal(head, &m); err != nil {
		return m, nil, err
	}
	fields, err := orderedFields(head)
	if err != nil {
		return m, nil, err
	}
	var extra []field
	for _, f := range fields {
		if !knownKeys[f.key] {
			extra = append(extra, f)
		}
	}
	m.Content = string(b[end+len(fence):])
	return m, extra, nil
}

func encodeFile(m NativeMemory, extra []field) ([]byte, error) {
	raw, err := json.Marshal(m)
	if err != nil {
		return nil, err
	}
	fields, err := orderedFields(raw)
	if err != nil {
		return nil, err
	}
	var buf bytes.Buffer
	buf.WriteString("---\n{\n")
	first := true
	emit := func(f field) error {
		var c bytes.Buffer
		if err := json.Compact(&c, f.raw); err != nil {
			return err
		}
		k, _ := json.Marshal(f.key)
		if !first {
			buf.WriteString(",\n")
		}
		first = false
		fmt.Fprintf(&buf, "  %s: %s", k, c.Bytes())
		return nil
	}
	for _, f := range fields {
		if f.key == "content" {
			continue
		}
		if err := emit(f); err != nil {
			return nil, err
		}
	}
	for _, f := range extra {
		if err := emit(f); err != nil {
			return nil, err
		}
	}
	buf.WriteString(fence)
	buf.WriteString(m.Content)
	return buf.Bytes(), nil
}

// Write stores m atomically (temp file in the folder, then rename). Fields an
// older or newer hug wrote that this one does not know survive a rewrite.
func (s FileStore) Write(m NativeMemory) error {
	p, err := s.Path(m.ID)
	if err != nil {
		return err
	}
	var extra []field
	if old, err := sharefile.ReadFile(p); err == nil {
		if _, extra, err = parseFile(old); err != nil {
			return fmt.Errorf("%s: %w", p, err)
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}
	b, err := encodeFile(m, extra)
	if err != nil {
		return err
	}
	dir := filepath.Dir(p)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	var salt [6]byte
	_, _ = rand.Read(salt[:])
	tmp := filepath.Join(dir, ".tmp-"+hex.EncodeToString(salt[:]))
	if err := os.WriteFile(tmp, b, 0o600); err != nil {
		return err
	}
	beforeRename(m.ID)
	if err := sharefile.Rename(tmp, p); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	return nil
}

// Read returns the memory with this id; a missing one is os.ErrNotExist.
func (s FileStore) Read(id string) (NativeMemory, error) {
	p, err := s.Path(id)
	if err != nil {
		return NativeMemory{}, err
	}
	b, err := sharefile.ReadFile(p)
	if err != nil {
		return NativeMemory{}, err
	}
	m, _, err := parseFile(b)
	if err != nil {
		return NativeMemory{}, fmt.Errorf("%s: %w", p, err)
	}
	return m, nil
}

// ReadMemoryFile reads one memory file by its path (the index names its
// sources by path).
func ReadMemoryFile(path string) (NativeMemory, error) {
	b, err := sharefile.ReadFile(path)
	if err != nil {
		return NativeMemory{}, err
	}
	m, _, err := parseFile(b)
	if err != nil {
		return NativeMemory{}, fmt.Errorf("%s: %w", path, err)
	}
	return m, nil
}

// List reads every memory file (migration, export and repair only: it is
// slow). A damaged file is skipped, not an error; Scan names them.
func (s FileStore) List() ([]NativeMemory, error) {
	mems, _, err := s.Scan()
	return mems, err
}

// Scan is List that also returns the paths of the files it could not read or
// parse: one damaged file does not hide the memories after it.
func (s FileStore) Scan() (mems []NativeMemory, damaged []string, err error) {
	dirs, err := os.ReadDir(s.Root)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil, nil
	}
	if err != nil {
		return nil, nil, err
	}
	for _, d := range dirs {
		if !d.IsDir() || len(d.Name()) != 2 {
			continue // .locks, _retired, _conflicts, _stale-*
		}
		files, err := os.ReadDir(filepath.Join(s.Root, d.Name()))
		if err != nil {
			return nil, nil, err
		}
		for _, f := range files {
			if !strings.HasSuffix(f.Name(), ".md") {
				continue // .tmp-*
			}
			m, err := s.Read(strings.TrimSuffix(f.Name(), ".md"))
			if err != nil {
				damaged = append(damaged, filepath.Join(s.Root, d.Name(), f.Name()))
				continue
			}
			mems = append(mems, m)
		}
	}
	return mems, damaged, nil
}

func (s FileStore) journal() string { return filepath.Join(s.Root, ".changes") }

// AppendJournal records changed ids in Root/.changes, one line each, O_APPEND,
// no lock. Line 1 is "gen <id>"; the file is never truncated.
func (s FileStore) AppendJournal(ids ...string) error {
	var line strings.Builder
	for _, id := range ids {
		if !idPattern.MatchString(id) {
			return fmt.Errorf("journal: id %q is not [A-Za-z0-9_-]+", id)
		}
		line.WriteString(id + "\n")
	}
	if err := os.MkdirAll(s.Root, 0o700); err != nil {
		return err
	}
	if _, err := os.Stat(s.journal()); errors.Is(err, os.ErrNotExist) {
		// Create it with its generation already in it: link a finished file,
		// so no reader sees an empty journal and a racing creator loses cleanly.
		var g [8]byte
		_, _ = rand.Read(g[:])
		tmp := filepath.Join(s.Root, ".changes.new-"+hex.EncodeToString(g[:4]))
		if err := os.WriteFile(tmp, []byte("gen "+hex.EncodeToString(g[:])+"\n"), 0o600); err != nil {
			return err
		}
		lerr := os.Link(tmp, s.journal())
		_ = os.Remove(tmp)
		if lerr != nil && !errors.Is(lerr, os.ErrExist) {
			return lerr
		}
	}
	f, err := os.OpenFile(s.journal(), os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	_, werr := f.WriteString(line.String()) // one write: lines of two writers never mix
	if cerr := f.Close(); werr == nil {
		werr = cerr
	}
	return werr
}

// JournalState is the journal's generation and size (its first line and a
// stat): what an index compares with what it consumed. A missing journal is
// generation "" and size 0.
func (s FileStore) JournalState() (gen string, size int64, err error) {
	f, err := os.Open(s.journal())
	if errors.Is(err, os.ErrNotExist) {
		return "", 0, nil
	}
	if err != nil {
		return "", 0, err
	}
	defer f.Close()
	fi, err := f.Stat()
	if err != nil {
		return "", 0, err
	}
	buf := make([]byte, 64)
	n, _ := f.Read(buf)
	line, _, ok := bytes.Cut(buf[:n], []byte("\n"))
	if !ok || !bytes.HasPrefix(line, []byte("gen ")) {
		return "", 0, errors.New(s.journal() + " has no generation line\nfix: hug mem index --full")
	}
	return string(line[4:]), fi.Size(), nil
}

// JournalFrom returns the generation and the ids written after byte offset
// off, and the offset to continue from. A missing journal is generation "".
// Offset 0 starts after the generation line.
func (s FileStore) JournalFrom(off int64) (gen string, ids []string, next int64, err error) {
	b, err := sharefile.ReadFile(s.journal())
	if errors.Is(err, os.ErrNotExist) {
		return "", nil, 0, nil
	}
	if err != nil {
		return "", nil, 0, err
	}
	nl := bytes.IndexByte(b, '\n')
	if nl < 0 || !bytes.HasPrefix(b, []byte("gen ")) {
		return "", nil, 0, errors.New(s.journal() + " has no generation line\nfix: hug mem index --full")
	}
	gen = string(b[4:nl])
	if off < int64(nl+1) {
		off = int64(nl + 1)
	}
	if off > int64(len(b)) {
		return gen, nil, int64(len(b)), nil
	}
	tail := b[off:]
	if i := bytes.LastIndexByte(tail, '\n'); i >= 0 {
		tail = tail[:i+1]
	} else {
		tail = nil
	}
	for _, l := range strings.Split(strings.TrimSuffix(string(tail), "\n"), "\n") {
		if l != "" {
			ids = append(ids, l)
		}
	}
	return gen, ids, off + int64(len(tail)), nil
}

// LockText serializes writers of the same text: keyed by a hash of scope,
// category and text (12 bits of it: 4096 lock files, so two texts can share
// one for some ms). Always taken before LockID.
func (s FileStore) LockText(scope, category, text string) (func(), error) {
	return flock.Acquire(filepath.Join(s.Root, ".locks", s.textLockName(scope, category, text)))
}

func (s FileStore) textLockName(scope, category, text string) string {
	sum := sha256.Sum256([]byte(scope + "\x00" + category + "\x00" + text))
	return fmt.Sprintf("t-%02x%x.lock", sum[0], sum[1]>>4)
}

// LockID serializes read-modify-write of one memory by folder stripe
// (Root/.locks/i-AB.lock). A new memory takes none.
func (s FileStore) LockID(id string) (func(), error) {
	if !idPattern.MatchString(id) {
		return nil, fmt.Errorf("memory id %q is not [A-Za-z0-9_-]+", id)
	}
	return flock.Acquire(filepath.Join(s.Root, ".locks", "i-"+shortid.Full(id)[:2]+".lock"))
}

// WriteJournaled is the one way a writer changes memory files: it journals the
// ids, writes the files, and journals the ids again. A kill anywhere leaves at
// least one line for every file that may differ from what the index read, and
// a repeat finishes it; a line for an unchanged file costs the indexer one
// stat. The caller holds the ids' locks. No caller calls Write and
// AppendJournal itself (crab, fr2205 review 3).
func (s FileStore) WriteJournaled(mems ...NativeMemory) error {
	if len(mems) == 0 {
		return nil
	}
	ids := make([]string, len(mems))
	for i, m := range mems {
		ids[i] = m.ID
	}
	if err := migrateHook("wj-before", 0); err != nil {
		return err
	}
	if err := s.AppendJournal(ids...); err != nil {
		return err
	}
	if err := migrateHook("wj-journaled", 0); err != nil {
		return err
	}
	for _, m := range mems {
		if err := s.writeIfChanged(m); err != nil {
			return err
		}
	}
	if err := migrateHook("wj-written", 0); err != nil {
		return err
	}
	return s.AppendJournal(ids...)
}

// ParseMemoryBytes reads the bytes of one memory file (a backup of it).
func ParseMemoryBytes(b []byte) (NativeMemory, error) {
	m, _, err := parseFile(b)
	return m, err
}
