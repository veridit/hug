package ingest

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/veridit/hug/internal/flock"
	"github.com/veridit/hug/internal/sharefile"
	"github.com/veridit/hug/muninn/internal/store"
)

// Memories as files (fr2205). MigrateToFiles turns memories.json into
// memories/<folder>/<id>.md; FoldIn takes in what an older hug, still
// running, wrote to memories.json afterwards.
//
// The migration never runs inside a hook (a hook can be killed on a time
// limit): one background process or `hug upgrade` starts it, one at a time.
// It copies and verifies without memories.json.lock while memories.json is
// still the store older and newer processes both use; then it takes that lock,
// copies and verifies only what changed since, renames memories.json to a
// dated backup and writes the marker that switches the store to files. A kill
// at any point is repeated by running it again.

// MigrateReport is what MigrateToFiles did.
type MigrateReport struct {
	Count        int           // memories now files
	Backup       string        // memories.json.bak-DATE; "" when there was nothing to do
	LockHeld     time.Duration // how long memories.json.lock was held
	LockedReads  int           // memories re-read from disk under the lock
	LockedWrites int           // memory files written or removed under the lock
	Resumed      bool          // an earlier run was killed and this one finished it
}

// FoldReport is what FoldIn did.
type FoldReport struct {
	Folded, Skipped, Conflicts int
	Retired                    int    // files retired because an older hug forgot the memory (memory_fixes)
	Moved                      string // where memories.json went
}

// migrateHook runs at named points; a test stops the run there by returning an
// error, which is a kill. Stages: copy N, verify N (N rows done), before-lock,
// before-rename, after-rename, fold-before-move.
var migrateHook = func(stage string, n int) error { return nil }

// migrationMarker is what .migrated holds.
type migrationMarker struct {
	Backup string    `json:"backup"` // the baseline of FoldIn: memories.json as it was at the switch
	At     time.Time `json:"at"`
	Count  int       `json:"count"`
}

type migrating struct {
	Started time.Time `json:"started"`
}

func readRows(b []byte) ([]NativeMemory, error) {
	var f nativeFile
	if err := json.Unmarshal(b, &f); err != nil {
		return nil, err
	}
	rows, _, _, err := normalizeNative(f.Memories)
	return rows, err
}

func rowJSON(m NativeMemory) string {
	b, _ := json.Marshal(m)
	return string(b)
}

// rowJSONNoSID ignores the short id: an index writes it back into files, and
// an older hug assigns it on save, so it is no edit.
func rowJSONNoSID(m NativeMemory) string {
	m.SID = ""
	return rowJSON(m)
}

// writeIfChanged writes m unless its file already holds exactly it.
func (s FileStore) writeIfChanged(m NativeMemory) error {
	if old, err := s.Read(m.ID); err == nil && rowJSON(old) == rowJSON(m) {
		return nil
	}
	return s.Write(m)
}

func (s FileStore) remove(id string) error {
	p, err := s.Path(id)
	if err != nil {
		return err
	}
	if err := os.Remove(p); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return nil
}

// ids lists the memory file names without reading them.
func (s FileStore) ids() (map[string]bool, error) {
	out := map[string]bool{}
	dirs, err := os.ReadDir(s.Root)
	if errors.Is(err, os.ErrNotExist) {
		return out, nil
	}
	if err != nil {
		return nil, err
	}
	for _, d := range dirs {
		if !d.IsDir() || len(d.Name()) != 2 {
			continue
		}
		files, err := os.ReadDir(filepath.Join(s.Root, d.Name()))
		if err != nil {
			return nil, err
		}
		for _, f := range files {
			if strings.HasSuffix(f.Name(), ".md") {
				out[strings.TrimSuffix(f.Name(), ".md")] = true
			}
		}
	}
	return out, nil
}

func verifyFailed(what string, n int) error {
	return fmt.Errorf("migration verify: %s (%d differences); memories.json is unchanged and nothing was deleted\nfix: hug mem store --migrate (it copies again), or hug mem store --check to list the differences", what, n)
}

// verifyAll compares every file with want, by id and by every field.
func (s FileStore) verifyAll(want []NativeMemory, stage string) error {
	have, err := s.ids()
	if err != nil {
		return err
	}
	diff := 0
	for i, m := range want {
		if err := migrateHook(stage, i+1); err != nil {
			return err
		}
		got, err := s.Read(m.ID)
		if err != nil || rowJSON(got) != rowJSON(m) {
			diff++
		}
		delete(have, m.ID)
	}
	diff += len(have) // files with no source row
	if diff > 0 {
		return verifyFailed("a file differs from its memories.json row, is missing, or has no row", diff)
	}
	return nil
}

