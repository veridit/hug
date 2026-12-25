package textin

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const body = "line `one` $(two) \"three\" 'four'\n\n\tfive \\n six\n"

func TestStdinAndFileKeepTheBytes(t *testing.T) {
	t.Parallel()
	got, err := Stdin(strings.NewReader(body), "fix")
	if err != nil || got != body {
		t.Errorf("Stdin = %q, %v; want the bytes", got, err)
	}
	p := filepath.Join(t.TempDir(), "m.txt")
	if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	if got, err := File(p, "fix"); err != nil || got != body {
		t.Errorf("File = %q, %v; want the bytes", got, err)
	}
}

func TestNothingToReadIsAProblemWithAFix(t *testing.T) {
	t.Parallel()
	var p *Problem
	if _, err := Stdin(nil, "the fix"); !errors.As(err, &p) || p.Fix != "the fix" {
		t.Errorf("no stdin: %v", err)
	}
	if _, err := File(filepath.Join(t.TempDir(), "gone"), "the fix"); !errors.As(err, &p) {
		t.Errorf("missing file: %v", err)
	}
}
