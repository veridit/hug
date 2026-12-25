package ingest

import (
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/veridit/hug/muninn/internal/shortid"
	"github.com/veridit/hug/muninn/internal/trigger"
)

// Import and sync on memory files (fr2205). The rules are MergeImport's, per
// memory: an item is found by its origin (the index and the journal tail),
// by the id of the line (its own memory read back) and by the id an import
// would give it; a memory found is never added again, so one forgotten here
// stays forgotten when the same line, or an edited one, is pulled.

// importLookup finds the memory an item stands for. The journal tail is read
// once, before the index is asked (crab review 5); with no index every file
// is read once.
type importLookup struct {
	fs   FileStore
	fi   *FilesIndex
	tail []NativeMemory
	all  []NativeMemory
	have bool
}

// readOne reads the file of id. Only a missing file is "not there"; a file
// that exists and cannot be read stops the import (crab review 7): it would
// get a twin, and its line would be rewritten over what the file holds.
func readOne(fs FileStore, id string) (NativeMemory, bool, error) {
	m, err := fs.Read(id)
	if err == nil {
		return m, true, nil
	}
	if errors.Is(err, os.ErrNotExist) {
		return NativeMemory{}, false, nil
	}
	p, _ := fs.Path(id)
	return NativeMemory{}, false, fmt.Errorf("hug: the memory file %s exists but cannot be read, so the import would make a twin of it: %w\nfix: repair the file (it starts with ---), or move it out of %s and run hug mem index", p, err, fs.Root)
}

func newImportLookup(fs FileStore, fi *FilesIndex) (*importLookup, error) {
	l := &importLookup{fs: fs, fi: fi}
	if fi == nil || fi.ByOrigin == nil {
		all, err := fs.List()
		if err != nil {
			return nil, err
		}
		l.all, l.have = all, true
		return l, nil
	}
	ids, err := fs.journalTail(fi)
	if err != nil {
		return nil, err
	}
	for _, id := range uniqueStrings(ids) {
		m, ok, err := readOne(fs, id)
		if err != nil {
			return nil, err
		}
		if ok {
			l.tail = append(l.tail, m)
		}
	}
	return l, nil
}

// find returns the stored memory of it, if any.
func (l *importLookup) find(it Imported) (NativeMemory, bool, error) {
	if l.have {
		for _, m := range l.all {
			if m.Origin == it.Origin {
				return m, true, nil
			}
		}
	} else {
		for _, m := range l.tail {
			if m.Origin == it.Origin {
				return m, true, nil
			}
		}
		ids, err := l.fi.ByOrigin(it.Origin)
		if err != nil {
			return NativeMemory{}, false, err
		}
		for _, id := range ids {
			m, ok, err := readOne(l.fs, id)
			if err != nil {
				return NativeMemory{}, false, err
			}
			if ok && m.Origin == it.Origin {
				return m, true, nil
			}
		}
	}
	if it.ID != "" {
		// Its own memory read back: the same memory, never a twin.
		m, ok, err := readOne(l.fs, it.ID)
		if err != nil {
			return NativeMemory{}, false, err
		}
		if ok && m.Scope == it.Scope {
			return m, true, nil
		}
	}
	m, ok, err := readOne(l.fs, importID(it.Origin))
	if err != nil {
		return NativeMemory{}, false, err
	}
	if ok {
		return m, true, nil
	}
	return NativeMemory{}, false, nil
}

