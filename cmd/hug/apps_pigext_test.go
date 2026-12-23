package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"testing"

	"github.com/veridit/hug/internal/agyhooks"
	"github.com/veridit/hug/internal/hugconf"
)

// 6stht9: hug apps shows hug's PiG extension (pig/hug) as ok, missing or
// stale, and hug apps install installs it through pig's own `pig install`,
// only when pig is on PATH. hug carries the extension's source in its
// binary and writes it to <hug data dir>/pig-extension/<version>/; the
// package pig loads is that folder's pig/hug.

const pigExtRow = "PiG extension"

// fakePig is a pig on PATH that keeps its package list in a file, as
// `pig install`, `pig remove` and `pig list` do in settings.json, and logs
// every call. It starts with the user's own npm:pi-web-access.
const fakePigScript = `#!/bin/sh
echo "$*" >> "$FAKEPIG_LOG"
st="$FAKEPIG_STATE"
touch "$st"
cmd=$1
shift
src=
for a in "$@"; do case $a in -*) ;; *) src=$a ;; esac; done
case $cmd in
list)
  if [ ! -s "$st" ]; then echo "No packages installed."; exit 0; fi
  echo "User packages:"
  while IFS= read -r p; do
    echo "  $p"
    case $p in npm:*) echo "    $HOME/.pig/agent/npm/node_modules/${p#npm:}" ;; *) echo "    $p" ;; esac
  done < "$st" ;;
install)
  if [ -n "$FAKEPIG_FAIL" ]; then echo "Installing $src..."; echo "Error: go build: fake failure" >&2; exit 1; fi
  case $src in npm:*) ;; *) [ -e "$src" ] || { echo "Error: Path does not exist: $src" >&2; exit 1; } ;; esac
  echo "Installing $src..."
  grep -qxF "$src" "$st" || echo "$src" >> "$st"
  echo "Installed $src" ;;
remove|uninstall)
  grep -qxF "$src" "$st" || { echo "No matching package found for $src"; exit 1; }
  grep -vxF "$src" "$st" > "$st.tmp"
  mv "$st.tmp" "$st"
  echo "Removed $src" ;;
*) echo "fake pig: $cmd" >&2; exit 2 ;;
esac
`

type fakePigRig struct {
	home, data, state, log string
}

// pigExtHome is a temp HOME and HUG_HOME with no PiG on PATH.
func pigExtHome(t *testing.T) *fakePigRig {
	t.Helper()
	home, _ := pigHome(t)
	base := t.TempDir()
	if real, err := filepath.EvalSymlinks(base); err == nil {
		base = real
	}
	hh := filepath.Join(base, "hughome")
	t.Setenv("HUG_HOME", hh)
	t.Setenv("XDG_DATA_HOME", "")
	empty := filepath.Join(base, "nopig")
	os.MkdirAll(empty, 0o755)
	t.Setenv("PATH", empty+string(os.PathListSeparator)+"/usr/bin"+string(os.PathListSeparator)+"/bin")
	return &fakePigRig{home: home, data: filepath.Join(hh, "data"), state: filepath.Join(base, "pig-packages"), log: filepath.Join(base, "pig.log")}
}

// withFakePig puts the fake pig first on PATH, its list holding packages.
func withFakePig(t *testing.T, packages ...string) *fakePigRig {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("the fake pig is a shell script")
	}
	r := pigExtHome(t)
	bin := filepath.Join(filepath.Dir(r.state), "bin")
	os.MkdirAll(bin, 0o755)
	if err := os.WriteFile(filepath.Join(bin, "pig"), []byte(fakePigScript), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+"/usr/bin"+string(os.PathListSeparator)+"/bin")
	t.Setenv("FAKEPIG_STATE", r.state)
	t.Setenv("FAKEPIG_LOG", r.log)
	t.Setenv("FAKEPIG_FAIL", "")
	if len(packages) > 0 {
		os.WriteFile(r.state, []byte(strings.Join(packages, "\n")+"\n"), 0o644)
	}
	return r
}

