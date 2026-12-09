//go:build windows

package sharefile

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"

	"golang.org/x/sys/windows"
)

// open shares delete as well as read and write, so a writer can rename a
// new version over the file while it is read. It opens while no replace in
// the folder runs (w3kxm2), so it never lands in a replace's gap.
func open(path string) (*os.File, error) {
	p, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return nil, &os.PathError{Op: "open", Path: path, Err: err}
	}
	unlock := lockFolder(filepath.Dir(path))
	h, err := windows.CreateFile(p, windows.GENERIC_READ,
		windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE|windows.FILE_SHARE_DELETE,
		nil, windows.OPEN_EXISTING, windows.FILE_ATTRIBUTE_NORMAL, 0)
	unlock()
	if err != nil {
		return nil, &os.PathError{Op: "open", Path: path, Err: err}
	}
	return os.NewFile(uintptr(h), path), nil
}

// replace is the rename itself. A test puts Windows' gap into it on purpose
// (w3kxm2): the name gone, the new file not linked yet.
var replace = func(r *os.Root, oldname, newname string) error { return r.Rename(oldname, newname) }

// move is the rename from another folder; a test puts the gap into it too.
var move = os.Rename

// waiting, when a test sets it, is called when an open or a replace has to
// wait for another in the same folder (w3kxm2).
var waiting func()

// rename replaces newpath with FILE_RENAME_POSIX_SEMANTICS, as os.Root does
// on Windows (Go's internal/syscall/windows Renameat): it succeeds while
// others hold newpath open with delete sharing, and they keep the old bytes.
// No open in newpath's folder runs meanwhile (lockFolder).
func rename(oldpath, newpath string) error {
	dir := filepath.Dir(newpath)
	if filepath.Dir(oldpath) != dir {
		defer lockFolder(dir)()
		return move(oldpath, newpath)
	}
	r, err := os.OpenRoot(dir)
	if err != nil {
		return err
	}
	defer r.Close()
	unlock := lockFolder(dir)
	err = replace(r, filepath.Base(oldpath), filepath.Base(newpath))
	unlock()
	if err != nil {
		if le, ok := err.(*os.LinkError); ok {
			err = le.Err
		}
		return &os.LinkError{Op: "rename", Old: oldpath, New: newpath, Err: err}
	}
	return nil
}

// lockFolder keeps opens and replaces in dir from overlapping (w3kxm2).
// Windows' replacing rename, POSIX semantics or not, takes the old name
// away before it links the new file: a few microseconds, on a loaded
// runner milliseconds, and an open in between finds no file (probe CI
// 48385982995: 9 not-found reads, each while a rename ran, the folder then
// holding only the temp files). Unix renames never leave the name empty.
// The lock is a named mutex per folder in this login session (Local\), so
// every hug process shares it; an open waits for at most the rename under
// way, a rename for the opens under way (an open, not the read after it).
// A process that dies holding it abandons it, and the next waiter owns it.
// Without the mutex (it cannot be made) the open or rename runs unlocked,
// as before.
func lockFolder(dir string) (unlock func()) {
	h := folderMutex(dir)
	if h == 0 {
		return func() {}
	}
	// A mutex belongs to the thread that took it: stay on it until released.
	runtime.LockOSThread()
	ev, err := windows.WaitForSingleObject(h, 0)
	if err == nil && ev == uint32(windows.WAIT_TIMEOUT) {
		if waiting != nil {
			waiting()
		}
		ev, err = windows.WaitForSingleObject(h, windows.INFINITE)
	}
	if err != nil || (ev != windows.WAIT_OBJECT_0 && ev != windows.WAIT_ABANDONED) {
		runtime.UnlockOSThread()
		return func() {}
	}
	return func() {
		windows.ReleaseMutex(h)
		runtime.UnlockOSThread()
	}
}

var folderMutexes = struct {
	sync.Mutex
	m map[string]windows.Handle
}{m: map[string]windows.Handle{}}

// folderMutex is dir's mutex, opened once per process and kept: one per
// folder hug reads. Windows names are case-blind, so the key is lower case.
func folderMutex(dir string) windows.Handle {
	if abs, err := filepath.Abs(dir); err == nil {
		dir = abs
	}
	key := strings.ToLower(filepath.Clean(dir))
	folderMutexes.Lock()
	defer folderMutexes.Unlock()
	if h, ok := folderMutexes.m[key]; ok {
		return h
	}
	sum := sha256.Sum256([]byte(key))
	name, err := windows.UTF16PtrFromString(`Local\hug-sharefile-` + hex.EncodeToString(sum[:16]))
	if err != nil {
		return 0
	}
	// An existing mutex comes back with ERROR_ALREADY_EXISTS and its handle.
	h, _ := windows.CreateMutex(nil, false, name)
	if h != 0 {
		folderMutexes.m[key] = h
	}
	return h
}
