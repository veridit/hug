//go:build linux || darwin

package tui

import (
	"io"
	"os"
	"os/exec"
	"time"

	"golang.org/x/sys/unix"
)

// drainFor is how long what the editor printed is read after it has ended.
const drainFor = 200 * time.Millisecond

// runCapturingStderr runs cmd with a pty as its stderr (vj1wrm): the editor
// still sees a terminal on fd 2, what it prints goes on to errOut as it did,
// and the last line is kept. A program the editor leaves behind (subl) may
// hold the pty open for days: nothing waits for its end of file; after the
// editor's exit what is there is read for drainFor, then the pty is closed.
// When no pty can be opened the editor keeps errOut and nothing is captured.
func runCapturingStderr(cmd *exec.Cmd, errOut io.Writer) (string, error) {
	master, slave, err := openPty()
	if err != nil {
		cmd.Stderr = errOut
		return "", cmd.Run()
	}
	if ws, e := unix.IoctlGetWinsize(int(os.Stdout.Fd()), unix.TIOCGWINSZ); e == nil {
		_ = unix.IoctlSetWinsize(int(slave.Fd()), unix.TIOCSWINSZ, ws)
	}
	cmd.Stderr = slave
	if err := cmd.Start(); err != nil {
		slave.Close()
		master.Close()
		return "", err
	}
	slave.Close() // ours: only the editor (and what it starts) holds it now
	tail := &tailBuf{}
	stop := make(chan time.Time, 1)
	finished := make(chan struct{})
	go func() {
		defer close(finished)
		copyUntil(master, io.MultiWriter(errOut, tail), stop)
	}()
	werr := cmd.Wait()
	stop <- time.Now().Add(drainFor)
	<-finished
	master.Close()
	return lastErrLine(tail.b), werr
}

// copyUntil copies the pty's output to w. It reads only what select says is
// there, so it never blocks past stop: after stop gives its deadline it ends
// at the first quiet moment, or at the deadline.
func copyUntil(master *os.File, w io.Writer, stop <-chan time.Time) {
	fd := int(master.Fd())
	buf := make([]byte, 4096)
	var deadline time.Time
	for {
		if deadline.IsZero() {
			select {
			case deadline = <-stop:
			default:
			}
		}
		quiet := !deadline.IsZero()
		if quiet && !time.Now().Before(deadline) {
			return
		}
		var set unix.FdSet
		set.Set(fd)
		tv := unix.NsecToTimeval(int64(50 * time.Millisecond))
		n, err := unix.Select(fd+1, &set, nil, nil, &tv)
		if err == unix.EINTR {
			continue
		}
		if err != nil {
			return
		}
		if n == 0 {
			if quiet {
				return
			}
			continue
		}
		k, err := master.Read(buf)
		if k > 0 {
			_, _ = w.Write(buf[:k])
		}
		if err != nil {
			return // the pty has no writer left (EIO), or it is closed
		}
	}
}