// backupName is a name for the baseline copy that no file has yet.
func backupName(dir string, now time.Time, taken int) string {
	base := filepath.Join(dir, "memories.json.bak-"+now.UTC().Format("20060102"))
	if taken > 0 {
		base += fmt.Sprintf("T%s-%d", now.UTC().Format("150405"), taken)
	}
	return base
}

func fileExists(p string) bool { _, err := os.Lstat(p); return err == nil }

// linkBackup makes the backup a second name of memories.json (a copy where
// links fail), never replacing a file: a taken name makes it pick another.
// The backup is made before the marker and memories.json is removed only after
// it, so there is never a moment with neither.
func linkBackup(dir, native string, now time.Time) (string, error) {
	for taken := 0; taken < 1000; taken++ {
		name := backupName(dir, now, taken)
		err := os.Link(native, name)
		if err == nil {
			return name, nil
		}
		if errors.Is(err, os.ErrExist) {
			continue
		}
		// No hard links here: copy, exclusively.
		in, rerr := os.ReadFile(native)
		if rerr != nil {
			return "", rerr
		}
		f, oerr := os.OpenFile(name, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
		if errors.Is(oerr, os.ErrExist) {
			continue
		}
		if oerr != nil {
			return "", oerr
		}
		_, werr := f.Write(in)
		if cerr := f.Close(); werr == nil {
			werr = cerr
		}
		return name, werr
	}
	return "", errors.New("no free name for memories.json.bak-DATE\nfix: remove old memories.json.bak-* files you no longer need")
}

// existingBackups lists the dated backups of memories.json.
func existingBackups(dir string) []string {
	m, _ := filepath.Glob(filepath.Join(dir, "memories.json.bak-*"))
	return m
}

// quarantine moves a memory file out of the store, to memories/_stale-STAMP/:
// the migration deletes no memory file.
func (s FileStore) quarantine(id, stamp string) error {
	p, err := s.Path(id)
	if err != nil {
		return err
	}
	dst := filepath.Join(s.Root, "_stale-"+stamp)
	if err := os.MkdirAll(dst, 0o700); err != nil {
		return err
	}
	if err := os.Rename(p, filepath.Join(dst, id+".md")); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return nil
}

// MigrateToFiles migrates the store next to nativePath. Run on a migrated
// store it folds in a leftover memories.json (FoldIn), so a run repeated after
// a kill finishes the job.
//
// The marker is the one commit point. Under the lock: memories.json is
// hard-linked to the backup, the marker is written, and only then is
// memories.json removed. A kill before the marker changes nothing; a kill
// after it leaves a memories.json equal to its baseline, which FoldIn skips.
// No state has neither store. The migration deletes no memory file: leftovers
// go to memories/_stale-UTC/.
func MigrateToFiles(nativePath string) (MigrateReport, error) {
	return MigrateToFilesWith(nativePath, nil)
}

// IDs lists the ids of the memory files, in no order, without reading them.
func (s FileStore) IDs() ([]string, error) {
	m, err := s.ids()
	if err != nil {
		return nil, err
	}
	out := make([]string, 0, len(m))
	for id := range m {
		out = append(out, id)
	}
	return out, nil
}

// MigrateToFilesWith is MigrateToFiles that calls buildIndex once the files
// are copied and verified, with no lock held and before the marker: it builds
// the index of the files (files.index-NNNNNN.db) so that the first recall
// after the switch finds what it found before. An error from it stops the
// migration; memories.json keeps serving and no marker is written.
func MigrateToFilesWith(nativePath string, buildIndex func() error) (MigrateReport, error) {
	var rep MigrateReport
	dir := filepath.Dir(nativePath)
	root := filepath.Join(dir, "memories")
	s := FileStore{Root: root}
	marker := store.MigratedMarker(dir)
	if fileExists(marker) {
		os.Remove(filepath.Join(root, ".migrating")) // a kill after the marker left it
		fr, err := FoldIn(nativePath)
		rep.Resumed = fr.Moved != ""
		return rep, err
	}
	if err := os.MkdirAll(root, 0o700); err != nil {
		return rep, err
	}
	release, ok, err := flock.TryAcquire(filepath.Join(root, ".migrate.lock"))
	if err != nil {
		return rep, err
	}
	if !ok {
		return rep, errors.New("hug: another migration of the memories to files is running\nfix: wait for it; it ends by itself (memories/.migrated appears when it is done)")
	}
	defer release()
	if fileExists(marker) { // finished while we were starting
		return rep, nil
	}

	statePath := filepath.Join(root, ".migrating")
	if b, err := os.ReadFile(statePath); err == nil && json.Unmarshal(b, &migrating{}) == nil {
		rep.Resumed = true
	}
	haveFiles, err := s.ids()
	if err != nil {
		return rep, err
	}
	if !rep.Resumed && len(haveFiles) > 0 && !fileExists(exportedMarker(nativePath)) {
		return rep, fmt.Errorf("hug: %s holds %d memory files but no marker and no migration in progress; memories.json is not the store to copy from\nfix: hug mem store --adopt (it checks the files against the newest memories.json.bak-* and writes the marker)", root, len(haveFiles))
	}
	stamp := time.Now().UTC().Format("20060102T150405Z")

	// Phase 1, no lock: memories.json keeps serving.
	src, err := sharefile.ReadFile(nativePath)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return rep, err
	}
	var rows []NativeMemory
	if len(src) > 0 {
		if rows, err = readRows(src); err != nil {
			return rep, err
		}
	}
	if len(rows) == 0 && (len(haveFiles) > 0 || len(existingBackups(dir)) > 0) {
		return rep, fmt.Errorf("hug: memories.json is missing or empty but %d memory files and %d memories.json.bak-* exist; this is not a new store\nfix: restore memories.json (cp memories.json.bak-DATE memories.json), or hug mem store --adopt when the files are the store", len(haveFiles), len(existingBackups(dir)))
	}
	// Only now, with rules c and d passed, is this a migration in progress.
	if !rep.Resumed {
		b, _ := json.Marshal(migrating{Started: time.Now().UTC()})
		if err := os.WriteFile(statePath, append(b, '\n'), 0o600); err != nil {
			return rep, err
		}
	}
	snapshot := map[string]string{}
	for i, m := range rows {
		if err := s.writeIfChanged(m); err != nil {
			return rep, err
		}
		snapshot[m.ID] = rowJSON(m)
		if err := migrateHook("copy", i+1); err != nil {
			return rep, err
		}
	}
	have, err := s.ids()
	if err != nil {
		return rep, err
	}
	for id := range have {
		if _, ok := snapshot[id]; !ok {
			// A copy by an earlier, killed run of a memory forgotten since: kept aside.
			if err := s.quarantine(id, stamp); err != nil {
				return rep, err
			}
		}
	}
	if err := s.verifyAll(rows, "verify"); err != nil {
		return rep, err
	}
	// One sync of the filesystem before the switch: a power cut cannot leave
	// empty files behind a finished marker.
	if err := migrateHook("sync", 0); err != nil {
		return rep, err
	}
	syncFilesystem()
	if buildIndex != nil {
		if err := buildIndex(); err != nil {
			return rep, fmt.Errorf("hug: the index of the memory files was not built, memories.json stays the store: %w\nfix: hug mem index --rebuild, then run the migration again", err)
		}
	}
	if err := migrateHook("before-lock", 0); err != nil {
		return rep, err
	}

	// Phase 2, the lock: only what changed since the snapshot.
	unlock, err := lockNative(nativePath)
	if err != nil {
		return rep, err
	}
	held := time.Now()
	defer unlock()
	now, err := sharefile.ReadFile(nativePath)
	if errors.Is(err, os.ErrNotExist) && len(src) == 0 {
		err = nil // a new store has none
	}
	if err != nil {
		return rep, fmt.Errorf("hug: memories.json is gone while the migration copies it: %w\nfix: restore memories.json (cp memories.json.bak-DATE memories.json) and run the migration again", err)
	}
	if sha256.Sum256(now) != sha256.Sum256(src) {
		nowRows, err := readRows(now)
		if err != nil {
			return rep, err
		}
		seen := map[string]bool{}
		var changed []NativeMemory
		for _, m := range nowRows {
			seen[m.ID] = true
			if snapshot[m.ID] != rowJSON(m) {
				changed = append(changed, m)
			}
		}
		if err := s.WriteJournaled(changed...); err != nil {
			return rep, err
		}
		rep.LockedWrites += len(changed)
		for id := range snapshot {
			if !seen[id] {
				if err := s.quarantine(id, stamp); err != nil {
					return rep, err
				}
				rep.LockedWrites++
			}
		}
		for _, m := range changed {
			got, err := s.Read(m.ID)
			rep.LockedReads++
			if err != nil || rowJSON(got) != rowJSON(m) {
				return rep, verifyFailed("a file written under the lock differs from its row", 1)
			}
		}
		// The index was built from the snapshot: the next pass reads these.
		var ids []string
		for id := range snapshot {
			if !seen[id] {
				ids = append(ids, id)
			}
		}
		if len(ids) > 0 {
			if err := s.AppendJournal(ids...); err != nil {
				return rep, err
			}
		}
		rows = nowRows
		syncFilesystem()
	}
	if err := migrateHook("before-rename", 0); err != nil {
		return rep, err
	}
	backup := ""
	if fileExists(nativePath) {
		if backup, err = linkBackup(dir, nativePath, time.Now()); err != nil {
			return rep, err
		}
	}
	rep.Count, rep.Backup = len(rows), backup
	if err := finishSwitch(statePath, marker, backup, len(rows)); err != nil {
		return rep, err
	}
	// The switch is done. A kill here leaves memories.json equal to its baseline.
	if err := migrateHook("after-rename", 0); err != nil {
		return rep, err
	}
	if backup != "" {
		if err := os.Remove(nativePath); err != nil {
			return rep, err
		}
	}
	rep.LockHeld = time.Since(held)
	return rep, nil
}