func (r *fakePigRig) packages(t *testing.T) []string {
	t.Helper()
	b, _ := os.ReadFile(r.state)
	return strings.Fields(string(b))
}

// calls are the pig calls since the last calls(), without `pig list`.
func (r *fakePigRig) calls(t *testing.T) []string {
	t.Helper()
	b, _ := os.ReadFile(r.log)
	os.Remove(r.log)
	var out []string
	for _, l := range strings.Split(strings.TrimSpace(string(b)), "\n") {
		if l != "" && !strings.HasPrefix(l, "list") {
			out = append(out, l)
		}
	}
	return out
}

var pigExtPath = regexp.MustCompile(`^(.*)/pig-extension/([0-9a-f]{12})/pig/hug$`)

// The files pig builds hug's extension from: pig/hug and the two root
// packages it imports, as in the repo.
func pigExtSources(t *testing.T) map[string]string {
	t.Helper()
	out := map[string]string{}
	for _, dir := range []string{"pig/hug", "huginn/guard", "huginn/piginbox", "muninn/pigrecall"} {
		ents, err := os.ReadDir(filepath.Join("..", "..", dir))
		if err != nil {
			t.Fatal(err)
		}
		for _, e := range ents {
			if e.IsDir() || strings.HasSuffix(e.Name(), "_test.go") {
				continue
			}
			b, err := os.ReadFile(filepath.Join("..", "..", dir, e.Name()))
			if err != nil {
				t.Fatal(err)
			}
			out[dir+"/"+e.Name()] = string(b)
		}
	}
	return out
}

// sameTree fails unless root holds the repo's extension sources and a
// go.mod for module github.com/veridit/hug.
func sameTree(t *testing.T, root string) {
	t.Helper()
	for rel, want := range pigExtSources(t) {
		got, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(rel)))
		if err != nil || string(got) != want {
			t.Fatalf("%s in %s: err %v, same as the repo's %v", rel, root, err, string(got) == want)
		}
	}
	mod, err := os.ReadFile(filepath.Join(root, "go.mod"))
	if err != nil || !strings.HasPrefix(string(mod), "module github.com/veridit/hug\n") {
		t.Fatalf("root go.mod: %v\n%s", err, mod)
	}
}

// Check 1: missing, then one pig install that keeps the user's other
// packages, then ok; a second install runs no pig install and writes
// nothing.
func TestAppsPigExtensionInstallsOnceKeepsOthers(t *testing.T) {
	handMade := filepath.Join(t.TempDir(), "checkout", "pig", "hug")
	os.MkdirAll(handMade, 0o755)
	r := withFakePig(t, "npm:pi-web-access", handMade)

	got := appsLine(t, pigExtRow)
	path := toString(got["path"])
	m := pigExtPath.FindStringSubmatch(path)
	if got["status"] != "missing" || m == nil || m[1] != r.data {
		t.Fatalf("before install: %v, want missing at %s/pig-extension/<version>/pig/hug", got, r.data)
	}
	if c := r.calls(t); len(c) != 0 {
		t.Fatalf("hug apps ran pig %v, want only pig list", c)
	}

	if got := appsLine(t, pigExtRow, "install", "--dry-run"); got["action"] != "would run pig install -na "+path {
		t.Fatalf("dry run: %v", got)
	}
	if c := r.calls(t); len(c) != 0 {
		t.Fatalf("--dry-run ran pig %v", c)
	}
	if _, err := os.Stat(filepath.Join(r.data, "pig-extension")); err == nil {
		t.Fatal("--dry-run wrote the extension")
	}

	got = appsLine(t, pigExtRow, "install")
	if !strings.HasPrefix(toString(got["action"]), "installed") || got["error"] != nil {
		t.Fatalf("install: %v", got)
	}
	if c := r.calls(t); len(c) != 1 || c[0] != "install -na "+path {
		t.Fatalf("pig calls %q, want one %q", c, "install -na "+path)
	}
	sameTree(t, strings.TrimSuffix(path, "/pig/hug"))
	// (d) the user's other packages stay.
	if p := r.packages(t); len(p) != 3 || p[0] != "npm:pi-web-access" || p[1] != handMade || p[2] != path {
		t.Fatalf("pig packages after install %q, want npm:pi-web-access, %s and %s", p, handMade, path)
	}
	if got := appsLine(t, pigExtRow); got["status"] != "ok" {
		t.Fatalf("after install: %v, want ok", got)
	}

	// (c) idempotent: ok, no pig install, nothing written.
	before := treeStamp(t, r.data)
	if got := appsLine(t, pigExtRow, "install"); got["status"] != "ok" || got["action"] != nil {
		t.Fatalf("second install: %v, want ok and no action", got)
	}
	if c := r.calls(t); len(c) != 0 {
		t.Fatalf("second install ran pig %v, want none", c)
	}
	if after := treeStamp(t, r.data); after != before {
		t.Fatalf("second install rewrote files:\n%s\nthen\n%s", before, after)
	}
	if p := r.packages(t); len(p) != 3 {
		t.Fatalf("pig packages after the second install: %q", p)
	}
}