// decideImport is one item of MergeImport against what is stored (cur, when
// found): the memory to write, if any, and which counter it counts in.
func decideImport(it Imported, cur NativeMemory, found bool, now time.Time) (m NativeMemory, write bool, kind string, err error) {
	if !it.ExactText {
		it.Content = strings.TrimSpace(it.Content)
	}
	if it.Origin == "" || it.Content == "" {
		return m, false, "skipped", nil
	}
	if it.Scope == "" {
		it.Scope = "global"
	}
	if found && (it.keepScope || it.Placed && strings.HasPrefix(cur.Scope, "jcode@")) {
		it.Scope = cur.Scope
	}
	canon, terr := trigger.Stored(it.Trigger) // keeps a clear ("trigger":{}) as None
	if terr != nil {
		canon = it.Trigger // a hand-edited file: keep what it says
	}
	it.Trigger = canon
	if found && it.Trigger == nil {
		it.Trigger = cur.Trigger
	}
	h := originHash(it.Title, it.Content, it.Scope, it.Active, it.Trigger)
	if !found {
		created, updated := it.Created, it.Updated
		if created.IsZero() {
			created = now
		}
		if updated.IsZero() {
			updated = created
		}
		return NativeMemory{ID: importID(it.Origin), Title: it.Title, Content: it.Content,
			Category: it.Category, Tags: it.Tags, Scope: it.Scope, Active: it.Active, Strength: 1,
			Created: created, Updated: updated, Origin: it.Origin, OriginHash: h, Trigger: trigger.Clone(it.Trigger)}, true, "added", nil
	}
	m = cur
	if m.OriginHash == h {
		return m, false, "unchanged", nil
	}
	if memHash(m) != m.OriginHash {
		return m, false, "kept", nil // edited in muninn since the last import
	}
	if clientBoundary(m.Scope) != clientBoundary(it.Scope) {
		return m, false, "", fmt.Errorf("import cannot cross a client boundary; use hug mem rescope --cross-client")
	}
	m.Title, m.Content, m.Category, m.Tags, m.Active = it.Title, it.Content, it.Category, it.Tags, it.Active
	m.Trigger = trigger.Clone(it.Trigger)
	m.Scope, m.OriginHash, m.Updated = it.Scope, h, now
	if !it.Updated.IsZero() {
		m.Updated = it.Updated // a copy, not a new edit: keep upstream time
	}
	return m, true, "updated", nil
}

func (st *ImportStats) count(kind string) {
	switch kind {
	case "added":
		st.Added++
	case "updated":
		st.Updated++
	case "unchanged":
		st.Unchanged++
	case "kept":
		st.LocalKept++
	case "skipped":
		st.Skipped++
	}
}

// MergeImportFiles is MergeImport for memory files: the items are checked
// first, against what is stored, so one that cannot be imported (a client
// boundary) stops the call before any file is written; then each memory is
// read again under its id lock and written whole, journaled. A kill leaves
// the first items whole and the repeat does the rest: a found memory is not
// added again. It returns the memories it wrote. fi may be nil (every file
// is read once).
func MergeImportFiles(path string, items []Imported, dry bool, fi *FilesIndex) (ImportStats, []NativeMemory, error) {
	var st ImportStats
	fs := filesOf(path)
	look, err := newImportLookup(fs, fi)
	if err != nil {
		return st, nil, err
	}
	now := time.Now().UTC()
	var plan ImportStats
	for _, it := range items {
		cur, found, err := look.find(it)
		if err != nil {
			return st, nil, err
		}
		m, write, kind, err := decideImport(it, cur, found, now)
		if err != nil {
			return st, nil, err
		}
		plan.count(kind)
		if write {
			look.remember(m) // a second item of the same origin finds it, as in the real run
		}
	}
	if dry {
		return plan, nil, nil
	}
	if look, err = newImportLookup(fs, fi); err != nil { // the plan pass remembered what it would write
		return st, nil, err
	}
	var written []NativeMemory
	for _, it := range items {
		cur, found, err := look.find(it)
		if err != nil {
			return st, written, err
		}
		id := cur.ID
		if !found {
			id = importID(it.Origin)
		}
		m, kind, err := func() (NativeMemory, string, error) {
			unlock, err := fs.LockID(id)
			if err != nil {
				return NativeMemory{}, "", err
			}
			defer unlock()
			// Again under the lock: another writer may have changed it.
			cur, err := fs.Read(id)
			found := err == nil
			if err != nil && !errors.Is(err, os.ErrNotExist) {
				return NativeMemory{}, "", err
			}
			m, write, kind, err := decideImport(it, cur, found, time.Now().UTC())
			if err != nil || !write {
				return NativeMemory{}, kind, err
			}
			if m.SID == "" && fi != nil && fi.AllocSID != nil {
				if m.SID, err = fi.AllocSID(shortid.Identity(m.ID, m.Origin)); err != nil {
					return NativeMemory{}, "", err
				}
			}
			return m, kind, fs.WriteJournaled(m)
		}()
		if err != nil {
			return st, written, err
		}
		st.count(kind)
		if m.ID != "" {
			written = append(written, m)
			look.remember(m)
		}
	}
	return st, written, nil
}

