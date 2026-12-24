package task

import "testing"

// crab review, 75mxf3: deduce can note an older tag after a newer one (a
// backfill with --since). The newest release is the highest tag, not the last
// line written, or the ticket and its question show under the wrong release.
func TestCrabNewestReleaseIsTheHighestTag(t *testing.T) {
	for _, c := range []struct {
		done string
		tags []string
		want string
	}{
		{"v2612.0.30", []string{"v2612.0.36", "v2612.0.9"}, "v2612.0.36"},
		{"v2612.0.36", []string{"v2612.0.30"}, "v2612.0.36"},
	} {
		rel := append([]string{c.done}, c.tags...)
		if got := NewestRelease(Task{Releases: rel}); got != c.want {
			t.Errorf("releases %v: newest is %s, want %s", rel, got, c.want)
		}
	}
}
