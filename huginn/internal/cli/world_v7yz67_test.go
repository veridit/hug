package cli

import (
	"context"
	"strings"
	"sync"
	"testing"

	"github.com/veridit/hug/huginn/internal/task"
)

// v7yz67: what a wait is checked against (this clone's branches, tags) belongs
// to the board the command reads, not to the process. Two boards in one
// process, each with a branch wait the other's clone lacks, are read at the
// same time many times: each answer is from its own clone.
func TestTwoBoardsInOneProcessEachReadTheirOwnClone(t *testing.T) {
	t.Parallel()
	type board struct {
		a      *App
		id     string
		branch string
	}
	var boards []board
	for _, branch := range []string{"v7yz67-only-a", "v7yz67-only-b"} {
		a := boardApp(t)
		lgit(t, a.Cwd, "checkout", "-q", "-b", branch)
		lgit(t, a.Cwd, "-c", "user.name=T", "-c", "user.email=t@example.invalid", "commit", "-q", "--allow-empty", "-m", "work")
		lgit(t, a.Cwd, "checkout", "-q", "-")
		id := execute(t, a, "new", "Held", "--goal", "g", "--purpose", "p", "--principle", "q", "--accept", "a")["task"].(Reply)["id"].(string)
		execute(t, a, "dep", id, "--add", "when branch "+branch+" merged")
		boards = append(boards, board{a, id, branch})
	}
	var wg sync.WaitGroup
	fail := make(chan string, 2)
	for _, b := range boards {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := 0; i < 150; i++ {
				_, out := runText(b.a, "show", b.id)
				if !strings.Contains(out, "branch "+b.branch+" is not merged into") {
					fail <- "read #" + string(rune('0'+i%10)) + " of " + b.branch + " is not from its own clone:\n" + out
					return
				}
			}
		}()
	}
	wg.Wait()
	close(fail)
	for f := range fail {
		t.Error(f)
	}
}

// The same without a race: board A is opened, then board B, and A's waits are
// read after that. They are A's, not B's (the second open used to replace the
// process's one world).
func TestABoardOpenedFirstStillReadsItsOwnCloneAfterAnotherIsOpened(t *testing.T) {
	t.Parallel()
	mk := func(branch string) (*App, string) {
		a := boardApp(t)
		lgit(t, a.Cwd, "checkout", "-q", "-b", branch)
		lgit(t, a.Cwd, "-c", "user.name=T", "-c", "user.email=t@example.invalid", "commit", "-q", "--allow-empty", "-m", "work")
		lgit(t, a.Cwd, "checkout", "-q", "-")
		id := execute(t, a, "new", "Held", "--goal", "g", "--purpose", "p", "--principle", "q", "--accept", "a")["task"].(Reply)["id"].(string)
		execute(t, a, "dep", id, "--add", "when branch "+branch+" merged")
		return a, id
	}
	a, aid := mk("v7yz67-first")
	b, _ := mk("v7yz67-second")
	ctx := context.Background()
	sa, err := a.open(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer sa.c.Close()     // Windows cannot remove the TempDir with cache-N.db open
	sb, err := b.open(ctx) // the second board, opened while the first is in use
	if err != nil {
		t.Fatal(err)
	}
	defer sb.c.Close()
	ts, err := sa.s.Tasks()
	if err != nil {
		t.Fatal(err)
	}
	for _, x := range ts {
		if x.ID != aid {
			continue
		}
		ws := task.Waits(x, ts)
		if len(ws) != 1 || !strings.Contains(ws[0].Seen, "branch v7yz67-first is not merged into") {
			t.Fatalf("board A's wait read %+v, want its own branch read", ws)
		}
		return
	}
	t.Fatalf("task %s not found", aid)
}
