package recall_test

import (
	"context"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/veridit/hug/muninn/internal/recall"
	"github.com/veridit/hug/muninn/internal/testutil"
)

// bkeg94-search: the prefetch starts the prompt's embedding before Recall
// runs, so it must send exactly what Recall would: nothing for a prompt Recall
// skips, and the same truncated text for one it searches.

type countingNet struct {
	testutil.FakeEmbedder
	texts   chan string
	release chan struct{}
	calls   atomic.Int64
}

func newCountingNet() *countingNet {
	return &countingNet{texts: make(chan string, 8), release: make(chan struct{})}
}

func (c *countingNet) NetworkBound() bool { return true }
func (c *countingNet) Embed(ctx context.Context, texts []string) ([][]float32, error) {
	c.calls.Add(1)
	c.texts <- texts[0]
	select {
	case <-c.release:
	case <-ctx.Done():
		return nil, ctx.Err()
	}
	return c.FakeEmbedder.Embed(ctx, texts)
}

func TestThePrefetchSendsNothingForAPromptRecallSkips(t *testing.T) {
	db := setup(t)
	for name, msg := range map[string]string{
		"empty":          "   ",
		"own output":     recall.Marker + " an earlier block",
		"harness notice": "[auto] continue with the plan",
	} {
		c := newCountingNet()
		close(c.release)
		e := engine(db, c)
		e.Prefetch(context.Background(), recall.Request{Session: "s", Message: msg})()
		if n := c.calls.Load(); n != 0 {
			t.Errorf("%s: %d embed calls for a prompt Recall skips: the text left the machine for nothing", name, n)
		}
	}
}

func TestThePrefetchEmbedsTheTextRecallEmbedsAndRecallDoesNotAskAgain(t *testing.T) {
	db := setup(t)
	c := newCountingNet()
	e := engine(db, c)
	long := "banana " + strings.Repeat("pie ", 4000) // past MaxQueryBytes
	req := recall.Request{Session: "s", Message: long, Scopes: []string{"global"}}
	stop := e.Prefetch(context.Background(), req)
	defer stop()
	select {
	case got := <-c.texts:
		if len(got) > recall.MaxQueryBytes+200 {
			t.Errorf("the prefetch sent %d bytes: Recall truncates to %d first", len(got), recall.MaxQueryBytes)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("the prefetch did not start an embed call")
	}
	close(c.release)
	if _, err := e.Recall(context.Background(), req); err != nil {
		t.Fatal(err)
	}
	if n := c.calls.Load(); n != 1 {
		t.Errorf("Embed was called %d times for one hook, want 1", n)
	}
}
