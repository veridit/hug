package pigusage

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"
)

// t0 is the injected clock's start.
var t0 = time.Date(2026, 12, 25, 12, 0, 0, 0, time.UTC)

type route struct {
	status int
	body   string
}

// fake is one provider's server: it answers its routes, counts what it was
// asked and keeps the Authorization header of every request.
type fake struct {
	srv    *httptest.Server
	mu     sync.Mutex
	routes map[string]route
	hits   map[string]int
	auths  []string
	gate   func(path string) // called before the answer, outside the lock
}

func newFake(t *testing.T, routes map[string]route) *fake {
	t.Helper()
	f := &fake{routes: routes, hits: map[string]int{}}
	f.srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		f.mu.Lock()
		f.hits[r.URL.Path]++
		f.auths = append(f.auths, r.Header.Get("Authorization"))
		rt, ok := f.routes[r.URL.Path]
		f.mu.Unlock()
		if f.gate != nil {
			f.gate(r.URL.Path)
		}
		if !ok {
			http.NotFound(w, r)
			return
		}
		w.WriteHeader(rt.status)
		w.Write([]byte(rt.body))
	}))
	t.Cleanup(f.srv.Close)
	return f
}

func (f *fake) set(status int, body string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	for p := range f.routes {
		f.routes[p] = route{status, body}
	}
}

func (f *fake) count(path string) int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.hits[path]
}

func (f *fake) total() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	n := 0
	for _, c := range f.hits {
		n += c
	}
	return n
}

// Answers in the shape the providers send, with no personal data.
var answers = map[string]map[string]route{
	"anthropic": {
		"/api/oauth/profile": {200, `{"account":{"email":"user@example.test"}}`},
		"/api/oauth/usage": {200, `{"five_hour":null,"seven_day":{"utilization":42.5,"resets_at":"2026-12-29T09:00:00Z"},
"limits":[{"kind":"weekly_all","percent":42,"percent_precise":42.75,"resets_at":"2026-12-29T09:00:00Z"},
{"kind":"weekly_scoped","percent":10,"resets_at":"2026-12-30T09:00:00Z","scope":{"model":{"display_name":"Fable"}}}]}`},
	},
	"openai-codex": {
		"/backend-api/wham/usage": {200, `{"email":"user@example.test","rate_limit":{"primary_window":{"used_percent":12.5,"limit_window_seconds":604800,"reset_at":1798000000},"secondary_window":null}}`},
	},
	"kimi-coding": {
		"/coding/v1/usages": {200, `{"usages":{"limit_5h":{"used_ratio":0.25,"reset_time":"2026-12-25T15:00:00Z"},"limit_month_code":{"used_ratio":0.1,"reset_time":"2027-01-01T00:00:00Z"}}}`},
	},
	"deepseek": {
		"/user/balance": {200, `{"balance_infos":[{"currency":"USD","total_balance":"12.34"}]}`},
	},
}

var allLogins = []string{"anthropic", "openai-codex", "kimi-coding", "deepseek"}

// the paths whose failure is the account's failure
var mainPath = map[string]string{
	"anthropic": "/api/oauth/usage", "openai-codex": "/backend-api/wham/usage",
	"kimi-coding": "/coding/v1/usages", "deepseek": "/user/balance",
}

func tokenOf(login string) string { return "tok-" + login + "-SECRET" }

type env struct {
	t     *testing.T
	r     *Reader
	fakes map[string]*fake
	dir   string
	now   *time.Time
}

// newEnv is a signed-in pig (auth.json names the logins) beside a fake server
// per login, a scratch cache folder and a clock that stands still.
func newEnv(t *testing.T, logins ...string) *env {
	t.Helper()
	dir := t.TempDir()
	e := &env{t: t, dir: dir, fakes: map[string]*fake{}, now: new(time.Time)}
	*e.now = t0
	agent := filepath.Join(dir, "agent")
	if err := os.MkdirAll(agent, 0o755); err != nil {
		t.Fatal(err)
	}
	auth := map[string]any{}
	base := map[string]string{}
	for _, l := range logins {
		auth[l] = map[string]string{"type": "oauth"}
		routes := map[string]route{}
		for p, r := range answers[l] {
			routes[p] = r
		}
		e.fakes[l] = newFake(t, routes)
		base[l] = e.fakes[l].srv.URL
	}
	b, _ := json.Marshal(auth)
	ap := filepath.Join(agent, "auth.json")
	if err := os.WriteFile(ap, b, 0o600); err != nil {
		t.Fatal(err)
	}
	// pig's login file is older than the clock: only a change makes it news.
	if err := os.Chtimes(ap, t0.Add(-time.Hour), t0.Add(-time.Hour)); err != nil {
		t.Fatal(err)
	}
	e.r = &Reader{
		AgentDir:     agent,
		CacheFile:    filepath.Join(dir, "data", "usage-pace.json"),
		OldCacheFile: filepath.Join(dir, "old", "usage-pace-pig.json"),
		SettingsFile: filepath.Join(dir, "config", "config.json"),
		Token:        func(login string) (string, error) { return tokenOf(login), nil },
		now:          func() time.Time { return *e.now },
		base:         base,
	}
	return e
}

// another is a second session of the same pig, on the same folders.
func (e *env) another() *Reader {
	c := *e.r
	return &c
}

func (e *env) settings(body string) {
	e.t.Helper()
	if err := os.MkdirAll(filepath.Dir(e.r.SettingsFile), 0o755); err != nil {
		e.t.Fatal(err)
	}
	if err := os.WriteFile(e.r.SettingsFile, []byte(body), 0o644); err != nil {
		e.t.Fatal(err)
	}
}

func (e *env) account(c Cache, key string) (Account, bool) {
	for _, a := range c.Accounts {
		if a.Key == key {
			return a, true
		}
	}
	return Account{}, false
}

// redirector answers every request with a redirect to target.
func redirector(t *testing.T, code int, target string) *httptest.Server {
	t.Helper()
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, target+"/steal", code)
	}))
	t.Cleanup(s.Close)
	return s
}
