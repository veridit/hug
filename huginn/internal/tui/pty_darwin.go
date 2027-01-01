package tui

import (
	"errors"
	"os"
	"syscall"
	"time"
	"unsafe"

	"golang.org/x/sys/unix"
)

// openPty opens a pseudo-terminal pair, never anyone's controlling terminal
// (O_NOCTTY) and close-on-exec (os.OpenFile's default).
func openPty() (master, slave *os.File, err error) {
	master, err = openPtmx()
	if err != nil {
		return nil, nil, err
	}
	fd := master.Fd()
	if _, _, e := syscall.Syscall(syscall.SYS_IOCTL, fd, unix.TIOCPTYGRANT, 0); e != 0 {
		master.Close()
		return nil, nil, e
	}
	if _, _, e := syscall.Syscall(syscall.SYS_IOCTL, fd, unix.TIOCPTYUNLK, 0); e != 0 {
		master.Close()
		return nil, nil, e
	}
	var name [128]byte
	if _, _, e := syscall.Syscall(syscall.SYS_IOCTL, fd, unix.TIOCPTYGNAME, uintptr(unsafe.Pointer(&name[0]))); e != 0 {
		master.Close()
		return nil, nil, e
	}
	n := 0
	for n < len(name) && name[n] != 0 {
		n++
	}
	slave, err = os.OpenFile(string(name[:n]), os.O_RDWR|syscall.O_NOCTTY, 0)
	if err != nil {
		master.Close()
		return nil, nil, err
	}
	return master, slave, nil
}

// openAgain is how often openPtmx opens before it gives up.
const openAgain = 100

// openPtmx opens /dev/ptmx. When several are opened at the same moment macOS
// can answer with its internal EREDRIVEOPEN (-6, "open it again"), which was
// never meant to reach a program: it is opened again. Any other error stands.
func openPtmx() (f *os.File, err error) {
	for i := 0; i < openAgain; i++ {
		f, err = os.OpenFile("/dev/ptmx", os.O_RDWR|syscall.O_NOCTTY, 0)
		var e syscall.Errno
		if !errors.As(err, &e) || int32(e) != -6 {
			return f, err
		}
		time.Sleep(time.Millisecond)
	}
	return f, err
}
