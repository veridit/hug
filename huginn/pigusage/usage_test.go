package pigusage

import (
	"context"
	"fmt"
	"os"
	"reflect"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"
)

func windowsOf(a Account) []string {
	var out []string
	for _, w := range a.Windows {
		out = append(out, fmt.Sprintf("%s used=%.2f length=%ds reset=%d", w.Name, w.Used, int64(w.Length/time.Second), w.Reset.Unix()))
	}
	return out
}

// Check 1: the rows each provider's recorded answer gives.
func TestEachProvidersAnswerGivesItsRows(t *testing.T) {
	t.Parallel()
	week := "length=604800s"
	rows := map[string]struct {
		title   string
		windows []string
	}{
		"anthropic": {"Claude  user@example.test", []string{
			"5h used=0.00 length=18000s reset=-62135596800",
			"7d used=42.75 " + week + " reset=" + fmt.Sprint(time.Date(2026, 12, 29, 9, 0, 0, 0, time.UTC).Unix()),
			"7d Fable used=10.00 " + week + " reset=" + fmt.Sprint(time.Date(2026, 12, 30, 9, 0, 0, 0, time.UTC).Unix()),
		}},
		"openai-codex": {"OpenAI  user@example.test", []string{"7d used=12.50 " + week + " reset=1798000000"}},
		"kimi-coding": {"Kimi for Coding", []string{
			"5h used=25.00 length=18000s reset=" + fmt.Sprint(time.Date(2026, 12, 25, 15, 0, 0, 0, time.UTC).Unix()),
			"month code used=10.00 length=2678400s reset=" + fmt.Sprint(time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC).Unix()),
		}},
		"deepseek": {"DeepSeek (prepaid)", nil},
	}
	e := newEnv(t, allLogins...)
	c, busy := e.r.Load(false)
	if busy {
		t.Fatal("nobody else reads: busy")
	}
	if len(c.Accounts) != 4 {
		t.Fatalf("want 4 rows, got %d: %+v", len(c.Accounts), c.Accounts)
	}
	for login, want := range rows {
		a, ok := e.account(c, login)
		if !ok {
			t.Errorf("%s: no row", login)
			continue
		}
		if a.Title != want.title || !reflect.DeepEqual(windowsOf(a), want.windows) {
			t.Errorf("%s: title %q windows %q; want %q %q", login, a.Title, windowsOf(a), want.title, want.windows)
		}
	}
	if d, _ := e.account(c, "deepseek"); d.Balance == nil || *d.Balance != 12.34 || d.Unit != "USD" {
		t.Errorf("deepseek balance: %+v", d)
	}
}

// Check 1: what a refusal, a rate limit, a broken answer or no network gives.
func TestFailuresGiveTheRowTheOldCodeGives(t *testing.T) {
	t.Parallel()
	for _, k := range []struct {
		name    string
		status  int
		body    string
		down    bool
		signIn  bool
		wantErr string
	}{
		{name: "401", status: 401, body: `{"error":"x"}`, signIn: true},
		{name: "403 with a JSON body", status: 403, body: `{"error":"x"}`, signIn: true},
		{name: "403 page of a proxy", status: 403, body: `<html>denied</html>`, wantErr: "HTTP 403"},
		{name: "429", status: 429, body: `{}`, wantErr: "asked too often (429)"},
		{name: "500", status: 500, body: `oops`, wantErr: "HTTP 500"},
		{name: "broken JSON", status: 200, body: `{"usages":`, wantErr: "unreadable answer"},
		{name: "no network", down: true, wantErr: "no answer"},
	} {
		for _, login := range allLogins {
			t.Run(k.name+"/"+login, func(t *testing.T) {
				t.Parallel()
				fail := func(e *env) {
					if k.down {
						e.fakes[login].srv.Close()
					} else {
						e.fakes[login].set(k.status, k.body)
					}
				}
				// Never answered: a dead login keeps its row, no answer has none.
				e := newEnv(t, login)
				fail(e)
				c, _ := e.r.Load(true)
				a, ok := e.account(c, login)
				if k.signIn {
					if !ok || !a.SignIn || len(a.Windows) != 0 || a.Balance != nil || a.Err != "" {
						t.Errorf("a dead login is a row that says sign in, no numbers: %+v ok=%v", a, ok)
					}
				} else if ok {
					t.Errorf("no answer and never one before is no row: %+v", a)
				}
				// Answered once: the last numbers stay, with the reason.
				e = newEnv(t, login)
				first, _ := e.r.Load(true)
				good, _ := e.account(first, login)
				fail(e)
				c, _ = e.r.Load(true)
				a, ok = e.account(c, login)
				switch {
				case !ok:
					t.Fatalf("a row that had numbers is gone: %+v", c)
				case k.signIn:
					if !a.SignIn || len(a.Windows) != 0 || a.Balance != nil || a.Title != good.Title {
						t.Errorf("dead login: sign in, its name, no old numbers: %+v", a)
					}
				default:
					if a.Err != k.wantErr || a.SignIn || !reflect.DeepEqual(windowsOf(a), windowsOf(good)) || (a.Balance == nil) != (good.Balance == nil) {
						t.Errorf("want the old numbers with %q: got %+v, had %+v", k.wantErr, a, good)
					}
				}
			})
		}
	}
}

