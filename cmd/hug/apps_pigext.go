package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	muninn "github.com/veridit/hug/muninn/run"
)

// hug's PiG extension (6stht9). brew ships only the hug binary, so hug
// carries the extension's source (pig/hug and the two packages it imports)
// and writes it to <hug data dir>/pig-extension/<version>/, one folder per
// version, so the one pig loads always matches the hug that wrote it.
// `hug apps install` then hands <that>/pig/hug to pig's own `pig install`.
// _pigext is a copy of the repo's files (TestPigExtensionCopy in internal/repocheck
// keeps it equal); go.mod is stored as go.mod.embed, since go:embed skips a folder
// that holds a go.mod.
//
//go:embed _pigext
var pigExtFS embed.FS

const pigExtName = "PiG extension"

// pigExtRootMod makes the written folder the module pig/hug's
// `replace github.com/veridit/hug => ../..` points at.
const pigExtRootMod = "module github.com/veridit/hug\n\ngo 1.26.4\n"

// pigExtFiles is the tree to write: slash path to bytes.
func pigExtFiles() map[string][]byte {
	out := map[string][]byte{"go.mod": []byte(pigExtRootMod)}
	fs.WalkDir(pigExtFS, "_pigext", func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		b, err := pigExtFS.ReadFile(p)
		if err != nil {
			return err
		}
		out[strings.TrimSuffix(strings.TrimPrefix(p, "_pigext/"), ".embed")] = b
		return nil
	})
	return out
}

// pigExtVersion is the first 12 hex digits of a sha256 over the tree's
// sorted paths and bytes: the version folder's name.
func pigExtVersion(files map[string][]byte) string {
	names := make([]string, 0, len(files))
	for n := range files {
		names = append(names, n)
	}
	sort.Strings(names)
	h := sha256.New()
	for _, n := range names {
		fmt.Fprintf(h, "%s\x00%d\x00", n, len(files[n]))
		h.Write(files[n])
	}
	return hex.EncodeToString(h.Sum(nil))[:12]
}

var pigExtVersionDir = regexp.MustCompile(`^[0-9a-f]{12}$`)

// pigPackage is one entry of `pig list`: the settings source and the path
// pig resolved it to.
type pigPackage struct{ source, path string }

// pigExtState is what hug apps knows about the extension.
type pigExtState struct {
	row     appTarget
	pig     string            // pig's path; "" when pig is not on PATH
	dir     string            // the version folder this hug writes
	files   map[string][]byte // what it holds
	current bool              // pig lists this version's package
	older   []pigPackage      // pig lists another version's package, older than this hug (or with no marker)
	newer   []pigPackage      // pig lists a package a newer (or equal) hug wrote: never replaced without --force
	fix     string            // for an error

	newerVersion string // the version in the newer folder's marker
}

func pigRun(pig string, timeout time.Duration, args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	c := exec.CommandContext(ctx, pig, args...)
	if home, err := os.UserHomeDir(); err == nil {
		c.Dir = home // pig's user settings only; -na ignores project files
	}
	out, err := c.CombinedOutput()
	if err != nil {
		last := strings.TrimSpace(string(out))
		if i := strings.LastIndex(last, "\n"); i >= 0 {
			last = last[i+1:]
		}
		if last == "" {
			last = err.Error()
		}
		return string(out), fmt.Errorf("pig %s: %s", strings.Join(args, " "), last)
	}
	return string(out), nil
}

// pigList parses `pig list`: a source line indented two spaces, then the
// resolved path indented four.
func pigList(out string) []pigPackage {
	var pkgs []pigPackage
	for _, l := range strings.Split(out, "\n") {
		l = strings.TrimRight(l, "\r")
		switch {
		case strings.HasPrefix(l, "    ") && len(pkgs) > 0:
			pkgs[len(pkgs)-1].path = strings.TrimSpace(l)
		case strings.HasPrefix(l, "  ") && strings.TrimSpace(l) != "":
			pkgs = append(pkgs, pigPackage{source: strings.TrimSpace(l)})
		}
	}
	return pkgs
}

