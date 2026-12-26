package ingest

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/veridit/hug/internal/flock"
	"github.com/veridit/hug/internal/sharefile"
	"github.com/veridit/hug/muninn/internal/store"
)

// The commands of hug mem store that are not the migration: --check lists how
// the files differ from the source they were copied from, --adopt writes the
// marker for files that are the store but lost it, --export-json is the way
// back to a memories.json an older hug reads. Every fix: line of the
// migration names one of them.

// newestBackup is the dated memories.json.bak-* written last, "" when there is
// none. The order is when a backup was written, never its name: 'bak-upgrade-
// 20261117...' sorts after 'bak-20261226...' and is the older file. Equal times
// fall back to the name, so the answer does not depend on directory order.
func newestBackup(dir string) string {
	best, bestT := "", time.Time{}
	for _, p := range existingBackups(dir) {
		fi, err := os.Stat(p)
		if err != nil {
			continue
		}
		if best == "" || fi.ModTime().After(bestT) || (fi.ModTime().Equal(bestT) && p > best) {
			best, bestT = p, fi.ModTime()
		}
	}
	return best
}

// baselineBackup is the backup the files are compared with: the one the marker
// (memories/.migrated) names, the backup of the move itself; only a folder
// without a marker, or whose named backup is gone, falls back to newestBackup.
func baselineBackup(dir string) string {
	if mb, err := os.ReadFile(store.MigratedMarker(dir)); err == nil {
		var mk migrationMarker
		if json.Unmarshal(mb, &mk) == nil && mk.Backup != "" {
			for _, p := range []string{mk.Backup, filepath.Join(dir, filepath.Base(mk.Backup))} {
				if fileExists(p) {
					return p
				}
			}
		}
	}
	return newestBackup(dir)
}

// sourceRows are the memories the files are compared with: memories.json while
// it holds memories (strict: every field must match), else the newest dated
// backup (a file may be newer than it, the store was written since).
func sourceRows(nativePath string) (rows []NativeMemory, from string, strict bool, err error) {
	if b, rerr := sharefile.ReadFile(nativePath); rerr == nil && len(b) > 0 {
		if rows, err = readRows(b); err != nil {
			return nil, "", false, fmt.Errorf("%s: %w\nfix: restore it from the newest memories.json.bak-DATE", nativePath, err)
		}
		if len(rows) > 0 {
			return rows, nativePath, true, nil
		}
	} else if rerr != nil && !errors.Is(rerr, os.ErrNotExist) {
		return nil, "", false, rerr
	}
	bak := baselineBackup(filepath.Dir(nativePath))
	if bak == "" {
		return nil, "", false, errors.New("hug: there is no memories.json with memories and no memories.json.bak-* to compare the memory files with\nfix: hug mem store --migrate (when memories.json is the store)")
	}
	b, err := os.ReadFile(bak)
	if err != nil {
		return nil, "", false, err
	}
	if rows, err = readRows(b); err != nil {
		return nil, "", false, fmt.Errorf("%s: %w\nfix: hug mem store --export-json writes a new memories.json from the files", bak, err)
	}
	return rows, bak, false, nil
}

// compareFiles lists how the files differ from rows, one "ID: what" per
// difference, sorted. Strict: a file with no row is one too, and every field
// must match. Not strict: a file may be written after the source (its Updated
// is later) and may have no row; only a missing file, an unreadable one or a
// changed one that kept its Updated is a difference. The short id is written
// back by the index and never counts.
func (s FileStore) compareFiles(rows []NativeMemory, strict bool) ([]string, error) {
	have, err := s.ids()
	if err != nil {
		return nil, err
	}
	var diffs []string
	for _, m := range rows {
		delete(have, m.ID)
		got, err := s.Read(m.ID)
		switch {
		case errors.Is(err, os.ErrNotExist):
			diffs = append(diffs, m.ID+": no file")
		case err != nil:
			diffs = append(diffs, m.ID+": unreadable: "+firstLine(err))
		case rowJSONNoSID(got) == rowJSONNoSID(m):
		case !strict && got.Updated.After(m.Updated):
		default:
			diffs = append(diffs, m.ID+": differs")
		}
	}
	if strict {
		for id := range have {
			diffs = append(diffs, id+": file with no row")
		}
	}
	sort.Strings(diffs)
	return diffs, nil
}

