package harness

import (
	"bytes"
	"encoding/binary"
	"errors"
	"net"
	"syscall"
	"time"

	"golang.org/x/sys/unix"
)

const ownerSupported = true

// procArgsEnv is a process's argv and environment from sysctl
// kern.procargs2: argc, the executable path, NUL padding, argv, env.
// Another user's process, or one gone, gives nothing.
func procArgsEnv(pid int) ([]string, map[string]string) {
	b, err := unix.SysctlRaw("kern.procargs2", pid)
	if err != nil || len(b) < 4 {
		return nil, nil
	}
	argc := int(binary.LittleEndian.Uint32(b[:4]))
	b = b[4:]
	i := bytes.IndexByte(b, 0) // the executable path
	if i < 0 {
		return nil, nil
	}
	b = b[i:]
	for len(b) > 0 && b[0] == 0 {
		b = b[1:]
	}
	var args, env []string
	for _, s := range bytes.Split(b, []byte{0}) {
		if len(args) < argc {
			args = append(args, string(s))
			continue
		}
		if len(s) == 0 {
			break
		}
		env = append(env, string(s))
	}
	return args, envMap(env)
}

// peerPID is the pid of the process listening on the Unix socket at path
// (LOCAL_PEERPID), 0 when nothing answers.
func peerPID(path string) int {
	c, err := net.DialTimeout("unix", path, time.Second)
	if err != nil {
		return 0
	}
	defer c.Close()
	raw, err := c.(*net.UnixConn).SyscallConn()
	if err != nil {
		return 0
	}
	pid := 0
	raw.Control(func(fd uintptr) {
		pid, _ = unix.GetsockoptInt(int(fd), unix.SOL_LOCAL, unix.LOCAL_PEERPID)
	})
	return pid
}

// PIDRunning reports whether process pid exists.
func PIDRunning(pid int) bool {
	err := syscall.Kill(pid, 0)
	return err == nil || errors.Is(err, syscall.EPERM)
}

// ParentPID is process pid's parent (kern.proc.pid), 0 when unknown.
func ParentPID(pid int) int {
	k, err := unix.SysctlKinfoProc("kern.proc.pid", pid)
	if err != nil || k == nil {
		return 0
	}
	return int(k.Eproc.Ppid)
}

// ProcName is process pid's executable name (kern.proc.pid p_comm, at most
// 16 bytes), "" when unknown.
func ProcName(pid int) string {
	k, err := unix.SysctlKinfoProc("kern.proc.pid", pid)
	if err != nil || k == nil {
		return ""
	}
	b := make([]byte, 0, len(k.Proc.P_comm))
	for _, c := range k.Proc.P_comm {
		if c == 0 {
			break
		}
		b = append(b, byte(c))
	}
	return string(b)
}

// osProcStart is process pid's start time (kern.proc.pid p_starttime).
func osProcStart(pid int) (time.Time, bool) {
	k, err := unix.SysctlKinfoProc("kern.proc.pid", pid)
	if err != nil || k == nil || k.Proc.P_starttime.Sec == 0 {
		return time.Time{}, false
	}
	return time.Unix(k.Proc.P_starttime.Sec, int64(k.Proc.P_starttime.Usec)*1000), true
}
