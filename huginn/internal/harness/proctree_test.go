package harness

import (
	"bufio"
	"os"
	"os/exec"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/veridit/hug/internal/timing"
)

// 8hbzkf: the system reader sees a child of this process, its command line,
// and CPU time that only grows. A child is started with a blocking read of a
// pipe: it is there until the test closes the pipe, no sleep.
func TestProcTreeSeesAChildOfThisProcessWithItsCommand(t *testing.T) {
	timing.Budget(t)
	cmd := exec.Command("cat")
	in, err := cmd.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { in.Close(); cmd.Wait() })
	tree, ok := ProcTree(os.Getpid())
	if !ok {
		t.Skip("this system does not give the process tree")
	}
	var got *TreeProc
	for i := range tree {
		if tree[i].Pid == cmd.Process.Pid {
			got = &tree[i]
		}
		if tree[i].Pid == os.Getpid() {
			t.Fatalf("the root itself is in its tree: %+v", tree[i])
		}
	}
	if got == nil {
		t.Fatalf("child %d not in the tree %+v", cmd.Process.Pid, tree)
	}
	if got.Ppid != os.Getpid() || len(got.Args) == 0 || got.Args[0] != "cat" || got.CPU < 0 || got.CPU > time.Minute {
		t.Fatalf("child read as %+v; want parent %d, args [cat], a small CPU time", *got, os.Getpid())
	}
}

func TestBelowWalksDescendantsOnlyAndStopsAtACycle(t *testing.T) {
	all := []rawProc{{10, 1}, {11, 10}, {12, 11}, {20, 2}, {13, 10}, {1, 12}}
	var pids []int
	for _, p := range below(all, 10) {
		pids = append(pids, p.pid)
	}
	want := []int{11, 13, 12, 1}
	if len(pids) != len(want) {
		t.Fatalf("below = %v; want %v", pids, want)
	}
	for i := range want {
		if pids[i] != want[i] {
			t.Fatalf("below = %v; want %v", pids, want)
		}
	}
}

// A child that ends moves its CPU time to the parent that waited for it: the
// outer shell runs a busy inner shell, says done after waiting for it, then
// blocks reading its stdin. No sleep: the test reads "done" from its stdout.
func TestProcTreeCountsTheTimeOfChildrenAProcessHasWaitedFor(t *testing.T) {
	timing.Budget(t)
	cmd := exec.Command("sh", "-c", `sh -c 'i=0; while [ $i -lt 300000 ]; do i=$((i+1)); done'; echo done; cat`)
	in, _ := cmd.StdinPipe()
	out, _ := cmd.StdoutPipe()
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { in.Close(); cmd.Wait() })
	if line, _ := bufio.NewReader(out).ReadString('\n'); line != "done\n" {
		t.Fatalf("outer shell said %q; want done", line)
	}
	tree, ok := ProcTree(os.Getpid())
	if !ok {
		t.Skip("this system does not give the process tree")
	}
	for _, p := range tree {
		if p.Pid == cmd.Process.Pid {
			if p.CPU < 20*time.Millisecond {
				t.Fatalf("outer shell's CPU %v after it waited for a busy child; want its time included", p.CPU)
			}
			if p.Start.IsZero() || time.Since(p.Start) > time.Minute || time.Since(p.Start) < -2*time.Second {
				t.Fatalf("start read as %v; want within the last minute", p.Start)
			}
			return
		}
	}
	t.Fatalf("outer shell %d not in %+v", cmd.Process.Pid, tree)
}

// The CPU unit is right: ProcTree reads a shell that has been busy for a second
// or more within a factor of two of what ps -o time says of it. A wrong tick
// unit (macOS counts in ticks of hw.tbfrequency, Linux in 10 ms) would be 10
// times off or more and pass every fake. macOS's ps prints hundredths; Linux's
// prints whole seconds, cut, so the shell works longer there and the second
// that ps cuts off is allowed for (0.63 s read as 0 s in CI 51214432634).
func TestProcTreeCPUAgreesWithPsWithinAFactorOfTwo(t *testing.T) {
	timing.Budget(t)
	loops := "400000"
	if runtime.GOOS != "darwin" {
		loops = "2000000"
	}
	cmd := exec.Command("sh", "-c", `i=0; while [ $i -lt "$1" ]; do i=$((i+1)); done; echo done; cat`, "sh", loops)
	in, _ := cmd.StdinPipe()
	out, _ := cmd.StdoutPipe()
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { in.Close(); cmd.Wait() })
	if line, _ := bufio.NewReader(out).ReadString('\n'); line != "done\n" {
		t.Fatalf("shell said %q; want done", line)
	}
	b, err := exec.Command("ps", "-o", "time=", "-p", strconv.Itoa(cmd.Process.Pid)).Output()
	if err != nil {
		t.Skip("no ps -o time here: " + err.Error())
	}
	psTime := strings.TrimSpace(string(b))
	psCPU, grain := parsePsTime(t, psTime), time.Second
	if strings.Contains(psTime, ".") {
		grain = 10 * time.Millisecond
	}
	if psCPU == 0 {
		t.Fatalf("ps time %q after %s loops: too little CPU to compare", psTime, loops)
	}
	tree, ok := ProcTree(os.Getpid())
	if !ok {
		t.Skip("this system does not give the process tree")
	}
	for _, p := range tree {
		if p.Pid == cmd.Process.Pid {
			t.Logf("ProcTree CPU %v, ps time %v", p.CPU, psCPU)
			if p.CPU < psCPU/2 || p.CPU > (psCPU+grain)*2 {
				t.Fatalf("ProcTree CPU %v, ps time %v: not within a factor of two", p.CPU, psCPU)
			}
			return
		}
	}
	t.Fatalf("shell %d not in %+v", cmd.Process.Pid, tree)
}

// parsePsTime reads ps's [DD-][HH:]MM:SS[.hh].
func parsePsTime(t *testing.T, s string) time.Duration {
	t.Helper()
	var d time.Duration
	if i := strings.IndexByte(s, '-'); i >= 0 {
		n, _ := strconv.Atoi(s[:i])
		d += time.Duration(n) * 24 * time.Hour
		s = s[i+1:]
	}
	units := []time.Duration{time.Second, time.Minute, time.Hour}
	parts := strings.Split(s, ":")
	for i := range parts {
		f, err := strconv.ParseFloat(parts[len(parts)-1-i], 64)
		if err != nil {
			t.Fatalf("ps time %q", s)
		}
		d += time.Duration(f * float64(units[i]))
	}
	return d
}
