package testutil

import (
	"fmt"
	"math/rand"
)

// Vocab is the 30 words Synthetic draws from.
var Vocab = []string{"deploy", "staging", "build", "cache", "index", "query", "banana", "kernel", "editor",
	"review", "branch", "commit", "schema", "migration", "latency", "token", "budget", "browser", "socket",
	"thread", "memory", "pointer", "release", "config", "secret", "network", "proxy", "docker", "postgres", "search"}

// Synthetic is made-up memory text number i: "Note i:" and 8 to 21 words
// of Vocab drawn from r. The index tests' fixtures and the reindex golden
// are built from it, so its output must not change.
func Synthetic(r *rand.Rand, i int) string {
	n := 8 + r.Intn(14)
	s := fmt.Sprintf("Note %d:", i)
	for j := 0; j < n; j++ {
		s += " " + Vocab[r.Intn(len(Vocab))]
	}
	return s + "."
}