// treeStamp lists every file under root with its size and mtime.
func treeStamp(t *testing.T, root string) string {
	t.Helper()
	var b strings.Builder
	filepath.Walk(root, func(p string, fi os.FileInfo, err error) error {
		if err == nil && !fi.IsDir() {
			b.WriteString(p + " " + fi.ModTime().String() + "\n")
		}
		return nil
	})
	return b.String()
}

// Check 1, stale: an older hug's extension (another version folder) is
// replaced: the new one installed, the old one removed from pig and from
// disk, the user's packages kept. Then ok.
func TestAppsPigExtensionStaleOtherVersion(t *testing.T) {
	r := pigExtHome(t)
	old := filepath.Join(r.data, "pig-extension", "000000000000")
	oldPkg := filepath.Join(old, "pig", "hug")
	os.MkdirAll(oldPkg, 0o755)
	os.WriteFile(filepath.Join(oldPkg, "extension.go"), []byte("package hug\n"), 0o644)
	r = withFakePigAt(t, r, "npm:pi-web-access", oldPkg)

	got := appsLine(t, pigExtRow)
	path := toString(got["path"])
	if got["status"] != "stale" || pigExtPath.FindStringSubmatch(path) == nil || path == oldPkg {
		t.Fatalf("an older hug's extension installed: %v, want stale", got)
	}
	r.calls(t)
	got = appsLine(t, pigExtRow, "install")
	if !strings.HasPrefix(toString(got["action"]), "installed") {
		t.Fatalf("install over stale: %v", got)
	}
	if c := r.calls(t); len(c) != 2 || c[0] != "install -na "+path || c[1] != "remove -na "+oldPkg {
		t.Fatalf("pig calls %q, want install -na %s then remove -na %s", c, path, oldPkg)
	}
	if p := r.packages(t); len(p) != 2 || p[0] != "npm:pi-web-access" || p[1] != path {
		t.Fatalf("pig packages %q, want npm:pi-web-access and %s", p, path)
	}
	if _, err := os.Stat(old); err == nil {
		t.Fatalf("the old version's folder %s is still there", old)
	}
	if got := appsLine(t, pigExtRow); got["status"] != "ok" {
		t.Fatalf("after replacing stale: %v, want ok", got)
	}
}

