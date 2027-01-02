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

// quietFor is how long, once the editor has ended, the pty must stay silent
// for the copy to be over: what the editor wrote is already in the pty, so
// the first quiet moment is the end.
const quietFor = 15 * time.Millisecond

// runCapturingStderr runs cmd with a pty as its stderr (vj1wrm): the editor
// still sees a terminal on fd 2, what it prints goes on to errOut as it did,
// and the last line is kept. A program the editor leaves behind (subl) may
// hold the pty open for days: nothing waits for its end of file; after the
// editor's exit what is there is read until the first quiet moment (at most
// drainFor), then the pty is closed. Our slave end stays open until then: on
// macOS what is unread goes when the last writer closes, and the editor's
// last line could be lost (crab, 480 runs). When no pty can be opened the
// editor keeps errOut and nothing is captured.
func runCapturingStderr(cmd *exec.Cmd, errOut io.Writer) (string, error) {
	master, slave, err := openPty()
	if err != nil {
		diag("openPty: %T %v", err, err)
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
	tail := &tailBuf{}
	stop := make(chan time.Time, 1)
	finished := make(chan struct{})
	go func() {
		// A panic here would take the whole program down with the terminal
		// raw: nothing captured is better than no hug.
		defer func() { _ = recover() }()
		defer close(finished)
		copyUntil(master, io.MultiWriter(errOut, tail), stop)
	}()
	werr := cmd.Wait()
	stop <- time.Now().Add(drainFor)
	<-finished
	if lastErrLine(tail.b) == "" {
		late := &tailBuf{}
		time.Sleep(50 * time.Millisecond)
		sweepPty(master, late)
		diag("lost; 50 ms later the pty holds %q; fds %d %d", late.b, master.Fd(), slave.Fd())
	}
	slave.Close()
	master.Close()
	return lastErrLine(tail.b), werr
}

// copyUntil copies the pty's output to w. It polls (select cannot hold an
// fd above 1023, and hug tui on a big board has thousands open), so it never
// blocks past stop: once stop gives its deadline it ends at the first quiet
// moment, or at the deadline.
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
		stopping := !deadline.IsZero()
		wait := 50 * time.Millisecond
		if stopping {
			if !time.Now().Before(deadline) {
				// The deadline is no reason to drop what is already
				// in the pty: this goroutine may only now get to run.
				sweepPty(master, w)
				return
			}
			wait = quietFor
		}
		fds := []unix.PollFd{{Fd: int32(fd), Events: unix.POLLIN}}
		n, err := unix.Poll(fds, int(wait/time.Millisecond))
		if err == unix.EINTR {
			continue
		}
		if err != nil {
			diag("poll err %v", err)
			return
		}
		if n == 0 {
			if stopping {
				if w.(interface{}) != nil {
					diagQuiet()
				}
				return
			}
			continue
		}
		if fds[0].Revents&(unix.POLLERR|unix.POLLNVAL) != 0 {
			diag("revents %x", fds[0].Revents)
			return
		}
		if fds[0].Revents&(unix.POLLIN|unix.POLLHUP) == 0 {
			continue
		}
		k, err := master.Read(buf)
		if k > 0 {
			_, _ = w.Write(buf[:k])
		}
		if err != nil {
			diag("read %d err %v", k, err)
			return // the pty has no writer left (EIO), or it is closed
		}
	}
}

// sweepLimit bounds what is read after the deadline: a program the editor
// left behind that keeps printing must not hold the copy.
const sweepLimit = 64 * 1024

// sweepPty reads what is already in the pty, without waiting: it polls with 0
// and stops at the first "nothing there", on an error, or after sweepLimit.
func sweepPty(master *os.File, w io.Writer) {
	fd := int(master.Fd())
	buf := make([]byte, 4096)
	for total := 0; total < sweepLimit; {
		fds := []unix.PollFd{{Fd: int32(fd), Events: unix.POLLIN}}
		n, err := unix.Poll(fds, 0)
		if err == unix.EINTR {
			continue
		}
		if err != nil || n == 0 || fds[0].Revents&(unix.POLLERR|unix.POLLNVAL) != 0 ||
			fds[0].Revents&(unix.POLLIN|unix.POLLHUP) == 0 {
			return
		}
		k, err := master.Read(buf)
		if k > 0 {
			_, _ = w.Write(buf[:k])
			total += k
		}
		if err != nil {
			return
		}
	}
}

var diag = func(string, ...any) {}
func diagQuiet() {}
