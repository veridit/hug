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
	started := map[int]time.Time{}
	for _, k := range ks {
		if t := k.Proc.P_starttime; t.Sec != 0 {
			started[int(k.Proc.P_pid)] = time.Unix(t.Sec, int64(t.Usec)*1000)
		}
	}
	cpu := func(pid int) (time.Duration, bool) {
		var u rusageV1
		_, _, e := syscall.Syscall6(procInfo, procInfoPidRusage, uintptr(pid), rusageInfoV1, 0, uintptr(unsafe.Pointer(&u)), unsafe.Sizeof(u))
		if e != 0 { // proc_info answers 0 for this flavor, an errno when the process is gone
			return 0, false
		}
		ticks := u.User + u.System + u.ChildUser + u.ChildSystem
		return time.Duration(float64(ticks) / float64(freq) * float64(time.Second)), true
	}
	start := func(pid int) time.Time { return started[pid] }
	args := func(pid int) []string { a, _ := procArgsEnv(pid); return a }
	return treeOf(all, root, cpu, start, args), true
}

// proc_info(2) with PROC_INFO_CALL_PIDRUSAGE and RUSAGE_INFO_V1: what libproc's
// proc_pid_rusage gives, without cgo: the process's own user and system time
// and those of the children it has waited for, in the ticks of hw.tbfrequency.
const (
	procInfo          = 336
	procInfoPidRusage = 9
	rusageInfoV1      = 1
)

// rusageV1 is struct rusage_info_v1.
type rusageV1 struct {
	UUID                                                        [16]byte
	User, System, PkgIdleWakeups, InterruptWakeups, Pageins     uint64
	WiredSize, ResidentSize, PhysFootprint, ProcStart, ProcExit uint64
	ChildUser, ChildSystem, ChildPkgIdle, ChildInterrupt        uint64
	ChildPageins, ChildElapsed                                  uint64
}
