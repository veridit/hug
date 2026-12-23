package harness

import (
	"bufio"
	"os"
	"os/exec"
	"testing"
	"time"
)

// 8hbzkf: the system reader sees a child of this process, its command line,
// and CPU time that only grows. A child is started with a blocking read of a
// pipe: it is there until the test closes the pipe, no sleep.
func TestProcTreeSeesAChildOfThisProcessWithItsCommand(t *testing.T) {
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
