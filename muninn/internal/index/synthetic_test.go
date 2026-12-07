package index_test

import (
	"math/rand"

	"github.com/veridit/hug/muninn/internal/testutil"
)

// vocab and synthetic are the made-up memory texts of this package's
// fixtures (testutil.Synthetic; index/scale uses it too).
var vocab = testutil.Vocab

func synthetic(r *rand.Rand, i int) string { return testutil.Synthetic(r, i) }
