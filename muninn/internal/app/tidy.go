package app

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/veridit/hug/internal/sharefile"
	"github.com/veridit/hug/muninn/internal/config"
	"github.com/veridit/hug/muninn/internal/ingest"
	"github.com/veridit/hug/muninn/internal/store"
	"github.com/veridit/hug/muninn/internal/tidy"
)

type TidyMove struct{ Ref, Source, Target, Upstream string }
type TidyResult struct {
	Backup      string
	Moves       []TidyMove
	Retirements []TidyRetirement
}

func (a *App) tidyLease(ctx context.Context) (func(), error) {
	token := fmt.Sprintf("tidy-%d", time.Now().UnixNano())
	now := time.Now()
	r, err := a.DB.ExecContext(ctx, `INSERT INTO capture_lock(id,token,expires_ns) VALUES(1,?,?) ON CONFLICT(id) DO UPDATE SET token=excluded.token,expires_ns=excluded.expires_ns WHERE capture_lock.expires_ns<?`, token, now.Add(time.Hour).UnixNano(), now.UnixNano())
	if err != nil {
		return nil, err
	}
	n, err := r.RowsAffected()
	if err != nil {
		return nil, err
	}
	if n != 1 {
		return nil, fmt.Errorf("capture is busy, retry tidy when idle")
	}
	return func() { a.DB.Exec(`DELETE FROM capture_lock WHERE id=1 AND token=?`, token) }, nil
}