// Check 2: no token in the cache file, an error or a rendered line, whatever
// the providers and pig answer.
func TestNoTokenInCacheErrorOrLine(t *testing.T) {
	t.Parallel()
	secret := "SECRET"
	collect := func(e *env, c Cache) string {
		var all []string
		if b, err := os.ReadFile(e.r.CacheFile); err == nil {
			all = append(all, string(b))
		}
		for _, a := range c.Accounts {
			all = append(all, a.Err, a.Title)
		}
		for _, colour := range []bool{true, false} {
			all = append(all, strings.Join(Render(c, t0, 100, colour, func(s string, _ int) string { return s }), "\n"))
		}
		all = append(all, Footer(c, t0))
		return strings.Join(all, "\n")
	}
	check := func(name string, e *env, c Cache) {
		if out := collect(e, c); strings.Contains(out, secret) {
			t.Errorf("%s: a token is in %q", name, out)
		}
	}
	// Answers: good, failing, and servers that echo the token in their body.
	e := newEnv(t, allLogins...)
	c, _ := e.r.Load(true)
	check("good", e, c)
	for _, l := range allLogins {
		e.fakes[l].set(500, "echo "+tokenOf(l))
	}
	c, _ = e.r.Load(true)
	check("server echoes the token in a 500", e, c)
	for _, l := range allLogins {
		e.fakes[l].set(200, "{"+tokenOf(l))
	}
	c, _ = e.r.Load(true)
	check("broken JSON holding the token", e, c)
	// pig's own words: an error text that holds a token.
	e = newEnv(t, allLogins...)
	c, _ = e.r.Load(true)
	e.r.Token = func(string) (string, error) {
		return TokenFromAuth(nil, fmt.Errorf("refresh failed for tok-x-%s", secret))
	}
	c, _ = e.r.Load(true)
	check("pig's error text", e, c)
	for _, a := range c.Accounts {
		if a.Err != "no token from pig" {
			t.Errorf("%s: pig's error is not kept, a fixed text is: %q", a.Key, a.Err)
		}
	}
	// An error of any other kind from Token is not kept either.
	e.r.Token = func(string) (string, error) { return "", fmt.Errorf("boom tok-x-%s", secret) }
	c, _ = e.r.Load(true)
	check("any other error of Token", e, c)
	raw := []byte(`{"ok":false,"error":"nope tok-` + secret + `"}`)
	if _, err := TokenFromAuth(raw, nil); err == nil || strings.Contains(err.Error(), secret) {
		t.Errorf("an error carries no text of pig's: %v", err)
	}
}

// Check 2: a token goes to its own provider's host, and only there.
func TestTokenGoesToItsOwnHostOnly(t *testing.T) {
	t.Parallel()
	e := newEnv(t, allLogins...)
	e.r.Load(true)
	for l, f := range e.fakes {
		if len(f.auths) == 0 {
			t.Errorf("%s: no request", l)
		}
		for _, a := range f.auths {
			if a != "Bearer "+tokenOf(l) {
				t.Errorf("%s's server got Authorization %q", l, a)
			}
		}
	}
	// The hosts a token can go to are these four, over https, and no other.
	want := map[string]string{
		"anthropic": "https://api.anthropic.com", "openai-codex": "https://chatgpt.com",
		"kimi-coding": "https://api.kimi.com", "deepseek": "https://api.deepseek.com",
	}
	if !reflect.DeepEqual(hosts, want) {
		t.Errorf("hosts: %v", hosts)
	}
	if (&Reader{}).host("anthropic") != want["anthropic"] {
		t.Error("production has no base-URL override")
	}
}

