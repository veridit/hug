package app

import (
	"errors"
	"fmt"
	"strings"

	"github.com/veridit/hug/muninn/internal/store"
)

// LookupError turns what a memory lookup returned into words for the user.
// Not found and hidden read the same, "no visible memory": nothing may show
// that a hidden memory exists, and ResolveAllVisible has already left hidden
// ones out of the ambiguity count. Every other error is named, with a fix.
func LookupError(ref string, err error) error {
	switch {
	case err == nil:
		return nil
	case errors.Is(err, store.ErrNotFound):
		return noVisibleMemory{}
	case errors.Is(err, store.ErrAmbiguous):
		return fmt.Errorf("%w\nfix: hug mem search WORDS, then give more characters of the id (or all of it)", err)
	case strings.Contains(err.Error(), "SQLITE_BUSY") || strings.Contains(err.Error(), "database is locked"):
		return fmt.Errorf("memory store busy while looking up %q: %w\nfix: run the same command again", ref, err)
	}
	return fmt.Errorf("memory lookup of %q failed: %w\nfix: run the same command again; if it fails again, hug mem stats", ref, err)
}

// noVisibleMemory reads exactly "no visible memory" and still answers
// errors.Is(err, store.ErrNotFound); its cause is left out, since the text
// of a store error names the ref.
type noVisibleMemory struct{}

func (noVisibleMemory) Error() string { return "no visible memory" }
func (noVisibleMemory) Unwrap() error { return store.ErrNotFound }
