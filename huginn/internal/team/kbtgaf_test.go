package team

import (
	"os"
	"testing"
)

// kbtgaf: input or output on /dev/null is no terminal, so a run whose output
// is thrown away is not asked to host, open or pick.
func TestDevNullIsNoTerminal(t *testing.T) {
	null, err := os.OpenFile(os.DevNull, os.O_RDWR, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer null.Close()
	oi, oo := os.Stdin, os.Stdout
	t.Cleanup(func() { os.Stdin, os.Stdout = oi, oo })
	os.Stdin, os.Stdout = null, null
	// The default (tests replace isTerminal, so ask the original's twin).
	if defaultIsTerminal() {
		t.Fatal("input and output on /dev/null counted as a terminal")
	}
}