// withFakePigAt is withFakePig on an existing rig (its HUG_HOME kept).
func withFakePigAt(t *testing.T, r *fakePigRig, packages ...string) *fakePigRig {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("the fake pig is a shell script")
	}
	bin := filepath.Join(filepath.Dir(r.state), "bin")
	os.MkdirAll(bin, 0o755)
	if err := os.WriteFile(filepath.Join(bin, "pig"), []byte(fakePigScript), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+"/usr/bin"+string(os.PathListSeparator)+"/bin")
	t.Setenv("FAKEPIG_STATE", r.state)
	t.Setenv("FAKEPIG_LOG", r.log)
	t.Setenv("FAKEPIG_FAIL", "")
	os.WriteFile(r.state, []byte(strings.Join(packages, "\n")+"\n"), 0o644)
	return r
}

// Check 1, stale: this hug's version folder whose files were changed is
// stale; install puts the files back.
func TestAppsPigExtensionStaleEditedFiles(t *testing.T) {
	r := withFakePig(t, "npm:pi-web-access")
	got := appsLine(t, pigExtRow, "install")
	path := toString(got["path"])
	if !strings.HasPrefix(toString(got["action"]), "installed") {
		t.Fatalf("install: %v", got)
	}
	ext := filepath.Join(path, "extension.go")
	os.WriteFile(ext, []byte("package hug // edited\n"), 0o644)
	if got := appsLine(t, pigExtRow); got["status"] != "stale" {
		t.Fatalf("edited extension.go: %v, want stale", got)
	}
	appsLine(t, pigExtRow, "install")
	sameTree(t, strings.TrimSuffix(path, "/pig/hug"))
	if got := appsLine(t, pigExtRow); got["status"] != "ok" {
		t.Fatalf("after reinstall: %v, want ok", got)
	}
	if p := r.packages(t); len(p) != 2 || p[0] != "npm:pi-web-access" || p[1] != path {
		t.Fatalf("pig packages %q", p)
	}
}

// Check 2: no pig on PATH: one line saying so, nothing written, nothing run.
func TestAppsPigExtensionLeftAloneWithoutPig(t *testing.T) {
	r := pigExtHome(t)
	got := appsLine(t, pigExtRow, "install")
	if got["status"] != "absent" || got["detail"] != "pig is not on PATH; hug leaves PiG alone" || got["action"] != nil || got["error"] != nil {
		t.Fatalf("no pig: %v, want absent with the reason and no action", got)
	}
	if _, err := os.Stat(filepath.Join(r.data, "pig-extension")); err == nil {
		t.Fatal("hug apps install wrote the PiG extension with no pig on PATH")
	}
	out := capture(t, &os.Stdout, func() { runApps([]string{"install"}) })
	var lines []string
	for _, l := range strings.Split(out, "\n") {
		if strings.HasPrefix(l, pigExtRow) {
			lines = append(lines, l)
		}
	}
	if len(lines) != 1 || !strings.Contains(lines[0], "pig is not on PATH; hug leaves PiG alone") {
		t.Fatalf("hug apps install output:\n%s\nwant one %s line saying pig is not on PATH", out, pigExtRow)
	}
}

// A failing pig install is an error with a fix line.
func TestAppsPigExtensionErrorHasFix(t *testing.T) {
	withFakePig(t)
	t.Setenv("FAKEPIG_FAIL", "1")
	got := appsLine(t, pigExtRow, "install")
	path := toString(got["path"])
	if !strings.Contains(toString(got["error"]), "fake failure") || got["fix"] != "pig install -na "+path {
		t.Fatalf("failed pig install: %v, want the error and fix: pig install -na %s", got, path)
	}
	out := capture(t, &os.Stdout, func() { runApps([]string{"install"}) })
	if !strings.Contains(out, "fake failure") || !strings.Contains(out, "\n  fix: pig install -na "+path+"\n") {
		t.Fatalf("hug apps install output:\n%s\nwant the error, then fix: pig install -na %s", out, path)
	}
}

