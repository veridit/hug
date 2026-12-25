package ingest

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"time"

	"github.com/veridit/hug/internal/flock"
	"github.com/veridit/hug/muninn/internal/shortid"
	"github.com/veridit/hug/muninn/internal/store"
	"github.com/veridit/hug/muninn/internal/trigger"
)

// The write path on a migrated store (fr2205 C2): one file per memory, found
// through the index, written by WriteJournaled under the id locks, never a
// load of every memory.

// FilesMode reports whether the store whose memories.json would be at path
// has been migrated to files: the marker is there.
func FilesMode(path string) bool {
	_, err := os.Stat(store.MigratedMarker(filepath.Dir(path)))
	return err == nil
}

// filesHook, when set (tests), runs inside a writer at a named point, holding
// the locks it names.
var filesHook = func(stage, id string) {}

func filesOf(path string) FileStore {
	return FileStore{Root: filepath.Join(filepath.Dir(path), "memories")}
}

// FilesIndex is what the index of a migrated store answers for a writer; ingest
// cannot import the index, the app fills it. Every field is optional: a nil
// one makes the writer read the files (slow, correct). An answer is a hint:
// each memory it names is read and checked under its lock.
type FilesIndex struct {
	// SameText: ids of memories with this scope, category and text.
	SameText func(scope, category, content string) ([]string, error)
	// Resolve: ids of the memories a ref (short id or id) names.
	Resolve func(ref string) ([]string, error)
	// Children: ids of memories whose origin is repo:PROJECT/<id>: the twins
	// a sync made of that memory.
	Children func(id string) ([]string, error)
	// ByScope: ids of memories (active or not) in this scope.
	ByScope func(scope string) ([]string, error)
	// ByOrigin: ids of memories with this origin.
	ByOrigin func(origin string) ([]string, error)
	// Consumed: the journal generation and offset the index has read up to;
	// what the journal holds after it is not in the index yet.
	Consumed func() (gen string, off int64)
	// AllocSID reserves the short id of an identity in the index, so the id
	// written in the file is the one the index will use.
	AllocSID func(identity string) (string, error)
}

// journalTail lists the ids written after what the index has read.
func (fs FileStore) journalTail(fi *FilesIndex) ([]string, error) {
	if fi == nil || fi.Consumed == nil {
		return nil, nil
	}
	gen, off := fi.Consumed()
	jgen, ids, _, err := fs.JournalFrom(off)
	if err != nil {
		return nil, err
	}
	if jgen != gen && off != 0 {
		_, ids, _, err = fs.JournalFrom(0) // another journal: all of it is new
	}
	return ids, err
}

func uniqueStrings(in []string) []string {
	seen := map[string]bool{}
	var out []string
	for _, s := range in {
		if s != "" && !seen[s] {
			seen[s] = true
			out = append(out, s)
		}
	}
	return out
}

// Candidates is candidates for a caller outside ingest: the ids to check for a
// lookup, the index's answer plus the journal tail.
func (fs FileStore) Candidates(fi *FilesIndex, fromIndex func() ([]string, error)) ([]string, error) {
	return fs.candidates(fi, fromIndex)
}

// candidates: ids to check for a lookup: what the index says plus the journal
// tail; with no index, every file.
func (fs FileStore) candidates(fi *FilesIndex, fromIndex func() ([]string, error)) ([]string, error) {
	if fi == nil || fromIndex == nil {
		return fs.IDs()
	}
	// The journal tail is read before the index is asked: a pass between
	// the two moves the offset past a memory the answer did not have yet,
	// and the tail read after it would not name it either (crab review 5).
	tail, err := fs.journalTail(fi)
	if err != nil {
		return nil, err
	}
	ids, err := fromIndex()
	if err != nil {
		return nil, err
	}
	return uniqueStrings(append(ids, tail...)), nil
}

// LockIDs takes the id locks of every id, once per stripe and in stripe order,
// so two writers of overlapping sets never wait on each other crosswise.
func (fs FileStore) LockIDs(ids ...string) (func(), error) {
	stripes := map[string]string{}
	for _, id := range ids {
		if !idPattern.MatchString(id) {
			return nil, fmt.Errorf("memory id %q is not [A-Za-z0-9_-]+", id)
		}
		stripes[shortid.Full(id)[:2]] = id
	}
	names := make([]string, 0, len(stripes))
	for n := range stripes {
		names = append(names, n)
	}
	sort.Strings(names)
	var releases []func()
	unlock := func() {
		for i := len(releases) - 1; i >= 0; i-- {
			releases[i]()
		}
	}
	for _, n := range names {
		r, err := flock.Acquire(filepath.Join(fs.Root, ".locks", "i-"+n+".lock"))
		if err != nil {
			unlock()
			return nil, err
		}
		releases = append(releases, r)
	}
	return unlock, nil
}