// finishSwitch writes the marker (the switch) and ends the migration's state.
func finishSwitch(statePath, marker, backup string, count int) error {
	b, err := json.Marshal(migrationMarker{Backup: backup, At: time.Now().UTC(), Count: count})
	if err != nil {
		return err
	}
	tmp := marker + ".tmp"
	if err := os.WriteFile(tmp, append(b, '\n'), 0o600); err != nil {
		return err
	}
	if err := sharefile.Rename(tmp, marker); err != nil {
		return err
	}
	os.Remove(filepath.Join(filepath.Dir(marker), ".exported")) // a way back is over once the files are the store again
	if err := os.Remove(statePath); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return nil
}

// FoldIn takes in memories.json after the switch: an older hug that was still
// running wrote it. Its rows are compared with the baseline, memories.json as
// it was at the switch (the dated backup): a row equal to its baseline row was
// not written by that hug and is skipped (that also stops a stale full
// snapshot from bringing back what was retired or purged); a new or different
// row is its write. A row absent from memories.json is nothing: a hug that
// found no file writes one holding only its own memories. When both sides
// changed one memory the retired one wins, else the later Updated, and the
// loser is kept in memories/_conflicts/ID.md. Then memories.json is renamed to
// memories.json.folded-UTC, kept.
func FoldIn(nativePath string) (FoldReport, error) {
	rep, err := foldRows(nativePath)
	if err != nil {
		return rep, err
	}
	mb, err := os.ReadFile(store.MigratedMarker(filepath.Dir(nativePath)))
	if err != nil {
		return rep, nil // not migrated
	}
	var mk migrationMarker
	if err := json.Unmarshal(mb, &mk); err != nil {
		return rep, fmt.Errorf("%s: %w\nfix: hug mem store --check", store.MigratedMarker(filepath.Dir(nativePath)), err)
	}
	// An older hug that forgot a memory leaves no memories.json: replay its
	// forget rows whether or not there was a file to fold.
	rep.Retired, err = replayOldForgets(nativePath, mk)
	return rep, err
}

