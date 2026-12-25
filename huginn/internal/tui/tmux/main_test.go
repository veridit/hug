// Package tmux holds the TUI's real-terminal tests: the hug binary run in
// tmux, its screens captured and judged. They were in package tui; they
// moved here (c38qet) because go test gives each package its own 10
// minutes, and under -race on CI the tui package's model tests and these
// together reached 585-600 s. These tests use the binary only, never
// tui's internals; the few test helpers they shared with tui's own tests
// are copied below, unchanged. Goldens and boards stay in
// huginn/internal/tui/testdata (testdataDir), where they were.
package tmux

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"sync"
	"testing"
	"unicode/utf8"

	"github.com/veridit/hug/internal/gitquiet"
	"github.com/veridit/hug/internal/homeguard"
	"github.com/veridit/hug/internal/tmuxtest"
)

// testdataDir is huginn/internal/tui/testdata: the goldens and boards
// these tests read, from tui's tests' time.
var testdataDir = filepath.Join("..", "testdata")

func TestMain(m *testing.M) {
	gitquiet.Setenv() // hnax43
	// A tmux server left by a test run that died (wacc33) ends here.
	if runtime.GOOS != "windows" {
		if reaped, err := tmuxtest.Reap(); err != nil {
			fmt.Fprintln(os.Stderr, "tmux orphan sweep:", err)
		} else if len(reaped) > 0 {
			fmt.Fprintf(os.Stderr, "tmux orphan sweep: SIGTERM to %v\n", reaped)
		}
	}
	// The caller's PI_*, JCODE_* and ANTIGRAVITY_* are not the tests' (nce5kz).
	restore := homeguard.ClearHarnessVars()
	code := m.Run()
	restore()
	// A skipped screen test is said where go test would hide it (hx6xj7).
	skipped := theLoadGate.skippedTests()
	if report := skipReport(skipped); report != "" {
		fmt.Fprintln(os.Stderr, report)
	}
	code = strictExit(code, skipped, os.Getenv("HUG_TMUX_STRICT") == "1")
	builds.Lock()
	if builds.dir != "" {
		os.RemoveAll(builds.dir)
	}
	builds.Unlock()
	os.Exit(code)
}

// builds holds each binary the tests ask for, built once per test
// process: go build of ./cmd/huginn took 1.6-6 s here and more on CI, and
// 15 tests each built the same one (c38qet).
var builds struct {
	sync.Mutex
	dir  string
	done map[string]string // "main|ldflags": the built binary
}

// buildHug puts at path the binary go build makes of main, a path from
// the module root (./huginn/cmd/huginn, ./cmd/hug), with ldflags if any: built on first use, then linked (or
// copied) to path. path keeps the file name a test gave its binary, which
// the binary reads (os.Executable: a huginn spawns without "task").
func buildHug(t *testing.T, path, main, ldflags string) {
	t.Helper()
	key := main + "|" + ldflags
	builds.Lock()
	defer builds.Unlock()
	built, ok := builds.done[key]
	if !ok {
		if builds.dir == "" {
			dir, err := os.MkdirTemp(os.Getenv("JCODE_SCRATCH_DIR"), "hug-tmux-bin-")
			if err != nil {
				t.Fatal(err)
			}
			builds.dir, builds.done = dir, map[string]string{}
		}
		built = filepath.Join(builds.dir, fmt.Sprintf("%d", len(builds.done)), filepath.Base(main))
		args := []string{"-n", "19", "env", "GOMAXPROCS=2", "GOFLAGS=-p=2", "go", "build"}
		if ldflags != "" {
			args = append(args, "-ldflags", ldflags)
		}
		build := exec.Command("nice", append(args, "-o", built, main)...)
		build.Dir = filepath.Join("..", "..", "..", "..") // the module root
		if out, err := build.CombinedOutput(); err != nil {
			t.Fatalf("build %s %s: %v\n%s", main, ldflags, err, out)
		}
		builds.done[key] = built
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Link(built, path); err == nil {
		return
	}
	copyFile(t, built, path, 0o755)
}

func copyFile(t *testing.T, from, to string, mode os.FileMode) {
	t.Helper()
	in, err := os.Open(from)
	if err != nil {
		t.Fatal(err)
	}
	defer in.Close()
	out, err := os.OpenFile(to, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, mode)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		t.Fatal(err)
	}
	if err := out.Close(); err != nil {
		t.Fatal(err)
	}
}

// The helpers below are tui's test helpers, copied unchanged.

// png1 is a 1x1 PNG: the smallest real image.
var png1 = []byte("\x89PNG\r\n\x1a\n\x00\x00\x00\rIHDR\x00\x00\x00\x01\x00\x00\x00\x01\x08\x06\x00\x00\x00\x1f\x15\xc4\x89\x00\x00\x00\rIDATx\x9cc\xf8\x0f\x00\x00\x01\x01\x00\x05\x18\xd8N\x00\x00\x00\x00IEND\xaeB`\x82")

// cell is what a terminal draws a character with.
type cell struct {
	bold, underline, bg bool
	fg                  string
}

// sgrAt is the attributes in effect at column col of a one-line s.
func sgrAt(s string, col int) cell {
	var c cell
	for _, code := range regexp.MustCompile(`\x1b\[([0-9;]*)m`).FindAllStringSubmatch(cellAt(s, col), -1) {
		ps := strings.Split(code[1], ";")
		for i := 0; i < len(ps); i++ {
			switch p := ps[i]; {
			case p == "" || p == "0":
				c = cell{}
			case p == "1":
				c.bold = true
			case p == "22":
				c.bold = false
			case p == "4":
				c.underline = true
			case p == "24":
				c.underline = false
			case p == "39":
				c.fg = ""
			case p == "49":
				c.bg = false
			case (p == "38" || p == "48") && i+4 < len(ps) && ps[i+1] == "2":
				if p == "38" {
					c.fg = strings.Join(ps[i:i+5], ";")
				} else {
					c.bg = true
				}
				i += 4
			case len(p) == 2 && p[0] == '4', len(p) == 3 && p[:2] == "10":
				c.bg = true // 40-47, 100-107
			case len(p) == 2 && (p[0] == '3' || p[0] == '9'):
				c.fg = p
			}
		}
	}
	return c
}

// cellAt is the visible character at column col of a one-line s, after
// the codes in effect for it (those since the last reset).
func cellAt(s string, col int) string {
	active, at := "", 0
	for i := 0; i < len(s); {
		if s[i] == 0x1b {
			j := strings.IndexByte(s[i:], 'm')
			if j < 0 {
				break
			}
			if code := s[i : i+j+1]; code == "\x1b[0m" || code == "\x1b[m" {
				active = ""
			} else {
				active += code
			}
			i += j + 1
			continue
		}
		_, n := utf8.DecodeRuneInString(s[i:])
		if at == col {
			return active + s[i:i+n]
		}
		at++
		i += n
	}
	return ""
}

func goldenFile(t *testing.T, path, text string) {
	t.Helper()
	if os.Getenv("HUG_UPDATE_GOLDEN") == "1" {
		_ = os.MkdirAll(filepath.Dir(path), 0o755)
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	want, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("%v\nfix: HUG_UPDATE_GOLDEN=1 go test -run %s ./huginn/internal/tui/tmux/", err, t.Name())
	}
	if text != strings.ReplaceAll(string(want), "\r\n", "\n") {
		t.Fatalf("differs from %s:\n%s", path, text)
	}
}
