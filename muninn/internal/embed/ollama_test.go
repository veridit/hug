package embed

import (
	"context"
	"encoding/json"
	"math"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"
)

type fakeOllama struct {
	batchCalls, legacyCalls atomic.Int64
	sizes                   []int
	keepAlive               string
	noBatch                 bool
	wrongCount              bool
}

func (f *fakeOllama) handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/tags", func(w http.ResponseWriter, _ *http.Request) { w.Write([]byte(`{"models":[]}`)) })
	mux.HandleFunc("/api/embed", func(w http.ResponseWriter, r *http.Request) {
		if f.noBatch {
			http.NotFound(w, r) // "404 page not found", like an old Ollama
			return
		}
		var in struct {
			Model     string   `json:"model"`
			Input     []string `json:"input"`
			KeepAlive string   `json:"keep_alive"`
		}
		json.NewDecoder(r.Body).Decode(&in)
		if in.Model == "missing" {
			w.WriteHeader(404)
			w.Write([]byte(`{"error":"model 'missing' not found"}`))
			return
		}
		f.batchCalls.Add(1)
		f.sizes = append(f.sizes, len(in.Input))
		f.keepAlive = in.KeepAlive
		n := len(in.Input)
		if f.wrongCount {
			n--
		}
		out := make([][]float32, n)
		for i := range out {
			out[i] = []float32{3, 4} // unnormalised on purpose
		}
		json.NewEncoder(w).Encode(map[string]any{"embeddings": out})
	})
	mux.HandleFunc("/api/embeddings", func(w http.ResponseWriter, r *http.Request) {
		f.legacyCalls.Add(1)
		json.NewEncoder(w).Encode(map[string]any{"embedding": []float32{0, 5}})
	})
	return mux
}

func texts(n int) []string {
	out := make([]string, n)
	for i := range out {
		out[i] = "t"
	}
	return out
}

func TestOllamaBatchingNormalisationKeepAlive(t *testing.T) {
	f := &fakeOllama{}
	srv := httptest.NewServer(f.handler())
	defer srv.Close()
	o := NewOllama(srv.URL, "m", 0)
	if !o.Available(context.Background()) {
		t.Fatal("Available = false")
	}
	vecs, err := o.Embed(context.Background(), texts(70))
	if err != nil {
		t.Fatal(err)
	}
	if len(vecs) != 70 || f.batchCalls.Load() != 3 || f.sizes[0] != 32 || f.sizes[2] != 6 {
		t.Fatalf("batching: %d vecs, %d calls, sizes %v", len(vecs), f.batchCalls.Load(), f.sizes)
	}
	if math.Abs(float64(vecs[0][0])-0.6) > 1e-6 || math.Abs(float64(vecs[0][1])-0.8) > 1e-6 {
		t.Fatalf("not normalised: %v", vecs[0])
	}
	if f.keepAlive != "30m" {
		t.Fatalf("keep_alive = %q", f.keepAlive)
	}
}

func TestOllamaLegacyFallbackAndErrors(t *testing.T) {
	f := &fakeOllama{noBatch: true}
	srv := httptest.NewServer(f.handler())
	defer srv.Close()
	vecs, err := NewOllama(srv.URL, "m", 0).Embed(context.Background(), texts(3))
	if err != nil || len(vecs) != 3 || f.legacyCalls.Load() != 3 || vecs[0][1] != 1 {
		t.Fatalf("legacy fallback: %v %v calls=%d", vecs, err, f.legacyCalls.Load())
	}

	// A missing model is an error, not a silent legacy fallback.
	f2 := &fakeOllama{}
	srv2 := httptest.NewServer(f2.handler())
	defer srv2.Close()
	if _, err := NewOllama(srv2.URL, "missing", 0).Embed(context.Background(), texts(1)); err == nil || !strings.Contains(err.Error(), "not found") || f2.legacyCalls.Load() != 0 {
		t.Fatalf("missing model: err=%v legacy=%d", err, f2.legacyCalls.Load())
	}

	// A response with the wrong number of vectors is rejected.
	f3 := &fakeOllama{wrongCount: true}
	srv3 := httptest.NewServer(f3.handler())
	defer srv3.Close()
	if _, err := NewOllama(srv3.URL, "m", 0).Embed(context.Background(), texts(2)); err == nil {
		t.Fatal("wrong vector count accepted")
	}
}

// roundTrip is an http.RoundTripper made of a func.
type roundTrip func(*http.Request) (*http.Response, error)

func (f roundTrip) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

// Available says no for a server that is not there, and gives up on one
// that never answers at its own 1.5 s timeout, so hooks degrade. Judged on
// synctest's clock (5tnm5e): the hung server answers nothing until the
// request is cancelled, and the clock moves only while everything waits, so
// the time Available took is its timeout exactly, however slow the runner.
func TestOllamaUnavailableIsFast(t *testing.T) {
	// Nothing listens here: Available says no.
	if NewOllama("http://127.0.0.1:1", "m", 0).Available(context.Background()) {
		t.Fatal("Available = true for a closed port")
	}
	synctest.Test(t, func(t *testing.T) {
		var asked string
		o := NewOllama("http://ollama.invalid", "m", 0)
		o.HTTP.Transport = roundTrip(func(r *http.Request) (*http.Response, error) {
			asked = r.URL.Path
			<-r.Context().Done() // hung: never answers
			return nil, r.Context().Err()
		})
		start := time.Now()
		if o.Available(context.Background()) {
			t.Fatal("hung server reported available")
		}
		if took := time.Since(start); took != 1500*time.Millisecond {
			t.Fatalf("Available gave up on a hung server after %v, want its own 1.5s timeout", took)
		}
		if asked != "/api/version" {
			t.Fatalf("Available asked %q, want /api/version (the hung server leaves no time to ask /api/tags)", asked)
		}
	})
}
