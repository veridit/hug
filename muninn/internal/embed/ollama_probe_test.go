package embed

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
)

// bkeg94-split: every hook probes the server before it embeds. GET /api/tags
// made Ollama list its models (38-40 ms on a small install, 101 ms cold);
// GET /api/version is Ollama's own and answers at once. A server without it
// (an old or compatible one) is still judged by /api/tags, as before.
type probeServer struct {
	*httptest.Server
	mu    sync.Mutex
	asked []string
}

func newProbeServer(t *testing.T, routes map[string]http.HandlerFunc) *probeServer {
	t.Helper()
	p := &probeServer{}
	p.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		p.mu.Lock()
		p.asked = append(p.asked, r.URL.Path)
		p.mu.Unlock()
		if h, ok := routes[r.URL.Path]; ok {
			h(w, r)
			return
		}
		http.NotFound(w, r)
	}))
	t.Cleanup(p.Close)
	return p
}

func (p *probeServer) paths() string {
	p.mu.Lock()
	defer p.mu.Unlock()
	return strings.Join(p.asked, " ")
}

func body(s string) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) { w.Write([]byte(s)) }
}

func TestAvailableAsksOllamasVersionAndNotItsModelList(t *testing.T) {
	p := newProbeServer(t, map[string]http.HandlerFunc{
		"/api/version": body(`{"version":"0.5.1"}`),
		"/api/tags":    body(`{"models":[]}`),
	})
	if !NewOllama(p.URL, "m", 0).Available(context.Background()) {
		t.Fatal("a server that answers /api/version was not available")
	}
	if got := p.paths(); got != "/api/version" {
		t.Errorf("Available asked %q, want only /api/version", got)
	}
}

func TestAServerWithOnlyTheModelListIsStillAvailable(t *testing.T) {
	p := newProbeServer(t, map[string]http.HandlerFunc{"/api/tags": body(`{"models":[]}`)})
	if !NewOllama(p.URL, "m", 0).Available(context.Background()) {
		t.Fatal("an old or compatible server with only /api/tags was not available")
	}
	if got := p.paths(); got != "/api/version /api/tags" {
		t.Errorf("Available asked %q, want /api/version then /api/tags", got)
	}
}

// Anything that answers 200 on a port is not taken for Ollama on the version
// alone: a body without a version is judged by /api/tags, as today.
func TestAVersionAnswerWithoutAVersionIsJudgedByTheModelListAsToday(t *testing.T) {
	for name, version := range map[string]string{
		"html":          "<html>hello</html>",
		"empty version": `{"version":""}`,
		"no field":      `{"ok":true}`,
	} {
		t.Run(name, func(t *testing.T) {
			ok := newProbeServer(t, map[string]http.HandlerFunc{"/api/version": body(version), "/api/tags": body("whatever")})
			if !NewOllama(ok.URL, "m", 0).Available(context.Background()) {
				t.Errorf("200 on /api/tags was not available, as today")
			}
			if got := ok.paths(); got != "/api/version /api/tags" {
				t.Errorf("asked %q, want /api/version then /api/tags", got)
			}
			none := newProbeServer(t, map[string]http.HandlerFunc{"/api/version": body(version)})
			if NewOllama(none.URL, "m", 0).Available(context.Background()) {
				t.Errorf("a server with no model list and no version was available: today it is not")
			}
			bad := newProbeServer(t, map[string]http.HandlerFunc{
				"/api/version": body(version),
				"/api/tags":    func(w http.ResponseWriter, _ *http.Request) { http.Error(w, "no", http.StatusInternalServerError) },
			})
			if NewOllama(bad.URL, "m", 0).Available(context.Background()) {
				t.Errorf("a 500 on /api/tags was available: today it is not")
			}
		})
	}
}

// The version body is read with a limit: a server that sends endless bytes
// does not hold the hook beyond its time limit nor fill memory.
func TestAnEndlessVersionBodyIsReadOnlyToALimit(t *testing.T) {
	p := newProbeServer(t, map[string]http.HandlerFunc{
		"/api/version": func(w http.ResponseWriter, _ *http.Request) {
			w.Write([]byte(`{"version":"`))
			chunk := []byte(strings.Repeat("x", 4096))
			for i := 0; i < 1<<12; i++ { // 16 MiB, never closes the string
				if _, err := w.Write(chunk); err != nil {
					return
				}
			}
		},
		"/api/tags": body(`{"models":[]}`),
	})
	if !NewOllama(p.URL, "m", 0).Available(context.Background()) {
		t.Fatal("not available: an unreadable version must fall back to /api/tags")
	}
}