func rememberFiles(path string, r Remembering, content, typ, category, scope string, tr *trigger.Trigger) (NativeMemory, bool, Written, error) {
	fs := filesOf(path)
	w := Written{Files: true}
	// Text lock first, then id locks (never the other way).
	unlockText, err := fs.LockText(scope, category, content)
	if err != nil {
		return NativeMemory{}, false, w, err
	}
	defer unlockText()
	var ids []string
	if r.Files != nil && r.Files.SameText != nil {
		ids, err = fs.candidates(r.Files, func() ([]string, error) { return r.Files.SameText(scope, category, content) })
	} else {
		ids, err = fs.candidates(nil, nil)
	}
	if err != nil {
		return NativeMemory{}, false, w, err
	}
	sort.Strings(ids)
	filesHook("looked", "")
	now := time.Now().UTC()
	for _, id := range ids {
		got, hit, err := func() (NativeMemory, bool, error) {
			unlock, err := fs.LockID(id)
			if err != nil {
				return NativeMemory{}, false, err
			}
			defer unlock()
			m, err := fs.Read(id)
			if errors.Is(err, os.ErrNotExist) {
				return NativeMemory{}, false, nil
			}
			if err != nil {
				return NativeMemory{}, false, nil // a damaged file is not this text's memory
			}
			if !(m.Active && m.Content == content && m.Category == category && m.Scope == scope) {
				return NativeMemory{}, false, nil
			}
			filesHook("reinforcing", id)
			if err := reinforce(&m, r, typ, tr, now); err != nil {
				return m, true, err
			}
			return m, true, fs.WriteJournaled(m)
		}()
		if err != nil {
			return got, false, w, err
		}
		if hit {
			w.Changed = []NativeMemory{got}
			return got, true, w, nil
		}
	}
	m := newNative(r, content, typ, category, scope, tr, now)
	if r.Files != nil && r.Files.AllocSID != nil {
		if m.SID, err = r.Files.AllocSID(shortid.Identity(m.ID, m.Origin)); err != nil {
			return NativeMemory{}, false, w, err
		}
	} else {
		one := []NativeMemory{m}
		assignNativeSIDs(one)
		m = one[0]
	}
	// A new memory takes no id lock: nobody else knows its id.
	if err := fs.WriteJournaled(m); err != nil {
		return NativeMemory{}, false, w, err
	}
	w.Changed = []NativeMemory{m}
	return m, false, w, nil
}

// resolveRef: ids a ref names.
func (fs FileStore) resolveRef(fi *FilesIndex, ref string, scan func() ([]NativeMemory, error)) ([]string, error) {
	if ref == "" {
		return nil, nil
	}
	if fi != nil && fi.Resolve != nil {
		tail, err := fs.journalTail(fi) // before the index is asked, see candidates
		if err != nil {
			return nil, err
		}
		ids, err := fi.Resolve(ref)
		if err != nil {
			return nil, err
		}
		for _, id := range tail {
			if m, err := fs.Read(id); err == nil && (m.ID == ref || m.SID == ref) {
				ids = append(ids, id)
			}
		}
		return uniqueStrings(ids), nil
	}
	all, err := scan()
	if err != nil {
		return nil, err
	}
	var ids []string
	for _, m := range all {
		if m.ID == ref || m.SID == ref {
			ids = append(ids, m.ID)
		}
	}
	return ids, nil
}

func forgetFiles(path string, refs []string, fi *FilesIndex) (Forgotten, error) {
	fs := filesOf(path)
	f := Forgotten{Done: map[string]bool{}, Files: true}
	var all []NativeMemory
	scanned := false
	scan := func() ([]NativeMemory, error) {
		if !scanned {
			var err error
			if all, err = fs.List(); err != nil {
				return nil, err
			}
			scanned = true
		}
		return all, nil
	}
	for _, ref := range refs {
		ids, err := fs.resolveRef(fi, ref, scan)
		if err != nil {
			return f, err
		}
		for _, id := range ids {
			changed, err := fs.retireWithTwins(id, fi, scan)
			if err != nil {
				return f, err
			}
			if len(changed) > 0 {
				f.Done[ref] = true
				f.Changed = append(f.Changed, changed...)
			}
		}
	}
	return f, nil
}