// remember keeps a memory this call wrote in the lookup, so a second item of
// the same origin finds it.
func (l *importLookup) remember(m NativeMemory) {
	if l.have {
		for i := range l.all {
			if l.all[i].ID == m.ID {
				l.all[i] = m
				return
			}
		}
		l.all = append(l.all, m)
		return
	}
	l.tail = append(l.tail, m)
}

// MarkSyncedFiles is MarkSynced for memory files: only the memories of
// written are read, each under its id lock.
func MarkSyncedFiles(path, scope string, origin func(id string) string, written []NativeMemory) error {
	for _, w := range written {
		unlock, err := filesOf(path).LockID(w.ID)
		if err != nil {
			return err
		}
		m, err := filesOf(path).Read(w.ID)
		if err != nil {
			unlock()
			if errors.Is(err, os.ErrNotExist) {
				continue
			}
			return err
		}
		h := memHash(w)
		changed := false
		if m.Scope == scope && memHash(m) == h { // not changed since it was written
			if m.Origin == "" {
				m.Origin, changed = origin(m.ID), true
			}
			if m.OriginHash != h {
				m.OriginHash, changed = h, true
			}
		}
		if changed {
			err = filesOf(path).WriteJournaled(m)
		}
		unlock()
		if err != nil {
			return err
		}
	}
	return nil
}

// ScopeMemories is every memory of one scope, active or not: the index
// names them and the journal tail adds what it has not read; with no index
// every file is read.
func ScopeMemories(path, scope string, fi *FilesIndex) ([]NativeMemory, error) {
	if !FilesMode(path) {
		mems, err := LoadNative(path)
		if err != nil {
			return nil, err
		}
		var out []NativeMemory
		for _, m := range mems {
			if m.Scope == scope {
				out = append(out, m)
			}
		}
		return out, nil
	}
	fs := filesOf(path)
	if fi == nil || fi.ByScope == nil {
		all, err := fs.List()
		if err != nil {
			return nil, err
		}
		var out []NativeMemory
		for _, m := range all {
			if m.Scope == scope {
				out = append(out, m)
			}
		}
		return out, nil
	}
	ids, err := fs.candidates(fi, func() ([]string, error) { return fi.ByScope(scope) })
	if err != nil {
		return nil, err
	}
	var out []NativeMemory
	for _, id := range ids {
		if m, err := fs.Read(id); err == nil && m.Scope == scope {
			out = append(out, m)
		}
	}
	return out, nil
}

// OriginScopes maps each of the origins to the scope of the memory that has
// it, for the ones that exist.
func OriginScopes(path string, origins []string, fi *FilesIndex) (map[string]string, error) {
	out := map[string]string{}
	if !FilesMode(path) {
		mems, err := LoadNative(path)
		if err != nil {
			return nil, err
		}
		for _, m := range mems {
			out[m.Origin] = m.Scope
		}
		return out, nil
	}
	items := make([]Imported, 0, len(origins))
	for _, o := range origins {
		items = append(items, Imported{Origin: o})
	}
	look, err := newImportLookup(filesOf(path), fi)
	if err != nil {
		return nil, err
	}
	for _, it := range items {
		if m, found, err := look.find(it); err != nil {
			return nil, err
		} else if found {
			out[it.Origin] = m.Scope
		}
	}
	return out, nil
}