// ApplyTidy is owner-operated through the CLI or confirmed TUI review. It is not
// registered with any agent or network surface. Dry runs never repair files or
// acquire a write lock.
func (a *App) ApplyTidy(ctx context.Context, p tidy.Plan, only string, dry bool) (result TidyResult, err error) {
	if !dry {
		var release func()
		if ctx, release, err = a.WriteTurn(ctx); err != nil {
			return result, err
		}
		defer release()
	}
	if p.Kind == "dupes" {
		if only != "" {
			return result, fmt.Errorf("--only is for placement plans; set duplicate cluster decision to keep instead")
		}
		return a.applyDuplicates(ctx, p, dry)
	}
	entries, err := tidy.Selected(p, only)
	if err != nil {
		return result, err
	}
	if p.Database != "" && filepath.Clean(p.Database) != filepath.Clean(a.DB.Path) {
		return result, fmt.Errorf("plan belongs to a different database")
	}
	if len(entries) == 0 {
		return result, nil
	}
	// Share the capture lease so hooks cannot rewrite memories during the batch.
	if !dry {
		release, e := a.tidyLease(ctx)
		if e != nil {
			return result, e
		}
		defer release()
	}
	type pending struct {
		entry      tidy.Entry
		unit       store.Unit
		kind, path string
	}
	var moves []pending
	files := filesMode() // the store is memory files: nothing here reads memories.json (fr2205)
	fs, fi := filesStore(), a.filesIndex()
	paths := map[string]bool{}
	if !files {
		paths[NativePath()] = true
	}
	// Check the destination file even for upstream-only batches. MergeImport's
	// normal loader can repair duplicate IDs, and must not do that during tidy.
	var destination []byte
	readErr := os.ErrNotExist
	if !files {
		destination, readErr = sharefile.ReadFile(NativePath()) // a save may replace it meanwhile (zd3x24)
	}
	if readErr != nil && !errors.Is(readErr, os.ErrNotExist) {
		return result, readErr
	}
	var nativeStore struct{ Memories []ingest.NativeMemory }
	if readErr == nil {
		if err = json.Unmarshal(destination, &nativeStore); err != nil {
			return result, err
		}
	}
	ids := map[string]bool{}
	origins := map[string]bool{}
	for _, m := range nativeStore.Memories {
		if ids[m.ID] {
			return result, fmt.Errorf("duplicate native ids: repair before tidy")
		}
		ids[m.ID] = true
		origins[m.Origin] = true
	}
	for _, e := range entries {
		u, x := a.DB.Resolve(e.SID)
		if x != nil || !u.Active || u.Origin != e.Origin || u.Scope != e.Source || tidy.Fingerprint(u) != e.Fingerprint {
			return result, fmt.Errorf("stale plan for %s: rescan and review", e.SID)
		}
		var kind, path string
		if x = a.DB.QueryRow(`SELECT kind,path FROM sources WHERE id=?`, u.SourceID).Scan(&kind, &path); x != nil {
			return result, x
		}
		if kind == "native" && files {
			// One file by id: the index only said which; the file is the truth.
			m, x := fs.Read(u.Key)
			if x != nil {
				return result, fmt.Errorf("native file changed for %s: reindex and rescan (%v)", u.SID, x)
			}
			if !(m.Active && m.Content == u.Body && m.Title == u.Title && m.Scope == u.Scope && m.Category == u.Category) {
				return result, fmt.Errorf("native file changed for %s: reindex and rescan", u.SID)
			}
			paths[path] = true
		} else if kind == "native" {
			paths[path] = true
			// Raw JSON reads are intentional: LoadNative can repair duplicates, which
			// would violate dry-run and preflight guarantees.
			raw, x := os.ReadFile(path)
			if x != nil {
				return result, x
			}
			var f struct{ Memories []ingest.NativeMemory }
			if x = json.Unmarshal(raw, &f); x != nil {
				return result, x
			}
			found := false
			ids := map[string]bool{}
			for _, m := range f.Memories {
				if ids[m.ID] {
					return result, fmt.Errorf("duplicate native ids: repair before tidy")
				}
				ids[m.ID] = true
				if m.ID == u.Key {
					found = m.Active && m.Content == u.Body && m.Title == u.Title && m.Scope == u.Scope && m.Category == u.Category
				}
			}
			if !found {
				return result, fmt.Errorf("native file changed for %s: reindex and rescan", u.SID)
			}
		} else {
			// A detached identity is required: Suppress(original SID) otherwise also
			// hides a normal imported native twin with that same identity.
			if files {
				have, x := ingest.OriginScopes(NativePath(), []string{"tidy:" + u.Origin}, fi)
				if x != nil {
					return result, x
				}
				if _, ok := have["tidy:"+u.Origin]; ok {
					return result, fmt.Errorf("tidy copy already exists on disk for %s; reindex and inspect it", u.SID)
				}
			}
			if origins["tidy:"+u.Origin] {
				return result, fmt.Errorf("tidy copy already exists on disk for %s; reindex and inspect it", u.SID)
			}
			var exists int
			if x = a.DB.QueryRow(`SELECT COUNT(*) FROM units WHERE origin=?`, "tidy:"+u.Origin).Scan(&exists); x != nil {
				return result, x
			}
			if exists > 0 {
				return result, fmt.Errorf("tidy copy already exists for %s; inspect it before retrying", u.SID)
			}
		}
		moves = append(moves, pending{e, u, kind, path})
	}
	if dry {
		for _, m := range moves {
			result.Moves = append(result.Moves, TidyMove{m.unit.SID, m.entry.Source, m.entry.Target, ""})
		}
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
	type saved = tidyFile
	var originals []saved
	for path := range paths {
		raw, e := os.ReadFile(path)
		if e != nil && !errors.Is(e, os.ErrNotExist) {
			return result, e
		}
		originals = append(originals, saved{path, raw, e == nil})
	}
	// Both raw memories and the reviewed suppression identities are saved before mutation.
	raw, _ := json.MarshalIndent(originals, "", "  ")
	if err = os.WriteFile(filepath.Join(result.Backup, "files.json"), raw, 0600); err != nil {
		return result, err
	}
	for _, s := range originals {
		if s.Path == NativePath() {
			data := s.Data
			if !s.Existed {
				data = []byte("{\"version\":1,\"memories\":[]}")
			}
			if err = os.WriteFile(filepath.Join(result.Backup, "memories.json"), data, 0600); err != nil {
				return result, err
			}
		}
	}
	raw, _ = json.MarshalIndent(p, "", "  ")
	if err = os.WriteFile(filepath.Join(result.Backup, "plan.json"), raw, 0600); err != nil {
		return result, err
	}
	var suppressed, created []string
	wrote := tidyWrote{}
	var moveSaved []tidyFile // files mode: each moved memory as it was when its own move began
	// On a normal error restore the exact bytes and only the new suppressions.
	// The backup and per-move receipt survive a crash for manual recovery.
	defer func() {
		if err == nil {
			return
		}
		if files {
			err = errors.Join(err, restoreMemoryFiles(fs, moveSaved, created, wrote))
		}
		for _, s := range originals {
			var e error
			if files {
				continue // restored above, through the journal
			}
			if s.Existed {
				e = os.WriteFile(s.Path, s.Data, 0600)
			} else {
				e = os.Remove(s.Path)
				if errors.Is(e, os.ErrNotExist) {
					e = nil
				}
			}
			err = errors.Join(err, e)
		}
		for _, sid := range suppressed {
			_, e := a.DB.Exec(`DELETE FROM suppressed WHERE sid=?`, sid)
			err = errors.Join(err, e)
		}
		_, e := a.Reindex(context.WithoutCancel(ctx))
		err = errors.Join(err, e)
		result.Moves = nil
	}()
	cwd, _ := os.Getwd()
	binding := a.Bound("", cwd)
	for _, m := range moves {
		ref := m.unit.SID
		upstream := ""
		if m.kind == "native" {
			var path string
			var before []byte
			if files { // this memory's bytes as they are now, not as the apply started
				if path, err = fs.Path(m.unit.Key); err == nil {
					before, err = os.ReadFile(path)
				}
			}
			if err == nil {
				err = TidyHook("placement-moving")
			}
			if err == nil {
				_, err = binding.rescope(ctx, a, m.unit.SID, m.entry.Target, true, false, "")
			}
			if files && before != nil {
				// Only a file that is the move of the bytes read above is the apply's own;
				// anything else was changed by another session and stays as it is.
				after, e := os.ReadFile(path)
				if e == nil && movedFrom(before, after, m.entry.Target) {
					wrote[path] = after
					moveSaved = append(moveSaved, tidyFile{path, before, true})
				} else if err == nil {
					err = fmt.Errorf("hug: %s changed while the tidy moved it; the change is kept\nfix: hug mem show %s, then hug mem tidy scan", m.unit.Key, m.unit.Key)
				}
			}
		} else if files {
			origin := "tidy:" + m.unit.Origin
			var written []ingest.NativeMemory
			_, written, err = ingest.MergeImportFiles(NativePath(), []ingest.Imported{{ExactText: true, Origin: origin, Title: m.unit.Title, Content: m.unit.Body, Category: m.unit.Category, Tags: m.unit.Tags, Scope: m.entry.Target, Active: true, Created: m.unit.Updated, Updated: m.unit.Updated}}, false, fi)
			wrote.noteMems(fs, written)
			if err == nil {
				if len(written) == 1 {
					created = append(created, written[0].ID)
				}
				if len(written) != 1 || written[0].Content != m.unit.Body || written[0].Scope != m.entry.Target || !written[0].Active || written[0].Origin != origin {
					err = fmt.Errorf("import did not preserve reviewed memory")
				} else {
					ref = written[0].ID
				}
			}
			if err == nil {
				err = a.DB.Suppress(m.unit.SID)
				if err == nil {
					suppressed = append(suppressed, m.unit.SID)
					upstream = m.unit.SID
				}
			}
		} else {
			origin := "tidy:" + m.unit.Origin
			_, err = ingest.MergeImport(NativePath(), []ingest.Imported{{ExactText: true, Origin: origin, Title: m.unit.Title, Content: m.unit.Body, Category: m.unit.Category, Tags: m.unit.Tags, Scope: m.entry.Target, Active: true, Created: m.unit.Updated, Updated: m.unit.Updated}}, false)
			if err == nil {
				var mems []ingest.NativeMemory
				mems, err = ingest.LoadNative(NativePath())
				found := false
				for _, mem := range mems {
					if mem.Origin == origin {
						ref = mem.ID
						found = mem.Content == m.unit.Body && mem.Scope == m.entry.Target && mem.Active
					}
				}
				if err == nil && !found {
					err = fmt.Errorf("import did not preserve reviewed memory")
				}
			}
			if err == nil {
				err = a.DB.Suppress(m.unit.SID)
				if err == nil {
					suppressed = append(suppressed, m.unit.SID)
					upstream = m.unit.SID
				}
			}
		}
		if err != nil {
			return result, err
		}
		result.Moves = append(result.Moves, TidyMove{ref, m.entry.Source, m.entry.Target, upstream})
		raw, _ = json.MarshalIndent(result, "", "  ")
		if err = os.WriteFile(filepath.Join(result.Backup, "receipt.json"), raw, 0600); err != nil {
			return result, err
		}
		if err = TidyHook("placement-moved"); err != nil {
			return result, err
		}
	}
	_, err = a.Reindex(ctx)
	return result, err
}
