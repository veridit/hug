package task

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

// mmfw71 (crab 21:05): an old hug writing a board a newer hug has written
// lost what it could not read (p87ngv: a pre-q2adr8 hug wrote questions
// into a board that had them). hug.toml says format = N, the newest task
// format its writers used; a hug whose Format is lower writes nothing, a
// board below this hug's Format is raised with the first write.

func formatBoard(t *testing.T, toml string) (dir, file string) {
	t.Helper()
	dir = t.TempDir()
	if toml != "" {
		if e := os.WriteFile(filepath.Join(dir, ConfigName), []byte(toml), 0o644); e != nil {
			t.Fatal(e)
		}
	}
	return dir, filepath.Join(dir, "A", "abc123.md")
}

func TestWriteRefusesNewerFormat(t *testing.T) {
	dir, file := formatBoard(t, "layout = 3\nformat = 99\n")
	e := AtomicWrite(file, []byte("x"))
	if e == nil {
		t.Fatal("wrote into a board whose format is newer than this hug's")
	}
	for _, want := range []string{"newer than this hug", "format 99", "fix: brew upgrade veridit/tap/hug, then R in hug tui"} {
		if !strings.Contains(e.Error(), want) {
			t.Errorf("error lacks %q:\n%s", want, e)
		}
	}
	if _, e := os.Stat(file); e == nil {
		t.Error("the file was written anyway")
	}
	if b, _ := os.ReadFile(filepath.Join(dir, ConfigName)); string(b) != "layout = 3\nformat = 99\n" {
		t.Errorf("hug.toml changed: %q", b)
	}
}

func TestWriteRaisesLowerFormat(t *testing.T) {
	for _, from := range []string{"layout = 3\n", "layout = 3\nformat = 0\n"} {
		dir, file := formatBoard(t, from)
		if e := AtomicWrite(file, []byte("x")); e != nil {
			t.Fatal(e)
		}
		b, _ := os.ReadFile(filepath.Join(dir, ConfigName))
		n, e := FormatOf(string(b))
		if e != nil || n != Format {
			t.Errorf("from %q: hug.toml %q reads format %d, %v; want %d", from, b, n, e, Format)
		}
		if l, _ := LayoutOf(string(b)); l != 3 {
			t.Errorf("from %q: layout lost: %q", from, b)
		}
	}
	// The same format and a board with no hug.toml are left alone.
	dir, file := formatBoard(t, "layout = 3\nformat = "+strconv.Itoa(Format)+"\n")
	before, _ := os.ReadFile(filepath.Join(dir, ConfigName))
	if e := AtomicWrite(file, []byte("x")); e != nil {
		t.Fatal(e)
	}
	if after, _ := os.ReadFile(filepath.Join(dir, ConfigName)); string(after) != string(before) {
		t.Errorf("hug.toml rewritten at the same format: %q", after)
	}
	_, file = formatBoard(t, "")
	if e := AtomicWrite(file, []byte("x")); e != nil {
		t.Fatal(e)
	}
}

func TestFormatOfAndWithFormat(t *testing.T) {
	for _, c := range []struct {
		text string
		want int
		bad  bool
	}{{"", 0, false}, {"layout = 3\n", 0, false}, {"layout = 3\nformat = 4\n", 4, false}, {"[board]\nformat = 9\n", 0, false}, {"format = x\n", 0, true}} {
		n, e := FormatOf(c.text)
		if (e != nil) != c.bad || n != c.want {
			t.Errorf("FormatOf(%q) = %d, %v", c.text, n, e)
		}
	}
	got := WithFormat("layout = 3\n\n[board]\ncoordinator = \"crab\"\n", 5)
	if got != "layout = 3\nformat = 5\n\n[board]\ncoordinator = \"crab\"\n" && !strings.HasPrefix(got, "format = 5\n") {
		t.Errorf("WithFormat: %q", got)
	}
	if n, _ := FormatOf(got); n != 5 {
		t.Errorf("WithFormat did not stick: %q", got)
	}
	if got := WithFormat("format = 2\nlayout = 3\n", 5); got != "format = 5\nlayout = 3\n" {
		t.Errorf("WithFormat on an existing key: %q", got)
	}
}

// The gate: Format must rise when what task files may contain changes.
// A hug that adds a front-matter key or a section writes files an older
// hug misreads; the older hug can only know by the number. This fails when
// the fingerprint moves without a bump, and names the bump.
func TestFormatFingerprintGate(t *testing.T) {
	got := FormatFingerprint(t)
	if got != formatFingerprint {
		t.Fatalf("what task files may contain changed (the front-matter keys Parse reads, the sections, the states, the types).\nfix: raise Format in huginn/internal/task/format.go (now %d) and set formatFingerprint to %q, in one commit with the change; a hug that writes the new shape must not be undone by an older one (mmfw71)", Format, got)
	}
}

// FormatFingerprint hashes what task files may contain: the front-matter
// keys Parse reads (the case labels of parseFrontmatter's switch, read from
// the source so a new key cannot be forgotten), the section names and
// order, the states and the types.
func FormatFingerprint(t *testing.T) string {
	t.Helper()
	src, e := os.ReadFile("frontmatter.go")
	if e != nil {
		t.Fatal(e)
	}
	var keys []string
	for _, m := range regexp.MustCompile(`(?m)^\t\tcase ("[a-z_]+"(?:, "[a-z_]+")*):`).FindAllStringSubmatch(string(src), -1) {
		keys = append(keys, m[1])
	}
	if len(keys) < 20 {
		t.Fatalf("found %d front-matter case labels in frontmatter.go, want at least 20: the gate reads the wrong thing", len(keys))
	}
	b, e := json.Marshal(struct {
		Keys                                     []string
		SectionOrder, TailSections, Descriptions []string
		States, Types                            []string
	}{keys, SectionOrder, TailSections, DescriptionSections, StateList, Types})
	if e != nil {
		t.Fatal(e)
	}
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])[:16]
}
