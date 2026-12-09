//go:build windows

package sharefile

import (
	"os"
	"path/filepath"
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
	dir := t.TempDir()
	path, tmp := filepath.Join(dir, "setup-files-x.json"), filepath.Join(dir, ".setup-files-x.json.1.tmp")
	if err := os.WriteFile(path, []byte("old"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(tmp, []byte("new"), 0o644); err != nil {
		t.Fatal(err)
	}
	gap, answered, waited := make(chan struct{}), make(chan struct{}), make(chan struct{})
	var once sync.Once
	real := replace
	replace = func(r *os.Root, oldname, newname string) error {
		if err := r.Remove(newname); err != nil {
			return err
		}
		close(gap)
		select {
		case <-answered:
		case <-waited:
		}
		return real(r, oldname, newname)
	}
	waiting = func() { once.Do(func() { close(waited) }) }
	defer func() { replace, waiting = real, nil }()
	var got []byte
	var readErr error
	go func() {
		<-gap
		got, readErr = ReadFile(path)
		close(answered)
	}()
	if err := Rename(tmp, path); err != nil {
		t.Fatal(err)
	}
	<-answered
	if readErr != nil || string(got) != "new" {
		t.Fatalf("a read while the replace had the name away got %q, %v; want %q", got, readErr, "new")
	}
}