// retireWithTwins retires the active memory id and the twins a sync made of
// it (5sc5rw), under the locks of all of them, and returns what it changed.
func (fs FileStore) retireWithTwins(id string, fi *FilesIndex, scan func() ([]NativeMemory, error)) ([]NativeMemory, error) {
	first, err := fs.Read(id)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if !first.Active {
		return nil, nil
	}
	var tail []string
	if fi != nil && fi.Children != nil {
		var err error
		if tail, err = fs.journalTail(fi); err != nil { // before the index is asked
			return nil, err
		}
	}
	set := []string{id}
	if r := repoOrigin.FindStringSubmatch(first.Origin); r != nil && r[1] != id {
		set = append(set, r[1])
	}
	if fi != nil && fi.Children != nil {
		kids, err := fi.Children(id)
		if err != nil {
			return nil, err
		}
		set = append(set, kids...)
		// A twin written after the last pass is in the journal only: each id
		// there is read and kept when its origin names this memory.
		for _, tid := range tail {
			if t, err := fs.Read(tid); err == nil && t.ID != id {
				if r := repoOrigin.FindStringSubmatch(t.Origin); r != nil && r[1] == id {
					set = append(set, t.ID)
				}
			}
		}
	} else {
		all, err := scan()
		if err != nil {
			return nil, err
		}
		for _, m := range all {
			if r := repoOrigin.FindStringSubmatch(m.Origin); r != nil && r[1] == id && r[1] != m.ID {
				set = append(set, m.ID)
			}
		}
	}
	set = uniqueStrings(set)
	unlock, err := fs.LockIDs(set...)
	if err != nil {
		return nil, err
	}
	defer unlock()
	now := time.Now().UTC()
	main, err := fs.Read(id)
	if err != nil || !main.Active {
		return nil, nil // retired by another writer meanwhile
	}
	main.Active, main.Updated = false, now
	out := []NativeMemory{main}
	for _, tid := range set[1:] {
		t, err := fs.Read(tid)
		if err != nil || !t.Active || t.Scope != main.Scope {
			continue
		}
		pc := repoOrigin.FindStringSubmatch(t.Origin)
		cc := repoOrigin.FindStringSubmatch(main.Origin)
		if !(pc != nil && pc[1] == id) && !(cc != nil && cc[1] == tid) {
			continue
		}
		t.Active, t.Updated = false, now
		out = append(out, t)
	}
	if err := fs.WriteJournaled(out...); err != nil {
		return nil, err
	}
	return out, nil
}

func replaceTriggerFiles(path, ref string, stored *trigger.Trigger, fi *FilesIndex) (NativeMemory, bool, Written, error) {
	fs := filesOf(path)
	w := Written{Files: true}
	ids, err := fs.resolveRef(fi, ref, fs.List)
	if err != nil {
		return NativeMemory{}, false, w, err
	}
	for _, id := range ids {
		got, found, err := func() (NativeMemory, bool, error) {
			unlock, err := fs.LockID(id)
			if err != nil {
				return NativeMemory{}, false, err
			}
			defer unlock()
			m, err := fs.Read(id)
			if err != nil || !m.Active || (m.ID != ref && m.SID != ref) {
				return NativeMemory{}, false, nil
			}
			if trigger.Encode(m.Trigger) == trigger.Encode(stored) && trigger.Cleared(m.Trigger) == trigger.Cleared(stored) {
				return m, true, nil
			}
			m.Trigger, m.Updated = stored, time.Now().UTC()
			if err := fs.WriteJournaled(m); err != nil {
				return m, true, err
			}
			w.Changed = []NativeMemory{m}
			return m, true, nil
		}()
		if err != nil || found {
			return got, found, w, err
		}
	}
	return NativeMemory{}, false, w, nil
}

