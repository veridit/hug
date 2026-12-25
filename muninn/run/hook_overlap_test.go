package run

import (
	"context"
	"encoding/json"
	"hash/fnv"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/veridit/hug/muninn/internal/config"
	"github.com/veridit/hug/muninn/internal/index"
	"github.com/veridit/hug/muninn/internal/recall"
)

// bkeg94-search: the hook waits for Ollama and for the nudge's git beside the
// index pass instead of one after the other. What it prints stays the same.

type fakeOllama struct {
	*httptest.Server
	mu    sync.Mutex
	texts []string
	fail  atomic.Bool
}

func (f *fakeOllama) embedTexts() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]string(nil), f.texts...)
}

func (f *fakeOllama) reset() {
	f.mu.Lock()
	f.texts = nil
	f.mu.Unlock()
}

func vecOf(text string) []float32 {
	v := make([]float32, 8)
	for _, w := range strings.Fields(strings.ToLower(text)) {
		h := fnv.New32a()
		h.Write([]byte(w))
		s := h.Sum32()
		for i := range v {
			s = s*1664525 + 1013904223
			v[i] += float32(int32(s>>8)%2001-1000) / 1000
		}
	}
	return v
}

func newFakeOllama(t *testing.T, embedder string) *fakeOllama {
	t.Helper()
	f := &fakeOllama{}
	f.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/tags":
			w.Write([]byte(`{"models":[]}`))
		case "/api/embed":
			var in struct {
				Input []string `json:"input"`
			}
			json.NewDecoder(r.Body).Decode(&in)
			f.mu.Lock()
			f.texts = append(f.texts, in.Input...)
			f.mu.Unlock()
			if f.fail.Load() {
				http.Error(w, "down", http.StatusInternalServerError)
				return
			}
			out := make([][]float32, len(in.Input))
			for i, s := range in.Input {
				out[i] = vecOf(s)
			}
			json.NewEncoder(w).Encode(map[string]any{"embeddings": out})
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(f.Close)
	cfg := config.Defaults()
	cfg.Embedder, cfg.OllamaURL, cfg.EmbedModel = embedder, f.URL, "fake-model"
	if err := config.Save(cfg); err != nil {
		t.Fatal(err)
	}
	return f
}

const overlapPrompt = "quartz furnace schedule for the deploy rotation"

// overlapHome is a store with memories indexed through the fake embedder.
func overlapHome(t *testing.T) *fakeOllama {
	t.Helper()
	memHome(t)
	t.Setenv("HUG_NO_EMBED", "")
	f := newFakeOllama(t, "ollama")
	for _, m := range []string{overlapPrompt, "quartz clocks drift by a second a year", "deploys go through staging first"} {
		if out, errOut, code := runCLI(t, "", "remember", m); code != 0 {
			t.Fatalf("remember: %d %s%s", code, out, errOut)
		}
	}
	return f
}

func hookBlock(t *testing.T, session string) string {
	t.Helper()
	resp, err := hookRecall(context.Background(), "claude", session, overlapPrompt, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	return resp.Block
}

func TestTheHookPrintsTheSameWithTheOverlapOnAndOffWhateverTheEmbedder(t *testing.T) {
	f := overlapHome(t)
	real := hookOverlap
	t.Cleanup(func() { hookOverlap = real })
	for _, state := range []string{"on", "failing", "off"} {
		switch state {
		case "failing":
			f.fail.Store(true)
		case "off":
			cfg := config.Defaults()
			cfg.Embedder = "none"
			if err := config.Save(cfg); err != nil {
				t.Fatal(err)
			}
		}
		hookOverlap = false
		want := hookBlock(t, "before-"+state)
		hookOverlap = true
		got := hookBlock(t, "after-"+state)
		if !strings.Contains(want, "quartz") {
			t.Fatalf("embedder %s: recall found nothing, the test compares nothing: %q", state, want)
		}
		if got != want {
			t.Errorf("embedder %s: the hook printed something else with the overlap:\n--- without\n%s\n--- with\n%s", state, want, got)
		}
	}
}

func TestTheHookAsksTheEmbedderOncePerPrompt(t *testing.T) {
	f := overlapHome(t)
	f.reset()
	if hookBlock(t, "once") == "" {
		t.Fatal("recall found nothing: the test checks nothing")
	}
	n := 0
	for _, s := range f.embedTexts() {
		if strings.Contains(s, "quartz furnace schedule") {
			n++
		}
	}
	if n != 1 {
		t.Errorf("the prompt was sent to the embedder %d times in one hook, want 1 (all: %q)", n, f.embedTexts())
	}
}

// The nudge starts beside the pass (it waits for the pass to begin: run one
// after the other it would never see it) and is finished before recall reads.
func TestTheNudgeRunsBesideThePassAndIsJoinedBeforeRecallReads(t *testing.T) {
	overlapHome(t)
	realNudge, realHook, realReading := nudgeIfStale, index.PassHook, recall.Reading
	t.Cleanup(func() { nudgeIfStale, index.PassHook, recall.Reading = realNudge, realHook, realReading })
	passBegan := make(chan struct{})
	var once sync.Once
	index.PassHook = func(stage string) { realHook(stage); once.Do(func() { close(passBegan) }) }
	var finished atomic.Bool
	nudgeIfStale = func(string) {
		select {
		case <-passBegan:
		case <-time.After(5 * time.Second):
			t.Error("the nudge never saw the index pass begin: it does not run beside it")
		}
		finished.Store(true)
	}
	var finishedAtRead atomic.Bool
	recall.Reading = func() { finishedAtRead.Store(finished.Load()) }
	hookBlock(t, "nudge")
	if !finishedAtRead.Load() {
		t.Errorf("recall began reading the store before the nudge was finished")
	}
}

func TestAHookThatEndsEarlyStillJoinsTheNudgeAndSendsNothing(t *testing.T) {
	f := overlapHome(t)
	f.reset()
	realNudge, realHook := nudgeIfStale, index.PassHook
	t.Cleanup(func() { nudgeIfStale, index.PassHook = realNudge, realHook })
	passBegan := make(chan struct{})
	var once sync.Once
	index.PassHook = func(stage string) { realHook(stage); once.Do(func() { close(passBegan) }) }
	var finished atomic.Bool
	nudgeIfStale = func(string) {
		select {
		case <-passBegan:
		case <-time.After(5 * time.Second):
			t.Error("the nudge never saw the index pass begin")
		}
		finished.Store(true)
	}
	resp, err := hookRecall(context.Background(), "claude", "early", "   ", t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if resp.Skipped == "" {
		t.Fatalf("a blank prompt was not skipped: the test checks nothing")
	}
	if !finished.Load() {
		t.Errorf("the hook returned while the nudge was still running")
	}
	if got := f.embedTexts(); len(got) != 0 {
		t.Errorf("a prompt that recall skips was sent to the embedder: %q", got)
	}
}
