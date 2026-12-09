package index

import (
	"context"
	"fmt"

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
	b, err := store.BeginBuild(live.Path)
	if err != nil {
		return "", Stats{}, err
	}
	store.BuildPause()
	pipeline := ""
	if tmpl.Embedder != nil {
		pipeline = PipelineHash(tmpl.Embedder.Model())
	}
	if err := b.Seed(live.Generation(), pipeline); err != nil {
		b.Abort()
		return "", Stats{}, err
	}
	ix := &Indexer{DB: b.DB, Embedder: tmpl.Embedder, graphVisitOrder: tmpl.graphVisitOrder}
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
	live.Refresh()
	live.Cleanup()
	return name, st, nil
}
