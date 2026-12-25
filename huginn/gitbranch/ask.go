package gitbranch

import "sync"

// Ask runs git in dir and returns its trimmed output.
func Ask(dir string, args ...string) (string, error) {
	return (&Repository{Dir: dir}).runAt(dir, args...)
}

// Facts holds read-only git answers for one pass over the board (one
// Store.Active, one command's loop over its tasks): the same question about
// the same repository is asked once. It belongs to that pass and is dropped
// with it, never kept by a process: hug mcp, hug tui and hug task wait live
// for hours while another process lands work and moves origin/main (5dvty2).
// A pass must not write. A nil *Facts asks git every time.
type Facts struct {
	mu sync.Mutex
	m  map[string]any
}

// NewFacts starts a pass.
func NewFacts() *Facts { return &Facts{m: map[string]any{}} }

// Remember is fn's answer to key, computed once in the pass f.
func Remember[T any](f *Facts, key string, fn func() T) T {
	if f == nil {
		return fn()
	}
	f.mu.Lock()
	v, ok := f.m[key]
	f.mu.Unlock()
	if ok {
		return v.(T)
	}
	r := fn()
	f.mu.Lock()
	f.m[key] = r
	f.mu.Unlock()
	return r
}
