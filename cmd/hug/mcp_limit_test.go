package main

import (
	"context"
	"math"
	"os"
	"os/exec"
	"runtime/debug"
	"testing"
)

// jpt1cq: hug mcp runs under a soft memory limit of 64 MiB, so the Go heap
// a call grew is collected and given back soon after, not kept until the
// next collection: on a clone of Jørgen's 2.4 GB store the footprint 30 s
// after one memory_remember was 186-221 MB without it, 53-72 MB with it,
// recall latency unchanged. GOMEMLIMIT set in the environment wins.
func TestMCPSetsMemoryLimit(t *testing.T) {
	prev := debug.SetMemoryLimit(-1)
	t.Cleanup(func() { debug.SetMemoryLimit(prev) })
	build := func() {
		t.Helper()
		home := t.TempDir()
		t.Setenv("HOME", home)
		t.Setenv("USERPROFILE", home)
		t.Setenv("HUG_HOME", t.TempDir())
		t.Setenv("JCODE_HOME", "")
		t.Setenv("HUG_NO_EMBED", "1")
		repo := t.TempDir()
		if out, err := exec.Command("git", "-C", repo, "init", "-q").CombinedOutput(); err != nil {
			t.Skipf("git unavailable: %v %s", err, out)
		}
		old, _ := os.Getwd()
		if err := os.Chdir(repo); err != nil {
			t.Fatal(err)
		}
		defer os.Chdir(old)
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		_, closeFn, err := newMCPServer(ctx, "")
		if err != nil {
			t.Fatal(err)
		}
		closeFn()
	}
	t.Setenv("GOMEMLIMIT", "")
	debug.SetMemoryLimit(math.MaxInt64) // the runtime's default: no limit
	build()
	if got := debug.SetMemoryLimit(-1); got != 64<<20 {
		t.Errorf("hug mcp's memory limit is %d bytes, want %d (64 MiB)", got, 64<<20)
	}
	// GOMEMLIMIT in the environment: the runtime applied it at start; hug
	// mcp leaves it.
	t.Setenv("GOMEMLIMIT", "128MiB")
	debug.SetMemoryLimit(128 << 20)
	build()
	if got := debug.SetMemoryLimit(-1); got != 128<<20 {
		t.Errorf("with GOMEMLIMIT=128MiB hug mcp's memory limit is %d bytes, want %d (the environment wins)", got, 128<<20)
	}
}