func foldRows(nativePath string) (FoldReport, error) {
	var rep FoldReport
	dir := filepath.Dir(nativePath)
	mb, err := os.ReadFile(store.MigratedMarker(dir))
	if err != nil {
		return rep, nil // not migrated: memories.json is the store
	}
	if !fileExists(nativePath) {
		return rep, nil
	}
	var mk migrationMarker
	if err := json.Unmarshal(mb, &mk); err != nil {
		return rep, fmt.Errorf("%s: %w\nfix: hug mem store --check", store.MigratedMarker(dir), err)
	}
	s := FileStore{Root: filepath.Join(dir, "memories")}
	unlock, err := lockNative(nativePath)
	if err != nil {
		return rep, err
	}
	defer unlock()
	raw, err := sharefile.ReadFile(nativePath)
	if errors.Is(err, os.ErrNotExist) {
		return rep, nil
	}
	if err != nil {
		return rep, err
	}
	rows, err := readRows(raw)
	if err != nil {
		return rep, fmt.Errorf("%s: %w\nfix: restore it from %s", nativePath, err, mk.Backup)
	}
	base := map[string]string{}
	if mk.Backup != "" {
		bb, err := os.ReadFile(mk.Backup)
		if err != nil {
			return rep, fmt.Errorf("the baseline %s is missing: %w\nfix: put memories.json.bak-DATE back next to the store (the one memories/.migrated names)", mk.Backup, err)
		}
		brows, err := readRows(bb)
		if err != nil {
			return rep, err
		}
		for _, m := range brows {
			base[m.ID] = rowJSONNoSID(m)
		}
	}
	for _, r := range rows {
		b, inBase := base[r.ID]
		if inBase && b == rowJSONNoSID(r) {
			rep.Skipped++
			continue
		}
		u, err := s.LockID(r.ID)
		if err != nil {
			return rep, err
		}
		w, folded, conflict, err := s.foldRow(r, b, inBase)
		if err == nil {
			// Every row that differs from its baseline goes to the journal,
			// also when its file already equals it: a fold killed between
			// the file and the journal is repeated and the index must still
			// learn of it. WriteJournaled does both.
			if w != nil {
				err = s.WriteJournaled(*w)
			} else {
				err = s.AppendJournal(r.ID)
			}
		}
		u()
		if err != nil {
			return rep, err
		}
		switch {
		case folded:
			rep.Folded++
		case !conflict:
			rep.Skipped++
		}
		if conflict {
			rep.Conflicts++
		}
	}
	if err := migrateHook("fold-before-move", 0); err != nil {
		return rep, err
	}
	stamp := time.Now().UTC().Format("20060102T150405Z")
	moved := nativePath + ".folded-" + stamp
	for i := 2; fileExists(moved); i++ {
		moved = fmt.Sprintf("%s.folded-%s-%d", nativePath, stamp, i)
	}
	if err := os.Rename(nativePath, moved); err != nil {
		return rep, err
	}
	rep.Moved = moved
	return rep, nil
}

