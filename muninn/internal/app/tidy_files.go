package app

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/veridit/hug/muninn/internal/config"
	"github.com/veridit/hug/muninn/internal/ingest"
	"github.com/veridit/hug/muninn/internal/store"
	"github.com/veridit/hug/muninn/internal/tidy"
)

// tidyWrote is what an apply left in the files it wrote, by path: a rollback
// puts a file back only while it still holds that.
type tidyWrote map[string][]byte

// note reads what is in the file now; call it right after the apply wrote it
// (also after a write that failed: what is there is then the apply's own).
func (w tidyWrote) note(path string) {
	if b, err := os.ReadFile(path); err == nil {
		w[path] = b
	}
}

func (w tidyWrote) noteMems(fs ingest.FileStore, ms []ingest.NativeMemory) {
	for _, m := range ms {
		if p, err := fs.Path(m.ID); err == nil {
			w.note(p)
		}
	}
}

// movedFrom: after is before with the scope moved to target and a new Updated
// (the short id may differ): the move was the only change.
func movedFrom(before, after []byte, target string) bool {
	b, e1 := ingest.ParseMemoryBytes(before)
	a, e2 := ingest.ParseMemoryBytes(after)
	if e1 != nil || e2 != nil {
		return false
	}
	b.Scope, b.Updated = target, a.Updated
	a.SID, b.SID = "", ""
	ja, _ := json.Marshal(a)
	jb, _ := json.Marshal(b)
	return bytes.Equal(ja, jb)
}

// holdsWhatWasWritten: the index may write a short id into a file after the
// apply, so the short id does not count as a change.
func holdsWhatWasWritten(cur, wrote []byte) bool {
	if bytes.Equal(cur, wrote) {
		return true
	}
	a, e1 := ingest.ParseMemoryBytes(cur)
	b, e2 := ingest.ParseMemoryBytes(wrote)
	if e1 != nil || e2 != nil {
		return false
	}
	a.SID, b.SID = "", ""
	ja, _ := json.Marshal(a)
	jb, _ := json.Marshal(b)
	return bytes.Equal(ja, jb)
}

// restoreMemoryFiles puts memory files back after a failed tidy, under the id
// locks (the caller holds none of them): a file that still holds what the
// apply wrote gets its saved bytes (parsed and written through the journal),
// a memory the apply created is retired, never deleted. A file another session
// changed since stays as it is, and the error names it.
func restoreMemoryFiles(fs ingest.FileStore, saved []tidyFile, created []string, wrote tidyWrote) error {
	var ids []string
	for _, f := range saved {
		ids = append(ids, tidyMemoryID(f.Path))
	}
	ids = append(ids, created...)
	release, err := fs.LockIDs(ids...)
	if err != nil {
		return err
	}
	defer release()
	_ = TidyHook("rollback-locked") // tests look at the locks here; an error is not a stop
	return restoreMemoryFilesLocked(fs, saved, created, wrote)
}

// restoreMemoryFilesLocked is restoreMemoryFiles for a caller that holds the
// locks. A nil wrote puts every file back (undo checked the files itself).
func restoreMemoryFilesLocked(fs ingest.FileStore, saved []tidyFile, created []string, wrote tidyWrote) error {
	var err error
	var back []ingest.NativeMemory
	var changed []string
	mine := func(path string) (ok, written bool) {
		if wrote == nil {
			return true, true
		}
		w, has := wrote[path]
		if !has {
			return false, false // this apply never wrote it: leave it
		}
		cur, e := os.ReadFile(path)
		if e != nil {
			return false, true
		}
		return holdsWhatWasWritten(cur, w), true
	}
	for _, f := range saved {
		if !f.Existed {
			continue
		}
		ok, written := mine(f.Path)
		if !ok {
			if written {
				changed = append(changed, tidyMemoryID(f.Path))
			}
			continue
		}
		m, e := ingest.ParseMemoryBytes(f.Data)
		if e != nil {
			err = errors.Join(err, fmt.Errorf("%s: %w", f.Path, e))
			continue
		}
		back = append(back, m)
	}
	for _, id := range created {
		path, e := fs.Path(id)
		if e != nil {
			err = errors.Join(err, e)
			continue
		}
		ok, written := mine(path)
		if !ok {
			if written {
				changed = append(changed, id)
			}
			continue
		}
		m, e := fs.Read(id)
		if errors.Is(e, os.ErrNotExist) {
			continue
		}
		if e != nil {
			err = errors.Join(err, e)
			continue
		}
		if m.Active {
			m.Active = false
			back = append(back, m)
		}
	}
	if len(changed) > 0 {
		slices.Sort(changed)
		err = errors.Join(err, fmt.Errorf("hug: %d memories were changed by another session after the tidy wrote them and were left as they are: %s\nfix: hug mem show %s shows each; hug mem forget ID retires a tidy copy you do not want", len(changed), strings.Join(changed, ", "), changed[0]))
	}
	if len(back) == 0 {
		return err
	}
	return errors.Join(err, fs.WriteJournaled(back...))
}

