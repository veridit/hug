// Package archive writes a release archive that depends only on its content
// (a4mcvd): the same files give the same bytes on any machine, so the archive
// this Mac builds can be proven equal to the one CI published by its sha256.
//
// What made two archives of the same files differ, and what is fixed here:
//   - entry times: all 1980-01-01 00:00:00 UTC (the earliest a zip holds)
//   - owners: uid and gid 0, no names
//   - order: the folder's entries sorted by name
//   - modes: 0755 for a file with any execute bit and for folders, else 0644
//   - hard links: an entry that is the same file as an earlier one is a tar
//     link entry to it (hug, huginn, muninn), a copy in a zip
//   - the tar header format: USTAR, no PAX records (they carry times)
//   - the gzip header: no name, no time, the OS byte 255 (unknown), one level
//
// Not fixed here: the compressor itself. compress/flate and archive/zip are
// the Go version's; another Go version may write other bytes for the same
// input, so the archive is the same only where the Go version is the same (go.mod's
// toolchain line fixes that for this repository's builds).
package archive

import (
	"archive/tar"
	"archive/zip"
	"compress/gzip"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// Epoch is the time of every entry.
var Epoch = time.Date(1980, 1, 1, 0, 0, 0, 0, time.UTC)

// Level is the one gzip level.
const Level = gzip.BestCompression

type entry struct {
	rel  string // below the top folder, slash separated
	path string
	info fs.FileInfo
	link string // the earlier entry this is the same file as, "" for none
}

func entries(dir string) ([]entry, error) {
	var es []entry
	err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if p == dir {
			return nil
		}
		fi, err := os.Lstat(p)
		if err != nil {
			return err
		}
		if !fi.Mode().IsRegular() && !fi.IsDir() {
			return fmt.Errorf("%s is neither a file nor a folder: a release archive holds those only", p)
		}
		rel, _ := filepath.Rel(dir, p)
		es = append(es, entry{rel: filepath.ToSlash(rel), path: p, info: fi})
		return nil
	})
	if err != nil {
		return nil, err
	}
	sort.Slice(es, func(i, j int) bool { return es[i].rel < es[j].rel })
	for i := range es {
		if !es[i].info.Mode().IsRegular() {
			continue
		}
		for j := 0; j < i; j++ {
			if es[j].info.Mode().IsRegular() && os.SameFile(es[i].info, es[j].info) {
				es[i].link = es[j].rel
				break
			}
		}
	}
	return es, nil
}

func mode(fi fs.FileInfo) fs.FileMode {
	if fi.IsDir() || fi.Mode()&0o111 != 0 {
		return 0o755
	}
	return 0o644
}

// WriteTarGz writes the files below dir as out, inside the one folder name.
func WriteTarGz(out, name, dir string) (err error) {
	es, err := entries(dir)
	if err != nil {
		return err
	}
	f, err := os.Create(out)
	if err != nil {
		return err
	}
	defer func() {
		if e := f.Close(); err == nil {
			err = e
		}
	}()
	zw, err := gzip.NewWriterLevel(f, Level)
	if err != nil {
		return err
	}
	zw.Header = gzip.Header{OS: 255}
	tw := tar.NewWriter(zw)
	hdr := func(h tar.Header) tar.Header {
		h.ModTime, h.Format = Epoch, tar.FormatUSTAR
		return h
	}
	put := func(h tar.Header) error { h = hdr(h); return tw.WriteHeader(&h) }
	if err = put(tar.Header{Typeflag: tar.TypeDir, Name: name + "/", Mode: 0o755}); err != nil {
		return err
	}
	for _, e := range es {
		n := name + "/" + e.rel
		switch {
		case e.info.IsDir():
			err = put(tar.Header{Typeflag: tar.TypeDir, Name: n + "/", Mode: int64(mode(e.info))})
		case e.link != "":
			err = put(tar.Header{Typeflag: tar.TypeLink, Name: n, Linkname: name + "/" + e.link, Mode: int64(mode(e.info))})
		default:
			if err = put(tar.Header{Typeflag: tar.TypeReg, Name: n, Mode: int64(mode(e.info)), Size: e.info.Size()}); err != nil {
				return err
			}
			err = copyFile(tw, e.path)
		}
		if err != nil {
			return err
		}
	}
	if err = tw.Close(); err != nil {
		return err
	}
	return zw.Close()
}

// WriteZip writes the same as a zip: copies for links, deflate.
func WriteZip(out, name, dir string) (err error) {
	es, err := entries(dir)
	if err != nil {
		return err
	}
	f, err := os.Create(out)
	if err != nil {
		return err
	}
	defer func() {
		if e := f.Close(); err == nil {
			err = e
		}
	}()
	zw := zip.NewWriter(f)
	add := func(n string, e entry) error {
		h := &zip.FileHeader{Name: n, Method: zip.Deflate}
		h.SetModTime(Epoch)
		if e.info.IsDir() {
			h.Name, h.Method = n+"/", zip.Store
		}
		h.SetMode(mode(e.info))
		w, err := zw.CreateHeader(h)
		if err != nil || e.info.IsDir() {
			return err
		}
		return copyFile(w, e.path)
	}
	if err = add(name, entry{info: dirInfo{}}); err != nil {
		return err
	}
	for _, e := range es {
		if err = add(name+"/"+e.rel, e); err != nil {
			return err
		}
	}
	return zw.Close()
}

func copyFile(w io.Writer, path string) error {
	r, err := os.Open(path)
	if err != nil {
		return err
	}
	defer r.Close()
	_, err = io.Copy(w, r)
	return err
}

// Write picks the format by out's name: .zip, else .tar.gz.
func Write(out, name, dir string) error {
	if strings.HasSuffix(out, ".zip") {
		return WriteZip(out, name, dir)
	}
	return WriteTarGz(out, name, dir)
}

type dirInfo struct{ fs.FileInfo }

func (dirInfo) IsDir() bool       { return true }
func (dirInfo) Mode() fs.FileMode { return fs.ModeDir | 0o755 }