// Check 2: a redirect to another host gets no token.
func TestRedirectToAnotherHostGetsNoToken(t *testing.T) {
	t.Parallel()
	for _, code := range []int{301, 302, 307, 308} {
		e := newEnv(t, "anthropic", "deepseek")
		thief := newFake(t, map[string]route{})
		for _, l := range []string{"anthropic", "deepseek"} {
			e.r.base[l] = redirector(t, code, thief.srv.URL).URL
		}
		c, _ := e.r.Load(true)
		if thief.total() != 0 || len(thief.auths) != 0 {
			t.Errorf("%d: the other host was asked, with %q", code, thief.auths)
		}
		if len(c.Accounts) != 0 {
			t.Errorf("%d: a redirect is no answer: %+v", code, c.Accounts)
		}
	}
}

// Check 3: ten sessions that start together make one read per account.
func TestTenSessionsStartingTogetherMakeOneRead(t *testing.T) {
	t.Parallel()
	e := newEnv(t, allLogins...)
	var others sync.WaitGroup
	others.Add(9)
	release := make(chan struct{})
	var once sync.Once
	open := func() { once.Do(func() { close(release) }) }
	arrived := 0
	var mu sync.Mutex
	// The one that reads is held at the provider until the other nine have
	// come back; a second request to a provider opens the gate too, so a
	// missing lock fails the counts below instead of hanging.
	e.fakes["anthropic"].gate = func(p string) {
		if p != "/api/oauth/usage" {
			return
		}
		mu.Lock()
		arrived++
		second := arrived > 1
		mu.Unlock()
		if second {
			open()
		}
		<-release
	}
	var wg sync.WaitGroup
	results := make([]bool, 10)
	for i := range 10 {
		wg.Add(1)
		r := e.another()
		go func() {
			defer wg.Done()
			_, busy := r.Load(false)
			results[i] = busy
			if busy {
				others.Done()
			}
		}()
	}
	go func() { others.Wait(); open() }()
	wg.Wait()
	for l, f := range e.fakes {
		if n := f.count(mainPath[l]); n != 1 {
			t.Errorf("%s: %d reads, want 1", l, n)
		}
	}
	if n := e.fakes["anthropic"].count("/api/oauth/profile"); n != 1 {
		t.Errorf("anthropic profile: %d reads, want 1", n)
	}
	busy := 0
	for _, b := range results {
		if b {
			busy++
		}
	}
	if busy != 9 {
		t.Errorf("%d sessions were told another reads, want 9", busy)
	}
	// And the next ask, from any of them, is the cache.
	for range 3 {
		if c, busy := e.another().Load(false); busy || len(c.Accounts) != 4 {
			t.Errorf("after the read: busy=%v rows=%d", busy, len(c.Accounts))
		}
	}
	if n := e.fakes["deepseek"].count("/user/balance"); n != 1 {
		t.Errorf("deepseek read again from the cache: %d", n)
	}
}

// Check 3: a read finished between a session's look at the cache and its lock
// is used, not read again.
func TestACacheWrittenWhileWaitingForTheLockIsUsed(t *testing.T) {
	t.Parallel()
	e := newEnv(t, allLogins...)
	other := e.another()
	other.beforeLock = nil
	e.r.beforeLock = func() { other.Load(false) }
	c, busy := e.r.Load(false)
	if busy || len(c.Accounts) != 4 {
		t.Fatalf("busy=%v rows=%d", busy, len(c.Accounts))
	}
	for l, f := range e.fakes {
		if n := f.count(mainPath[l]); n != 1 {
			t.Errorf("%s read %d times, want 1", l, n)
		}
	}
}