// tidyMemoryID is the memory a file of the files folder holds.
func tidyMemoryID(path string) string {
	return strings.TrimSuffix(filepath.Base(path), ".md")
}

// applyDuplicatesFiles is applyDuplicates for memory files. Every memory it
// touches is read under its id lock and checked against the index row the plan
// was made from. The keepers' new strength and the copies of memories that
// were not files come first (one journaled write); the retirements of the
// files that were duplicates come after (a second one). A kill between them
// leaves every memory whole and both copies active. A repeat of the same plan
// is refused as stale (the keeper's fingerprint holds its strength) and writes
// nothing, so nothing counts twice; a new scan after a real kill counts the
// retired strength again, which is only a ranking number.
func (a *App) applyDuplicatesFiles(ctx context.Context, p tidy.Plan, dry bool, clusters []tidy.DuplicateCluster, units map[string]store.Unit) (result TidyResult, err error) {
	fs, fi := filesStore(), a.filesIndex()
	copyID := func(u store.Unit, prefix string) string { return prefix + rawHash([]byte(u.Origin))[:24] }
	type member struct {
		m     tidy.DuplicateMember
		keys  []string // the files that hold this memory
		prefx string
	}
	var members []member
	var lockIDs []string
	for _, c := range clusters {
		for i, m := range append([]tidy.DuplicateMember{c.Keeper}, c.Retire...) {
			mm := member{m: m, prefx: "tidy_retired_"}
			if i == 0 {
				mm.prefx = "tidy_keeper_"
			}
			mirrors, e := a.DB.ResolveAll(m.SID)
			if e != nil {
				return result, e
			}
			for _, u := range mirrors {
				var kind string
				if e = a.DB.QueryRowContext(ctx, `SELECT kind FROM sources WHERE id=?`, u.SourceID).Scan(&kind); e != nil {
					return result, e
				}
				if kind == "native" && !strings.HasPrefix(u.Key, "tidy_") {
					mm.keys = append(mm.keys, u.Key)
				}
			}
			if len(mm.keys) == 0 {
				lockIDs = append(lockIDs, copyID(units[m.SID], mm.prefx))
			}
			lockIDs = append(lockIDs, mm.keys...)
			members = append(members, mm)
		}
	}
	unlock := func() {}
	if !dry {
		u, e := fs.LockIDs(lockIDs...)
		if e != nil {
			return result, e
		}
		unlock = onceFunc(u)
		defer unlock()
	}
	// Check every file against the unit the plan came from before any write.
	current := map[string]ingest.NativeMemory{} // id -> memory as read
	snapshots := map[string]tidyFile{}          // path -> bytes
	for _, mm := range members {
		for _, key := range mm.keys {
			u, _ := a.DB.Resolve(mm.m.SID)
			if mirrors, e := a.DB.ResolveAll(mm.m.SID); e == nil {
				for _, x := range mirrors {
					if x.Key == key {
						u = x
					}
				}
			}
			n, e := fs.Read(key)
			if e != nil || !n.Active || n.Content != u.Body || n.Title != u.Title || n.Scope != u.Scope || n.Category != u.Category || strings.Join(n.Tags, " ") != strings.Join(u.Tags, " ") {
				return result, fmt.Errorf("native file changed for %s: reindex and rescan", mm.m.SID)
			}
			current[key] = n
			path, _ := fs.Path(key)
			raw, e := os.ReadFile(path)
			if e != nil {
				return result, e
			}
			snapshots[path] = tidyFile{path, raw, true}
		}
		// A native copy the index has not read cannot be silently overwritten.
		if len(mm.keys) == 0 && mm.m.Origin != "" {
			have, e := ingest.OriginScopes(NativePath(), []string{mm.m.Origin}, fi)
			if e != nil {
				return result, e
			}
			if _, ok := have[mm.m.Origin]; ok {
				return result, fmt.Errorf("unindexed native copy of %s: reindex and rescan", mm.m.SID)
			}
		}
	}
	for _, c := range clusters {
		for _, m := range c.Retire {
			result.Retirements = append(result.Retirements, TidyRetirement{m.SID, m.Origin, c.Keeper.SID, m.Strength})
		}
	}
	if dry {
		return result, nil
	}
	base := filepath.Join(config.DataDir(), "tidy")
	if err = os.MkdirAll(base, 0700); err != nil {
		return result, err
	}
	result.Backup, err = os.MkdirTemp(base, "apply-"+time.Now().UTC().Format("20060102T150405Z")+"-")
	if err != nil {
		return result, err
	}
	var originals []tidyFile
	for _, f := range snapshots {
		originals = append(originals, f)
	}
	var created []string
	wrote := tidyWrote{}
	for _, mm := range members {
		if len(mm.keys) == 0 {
			id := copyID(units[mm.m.SID], mm.prefx)
			path, e := fs.Path(id)
			if e != nil {
				return result, e
			}
			created = append(created, id)
			if _, e := os.Stat(path); e == nil { // a repeat: the copy of the first try is there
				raw, e := os.ReadFile(path)
				if e != nil {
					return result, e
				}
				originals = append(originals, tidyFile{path, raw, true})
			} else {
				originals = append(originals, tidyFile{path, nil, false})
			}
		}
	}
	receipt := duplicateReceipt{Kind: "dupes", Database: a.DB.Path, Files: originals, After: map[string]string{}, Retirements: result.Retirements}
	if err = savePrivateJSON(filepath.Join(result.Backup, "files.json"), originals); err != nil {
		return result, err
	}
	if err = savePrivateJSON(filepath.Join(result.Backup, "plan.json"), p); err != nil {
		return result, err
	}
	if err = savePrivateJSON(filepath.Join(result.Backup, "receipt.json"), receipt); err != nil {
		return result, err
	}
	defer func() {
		if err == nil {
			return
		}
		unlock() // the rollback takes the locks again, after the apply let go of its own
		err = errors.Join(err, restoreMemoryFiles(fs, originals, created, wrote))
		for _, sid := range receipt.Suppressed {
			_, e := a.DB.Exec(`DELETE FROM suppressed WHERE sid=?`, sid)
			err = errors.Join(err, e)
		}
		_, e := a.Reindex(context.WithoutCancel(ctx))
		err = errors.Join(err, e)
		result.Retirements = nil
	}()
	copyMemory := func(u store.Unit, id string, active bool) ingest.NativeMemory {
		origin := u.Origin
		if !active {
			origin = "tidy:dupes:" + u.Origin
		}
		return ingest.NativeMemory{ID: id, SID: u.SID, Origin: origin, Content: u.Body, Title: u.Title, Category: u.Category, Tags: slices.Clone(u.Tags), Scope: u.Scope, Active: active, Created: u.Updated, Updated: u.Updated, Strength: 1, Trigger: storedTrigger(a.unitTrigger(u.SID))}
	}
	var first, second []ingest.NativeMemory
	byMember := map[string]member{}
	for _, mm := range members {
		byMember[mm.m.SID] = mm
	}
	for _, c := range clusters {
		total := c.Keeper.Strength
		for _, m := range c.Retire {
			total += m.Strength
		}
		if k := byMember[c.Keeper.SID]; len(k.keys) == 0 {
			n := copyMemory(units[c.Keeper.SID], copyID(units[c.Keeper.SID], k.prefx), true)
			n.Strength = total
			first = append(first, n)
		} else {
			for _, key := range k.keys {
				n := current[key]
				n.Strength = total
				first = append(first, n)
			}
		}
		for _, m := range c.Retire {
			r := byMember[m.SID]
			if len(r.keys) == 0 {
				n := copyMemory(units[m.SID], copyID(units[m.SID], r.prefx), false)
				n.Strength = m.Strength
				n.RetiredInto = c.Keeper.SID
				n.RetiredOrigin = m.Origin
				first = append(first, n)
			} else {
				for _, key := range r.keys {
					n := current[key]
					n.Active = false
					n.RetiredInto = c.Keeper.SID
					n.RetiredOrigin = m.Origin
					second = append(second, n)
				}
			}
			// Persist suppression intent BEFORE mutation for crash recovery.
			receipt.Suppressed = append(receipt.Suppressed, m.SID)
		}
	}
	if err = savePrivateJSON(filepath.Join(result.Backup, "receipt.json"), receipt); err != nil {
		return result, err
	}
	err = fs.WriteJournaled(first...)
	wrote.noteMems(fs, first)
	if err != nil {
		return result, err
	}
	if err = TidyHook("dupes-keeper-written"); err != nil {
		return result, err
	}
	err = fs.WriteJournaled(second...)
	wrote.noteMems(fs, second)
	if err != nil {
		return result, err
	}
	if err = TidyHook("dupes-retired-written"); err != nil {
		return result, err
	}
	unlock() // the index settles short ids into files: it takes the locks itself
	if err = TidyHook("dupes-unlocked"); err != nil {
		return result, err
	}
	tx, err := a.DB.BeginTx(ctx, nil)
	if err != nil {
		return result, err
	}
	defer tx.Rollback()
	for _, sid := range receipt.Suppressed {
		if _, err = tx.ExecContext(ctx, `INSERT INTO suppressed(sid) VALUES(?)`, sid); err != nil {
			return result, err
		}
	}
	if err = tx.Commit(); err != nil {
		return result, err
	}
	if _, err = a.Reindex(ctx); err != nil {
		return result, err
	}
	// Reindex can settle a short id into a file: hash the final bytes, so undo
	// is not refused after a normal collision.
	for _, f := range originals {
		raw, e := os.ReadFile(f.Path)
		if e != nil {
			return result, e
		}
		receipt.After[f.Path] = rawHash(raw)
	}
	receipt.Complete = true
	err = savePrivateJSON(filepath.Join(result.Backup, "receipt.json"), receipt)
	return result, err
}