// ReinforceFile is a reinforcement of one memory file by id (a remember that
// found its memory by meaning, a capture event): under the id lock it reads
// the file, adds one to its strength, stamps it, keeps the receipt when there
// is one, and writes it journaled. ok is false, and nothing written, when the
// memory is gone or no longer active (a forget came first).
func ReinforceFile(path, id, receipt string, now time.Time) (NativeMemory, bool, Written, error) {
	fs := filesOf(path)
	w := Written{Files: true}
	unlock, err := fs.LockID(id)
	if err != nil {
		return NativeMemory{}, false, w, err
	}
	defer unlock()
	m, err := fs.Read(id)
	if errors.Is(err, os.ErrNotExist) {
		return NativeMemory{}, false, w, nil
	}
	if err != nil {
		return NativeMemory{}, false, w, err
	}
	if !m.Active {
		return m, false, w, nil
	}
	if receipt != "" && slices.Contains(m.CaptureEvents, receipt) {
		return m, true, w, nil // this event is applied: done, nothing written
	}
	filesHook("reinforcing", id)
	m.Strength++
	m.Updated = now
	if receipt != "" {
		m.CaptureEvents = append(m.CaptureEvents, receipt)
	}
	if err := fs.WriteJournaled(m); err != nil {
		return m, false, w, err
	}
	w.Changed = []NativeMemory{m}
	return m, true, w, nil
}

// UpdateFile changes one memory file by id under its id lock: change edits
// the memory it is given and says whether to write it. found is false, and
// nothing written, when there is no such file.
func UpdateFile(path, id string, change func(m *NativeMemory) (bool, error)) (NativeMemory, bool, Written, error) {
	fs := filesOf(path)
	w := Written{Files: true}
	unlock, err := fs.LockID(id)
	if err != nil {
		return NativeMemory{}, false, w, err
	}
	defer unlock()
	m, err := fs.Read(id)
	if errors.Is(err, os.ErrNotExist) {
		return NativeMemory{}, false, w, nil
	}
	if err != nil {
		return NativeMemory{}, false, w, err
	}
	write, err := change(&m)
	if err != nil {
		return m, true, w, err
	}
	if write {
		if err := fs.WriteJournaled(m); err != nil {
			return m, true, w, err
		}
		w.Changed = []NativeMemory{m}
	}
	return m, true, w, nil
}

// CreateFile writes a new memory file (a capture's memory, with its id) under
// the text lock of its scope, category and text. When another active memory
// already has that text it is reinforced instead (receipt kept on it) and
// created is false: two writers of one text make one memory. The id lock is
// not taken for the new file: nobody else knows its id.
func CreateFile(path string, m NativeMemory, receipt string, fi *FilesIndex) (got NativeMemory, created bool, w Written, err error) {
	fs := filesOf(path)
	w = Written{Files: true}
	unlockText, err := fs.LockText(m.Scope, m.Category, m.Content)
	if err != nil {
		return m, false, w, err
	}
	defer unlockText()
	var ids []string
	if fi != nil && fi.SameText != nil {
		ids, err = fs.candidates(fi, func() ([]string, error) { return fi.SameText(m.Scope, m.Category, m.Content) })
	} else {
		ids, err = fs.candidates(nil, nil)
	}
	if err != nil {
		return m, false, w, err
	}
	sort.Strings(ids)
	for _, id := range ids {
		if id == m.ID {
			continue
		}
		r, ok, rw, err := reinforceIfSame(fs, id, m, receipt)
		if err != nil {
			return m, false, w, err
		}
		if ok {
			return r, false, rw, nil
		}
	}
	if m.SID == "" && fi != nil && fi.AllocSID != nil {
		if m.SID, err = fi.AllocSID(shortid.Identity(m.ID, m.Origin)); err != nil {
			return m, false, w, err
		}
	}
	filesHook("creating", m.ID)
	if err := fs.WriteJournaled(m); err != nil {
		return m, false, w, err
	}
	w.Changed = []NativeMemory{m}
	return m, true, w, nil
}

func reinforceIfSame(fs FileStore, id string, like NativeMemory, receipt string) (NativeMemory, bool, Written, error) {
	w := Written{Files: true}
	unlock, err := fs.LockID(id)
	if err != nil {
		return NativeMemory{}, false, w, err
	}
	defer unlock()
	m, err := fs.Read(id)
	if err != nil || !(m.Active && m.Content == like.Content && m.Category == like.Category && m.Scope == like.Scope) {
		return NativeMemory{}, false, w, nil // gone, damaged or not the same text
	}
	if receipt != "" && slices.Contains(m.CaptureEvents, receipt) {
		return m, true, w, nil // this event is applied: done, nothing written
	}
	m.Strength++
	m.Updated = time.Now().UTC()
	if receipt != "" {
		m.CaptureEvents = append(m.CaptureEvents, receipt)
	}
	if err := fs.WriteJournaled(m); err != nil {
		return m, false, w, err
	}
	w.Changed = []NativeMemory{m}
	return m, true, w, nil
}
