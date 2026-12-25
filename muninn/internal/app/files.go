package app

import (
	"context"
	"errors"
	"path/filepath"

	"github.com/veridit/hug/muninn/internal/index"
	"github.com/veridit/hug/muninn/internal/ingest"
)

// filesMode: the native store is memory files (the marker of a migration
// exists), not memories.json.
func filesMode() bool {
	p := NativePath()
	return p != "" && ingest.FilesMode(p)
}

// filesStore is the folder of the memory files next to the store path.
func filesStore() ingest.FileStore {
	return ingest.FileStore{Root: filepath.Join(filepath.Dir(NativePath()), "memories")}
}

// filesIndex is what the index answers a writer of memory files; nil when the
// store is memories.json. Every answer is a hint the writer checks under the
// memory's lock, and it adds the journal tail the index has not read yet.
func (a *App) filesIndex() *ingest.FilesIndex {
	if !filesMode() {
		return nil
	}
	keys := func(q string, args ...any) ([]string, error) {
		rows, err := a.DB.Query(q, args...)
		if err != nil {
			return nil, err
		}
		defer rows.Close()
		var out []string
		for rows.Next() {
			var k string
			if err := rows.Scan(&k); err != nil {
				return nil, err
			}
			out = append(out, k)
		}
		return out, rows.Err()
	}
	const native = ` FROM units u JOIN sources s ON s.id=u.source_id WHERE s.kind='native' AND u.kind='memory' AND `
	return &ingest.FilesIndex{
		SameText: func(scope, category, content string) ([]string, error) {
			return keys(`SELECT u.key`+native+`u.active=1 AND u.scope=? AND u.category=? AND u.body=?`, scope, category, content)
		},
		Resolve: func(ref string) ([]string, error) {
			return keys(`SELECT u.key`+native+`(u.sid=? OR u.key=?)`, ref, ref)
		},
		Children: func(id string) ([]string, error) {
			return keys(`SELECT u.key`+native+`u.origin LIKE 'repo:%' AND substr(u.origin, -length(?)-1)='/'||?`, id, id)
		},
		Consumed: func() (string, int64) { return a.Indexer.FilesConsumed() },
		ByScope: func(scope string) ([]string, error) {
			return keys(`SELECT u.key`+native+`u.scope=?`, scope)
		},
		ByOrigin: func(origin string) ([]string, error) {
			return keys(`SELECT u.key`+native+`u.origin=?`, origin)
		},
		AllocSID: func(identity string) (string, error) { return a.DB.AllocateSID(identity) },
	}
}

// indexFiles takes what a write to memory files changed into the index: the
// files of those memories only, no pass.
func (a *App) indexFiles(ctx context.Context, changed []ingest.NativeMemory, vecs map[string][]float32) error {
	ids := make([]string, 0, len(changed))
	for _, m := range changed {
		ids = append(ids, m.ID)
	}
	err := a.Indexer.ApplyFiles(ctx, filesStore(), ids, vecs)
	if errors.Is(err, index.ErrModeChanged) {
		return nil // the store switched meanwhile: the next pass of the new mode does it
	}
	return err
}

// CaptureHook runs inside a capture's write at a named stage ("created": the
// new memory is written and journaled, the original not yet retired); an
// error stops the write there, as a kill would. Tests only.
var CaptureHook = func(stage string) error { return nil }

// FilesIndex is what the index answers a reader or writer of memory files
// outside this package (project sync, the gate); nil when the store is
// memories.json.
func (a *App) FilesIndex() *ingest.FilesIndex { return a.filesIndex() }

// TidyHook runs inside a tidy apply at a named stage; an error stops it there
// (tests). Stages: "dupes-keeper-written".
var TidyHook = func(stage string) error { return nil }