func firstLine(err error) string {
	l, _, _ := strings.Cut(err.Error(), "\n")
	return l
}

// CheckFiles lists the differences between the memory files and the source
// they were copied from (see sourceRows); none means they agree.
func CheckFiles(nativePath string) ([]string, error) {
	diffs, _, err := CheckFilesFrom(nativePath)
	return diffs, err
}

// CheckFilesFrom is CheckFiles that also names the source compared with.
func CheckFilesFrom(nativePath string) ([]string, string, error) {
	rows, from, strict, err := sourceRows(nativePath)
	if err != nil {
		return nil, "", err
	}
	diffs, err := FileStore{Root: filesOf(nativePath).Root}.compareFiles(rows, strict)
	return diffs, from, err
}

// CheckFixLine is the fix: line of a check that found n differences with the
// source from (a path); filesMode is whether the files are the store.
func CheckFixLine(filesMode bool, from string, n int) string {
	if filesMode {
		return fmt.Sprintf("fix: %d files differ from %s, the backup made by the move; a file written since is newer than it and is no difference. For each file named: hug mem forget ID if you removed that memory on purpose; else copy it back from that backup only when it is damaged: the backup is older than any change since", n, filepath.Base(from))
	}
	return "fix: hug mem store --migrate (it copies again), or restore the files named"
}

func refuseDiffs(what string, diffs []string) error {
	show := diffs
	if len(show) > 5 {
		show = append(append([]string{}, diffs[:5]...), fmt.Sprintf("... and %d more", len(diffs)-5))
	}
	return fmt.Errorf("hug: %s: %d differences\n  %s\nfix: hug mem store --check lists them all; put back or restore the files named, then run this again", what, len(diffs), strings.Join(show, "\n  "))
}

// AdoptFiles writes the marker for a folder of memory files that is the store
// but has none (a lost marker, a copy of the folder): it checks the files
// against the newest memories.json.bak-* (every memory there is a file, and a
// file that differs is newer than the backup's row), builds the index of the
// files with buildIndex before the marker, and writes the marker with that
// backup as the baseline. It writes nothing when the check fails. A store that
// has the marker is left alone.
func AdoptFiles(nativePath string, buildIndex func() error) (MigrateReport, error) {
	var rep MigrateReport
	dir := filepath.Dir(nativePath)
	root := filepath.Join(dir, "memories")
	marker := store.MigratedMarker(dir)
	if fileExists(marker) {
		return rep, nil
	}
	if err := os.MkdirAll(root, 0o700); err != nil {
		return rep, err
	}
	release, ok, err := flock.TryAcquire(filepath.Join(root, ".migrate.lock"))
	if err != nil {
		return rep, err
	}
	if !ok {
		return rep, errors.New("hug: a migration of the memories to files is running\nfix: wait for it; it ends by itself (memories/.migrated appears when it is done)")
	}
	defer release()
	if fileExists(marker) {
		return rep, nil
	}
	if b, err := sharefile.ReadFile(nativePath); err == nil && len(b) > 0 {
		if rows, err := readRows(b); err == nil && len(rows) > 0 {
			return rep, fmt.Errorf("hug: memories.json holds %d memories: it is the store, not the files\nfix: hug mem store --migrate", len(rows))
		}
	}
	s := FileStore{Root: root}
	have, err := s.ids()
	if err != nil {
		return rep, err
	}
	if len(have) == 0 {
		return rep, errors.New("hug: there are no memory files to adopt\nfix: hug mem store --migrate (when memories.json is the store)")
	}
	bak := baselineBackup(dir)
	if bak == "" {
		return rep, fmt.Errorf("hug: %s holds %d memory files and there is no memories.json.bak-* to check them against\nfix: hug mem store --check, or put the dated backup next to the store", root, len(have))
	}
	b, err := os.ReadFile(bak)
	if err != nil {
		return rep, err
	}
	rows, err := readRows(b)
	if err != nil {
		return rep, fmt.Errorf("%s: %w\nfix: hug mem store --export-json writes a new memories.json from the files", bak, err)
	}
	diffs, err := s.compareFiles(rows, false)
	if err != nil {
		return rep, err
	}
	if len(diffs) > 0 {
		return rep, refuseDiffs("the memory files do not hold what "+filepath.Base(bak)+" held", diffs)
	}
	if buildIndex != nil {
		if err := buildIndex(); err != nil {
			return rep, fmt.Errorf("hug: the index of the memory files was not built, no marker was written: %w\nfix: hug mem index --rebuild, then hug mem store --adopt", err)
		}
	}
	if err := finishSwitch(filepath.Join(root, ".migrating"), marker, bak, len(have)); err != nil {
		return rep, err
	}
	rep.Count, rep.Backup = len(have), bak
	return rep, nil
}