// The copy hug embeds (cmd/hug/_pigext) is the repo's extension source.
func TestPigExtensionCopy(t *testing.T) {
	src := pigExtSources(t)
	if os.Getenv("HUG_UPDATE_GOLDEN") == "1" {
		os.RemoveAll("_pigext")
		for rel, b := range src {
			p := filepath.Join("_pigext", filepath.FromSlash(embedName(rel)))
			os.MkdirAll(filepath.Dir(p), 0o755)
			if err := os.WriteFile(p, []byte(b), 0o644); err != nil {
				t.Fatal(err)
			}
		}
	}
	have := map[string]string{}
	filepath.Walk("_pigext", func(p string, fi os.FileInfo, err error) error {
		if err == nil && !fi.IsDir() {
			rel, _ := filepath.Rel("_pigext", p)
			b, _ := os.ReadFile(p)
			have[strings.TrimSuffix(filepath.ToSlash(rel), ".embed")] = string(b)
		}
		return nil
	})
	for rel, want := range src {
		if have[rel] != want {
			t.Errorf("cmd/hug/_pigext/%s differs from %s\nfix: HUG_UPDATE_GOLDEN=1 go test -run TestPigExtensionCopy ./cmd/hug/", embedName(rel), rel)
		}
	}
	for rel := range have {
		if _, ok := src[rel]; !ok {
			t.Errorf("cmd/hug/_pigext/%s is not in the repo's extension source\nfix: HUG_UPDATE_GOLDEN=1 go test -run TestPigExtensionCopy ./cmd/hug/", rel)
		}
	}
}

// embedName is a file's name in _pigext: go:embed skips a folder with a
// go.mod (another module), so go.mod is kept as go.mod.embed.
func embedName(rel string) string {
	if filepath.Base(rel) == "go.mod" || filepath.Base(rel) == "go.sum" {
		return rel + ".embed"
	}
	return rel
}