// undoDuplicatesFiles restores a completed duplicate batch of memory files only
// when every file still holds the bytes the apply left. Files that existed get
// their saved bytes back; the copies the apply created are retired, not deleted.
func (a *App) undoDuplicatesFiles(ctx context.Context, backup string, r duplicateReceipt) error {
	fs := filesStore()
	var ids []string
	for _, f := range r.Files {
		if !strings.HasSuffix(f.Path, ".md") {
			return fmt.Errorf("this receipt is from before the memories moved to files (it names %s)\nfix: hug mem rescope ID SCOPE moves a memory back; hug mem forget ID retires a copy", f.Path)
		}
		ids = append(ids, tidyMemoryID(f.Path))
	}
	release, err := fs.LockIDs(ids...)
	if err != nil {
		return err
	}
	unlock := onceFunc(release)
	defer unlock()
	for _, f := range r.Files {
		var kind string
		if err = a.DB.QueryRowContext(ctx, `SELECT kind FROM sources WHERE path=?`, f.Path).Scan(&kind); err != nil || kind != "native" {
			return fmt.Errorf("undo file is not an owned native source")
		}
		current, e := os.ReadFile(f.Path)
		if e != nil {
			return e
		}
		if r.After[f.Path] == "" || rawHash(current) != r.After[f.Path] {
			return fmt.Errorf("memories changed since apply: refusing to overwrite %s", f.Path)
		}
	}
	tx, err := a.DB.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for _, sid := range r.Suppressed {
		if _, err = tx.ExecContext(ctx, `DELETE FROM suppressed WHERE sid=?`, sid); err != nil {
			return err
		}
	}
	var created []string
	for _, f := range r.Files {
		if !f.Existed {
			created = append(created, tidyMemoryID(f.Path))
		}
	}
	if err = restoreMemoryFilesLocked(fs, r.Files, created, nil); err != nil {
		return err
	}
	if err = tx.Commit(); err != nil {
		return err
	}
	unlock()
	if _, err = a.Reindex(ctx); err != nil {
		return err
	}
	r.Complete = false
	return savePrivateJSON(filepath.Join(backup, "receipt.json"), r)
}

func onceFunc(f func()) func() {
	var once sync.Once
	return func() { once.Do(f) }
}
