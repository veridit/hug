package gitbranch

import (
	"strings"
	"sync"
	"sync/atomic"
)

// Ask runs git in dir and returns its trimmed output. Like every git this
// package starts, it counts as a move of the repository's refs unless its
// subcommand only reads (see Moves).
func Ask(dir string, args ...string) (string, error) {
	return (&Repository{Dir: dir}).runAt(dir, args...)
}

// moves counts the git commands this process started that may have moved a
// ref. Anything not known to only read counts: a missed read costs one more
// git process, a missed write would serve an answer from before it.
var moves atomic.Uint64

// Moves is the number of git commands this process started that may have
// moved a ref. A fact read at one value of Moves holds while it is unchanged.
func Moves() uint64 { return moves.Load() }

// RefsMoved says the process moved a ref in a way this package cannot see (git
// run elsewhere, in the same process).
func RefsMoved() { moves.Add(1) }

// NoteGit is RefsMoved unless args, the arguments of one git command, only read.
func NoteGit(args []string) {
	if !readsOnly(args) {
		RefsMoved()
	}
}

func readsOnly(args []string) bool {
	for len(args) >= 2 && (args[0] == "-C" || args[0] == "-c") {
		args = args[2:]
	}
	if len(args) == 0 {
		return false
	}
	switch args[0] {
	case "rev-parse", "merge-base", "rev-list", "show", "log", "cat-file", "diff", "ls-remote", "show-ref", "ls-files", "ls-tree", "for-each-ref", "status", "version":
		return true
	case "symbolic-ref":
		// symbolic-ref REF TARGET writes; REF alone reads.
		words := 0
		for _, a := range args[1:] {
			if !strings.HasPrefix(a, "-") {
				words++
			}
		}
		return words <= 1
	case "worktree":
		return len(args) > 1 && args[1] == "list"
	}
	return false
}

type memoKey struct{ dir, question string }

type memoVal struct {
	at  uint64
	val any
}

var (
	memoMu sync.Mutex
	memo   = map[memoKey]memoVal{}
)

// Memo is f's answer to question about the repository at dir, asked once
// while Moves holds still: a command that asks the same read-only git
// question for each task it looks at pays for it once. A command that moves
// a ref asks again. Never keep an answer past the process.
func Memo[T any](dir, question string, f func() T) T {
	k := memoKey{dir, question}
	at := Moves()
	memoMu.Lock()
	v, ok := memo[k]
	memoMu.Unlock()
	if ok && v.at == at {
		return v.val.(T)
	}
	r := f()
	memoMu.Lock()
	memo[k] = memoVal{at: at, val: r}
	memoMu.Unlock()
	return r
}