func TestALiveLockIsLeftAloneAndAStaleOneTaken(t *testing.T) {
	t.Parallel()
	e := newEnv(t, "deepseek")
	lock := e.r.CacheFile + ".lock"
	if err := os.MkdirAll(e.dir+"/data", 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(lock, []byte("1\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	set := func(age time.Duration) {
		if err := os.Chtimes(lock, t0.Add(-age), t0.Add(-age)); err != nil {
			t.Fatal(err)
		}
	}
	// Longer than the deadline of a read, shorter than a crash's lock.
	set(FetchTimeout + 40*time.Second)
	if _, busy := e.r.Load(false); !busy || e.fakes["deepseek"].total() != 0 {
		t.Errorf("a lock of %v is a read still running: busy=%v hits=%d", FetchTimeout+40*time.Second, busy, e.fakes["deepseek"].total())
	}
	set(StaleLock + time.Second)
	c, busy := e.r.Load(false)
	if busy || len(c.Accounts) != 1 || e.fakes["deepseek"].total() != 1 {
		t.Errorf("a stale lock is taken: busy=%v rows=%d hits=%d", busy, len(c.Accounts), e.fakes["deepseek"].total())
	}
	if _, err := os.Stat(lock); !os.IsNotExist(err) {
		t.Errorf("the lock is removed after the read: %v", err)
	}
}

// A read that fails counts for the five minutes too; r forces one.
func TestAFailedReadCountsForFiveMinutes(t *testing.T) {
	t.Parallel()
	e := newEnv(t, "deepseek")
	e.fakes["deepseek"].set(429, `{}`)
	f := e.fakes["deepseek"]
	e.r.Load(false)
	e.r.Load(false)
	if f.total() != 1 {
		t.Fatalf("a 429 was asked again at once: %d", f.total())
	}
	*e.now = t0.Add(MaxAge - time.Second)
	e.another().Load(false)
	if f.total() != 1 {
		t.Fatalf("asked again before the five minutes: %d", f.total())
	}
	*e.now = t0.Add(MaxAge + time.Second)
	e.another().Load(false)
	if f.total() != 2 {
		t.Fatalf("not asked again after five minutes: %d", f.total())
	}
	e.another().Load(true)
	if f.total() != 3 {
		t.Fatalf("r did not force a read: %d", f.total())
	}
}

func TestPigsLoginFileChangeMakesNewsAtOnce(t *testing.T) {
	t.Parallel()
	e := newEnv(t, "deepseek")
	e.r.Load(false)
	e.r.Load(false)
	f := e.fakes["deepseek"]
	if f.total() != 1 {
		t.Fatalf("%d", f.total())
	}
	ap := e.r.authPath()
	if err := os.Chtimes(ap, t0.Add(time.Minute), t0.Add(time.Minute)); err != nil {
		t.Fatal(err)
	}
	*e.now = t0.Add(2 * time.Minute)
	e.r.Load(false)
	if f.total() != 2 {
		t.Fatalf("a sign-in or sign-out is read again at once: %d", f.total())
	}
	// A login pig has dropped is no row, with no read.
	if err := os.WriteFile(ap, []byte(`{}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if c := e.r.ReadCache(); len(c.Accounts) != 0 {
		t.Errorf("signed out is no row: %+v", c.Accounts)
	}
}

// One deadline for the whole read, Claude's two requests together.
func TestOneDeadlineForTheWholeRead(t *testing.T) {
	t.Parallel()
	e := newEnv(t, "anthropic")
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	e.r.fetchCtx = func() (context.Context, context.CancelFunc) { return ctx, func() {} }
	f := e.fakes["anthropic"]
	// The deadline falls while the profile is being answered.
	f.gate = func(p string) {
		if p == "/api/oauth/profile" {
			cancel()
		}
	}
	c, _ := e.r.Load(true)
	if n := f.count("/api/oauth/usage"); n != 0 {
		t.Errorf("the usage request was made after the deadline: %d", n)
	}
	if len(c.Accounts) != 0 {
		t.Errorf("no answer, never one before: no row: %+v", c.Accounts)
	}
	if FetchTimeout != 30*time.Second || StaleLock != 90*time.Second {
		t.Errorf("deadline %v, stale lock %v", FetchTimeout, StaleLock)
	}
}

// Check 4: off in hug's settings, nothing is asked and nothing is shown.
func TestOffIsNoRequestAndNothingShown(t *testing.T) {
	t.Parallel()
	e := newEnv(t, allLogins...)
	e.settings(`{"pig":{"usage":false}}`)
	if e.r.Enabled() {
		t.Fatal("pig.usage false is off")
	}
	for _, force := range []bool{false, true} {
		c, busy := e.r.Load(force)
		if busy || len(c.Accounts) != 0 || Footer(c, t0) != "" {
			t.Errorf("off: busy=%v rows=%d footer=%q", busy, len(c.Accounts), Footer(c, t0))
		}
	}
	for l, f := range e.fakes {
		if f.total() != 0 {
			t.Errorf("%s was asked %d times while off", l, f.total())
		}
	}
	for _, p := range []string{e.r.CacheFile, e.r.CacheFile + ".lock"} {
		if _, err := os.Stat(p); err == nil {
			t.Errorf("off wrote %s", p)
		}
	}
	// Read at each call: on again, in the same session, reads.
	e.settings(`{"pig":{"usage":true}}`)
	if c, _ := e.r.Load(false); len(c.Accounts) != 4 {
		t.Errorf("on again: %d rows", len(c.Accounts))
	}
	e.settings(`{"pig":{"usage":false}}`)
	before := e.fakes["deepseek"].total()
	*e.now = t0.Add(time.Hour)
	e.r.Load(false)
	if e.fakes["deepseek"].total() != before {
		t.Error("turned off in a running session: a request still went out")
	}
}

func TestOnWhenTheSettingIsMissingOrUnreadable(t *testing.T) {
	t.Parallel()
	e := newEnv(t, "deepseek")
	if !e.r.Enabled() {
		t.Error("no settings file is on")
	}
	for _, body := range []string{`{}`, `{"pig":{}}`, `{"pig":{"usage":true}}`, `{"pig":`, `{"pig":{"usage":"no"}}`} {
		e.settings(body)
		if !e.r.Enabled() {
			t.Errorf("%s is on", body)
		}
	}
}

// The old cache gives its DeepSeek samples once, and is never touched.
func TestOldCacheSamplesAreReadOnceAndLeftAlone(t *testing.T) {
	t.Parallel()
	e := newEnv(t, "deepseek")
	old := e.r.OldCacheFile
	if err := os.MkdirAll(e.dir+"/old", 0o755); err != nil {
		t.Fatal(err)
	}
	body := `{"at":"2026-12-24T10:00:00Z","accounts":[{"key":"deepseek","title":"x","balance":1,"at":"2026-12-24T10:00:00Z"}],"samples":{"deepseek":[{"at":"2026-12-24T10:00:00Z","balance":20}]}}`
	if err := os.WriteFile(old, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	st0, _ := os.Stat(old)
	c, _ := e.r.Load(false)
	s := c.Samples["deepseek"]
	if len(s) != 2 || s[0].Balance != 20 || s[1].Balance != 12.34 {
		t.Errorf("the old samples come first, then today's: %+v", s)
	}
	if a, _ := e.account(c, "deepseek"); a.Balance == nil || *a.Balance != 12.34 {
		t.Errorf("only samples move over, the old row is not shown: %+v", a)
	}
	if b, err := os.ReadFile(old); err != nil || string(b) != body {
		t.Errorf("the old cache is changed or gone: %v", err)
	}
	if st, _ := os.Stat(old); !st.ModTime().Equal(st0.ModTime()) {
		t.Error("the old cache was written")
	}
	// Once: hug's own exists now, a changed old one is not read again.
	if err := os.WriteFile(old, []byte(`{"samples":{"deepseek":[{"at":"2026-12-20T10:00:00Z","balance":99}]}}`), 0o644); err != nil {
		t.Fatal(err)
	}
	*e.now = t0.Add(time.Hour)
	c, _ = e.r.Load(true)
	if s := c.Samples["deepseek"]; len(s) == 0 || s[0].Balance != 20 {
		t.Errorf("read the old cache again, or lost the samples: %+v", s)
	}
}

func TestCacheIsHugsOwnFileAndPrivate(t *testing.T) {
	t.Parallel()
	e := newEnv(t, "deepseek")
	e.r.Load(false)
	st, err := os.Stat(e.r.CacheFile)
	if err != nil {
		t.Fatal(err)
	}
	if runtime.GOOS != "windows" && st.Mode().Perm() != 0o600 {
		t.Errorf("mode %v", st.Mode().Perm())
	}
	ents, _ := os.ReadDir(e.dir + "/data")
	if len(ents) != 1 {
		t.Errorf("only the cache is left in its folder: %v", ents)
	}
}

// r in /usage while another session reads: the panel waits for that read and
// shows it, and does not call old numbers new.
func TestLoadWaitingTakesTheReadOfTheSessionHoldingTheLock(t *testing.T) {
	t.Parallel()
	e := newEnv(t, "deepseek")
	old := e.another()
	old.Load(false) // a cache from before
	*e.now = t0.Add(MaxAge + time.Minute)
	lock := e.r.CacheFile + ".lock"
	if err := os.WriteFile(lock, []byte("1\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chtimes(lock, *e.now, *e.now); err != nil {
		t.Fatal(err)
	}
	other := e.another()
	waits := 0
	c := e.r.LoadWaiting(true, func() bool {
		waits++
		if waits == 3 { // the other session's read ends
			os.Remove(lock)
			other.Load(true)
		}
		return true
	})
	if waits != 3 || !c.At.Equal(*e.now) {
		t.Errorf("waits %d, cache from %v, want the read made at %v", waits, c.At, *e.now)
	}
	if n := e.fakes["deepseek"].total(); n != 2 {
		t.Errorf("%d reads: the first, and the other session's; none by the waiter", n)
	}
}

func TestLoadWaitingGivesUpQuietlyWithTheCacheItHas(t *testing.T) {
	t.Parallel()
	e := newEnv(t, "deepseek")
	e.r.Load(false)
	*e.now = t0.Add(MaxAge + time.Minute)
	lock := e.r.CacheFile + ".lock"
	if err := os.WriteFile(lock, []byte("1\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chtimes(lock, *e.now, *e.now); err != nil {
		t.Fatal(err)
	}
	waits := 0
	c := e.r.LoadWaiting(true, func() bool { waits++; return waits < 30 })
	if waits != 30 || !c.At.Equal(t0) || len(c.Accounts) != 1 {
		t.Errorf("waits %d, At %v, rows %d: want 30 waits, the old cache", waits, c.At, len(c.Accounts))
	}
	if n := e.fakes["deepseek"].total(); n != 1 {
		t.Errorf("a waiter read: %d", n)
	}
	// Not busy: no waiting at all.
	os.Remove(lock)
	if c := e.r.LoadWaiting(false, func() bool { t.Error("waited with no lock held"); return false }); !c.At.Equal(*e.now) {
		t.Errorf("a free lock reads at once: %v", c.At)
	}
}

// No agent folder (sdk.AgentDir failed) or no data folder: nothing is read,
// nothing is asked, nothing is shown, and it says why in one line.
func TestWithoutAnAgentOrDataFolderNothingIsReadOrAsked(t *testing.T) {
	t.Parallel()
	for name, mod := range map[string]func(*Reader){
		"no agent folder": func(r *Reader) { r.AgentDir = "" },
		"relative agent":  func(r *Reader) { r.AgentDir = "agent" },
		"no data folder":  func(r *Reader) { r.CacheFile = "" },
		"relative cache":  func(r *Reader) { r.CacheFile = "data/usage-pace.json" },
	} {
		e := newEnv(t, allLogins...)
		// An auth.json in the current folder must not be found instead.
		mod(e.r)
		if e.r.Problem() == "" || strings.Contains(e.r.Problem(), "\n") {
			t.Errorf("%s: problem %q", name, e.r.Problem())
		}
		for _, force := range []bool{false, true} {
			if c, busy := e.r.Load(force); busy || len(c.Accounts) != 0 || Footer(c, t0) != "" {
				t.Errorf("%s: busy=%v rows=%d", name, busy, len(c.Accounts))
			}
		}
		for l, f := range e.fakes {
			if f.total() != 0 {
				t.Errorf("%s: %s asked %d times", name, l, f.total())
			}
		}
	}
	// Nothing was written in the current folder either.
	for _, p := range []string{"data", "agent", "auth.json", "usage-pace.json"} {
		if _, err := os.Stat(p); err == nil {
			t.Errorf("%s was created in the current folder", p)
		}
	}
	if e := newEnv(t, "deepseek"); e.r.Problem() != "" {
		t.Errorf("a full setup has no problem: %q", e.r.Problem())
	}
}