// samePath compares two paths, symlinks resolved where they exist.
func samePath(a, b string) bool {
	clean := func(p string) string {
		if r, err := filepath.EvalSymlinks(p); err == nil {
			return r
		}
		return filepath.Clean(p)
	}
	return clean(a) == clean(b)
}

// underDir is the first path element of p below root, or "".
func underDir(root, p string) string {
	for _, r := range []string{filepath.Clean(root), evalOr(root)} {
		rel, err := filepath.Rel(r, evalOr(p))
		if err == nil && rel != "." && !strings.HasPrefix(rel, "..") {
			return strings.Split(filepath.ToSlash(rel), "/")[0]
		}
		rel, err = filepath.Rel(r, filepath.Clean(p))
		if err == nil && rel != "." && !strings.HasPrefix(rel, "..") {
			return strings.Split(filepath.ToSlash(rel), "/")[0]
		}
	}
	return ""
}

// pigExtMarker is the file in a version folder that says which hug wrote it
// (1szqpb): the folder's name is a content hash, which has no order.
const pigExtMarker = ".hug-version"

// hugVersion parses vYY.M.P-like versions (v2612.0.37) as three numbers.
func hugVersion(v string) ([3]int, bool) {
	var n [3]int
	parts := strings.Split(strings.TrimPrefix(strings.TrimSpace(v), "v"), ".")
	if len(parts) != 3 || !strings.HasPrefix(strings.TrimSpace(v), "v") {
		return n, false
	}
	for i, p := range parts {
		x := 0
		if p == "" {
			return n, false
		}
		for _, c := range p {
			if c < '0' || c > '9' {
				return n, false
			}
			x = x*10 + int(c-'0')
		}
		n[i] = x
	}
	return n, true
}

// leavesFolder says whether this hug (version Version) must leave the
// extension folder dir: a newer hug (or an equal version, another build)
// wrote it, by its marker. A dev build is no version and leaves any versioned
// folder. A folder with no readable marker was written by a hug before the
// marker existed: older.
func leavesFolder(dir string) (version string, leave bool) {
	b, err := os.ReadFile(filepath.Join(dir, pigExtMarker))
	if err != nil {
		return "", false
	}
	version = strings.TrimSpace(string(b))
	other, ok := hugVersion(version)
	if !ok {
		return version, false
	}
	mine, ok := hugVersion(Version)
	if !ok {
		return version, true
	}
	for i := range other {
		if other[i] != mine[i] {
			return version, other[i] > mine[i]
		}
	}
	return version, true
}

func evalOr(p string) string {
	if r, err := filepath.EvalSymlinks(p); err == nil {
		return r
	}
	return filepath.Clean(p)
}

// pigExtTreeMatches says whether dir holds files exactly.
func pigExtTreeMatches(dir string, files map[string][]byte) bool {
	for n, b := range files {
		got, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(n)))
		if err != nil || !bytes.Equal(got, b) {
			return false
		}
	}
	return true
}

// inspectPigExt: absent when pig is not on PATH (nothing read, nothing
// written); else from `pig list -na`: ok when pig lists this hug's version
// and its files match, stale when it lists another version or the files
// differ, missing when it lists none. Packages outside hug's
// pig-extension folder are the user's: not counted, never touched.
func inspectPigExt() pigExtState {
	s := pigExtState{row: appTarget{Name: pigExtName}}
	pig, err := exec.LookPath("pig")
	if err != nil {
		s.row.Status, s.row.Detail = "absent", "pig is not on PATH; hug leaves PiG alone"
		return s
	}
	s.pig = pig
	s.files = pigExtFiles()
	root := filepath.Join(muninn.DataDir(), "pig-extension")
	s.dir = filepath.Join(root, pigExtVersion(s.files))
	pkg := filepath.Join(s.dir, "pig", "hug")
	s.row.Path, s.row.Found = pkg, true
	out, err := pigRun(pig, time.Minute, "list", "-na")
	if err != nil {
		s.row.Status, s.row.Detail, s.fix = "error", err.Error(), "pig list -na"
		return s
	}
	for _, p := range pigList(out) {
		where := p.path
		if where == "" {
			where = p.source
		}
		if samePath(where, pkg) || samePath(p.source, pkg) {
			s.current = true
		} else if v := underDir(root, where); pigExtVersionDir.MatchString(v) {
			if ver, leave := leavesFolder(filepath.Join(root, v)); leave {
				s.newer = append(s.newer, p)
				s.newerVersion = ver
			} else {
				s.older = append(s.older, p)
			}
		}
	}
	switch {
	case len(s.newer) > 0:
		s.row.Status, s.row.Detail = "newer", "written by hug "+s.newerVersion+", not older than this hug "+Version+"; left as it is"
	case len(s.older) > 0:
		s.row.Status, s.row.Detail = "stale", "an older hug's extension: "+s.older[0].source
	case s.current && !pigExtTreeMatches(s.dir, s.files):
		s.row.Status, s.row.Detail = "stale", "its files differ from this hug's"
	case s.current:
		s.row.Status = "ok"
	default:
		s.row.Status = "missing"
	}
	return s
}

