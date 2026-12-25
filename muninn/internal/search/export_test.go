package search

import "context"

// SketchDistances exposes sketchDistances as (unit id, distance) pairs.
func SketchDistances(s *Searcher, ctx context.Context, pipeline string, qs []byte, o Options) ([][2]int64, error) {
	all, err := s.sketchDistances(ctx, pipeline, qs, o)
	out := make([][2]int64, len(all))
	for i, h := range all {
		out[i] = [2]int64{h.id, int64(h.d)}
	}
	return out, err
}
