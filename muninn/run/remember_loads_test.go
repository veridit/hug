package run

import (
	"strings"
	"testing"

	"github.com/veridit/hug/muninn/internal/ingest"
)

// jpt1cq step 1: one remember parses the native store once. memories.json
// is the whole store (26.9 MB on Jørgen's machine): each full parse
// allocated ~220 MB, and a remember did three (the duplicate check, the
// write, the readback; or for a repeat, the check, the batch and its
// merge-save), so a hug mcp that remembered once held ~270 MB of heap. When
// no other writer touched the file in between, the write and the readback
// use what the duplicate check read.
func TestRememberReadsStoreOnce(t *testing.T) {
	memHome(t)
	rememberN(t, 3)
	if _, _, code := runCLI(t, "", "index"); code != 0 {
		t.Fatal("index failed")
	}
	const text = "jpt1cq: a fact remembered once, then again"
	for _, c := range []struct{ what, want string }{{"a new memory", "remembered "}, {"the same text again (reinforce)", "reinforced "}} {
		before := ingest.Loads.Load()
		out, errOut, code := runCLI(t, "", "remember", "--place", "global", text)
		if code != 0 || !strings.Contains(out, c.want) {
			t.Fatalf("remember %s: exit %d, want %q\n%s%s", c.what, code, c.want, out, errOut)
		}
		if n := ingest.Loads.Load() - before; n != 1 {
			t.Errorf("remember %s parsed the store %d times, want 1", c.what, n)
		}
	}
}
