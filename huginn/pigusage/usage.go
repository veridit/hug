// Package pigusage reads, for every account pig is signed in to, how much of
// each limit is used, and judges it against how much of its time has passed
// (yc7kgz). The pig extension (pig/hug/usage.go) draws it: /usage and one
// footer line. This package knows nothing of pig's SDK, so it is tested with
// fake servers: the token comes in as a function.
//
// Credentials: a token comes only from pig (Reader.Token), goes only to the
// fixed host of its provider, follows no redirect and is never written, logged
// or put in an error. auth.json is read for provider names only.
package pigusage

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"time"

	"github.com/veridit/hug/huginn/pigusage/pace"
)

// Account is one pig login's report. It never holds a credential.
type Account struct {
	Key     string        `json:"key"`   // stable identity, for the cache
	Short   string        `json:"short"` // footer name
	Title   string        `json:"title"`
	Windows []pace.Window `json:"windows,omitempty"`
	Balance *float64      `json:"balance,omitempty"`
	Unit    string        `json:"unit,omitempty"`
	SignIn  bool          `json:"signIn,omitempty"` // the login is dead
	Err     string        `json:"err,omitempty"`    // no answer this time: one of the fixed texts below
	At      time.Time     `json:"at"`               // when Windows/Balance were read
}

// Cache is what the sessions share: the last read of every account.
type Cache struct {
	At       time.Time                `json:"at"`
	Accounts []Account                `json:"accounts"`
	Samples  map[string][]pace.Sample `json:"samples,omitempty"`
}

const (
	// MaxAge is how long a read, a failed one too, serves every session: ten
	// sessions must not ask a dead or rate-limiting provider again and again.
	MaxAge = 5 * time.Minute
	// FetchTimeout is one deadline for a whole read (Claude's profile and
	// usage are two requests), and a lock older than StaleLock is its owner's
	// crash, not a read: well after the deadline.
	FetchTimeout = 30 * time.Second
	StaleLock    = 90 * time.Second
)

// Reader is one session's view of the shared cache. The zero value of the
// unexported fields is the production behaviour; tests set them.
type Reader struct {
	AgentDir     string // pig's agent folder: auth.json, provider names only
	CacheFile    string // hug's own cache, in hug's data folder
	OldCacheFile string // kite's cache: its DeepSeek samples are read once when CacheFile is missing; never written or removed
	SettingsFile string // hug's config.json: pig.usage
	// Token is pig's token for a login; ErrSignIn when the login is dead. Any
	// other error is not shown: the account just has no answer.
	Token func(login string) (string, error)

	now        func() time.Time
	client     *http.Client
	base       map[string]string // login -> base URL, tests only: production never sets it
	fetchCtx   func() (context.Context, context.CancelFunc)
	beforeLock func() // test hook: after the first cache read, before the lock
}

func (r *Reader) clock() time.Time {
	if r.now != nil {
		return r.now()
	}
	return time.Now()
}

// Enabled is the pig.usage setting, read at each call so that turning it off
// stops the requests of a running session. Missing, unreadable or not false
// means on.
func (r *Reader) Enabled() bool {
	b, err := os.ReadFile(r.SettingsFile)
	if err != nil {
		return true
	}
	var f struct {
		Pig struct {
			Usage *bool `json:"usage"`
		} `json:"pig"`
	}
	if json.Unmarshal(b, &f) != nil || f.Pig.Usage == nil {
		return true
	}
	return *f.Pig.Usage
}

// Problem is why nothing can be read or shown, one line, or "". Without an
// absolute agent folder auth.json would be looked for in the current folder,
// and without an absolute cache path the cache would land there.
func (r *Reader) Problem() string {
	switch {
	case !filepath.IsAbs(r.AgentDir):
		return "no PiG agent folder, so pig's logins cannot be read"
	case !filepath.IsAbs(r.CacheFile):
		return "no hug data folder, so the shared cache has no place"
	}
	return ""
}

func (r *Reader) authPath() string { return filepath.Join(r.AgentDir, "auth.json") }

// logins is the providers pig is signed in to. Only the names are read.
func (r *Reader) logins() map[string]bool {
	var m map[string]json.RawMessage
	b, _ := os.ReadFile(r.authPath())
	_ = json.Unmarshal(b, &m)
	out := map[string]bool{}
	for k := range m {
		out[k] = true
	}
	return out
}

// ReadCache is the cache as it is, with no network: accounts pig is signed
// out of are gone.
func (r *Reader) ReadCache() Cache {
	var c Cache
	if r.Problem() != "" {
		return c
	}
	b, err := os.ReadFile(r.CacheFile)
	switch {
	case err == nil:
		_ = json.Unmarshal(b, &c)
	case errors.Is(err, os.ErrNotExist) && r.OldCacheFile != "":
		// Only the samples (a day's spending needs a day of them) move over.
		var old Cache
		if b, err := os.ReadFile(r.OldCacheFile); err == nil && json.Unmarshal(b, &old) == nil {
			c.Samples = old.Samples
		}
	}
	pig := r.logins()
	c.Accounts = slices.DeleteFunc(c.Accounts, func(a Account) bool { return !pig[a.Key] })
	return c
}

