package harness

import (
	"syscall"
	"time"
	"unsafe"

	"golang.org/x/sys/unix"
)

func osProcTree(root int) ([]TreeProc, bool) {
	ks, err := unix.SysctlKinfoProcSlice("kern.proc.all")
	if err != nil || len(ks) == 0 {
		return nil, false
	}
	freq, err := unix.SysctlUint64("hw.tbfrequency")
	if err != nil || freq == 0 {
		return nil, false
	}
	all := make([]rawProc, 0, len(ks))
	for _, k := range ks {
		all = append(all, rawProc{int(k.Proc.P_pid), int(k.Eproc.Ppid)})
	}
	cpu := func(pid int) (time.Duration, bool) {
		var ti taskInfo
		r, _, e := syscall.Syscall6(procInfo, procInfoPidInfo, uintptr(pid), procPidTaskInfo, 0, uintptr(unsafe.Pointer(&ti)), unsafe.Sizeof(ti))
		if e != 0 || r < 32 { // the first four fields are all it reads
			return 0, false
		}
		ticks := ti.TotalUser + ti.TotalSystem
		return time.Duration(float64(ticks) / float64(freq) * float64(time.Second)), true
	}
	args := func(pid int) []string { a, _ := procArgsEnv(pid); return a }
	return treeOf(all, root, cpu, args), true
}

// proc_info(2) with PROC_INFO_CALL_PIDINFO and PROC_PIDTASKINFO: the same
// numbers libproc's proc_pidinfo gives, without cgo. The times are in the
// ticks of hw.tbfrequency.
const (
	procInfo        = 336
	procInfoPidInfo = 2
	procPidTaskInfo = 4
)

// taskInfo is struct proc_taskinfo.
type taskInfo struct {
	VirtualSize, ResidentSize, TotalUser, TotalSystem, ThreadsUser, ThreadsSystem uint64
	Policy, Faults, Pageins, CowFaults, MessagesSent, MessagesReceived            int32
	SyscallsMach, SyscallsUnix, ContextSwitches, Threads, Running, Priority       int32
}
