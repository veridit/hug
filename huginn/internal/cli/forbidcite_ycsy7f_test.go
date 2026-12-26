package cli

import (
	"strings"
	"testing"

	"github.com/veridit/hug/internal/shellquote"
)

// ycsy7f: the line that forbids citing the scratch folder is the text it always
// was in a POSIX shell, and in PowerShell has no printf and no &&.
func TestForbidCiteLineInEachShell(t *testing.T) {
	t.Parallel()
	posix := forbidCiteLine(shellquote.POSIX, ".jcode/scratch/")
	want := "printf '\\nforbid_cite = [\".jcode/scratch/\"]\\n' >> .hug/tasks/hug.toml && git -C .hug/tasks add hug.toml && git -C .hug/tasks commit -m 'hug.toml: forbid_cite .jcode/scratch/' hug.toml && hug task lint --code forbidden-citation"
	if posix != want {
		t.Errorf("POSIX line changed:\n got %q\nwant %q", posix, want)
	}
	ps := forbidCiteLine(shellquote.PowerShell, ".jcode/scratch/")
	if strings.Contains(ps, "&&") || strings.Contains(ps, "printf") {
		t.Errorf("PowerShell line has && or printf: %q", ps)
	}
	if !strings.HasPrefix(ps, "Add-Content -ErrorAction Stop -LiteralPath .hug/tasks/hug.toml -Value (\"`nforbid_cite = [`\".jcode/scratch/`\"]\"); if ($?) { git -C .hug/tasks add hug.toml; if ($?) {") {
		t.Errorf("PowerShell line: %q", ps)
	}
}
