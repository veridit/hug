package app

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"github.com/veridit/hug/muninn/internal/ingest"
	"github.com/veridit/hug/muninn/internal/project"
	"github.com/veridit/hug/muninn/internal/store"
)

// Rescope is owner-only (CLI or confirmed terminal action), never a hook, MCP or HTTP route.
// Cross-client migration preserves the stable identity and upstream mapping.
func (b Binding) Rescope(ctx context.Context, a *App, ref, target string, crossClient bool) (string, error) {
	ctx, release, err := a.WriteTurn(ctx)
	if err != nil {
		return "", err
	}
	defer release()
	return b.rescope(ctx, a, ref, target, crossClient, true, "single")
}

// rescope lets the owner-only tidy batch defer indexing until all moves finish.
// A non-empty mode records the move in the fix trail (j13xs0) once the
// file holds it; tidy passes "" and keeps its own backup.
func (b Binding) rescope(ctx context.Context, a *App, ref, target string, crossClient, reindex bool, mode string) (string, error) {
	b = b.Refresh(a)
	if b.Err != nil {
		return "", b.Err
	}
	if target == "" || strings.ContainsAny(target, "*!\r\n") {
		return "", fmt.Errorf("--to requires a literal scope")
	}
	// Without --cross-client the view decides first: a memory it cannot see
	// reads as absent, and only a visible one hears about the crossing.
	var u store.Unit
	var err error
	if crossClient {
		u, err = a.DB.Resolve(ref)
		if err != nil {
			return "", LookupError(ref, err)
		}
	} else {
		rows, err := b.resolveRaw(a, ref)
		if err != nil {
			return "", err
		}
		u = rows[0]
	}
	crossing := clientOf(u.Scope) != clientOf(target)
	if crossing && !crossClient {
		return "", fmt.Errorf("crossing a client boundary requires --cross-client")
	}
	if !crossClient {
		if _, err := b.WriteScope(target); err != nil {
			return "", err
		}
	}
	var kind, path string
	if err := a.DB.QueryRow(`SELECT kind,path FROM sources WHERE id=?`, u.SourceID).Scan(&kind, &path); err != nil {
		return "", err
	}
	if kind != "native" {
		return "", fmt.Errorf("rescope requires an owned native memory; import the upstream memory first")
	}
	found := false
	if filesMode() {
		_, ok, w, err := ingest.UpdateFile(NativePath(), u.Key, func(m *ingest.NativeMemory) (bool, error) {
			m.Scope, m.Updated = target, time.Now().UTC()
			return true, nil
		})
		if err != nil {
			return "", err
		}
		if !ok {
			return "", fmt.Errorf("no visible memory")
		}
		if err := a.indexWritten(ctx, w); err != nil {
			return "", err
		}
		found = true
	} else if err := ingest.UpdateNative(path, func(mems []ingest.NativeMemory) ([]ingest.NativeMemory, bool, error) {
		for i := range mems {
			if mems[i].ID == u.Key {
				mems[i].Scope = target
				mems[i].Updated = time.Now().UTC()
				found = true
			}
		}
		return mems, found, nil
	}); err != nil {
		return "", err
	}
	if !found {
		return "", fmt.Errorf("no visible memory")
	}
	if mode != "" {
		recordFixes(ctx, a, "rescope", []fixTarget{rescopeTarget(u, target, mode)})
	}
	if reindex {
		if _, err := a.Reindex(ctx); err != nil {
			return "", err
		}
	}
	return u.SID, nil
}

// MergeImport prevents imports from becoming a second boundary-crossing path.
func (b Binding) MergeImport(path string, items []ingest.Imported, dry bool, sourceDirs ...string) (ingest.ImportStats, error) {
	return b.MergeImportOn(nil, path, items, dry, sourceDirs...)
}

// MergeImportOn is MergeImport answering a store of memory files from a's
// index; a may be nil (every file is read once).
func (b Binding) MergeImportOn(a *App, path string, items []ingest.Imported, dry bool, sourceDirs ...string) (ingest.ImportStats, error) {
	var fi *ingest.FilesIndex
	if a != nil {
		fi = a.filesIndex()
	}
	if b.Err != nil {
		return ingest.ImportStats{}, b.Err
	}
	client := ""
	if len(sourceDirs) > 0 {
		var err error
		client, _, err = project.ClientRoot(filepath.Clean(sourceDirs[0]))
		if err != nil {
			return ingest.ImportStats{}, err
		}
	}
	items = append([]ingest.Imported(nil), items...)
	for i := range items {
		if client != "" {
			items[i].Scope = "client:" + client
		} else if strings.HasPrefix(items[i].Scope, "client:") {
			return ingest.ImportStats{}, fmt.Errorf("external input has no client provenance; import outside the client then use hug mem rescope --cross-client")
		}
	}
	origins := make([]string, 0, len(items))
	for _, it := range items {
		origins = append(origins, it.Origin)
	}
	existing, err := ingest.OriginScopes(path, origins, fi)
	if err != nil {
		return ingest.ImportStats{}, err
	}
	for _, it := range items {
		scope := it.Scope
		if scope == "" {
			scope = "global"
		}
		// A copy the owner already moved into a client stays there: the store
		// keeps it as a local change, and still refuses any client crossing.
		if old, ok := existing[it.Origin]; ok && strings.HasPrefix(old, "client:") && !strings.HasPrefix(scope, "client:") {
			continue
		}
		// A placed item's scope is where it was physically written (never a
		// client, see ImportScopeForDir), so the importing binding's write
		// policy does not apply. Client boundaries still hold in MergeImport.
		if it.Placed && !strings.HasPrefix(scope, "client:") {
			if old, ok := existing[it.Origin]; !ok || !strings.HasPrefix(old, "client:") {
				continue
			}
		}
		if _, err := b.WriteScope(scope); err != nil {
			return ingest.ImportStats{}, err
		}
		if old, ok := existing[it.Origin]; ok {
			if _, err := b.WriteScope(old); err != nil {
				return ingest.ImportStats{}, err
			}
		}
	}
	if ingest.FilesMode(path) {
		st, _, err := ingest.MergeImportFiles(path, items, dry, fi)
		return st, err
	}
	return ingest.MergeImport(path, items, dry)
}