// foldRow folds one row r of the older hug's file; base is its baseline row
// (inBase). folded: the file now holds r. conflict: a loser was kept.
func (s FileStore) foldRow(r NativeMemory, base string, inBase bool) (write *NativeMemory, folded, conflict bool, err error) {
	f, err := s.Read(r.ID)
	if errors.Is(err, os.ErrNotExist) {
		if inBase { // purged here, edited there: the purge stands, the edit is kept
			return nil, false, true, s.keepConflict(r)
		}
		return &r, true, false, nil
	}
	if err != nil {
		return nil, false, false, err
	}
	if rowJSONNoSID(f) == rowJSONNoSID(r) {
		return nil, false, false, nil
	}
	r.SID = f.SID
	if inBase && rowJSONNoSID(f) == base { // only the older hug changed it
		return &r, true, false, nil
	}
	// Both changed it: a retired memory wins over an edit, else the later
	// Updated, a tie the store's.
	var winR bool
	if f.Active != r.Active {
		winR = !r.Active
	} else {
		winR = r.Updated.After(f.Updated)
	}
	if winR {
		if err := s.keepConflict(f); err != nil {
			return nil, false, false, err
		}
		return &r, true, true, nil
	}
	return nil, false, true, s.keepConflict(r)
}

// keepConflict saves the losing side of a conflict as _conflicts/ID.md (ID.2.md
// and so on when there already is one that differs).
func (s FileStore) keepConflict(m NativeMemory) error {
	if !idPattern.MatchString(m.ID) {
		return fmt.Errorf("memory id %q is not [A-Za-z0-9_-]+", m.ID)
	}
	b, err := encodeFile(m, nil)
	if err != nil {
		return err
	}
	dir := filepath.Join(s.Root, "_conflicts")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	for i := 1; ; i++ {
		name := m.ID + ".md"
		if i > 1 {
			name = fmt.Sprintf("%s.%d.md", m.ID, i)
		}
		p := filepath.Join(dir, name)
		old, err := os.ReadFile(p)
		if errors.Is(err, os.ErrNotExist) {
			return os.WriteFile(p, b, 0o600)
		}
		if err != nil {
			return err
		}
		if bytes.Equal(old, b) {
			return nil // a repeated fold keeps it once
		}
	}
}
