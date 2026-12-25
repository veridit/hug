package index

import (
	"context"
	"fmt"

	"github.com/veridit/hug/muninn/internal/ingest"
	"github.com/veridit/hug/muninn/internal/store"
)

// beforeFinish, when set (tests), runs after the build's passes and before
// the final step takes the live write turn: a writer's moment.
var beforeFinish func()

// Rebuild builds the whole index again beside the live one and swaps it in
// (hug mem index --rebuild, 1qe1xk): a new generation, seeded with the
// vectors of the current pipeline and the units' ids, filled by full passes
// of an indexer like tmpl (its embedder and options) on the build, so
// remember, forget, capture and search go on against the live generation.
// The swap runs under live's write turn, after a last pass on the build
// picks up what was written meanwhile. It returns the new generation's name
// and the first pass's stats.
func Rebuild(ctx context.Context, live *store.DB, tmpl *Indexer, o Options) (string, Stats, error) {
	return rebuild(ctx, live, tmpl, o, nil)
}

// BuildFilesIndex builds, before the marker of a migration exists, the
// index of the memory files (files.index-NNNNNN.db) from the live one: the
// vectors and unit ids are kept, each unit moves to the source row of its
// file, and passes over the files fill in the rest. The live index (the
// older hug's, index.current) is only read. Run it after the files are
// verified and before the marker is written (ingest.MigrateToFilesWith).
func BuildFilesIndex(ctx context.Context, live *store.DB, tmpl *Indexer, fs ingest.FileStore, o Options) (string, Stats, error) {
	return rebuild(ctx, live, tmpl, o, &fs)
}

func rebuild(ctx context.Context, live *store.DB, tmpl *Indexer, o Options, files *ingest.FileStore) (string, Stats, error) {
	var b *store.Build
	var err error
	if files != nil {
		b, err = store.BeginFilesBuild(live.Path)
		o.NativePath, o.FilesRoot = "", files.Root
	} else {
		b, err = store.BeginBuild(live.Path)
	}
	if err != nil {
		return "", Stats{}, err
	}
	store.BuildPause()
	pipeline := ""
	if tmpl.Embedder != nil {
		pipeline = PipelineHash(tmpl.Embedder.Model())
	}
	if files != nil {
		err = seedFiles(b, live.Generation(), pipeline, *files)
	} else {
		err = b.Seed(live.Generation(), pipeline)
	}
	if err != nil {
		b.Abort()
		return "", Stats{}, err
	}
	ix := &Indexer{DB: b.DB, Embedder: tmpl.Embedder, graphVisitOrder: tmpl.graphVisitOrder, carried: b.Carried}
	var st Stats
	for pass := 0; pass < 3; pass++ {
		s, err := ix.Run(ctx, o)
		if err != nil {
			b.Abort()
			return "", st, fmt.Errorf("rebuild: %w", err)
		}
		if pass == 0 {
			st = s
		}
		if pass > 0 && s.Added+s.Changed+s.Removed == 0 && s.EmbedPending == 0 {
			break
		}
	}
	if beforeFinish != nil {
		beforeFinish()
	}
	var name string
	err = store.TurnOf(ctx, live, func(tctx context.Context) error {
		var err error
		name, err = b.Finish(func() error {
			// The build has its own turn; this pass runs with the live turn
			// held, so nothing is written to the live generation meanwhile.
			_, err := ix.Run(ctx, o)
			return err
		})
		return err
	})
	if err != nil {
		return "", st, fmt.Errorf("rebuild: %w", err)
	}
	if files == nil {
		live.Refresh()
		live.Cleanup()
	}
	return name, st, nil
}

func seedFiles(b *store.Build, live, pipeline string, fs ingest.FileStore) error {
	ids, err := fs.IDs()
	if err != nil {
		return err
	}
	paths := make(map[string]string, len(ids))
	for _, id := range ids {
		if p, err := fs.Path(id); err == nil {
			paths[id] = p
		}
	}
	return b.SeedFiles(live, pipeline, paths)
}
