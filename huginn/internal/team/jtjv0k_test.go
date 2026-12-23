package team

import (
	"strings"
	"testing"
)

// jtjv0k check 1: step 2 of engineer.md says which tests a member runs by
// hand and which pretest runs, and the text is no longer than it was (1875
// bytes) when the sentence was written.
func TestEngineerTextSaysByHandVersusPretest(t *testing.T) {
	text := defaultText("engineer")
	for _, want := range []string{"go test -run only the names you touch", "pretest runs the whole packages, once"} {
		if !strings.Contains(text, want) {
			t.Errorf("engineer.md lacks %q", want)
		}
	}
	if n := len(text); n > 1875 {
		t.Errorf("engineer.md is %d bytes, it was 1875: a line added to it replaces another", n)
	}
}