// exportHook runs inside ExportJSON at "locked" (memories.json.lock held, before
// the files are read) and "written" (after memories.json is written, before it
// is read back); a test changes the world there.
var exportHook = func(stage, path string) {}

// ExportJSON writes memories.json from the memory files, every memory, and
// verifies it by reading it back; the files stay. An older hug reads that file
// and ignores the folder. A memories.json an older hug wrote is folded into
// the files first, so nothing in it is lost. A damaged file stops the export
// before anything is written. It returns how many memories it wrote.
func ExportJSON(nativePath string) (int, error) {
	if !FilesMode(nativePath) {
		return 0, errors.New("hug: the memories are in memories.json already; there is nothing to export\nfix: hug mem list")
	}
	if _, err := FoldIn(nativePath); err != nil {
		return 0, err
	}
	unlock, err := lockNative(nativePath)
	if err != nil {
		return 0, err
	}
	defer unlock()
	exportHook("locked", nativePath)
	if fileExists(nativePath) {
		return 0, errors.New("hug: an older hug wrote memories.json while the export started\nfix: hug mem store --export-json")
	}
	s := filesOf(nativePath)
	mems, damaged, err := s.Scan()
	if err != nil {
		return 0, err
	}
	if len(damaged) > 0 {
		return 0, fmt.Errorf("hug: %d memory files cannot be read, the first is %s; memories.json was not written\nfix: repair the file (it starts with ---), or move it out of %s and run hug mem store --export-json", len(damaged), damaged[0], s.Root)
	}
	want := map[string]string{}
	for _, m := range mems {
		want[m.ID] = rowJSONNoSID(m)
	}
	if err := SaveNative(nativePath, mems); err != nil {
		return 0, err
	}
	exportHook("written", nativePath)
	b, err := os.ReadFile(nativePath)
	var back []NativeMemory
	if err == nil {
		back, err = readRows(b)
	}
	bad := err != nil || len(back) != len(want)
	for _, m := range back {
		if want[m.ID] != rowJSONNoSID(m) {
			bad = true
		}
	}
	if bad {
		os.Remove(nativePath) // our own file, just written; the files are untouched
		return 0, fmt.Errorf("hug: memories.json did not read back equal to the memory files (%v); it was removed, the files are untouched\nfix: hug mem store --export-json", err)
	}
	// The store is memories.json again: end files mode, keep the files. Without
	// this the next command of this hug folds the export in and renames it.
	if err := os.Rename(store.MigratedMarker(filepath.Dir(nativePath)), exportedMarker(nativePath)); err != nil {
		return 0, fmt.Errorf("hug: memories.json is written but the marker could not be moved: %w\nfix: hug mem store --export-json", err)
	}
	return len(back), nil
}

// exportedMarker is what is left of the marker after --export-json: the files
// are kept, and a later --migrate may start from a folder that has them.
func exportedMarker(nativePath string) string {
	return filepath.Join(filepath.Dir(nativePath), "memories", ".exported")
}

// PlanMigration says what hug mem store --migrate would do: how many memories
// it would move and where memories.json would be kept. moved is false when the
// store is files already or has nothing to move.
func PlanMigration(nativePath string) (count int, backup string, moved bool, err error) {
	if FilesMode(nativePath) {
		return 0, "", false, nil
	}
	b, rerr := sharefile.ReadFile(nativePath)
	if rerr != nil && !errors.Is(rerr, os.ErrNotExist) {
		return 0, "", false, rerr
	}
	if len(b) == 0 {
		return 0, "", false, nil
	}
	rows, err := readRows(b)
	if err != nil {
		return 0, "", false, fmt.Errorf("%s: %w\nfix: restore it from the newest memories.json.bak-DATE", nativePath, err)
	}
	dir := filepath.Dir(nativePath)
	return len(rows), backupName(dir, time.Now(), 0), len(rows) > 0, nil
}