func (r *Reader) saveCache(c Cache) {
	b, err := json.MarshalIndent(c, "", " ")
	if err != nil {
		return
	}
	if os.MkdirAll(filepath.Dir(r.CacheFile), 0o700) != nil {
		return
	}
	tmp := fmt.Sprintf("%s.%d", r.CacheFile, os.Getpid())
	if os.WriteFile(tmp, b, 0o600) == nil {
		if os.Rename(tmp, r.CacheFile) != nil {
			_ = os.Remove(tmp)
		}
	}
}

// fresh: a read newer than MaxAge, and pig's login file not changed since
// (pig rewrites auth.json when you sign in or out: read again at once).
func (r *Reader) fresh(c Cache) bool {
	if st, err := os.Stat(r.authPath()); err == nil && st.ModTime().After(c.At) {
		return false
	}
	return !c.At.IsZero() && r.clock().Sub(c.At) < MaxAge
}

// lock takes the one-reader lock next to the cache. A lock older than
// StaleLock is a crashed reader's and is taken over.
func (r *Reader) lock() (unlock func(), ok bool) {
	path := r.CacheFile + ".lock"
	if os.MkdirAll(filepath.Dir(path), 0o700) != nil {
		return nil, false
	}
	for range 2 {
		f, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
		if err == nil {
			fmt.Fprintf(f, "%d\n", os.Getpid())
			f.Close()
			return func() { _ = os.Remove(path) }, true
		}
		st, serr := os.Stat(path)
		if serr != nil || r.clock().Sub(st.ModTime()) < StaleLock {
			return nil, false
		}
		_ = os.Remove(path)
	}
	return nil, false
}

// Load is the cache, read from the providers first when it is older than
// MaxAge or force asks. Of the sessions that ask together one reads; the rest
// return the cache they have at once, busy true, and ask again a little
// later. With pig.usage off nothing is read and the cache is empty.
func (r *Reader) Load(force bool) (c Cache, busy bool) {
	if !r.Enabled() || r.Problem() != "" {
		return Cache{}, false
	}
	c = r.ReadCache()
	if !force && r.fresh(c) {
		return c, false
	}
	if r.beforeLock != nil {
		r.beforeLock()
	}
	unlock, ok := r.lock()
	if !ok {
		return c, true
	}
	defer unlock()
	if !force {
		// Whoever held the lock before us has just written it.
		if c = r.ReadCache(); r.fresh(c) {
			return c, false
		}
	}
	ctx, cancel := r.deadline()
	defer cancel()
	c = merge(c, r.fetchAll(ctx), r.clock())
	r.saveCache(c)
	return c, false
}

// LoadWaiting is Load that does not say it is done when it read nothing: while
// another session holds the lock it looks at the cache again after each wait()
// and returns the first one newer than this call's start; wait sleeps a
// moment and says false when the time is up, and then the cache it has comes
// back (the caller shows what there is, quietly). Without waiting a refresh
// (r in /usage) would show the old numbers as if they were new.
func (r *Reader) LoadWaiting(force bool, wait func() bool) Cache {
	start := r.clock()
	c, busy := r.Load(force)
	for busy {
		if !wait() {
			return c
		}
		if n := r.ReadCache(); !n.At.Before(start) {
			return n
		}
	}
	return c
}

func (r *Reader) deadline() (context.Context, context.CancelFunc) {
	if r.fetchCtx != nil {
		return r.fetchCtx()
	}
	return context.WithTimeout(context.Background(), FetchTimeout)
}

// merge folds a fresh read into the cache. No answer keeps the last numbers,
// and no row if there never were any. A dead login shows no numbers, only
// that it needs signing in.
func merge(old Cache, fresh []Account, now time.Time) Cache {
	c := Cache{At: now, Accounts: fresh, Samples: old.Samples}
	if c.Samples == nil {
		c.Samples = map[string][]pace.Sample{}
	}
	for i := range fresh {
		a := &fresh[i]
		if a.SignIn || a.Err != "" {
			for _, o := range old.Accounts {
				if o.Key == a.Key && a.SignIn {
					a.Title = o.Title
				} else if o.Key == a.Key {
					a.Title, a.Windows, a.Balance, a.Unit, a.At = o.Title, o.Windows, o.Balance, o.Unit, o.At
				}
			}
			continue
		}
		if a.Balance == nil {
			continue
		}
		s := c.Samples[a.Key]
		if len(s) == 0 || now.Sub(s[len(s)-1].At) >= hour {
			s = append(s, pace.Sample{At: now, Balance: *a.Balance})
		}
		for len(s) > 0 && now.Sub(s[0].At) > 14*day {
			s = s[1:]
		}
		c.Samples[a.Key] = s
	}
	c.Accounts = slices.DeleteFunc(fresh, func(a Account) bool {
		return !a.SignIn && len(a.Windows) == 0 && a.Balance == nil
	})
	return c
}
