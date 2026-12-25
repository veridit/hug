package archive

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

// release makes a folder like build-release.sh's: hug, two hard links to it,
// LICENSE and README.md. Its times are when says, so two folders differ in
// everything the archive must not carry.
func release(t *testing.T, when time.Time, binary string) string {
	t.Helper()
	dir := t.TempDir()
	write := func(n, text string, mode os.FileMode) {
		if err := os.WriteFile(filepath.Join(dir, n), []byte(text), mode); err != nil {
			t.Fatal(err)
		}
	}
	write("README.md", "readme\n", 0o600) // a mode the archive normalises
	write("hug", binary, 0o700)
	write("LICENSE", "license\n", 0o664)
	for _, n := range []string{"muninn", "huginn"} {
		if err := os.Link(filepath.Join(dir, "hug"), filepath.Join(dir, n)); err != nil {
			t.Skipf("no hard links here: %v", err)
		}
	}
	for _, n := range []string{"README.md", "hug", "LICENSE", "muninn", "huginn", "."} {
		os.Chtimes(filepath.Join(dir, n), when, when)
	}
	return dir
}

func sum(t *testing.T, p string) string {
	t.Helper()
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	h := sha256.Sum256(b)
	return hex.EncodeToString(h[:])
}

func TestTheSameFilesGiveTheSameBytes(t *testing.T) {
	t.Parallel()
	a := release(t, time.Now(), "binary one")
	b := release(t, time.Date(2001, 2, 3, 4, 5, 6, 0, time.UTC), "binary one")
	out := t.TempDir()
	for _, ext := range []string{".tar.gz", ".zip"} {
		if err := Write(filepath.Join(out, "a"+ext), "hug_1_x_y", a); err != nil {
			t.Fatal(err)
		}
		if err := Write(filepath.Join(out, "b"+ext), "hug_1_x_y", b); err != nil {
			t.Fatal(err)
		}
		if sa, sb := sum(t, filepath.Join(out, "a"+ext)), sum(t, filepath.Join(out, "b"+ext)); sa != sb {
			t.Errorf("%s: other times and folder, other bytes: %s vs %s", ext, sa, sb)
		}
	}
	c := release(t, time.Now(), "binary TWO")
	Write(filepath.Join(out, "c.tar.gz"), "hug_1_x_y", c)
	if sum(t, filepath.Join(out, "c.tar.gz")) == sum(t, filepath.Join(out, "a.tar.gz")) {
		t.Error("another binary gave the same archive")
	}
}

func TestTarHoldsWhatBrewNeeds(t *testing.T) {
	t.Parallel()
	dir := release(t, time.Now(), "binary one")
	out := filepath.Join(t.TempDir(), "x.tar.gz")
	if err := Write(out, "hug_1_x_y", dir); err != nil {
		t.Fatal(err)
	}
	f, _ := os.Open(out)
	defer f.Close()
	zr, err := gzip.NewReader(f)
	if err != nil {
		t.Fatal(err)
	}
	if zr.OS != 255 || !zr.ModTime.IsZero() || zr.Name != "" {
		t.Errorf("gzip header: OS %d, time %v, name %q", zr.OS, zr.ModTime, zr.Name)
	}
	type row struct {
		typ  byte
		link string
		mode int64
	}
	got := map[string]row{}
	var order []string
	tr := tar.NewReader(zr)
	for {
		h, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
		if h.Uid != 0 || h.Gid != 0 || h.Uname != "" || h.Gname != "" || !h.ModTime.Equal(Epoch) || h.Format != tar.FormatUSTAR {
			t.Errorf("%s: uid %d gid %d %q %q time %v format %v", h.Name, h.Uid, h.Gid, h.Uname, h.Gname, h.ModTime, h.Format)
		}
		got[h.Name] = row{h.Typeflag, h.Linkname, h.Mode}
		order = append(order, h.Name)
	}
	top := "hug_1_x_y/"
	// Windows keeps no executable bit, so an archive made there has none; a
	// release is built on Linux and macOS.
	exe := int64(0o755)
	if runtime.GOOS == "windows" {
		exe = 0o644
	}
	want := map[string]row{
		top:               {tar.TypeDir, "", 0o755},
		top + "LICENSE":   {tar.TypeReg, "", 0o644},
		top + "README.md": {tar.TypeReg, "", 0o644},
		top + "hug":       {tar.TypeReg, "", exe},
		top + "huginn":    {tar.TypeLink, top + "hug", exe},
		top + "muninn":    {tar.TypeLink, top + "hug", exe},
	}
	for n, w := range want {
		if got[n] != w {
			t.Errorf("%s: %+v, want %+v", n, got[n], w)
		}
	}
	if len(got) != len(want) {
		t.Errorf("entries %v", order)
	}
	for i := 1; i < len(order); i++ {
		if order[i-1] >= order[i] {
			t.Errorf("not sorted: %v", order)
		}
	}
	// And the system's own tar unpacks it as brew would: one folder, hug runs, the links are hug.
	if _, err := exec.LookPath("tar"); err != nil || runtime.GOOS == "windows" {
		return
	}
	dst := t.TempDir()
	if o, err := exec.Command("tar", "-xzf", out, "-C", dst).CombinedOutput(); err != nil {
		t.Fatalf("tar -x: %v\n%s", err, o)
	}
	hug := filepath.Join(dst, "hug_1_x_y", "hug")
	hi, err := os.Stat(hug)
	if err != nil || hi.Mode()&0o111 == 0 {
		t.Fatalf("hug is not an executable file: %v %v", hi, err)
	}
	for _, n := range []string{"muninn", "huginn"} {
		li, err := os.Stat(filepath.Join(dst, "hug_1_x_y", n))
		if err != nil || !os.SameFile(hi, li) {
			t.Errorf("%s is not a link to hug: %v", n, err)
		}
	}
}