// pigExtStatus is hug apps' PiG extension row, for hug setup: status and
// detail, "absent" when pig is not on PATH.
func pigExtStatus() (status, detail string) {
	s := inspectPigExt()
	return s.row.Status, s.row.Detail
}

// installPigExt writes this hug's version folder (only files that differ),
// runs `pig install -na PKG` unless pig already lists it, then removes
// each older version from pig (`pig remove -na`) and from disk.
func installPigExt(s pigExtState, dry, force bool) (msg string, err error, fix string) {
	pkg := s.row.Path
	if force {
		s.older = append(s.older, s.newer...)
		s.newer = nil
	}
	var plan []string
	if !s.current {
		plan = append(plan, "pig install -na "+pkg)
	}
	for _, o := range s.older {
		plan = append(plan, "pig remove -na "+o.source)
	}
	if dry {
		if len(plan) == 0 {
			return "would rewrite " + s.dir, nil, ""
		}
		return "would run " + strings.Join(plan, ", then "), nil, ""
	}
	for n, b := range s.files {
		p := filepath.Join(s.dir, filepath.FromSlash(n))
		if got, e := os.ReadFile(p); e == nil && bytes.Equal(got, b) {
			continue
		}
		if e := os.MkdirAll(filepath.Dir(p), 0o755); e != nil {
			return "", e, "check that " + filepath.Dir(p) + " is writable, then hug apps install"
		}
		if e := writeAtomic(p, b, 0o644); e != nil {
			return "", e, "check that " + filepath.Dir(p) + " is writable, then hug apps install"
		}
	}
	// The marker first: pig must never list a folder that has none (1szqpb).
	if e := writeAtomic(filepath.Join(s.dir, pigExtMarker), []byte(Version+"\n"), 0o644); e != nil {
		return "", e, "check that " + s.dir + " is writable, then hug apps install"
	}
	var did []string
	if !s.current {
		if _, e := pigRun(s.pig, 10*time.Minute, "install", "-na", pkg); e != nil {
			return "", e, "pig install -na " + pkg
		}
		did = append(did, "installed (pig install -na "+pkg+")")
	} else {
		did = append(did, "rewrote "+s.dir)
	}
	root := filepath.Dir(s.dir)
	for _, o := range s.older {
		if _, e := pigRun(s.pig, time.Minute, "remove", "-na", o.source); e != nil {
			return "", e, "pig remove -na " + o.source
		}
		where := o.path
		if where == "" {
			where = o.source
		}
		if v := underDir(root, where); pigExtVersionDir.MatchString(v) && v != filepath.Base(s.dir) {
			os.RemoveAll(filepath.Join(root, v))
		}
		did = append(did, "removed "+o.source)
	}
	return strings.Join(did, "; ") + "; restart pig", nil, ""
}

// pigExtEnsure is hug team's step before it starts pig (z5v6fs): when the
// installed extension is stale (an older hug's, or its files differ) it
// installs this hug's, as hug apps install does, and says so. Absent (no
// pig), missing (the user never installed it) and current do nothing.
func pigExtEnsure() (bool, error) {
	s := inspectPigExt()
	if s.row.Status == "error" {
		return false, fmt.Errorf("%s", s.row.Detail)
	}
	if s.row.Status != "stale" {
		return false, nil
	}
	if _, err, _ := installPigExt(s, false, false); err != nil {
		return false, err
	}
	return true, nil
}
