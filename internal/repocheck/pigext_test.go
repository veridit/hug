package repocheck

import (
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

// 9xy2pf: cmd/hug/_pigext is the copy of the PiG extension's source that hug
// embeds (6stht9). The check lives here, in the package every review runs
// (./internal/repocheck), not in cmd/hug: on 2026-12-25 a land went red on
// Windows because a changed huginn/piginbox file had no regenerated copy and
// nobody ran cmd/hug, where no file had changed.

// pigExtDirs are the repo folders the embedded extension copies, each file but
// tests, and where each lands in the copy (the same relative path).
var pigExtDirs = []string{"pig/hug", "huginn/guard", "huginn/piginbox", "muninn/pigrecall", "huginn/pigusage", "huginn/pigusage/pace"}

const pigExtFix = "fix: HUG_UPDATE_GOLDEN=1 go test -run TestPigExtensionCopy ./internal/repocheck/ (rewrites cmd/hug/_pigext), then commit it"

// pigExtEmbedName is a file's name in _pigext: go:embed skips a folder with a
// go.mod (another module), so go.mod and go.sum are kept with .embed added.
func pigExtEmbedName(rel string) string {
	if b := filepath.Base(rel); b == "go.mod" || b == "go.sum" {
		return rel + ".embed"
	}
	return rel
}

// pigExtSource is the repo's extension source under root: slash path to bytes.
func pigExtSource(root string) (map[string]string, error) {
	out := map[string]string{}
	for _, dir := range pigExtDirs {
		ents, err := os.ReadDir(filepath.Join(root, filepath.FromSlash(dir)))
		if err != nil {
			return nil, err
		}
		for _, e := range ents {
			if e.IsDir() || strings.HasSuffix(e.Name(), "_test.go") {
				continue
			}
			b, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(dir), e.Name()))
			if err != nil {
				return nil, err
			}
			out[dir+"/"+e.Name()] = string(b)
		}
	}
	return out, nil
}

// pigExtDiff lists what differs between the source under root and the copy
// in copyDir, each as one line naming the file; empty when they are equal.
func pigExtDiff(root, copyDir string) ([]string, error) {
	src, err := pigExtSource(root)
	if err != nil {
		return nil, err
	}
	have := map[string]string{}
	filepath.Walk(copyDir, func(p string, fi os.FileInfo, err error) error {
		if err == nil && !fi.IsDir() {
			rel, _ := filepath.Rel(copyDir, p)
			b, _ := os.ReadFile(p)
			have[strings.TrimSuffix(filepath.ToSlash(rel), ".embed")] = string(b)
		}
		return nil
	})
	var out []string
	for rel, want := range src {
		got, ok := have[rel]
		switch {
		case !ok:
			out = append(out, "cmd/hug/_pigext/"+pigExtEmbedName(rel)+" is missing: "+rel+" has no copy")
		case got != want:
			out = append(out, "cmd/hug/_pigext/"+pigExtEmbedName(rel)+" differs from "+rel)
		}
	}
	for rel := range have {
		if _, ok := src[rel]; !ok {
			out = append(out, "cmd/hug/_pigext/"+pigExtEmbedName(rel)+" is not in the repo's extension source")
		}
	}
	sort.Strings(out)
	return out, nil
}

// pigExtWrite rewrites copyDir from the source under root.
func pigExtWrite(root, copyDir string) error {
	src, err := pigExtSource(root)
	if err != nil {
		return err
	}
	if err := os.RemoveAll(copyDir); err != nil {
		return err
	}
	for rel, b := range src {
		p := filepath.Join(copyDir, filepath.FromSlash(pigExtEmbedName(rel)))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(p, []byte(b), 0o644); err != nil {
			return err
		}
	}
	return nil
}

// The copy hug embeds (cmd/hug/_pigext) is the repo's extension source.
func TestPigExtensionCopy(t *testing.T) {
	root, copyDir := filepath.Join("..", ".."), filepath.Join("..", "..", "cmd", "hug", "_pigext")
	if os.Getenv("HUG_UPDATE_GOLDEN") == "1" {
		if err := pigExtWrite(root, copyDir); err != nil {
			t.Fatal(err)
		}
	}
	diff, err := pigExtDiff(root, copyDir)
	if err != nil {
		t.Fatal(err)
	}
	if len(diff) > 0 {
		t.Fatalf("the embedded PiG extension is not the repo's source:\n%s\n%s", strings.Join(diff, "\n"), pigExtFix)
	}
}

// The check itself: a changed file, a new file with no copy (huginn/piginbox/
// widget.go) and a copy with no source each fail, naming the file.
func TestPigExtensionCopyCheckSeesEachKindOfDrift(t *testing.T) {
	root, copyDir := t.TempDir(), filepath.Join(t.TempDir(), "_pigext")
	put := func(rel, body string) {
		p := filepath.Join(root, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	for _, d := range pigExtDirs {
		put(d+"/a.go", "package a\n")
	}
	put("pig/hug/go.mod", "module x\n")
	if err := pigExtWrite(root, copyDir); err != nil {
		t.Fatal(err)
	}
	if d, err := pigExtDiff(root, copyDir); err != nil || len(d) != 0 {
		t.Fatalf("a fresh copy differs: %v %v", d, err)
	}
	if _, err := os.Stat(filepath.Join(copyDir, "pig", "hug", "go.mod.embed")); err != nil {
		t.Fatalf("go.mod is not kept as go.mod.embed: %v", err)
	}
	put("huginn/piginbox/a.go", "package a // changed\n")
	put("huginn/piginbox/widget.go", "package a\n")
	put("huginn/piginbox/a_test.go", "package a\n") // tests are not copied
	if err := os.WriteFile(filepath.Join(copyDir, "huginn", "guard", "gone.go"), []byte("package a\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	d, err := pigExtDiff(root, copyDir)
	if err != nil {
		t.Fatal(err)
	}
	got := strings.Join(d, "\n")
	for _, want := range []string{
		"cmd/hug/_pigext/huginn/piginbox/a.go differs from huginn/piginbox/a.go",
		"cmd/hug/_pigext/huginn/piginbox/widget.go is missing: huginn/piginbox/widget.go has no copy",
		"cmd/hug/_pigext/huginn/guard/gone.go is not in the repo's extension source",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("the check does not report %q:\n%s", want, got)
		}
	}
	if strings.Contains(got, "a_test.go") || len(d) != 3 {
		t.Errorf("want exactly the three differences:\n%s", got)
	}
}