// allAppsOK gives every MCP app target in HOME a hug server, so hug apps
// counts only the PiG extension (review round 1 of 6stht9).
func allAppsOK(t *testing.T, home string) {
	t.Helper()
	for _, a := range appTargets(home) {
		body := `{"mcpServers":{"hug":{"command":"hug","args":["mcp"]}}}`
		if a.kind == "toml" {
			body = "[mcp_servers.hug]\ncommand = \"hug\"\nargs = [\"mcp\"]\n"
		}
		os.MkdirAll(filepath.Dir(a.Path), 0o755)
		if err := os.WriteFile(a.Path, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	// hug's Antigravity hook too (sqrsna): its own row in hug apps.
	if _, _, err := agyhooks.Edit(agyhooks.Path(home), hugconf.HookCommand(agyHookBin(hugBin()), "antigravity"), true, false); err != nil {
		t.Fatal(err)
	}
}

// Round 1, change 1: every MCP app ok and only the PiG extension missing:
// hug apps counts it open, and its next line leads to the install.
func TestAppsPigExtensionOnlyOpenRowLeadsToInstall(t *testing.T) {
	noBrew(t)
	r := withFakePig(t, "npm:pi-web-access")
	allAppsOK(t, r.home)
	var code int
	out := capture(t, &os.Stdout, func() { code = runApps([]string{"--json"}) })
	var doc struct {
		Apps []map[string]any `json:"apps"`
		Open int              `json:"open"`
		Next string           `json:"next"`
	}
	if err := json.Unmarshal([]byte(out), &doc); err != nil || code != 0 {
		t.Fatalf("hug apps --json: exit %d, %v\n%s", code, err, out)
	}
	for _, a := range doc.Apps {
		want := "ok"
		if a["name"] == pigExtRow {
			want = "missing"
		}
		if a["status"] != want {
			t.Fatalf("hug apps --json: %s is %v, want %s\n%s", a["name"], a["status"], want, out)
		}
	}
	if doc.Open != 1 || doc.Next != "hug apps install" {
		t.Fatalf("hug apps --json with only the PiG extension missing: open %d, next %q; want open 1, next \"hug apps install\"\n%s", doc.Open, doc.Next, out)
	}
	text := capture(t, &os.Stdout, func() { code = runApps(nil) })
	if code != 0 || !strings.HasSuffix(text, "\nnext: hug apps install --dry-run, then hug apps install\n") {
		t.Fatalf("hug apps with only the PiG extension missing: exit %d\n%s\nwant it to end: next: hug apps install --dry-run, then hug apps install", code, text)
	}
}

// Round 1, change 2: a package pig lists from a folder under
// <data>/pig-extension/ whose name is not a 12-hex version is not an
// older hug's: not stale, not pig-removed, its folder kept.
func TestAppsPigExtensionLeavesNonVersionFolder(t *testing.T) {
	r := pigExtHome(t)
	mine := filepath.Join(r.data, "pig-extension", "mine")
	minePkg := filepath.Join(mine, "pig", "hug")
	os.MkdirAll(minePkg, 0o755)
	os.WriteFile(filepath.Join(minePkg, "extension.go"), []byte("package hug // mine\n"), 0o644)
	r = withFakePigAt(t, r, "npm:pi-web-access", minePkg)

	got := appsLine(t, pigExtRow)
	path := toString(got["path"])
	if got["status"] != "missing" {
		t.Fatalf("a package in pig-extension/mine: %v, want missing (not an older hug's)", got)
	}
	r.calls(t)
	got = appsLine(t, pigExtRow, "install")
	if !strings.HasPrefix(toString(got["action"]), "installed") || strings.Contains(toString(got["action"]), "removed") {
		t.Fatalf("install beside pig-extension/mine: %v, want installed and nothing removed", got)
	}
	if c := r.calls(t); len(c) != 1 || c[0] != "install -na "+path {
		t.Fatalf("pig calls %q, want only install -na %s", c, path)
	}
	if p := r.packages(t); len(p) != 3 || p[1] != minePkg || p[2] != path {
		t.Fatalf("pig packages %q, want npm:pi-web-access, %s and %s", p, minePkg, path)
	}
	if b, err := os.ReadFile(filepath.Join(minePkg, "extension.go")); err != nil || string(b) != "package hug // mine\n" {
		t.Fatalf("%s after install: %v %q, want it kept", minePkg, err, b)
	}
	if got := appsLine(t, pigExtRow); got["status"] != "ok" {
		t.Fatalf("after install beside pig-extension/mine: %v, want ok", got)
	}
}

// z5v6fs: pigExtEnsure is hug team's step: it installs over a stale
// extension, and does nothing when the extension is current, missing or
// pig is absent.
func TestPigExtEnsureInstallsOnlyOverStale(t *testing.T) {
	r := pigExtHome(t)
	if acted, err := pigExtEnsure(); acted || err != nil {
		t.Fatalf("no pig: acted %v err %v", acted, err)
	}
	old := filepath.Join(r.data, "pig-extension", "000000000000")
	oldPkg := filepath.Join(old, "pig", "hug")
	os.MkdirAll(oldPkg, 0o755)
	os.WriteFile(filepath.Join(oldPkg, "extension.go"), []byte("package hug\n"), 0o644)
	r = withFakePigAt(t, r, "npm:pi-web-access")
	if acted, err := pigExtEnsure(); acted || err != nil || len(r.calls(t)) != 0 {
		t.Fatalf("missing: acted %v err %v: hug must not install what the user never did", acted, err)
	}
	withFakePigAt(t, r, "npm:pi-web-access", oldPkg)
	acted, err := pigExtEnsure()
	if !acted || err != nil {
		t.Fatalf("stale: acted %v err %v, want true", acted, err)
	}
	if c := r.calls(t); len(c) != 2 || !strings.HasPrefix(c[0], "install -na ") || c[1] != "remove -na "+oldPkg {
		t.Fatalf("pig calls %q", c)
	}
	if acted, err := pigExtEnsure(); acted || err != nil || len(r.calls(t)) != 0 {
		t.Fatalf("current: acted %v err %v, want nothing", acted, err)
	}
}
