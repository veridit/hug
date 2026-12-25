package run

import (
	"context"
	"encoding/json"
	"hash/fnv"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/veridit/hug/muninn/internal/config"
	"github.com/veridit/hug/muninn/internal/index"
	"github.com/veridit/hug/muninn/internal/recall"
	"github.com/veridit/hug/muninn/internal/scopetest"
)

// bkeg94-search: the hook waits for Ollama and for the nudge's git beside the
// index pass instead of one after the other. What it prints stays the same.

type fakeOllama struct {
	*httptest.Server
	mu    sync.Mutex
	texts []string
	paths []string
	fail  atomic.Bool
}

func (f *fakeOllama) askedPaths() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]string(nil), f.paths...)
}

func (f *fakeOllama) embedTexts() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]string(nil), f.texts...)
}

func (f *fakeOllama) reset() {
	f.mu.Lock()
	f.texts, f.paths = nil, nil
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
		f.mu.Lock()
		f.paths = append(f.paths, r.URL.Path)
		f.mu.Unlock()
		switch r.URL.Path {
		case "/api/version":
			w.Write([]byte(`{"version":"0.5.1"}`))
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

// fakeNudge records what the hook does with its nudge, in the order it
// happens, in one log with recall's "reading" mark.
type fakeNudge struct {
	log   *eventLog
	stale bool
}

func (f *fakeNudge) Stale() bool { return f.stale }
func (f *fakeNudge) Fire()       { f.log.add("fire") }

type eventLog struct {
	mu sync.Mutex
	ev []string
}

func (l *eventLog) add(e string) { l.mu.Lock(); l.ev = append(l.ev, e); l.mu.Unlock() }
func (l *eventLog) get() []string {
	l.mu.Lock()
	defer l.mu.Unlock()
	return append([]string(nil), l.ev...)
}

// nudgeLog swaps the nudge's questions for a fake and recall's read mark for
// a log entry; stale is what the fake's Stale answers.
func nudgeLog(t *testing.T, stale bool) *eventLog {
	t.Helper()
	l := &eventLog{}
	realPrep, realReading := prepareNudge, recall.Reading
	t.Cleanup(func() { prepareNudge, recall.Reading = realPrep, realReading })
	prepareNudge = func(string) nudger { l.add("asked"); return &fakeNudge{log: l, stale: stale} }
	recall.Reading = func() { l.add("reading") }
	return l
}

func TestTheNudgeIsFiredOnceBeforeRecallReadsWhenAPassIsDue(t *testing.T) {
	overlapHome(t)
	l := nudgeLog(t, true)
	hookBlock(t, "fires")
	got := strings.Join(l.get(), " ")
	if got != "asked fire reading" {
		t.Errorf("events %q, want %q: the pass starts once, before recall reads", got, "asked fire reading")
	}
}

func TestTheNudgeIsNotFiredWhenNoPassIsDue(t *testing.T) {
	overlapHome(t)
	l := nudgeLog(t, false)
	hookBlock(t, "not-due")
	if got := strings.Join(l.get(), " "); got != "asked reading" {
		t.Errorf("events %q, want %q", got, "asked reading")
	}
}

// A hook that fails before it searches starts no sync: not when the store
// does not open, not when the binding is refused.
func TestAHookThatFailsToOpenStartsNoSync(t *testing.T) {
	home := memHome(t)
	l := nudgeLog(t, true)
	t.Setenv("HUG_HOME", filepath.Join(home, "a-file"))
	if err := os.WriteFile(filepath.Join(home, "a-file"), []byte("not a folder"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := hookRecall(context.Background(), "claude", "no-open", overlapPrompt, t.TempDir()); err == nil {
		t.Fatal("the store opened: the test checks nothing")
	}
	for _, e := range l.get() {
		if e == "fire" {
			t.Errorf("a hook whose store did not open started a sync: %v", l.get())
		}
	}
	if len(l.get()) == 0 || l.get()[0] != "asked" {
		t.Errorf("the questions were not asked beside the open: %v", l.get())
	}
}

func TestAHookWhoseBindingIsRefusedStartsNoSync(t *testing.T) {
	f := scopetest.New(t)
	f.Invalidate(t)
	l := nudgeLog(t, true)
	if _, err := hookRecall(context.Background(), "claude", "refused", scopetest.Query, f.ClientCwd); err == nil {
		t.Fatal("the binding was accepted: the test checks nothing")
	}
	for _, e := range l.get() {
		if e == "fire" {
			t.Errorf("a hook whose binding was refused started a sync: %v", l.get())
		}
	}
}

// The questions are asked beside the pass: this one waits for the pass to
// begin, which run one after the other it never would.
func TestTheNudgesQuestionsAreAskedBesideThePass(t *testing.T) {
	overlapHome(t)
	realPrep, realHook := prepareNudge, index.PassHook
	t.Cleanup(func() { prepareNudge, index.PassHook = realPrep, realHook })
	passBegan := make(chan struct{})
	var once sync.Once
	index.PassHook = func(stage string) { realHook(stage); once.Do(func() { close(passBegan) }) }
	prepareNudge = func(string) nudger {
		select {
		case <-passBegan:
		case <-time.After(5 * time.Second):
			t.Error("the nudge's questions never saw the index pass begin: they do not run beside it")
		}
		return nil
	}
	hookBlock(t, "beside")
}

func TestAHookThatEndsEarlyStopsThePrefetchAndSendsNothing(t *testing.T) {
	f := overlapHome(t)
	f.reset()
	resp, err := hookRecall(context.Background(), "claude", "early", "   ", t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if resp.Skipped == "" {
		t.Fatalf("a blank prompt was not skipped: the test checks nothing")
	}
	if got := f.embedTexts(); len(got) != 0 {
		t.Errorf("a prompt that recall skips was sent to the embedder: %q", got)
	}
}

// bkeg94-split: the hook's open probed /api/tags, which makes Ollama list its
// models (38-40 ms here); /api/version is Ollama's own and answers at once.
func TestTheHooksOpenAsksOllamasVersionAndNotItsModelList(t *testing.T) {
	f := overlapHome(t)
	f.reset()
	hookBlock(t, "probe")
	var tags, version int
	for _, p := range f.askedPaths() {
		switch p {
		case "/api/tags":
			tags++
		case "/api/version":
			version++
		}
	}
	if tags != 0 || version != 1 {
		t.Errorf("a hook asked /api/tags %d times and /api/version %d times, want 0 and 1: %q", tags, version, f.askedPaths())
	}
}
