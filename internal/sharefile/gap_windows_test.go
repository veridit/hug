//go:build windows

package sharefile

import (
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

// TestReadDuringReplaceGap (w3kxm2): Windows' replacing rename takes the
// old name away before it links the new file, and a reader that opens the
// name in between got "The system cannot find the file specified" (CI
// 48367650580, TestCacheWriteRacesReads: 59999 of 67536 reads; probe
// 48385982995: every not-found read came while a rename ran, and the folder
// then held only the temp files). That gap is a few milliseconds and comes
// when it likes, so here the replace opens it itself: it removes the name,
// lets a reader open, and links the new file only once the reader has its
// answer or waits for the replace. The reader must get the new bytes.
func TestReadDuringReplaceGap(t *testing.T) {
	for _, c := range []struct {
		name        string
		otherFolder bool // the temp file is in another folder (move, not replace)
		readerUpper bool // the reader spells the folder in upper case
	}{
		{name: "temp beside the file"},
		{name: "reader spells the folder in another case", readerUpper: true},
		{name: "temp in another folder", otherFolder: true},
	} {
		t.Run(c.name, func(t *testing.T) {
			dir := t.TempDir()
			path, tmp := filepath.Join(dir, "setup-files-x.json"), filepath.Join(dir, ".setup-files-x.json.1.tmp")
			if c.otherFolder {
				tmp = filepath.Join(t.TempDir(), ".setup-files-x.json.1.tmp")
			}
			readPath := path
			if c.readerUpper {
				readPath = filepath.Join(strings.ToUpper(dir), "setup-files-x.json")
			}
			if err := os.WriteFile(path, []byte("old"), 0o644); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(tmp, []byte("new"), 0o644); err != nil {
				t.Fatal(err)
			}
			gap, answered, waited := make(chan struct{}), make(chan struct{}), make(chan struct{})
			var once sync.Once
			// The gap: the name is gone until the reader has its answer or
			// waits for this rename.
			hold := func() {
				close(gap)
				select {
				case <-answered:
				case <-waited:
				}
			}
			realReplace, realMove := replace, move
			replace = func(r *os.Root, oldname, newname string) error {
				if err := r.Remove(newname); err != nil {
					return err
				}
				hold()
				return realReplace(r, oldname, newname)
			}
			move = func(oldpath, newpath string) error {
				if err := os.Remove(newpath); err != nil {
					return err
				}
				hold()
				return realMove(oldpath, newpath)
			}
			waiting = func() { once.Do(func() { close(waited) }) }
			defer func() { replace, move, waiting = realReplace, realMove, nil }()
			var got []byte
			var readErr error
			go func() {
				<-gap
				got, readErr = ReadFile(readPath)
				close(answered)
			}()
			if err := Rename(tmp, path); err != nil {
				t.Fatal(err)
			}
			<-answered
			if readErr != nil || string(got) != "new" {
				t.Fatalf("a read while the replace had the name away got %q, %v; want %q", got, readErr, "new")
			}
		})
	}
}