// The tar stream itself (before gzip) is the same on every system that keeps
// an executable bit, and for every Go version: archive/tar writes it. Pinned here; the gzip of it is the Go
// version's and is compared by the release script's checksum instead.
func TestTheTarStreamIsPinned(t *testing.T) {
	t.Parallel()
	if runtime.GOOS == "windows" {
		t.Skip("Windows keeps no executable bit; a release is built on Linux and macOS")
	}
	dir := release(t, time.Now(), "binary one")
	out := filepath.Join(t.TempDir(), "x.tar.gz")
	if err := Write(out, "hug_1_x_y", dir); err != nil {
		t.Fatal(err)
	}
	f, _ := os.Open(out)
	defer f.Close()
	zr, _ := gzip.NewReader(f)
	var buf bytes.Buffer
	io.Copy(&buf, zr)
	h := sha256.Sum256(buf.Bytes())
	const want = "105192c79bc56f40b3230344c65544375a50eebf77a407f283f6273a55407a00"
	if got := hex.EncodeToString(h[:]); got != want {
		t.Errorf("the tar stream is %s, want %s: the archive's content or layout changed", got, want)
	}
}

func TestZipHoldsCopiesAndNoTimes(t *testing.T) {
	t.Parallel()
	dir := release(t, time.Now(), "binary one")
	out := filepath.Join(t.TempDir(), "x.zip")
	if err := Write(out, "hug_1_x_y", dir); err != nil {
		t.Fatal(err)
	}
	zr, err := zip.OpenReader(out)
	if err != nil {
		t.Fatal(err)
	}
	defer zr.Close()
	names := map[string]uint64{}
	for _, f := range zr.File {
		names[f.Name] = f.UncompressedSize64
		if !f.Modified.UTC().Equal(Epoch) {
			t.Errorf("%s: time %v", f.Name, f.Modified)
		}
	}
	for _, n := range []string{"hug", "huginn", "muninn"} {
		if names["hug_1_x_y/"+n] != uint64(len("binary one")) {
			t.Errorf("%s: %v", n, names)
		}
	}
}

func TestASymlinkIsRefused(t *testing.T) {
	t.Parallel()
	dir := release(t, time.Now(), "x")
	if err := os.Symlink("hug", filepath.Join(dir, "sym")); err != nil {
		t.Skip("no symlinks here")
	}
	if err := Write(filepath.Join(t.TempDir(), "x.tar.gz"), "n", dir); err == nil {
		t.Error("a symlink was archived")
	}
}
