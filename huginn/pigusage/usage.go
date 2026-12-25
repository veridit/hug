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
	"net/http"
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

func (r *Reader) authPath() string { return filepath.Join(r.AgentDir, "auth.json") }

// Stubs: the behaviour comes in the next commit (yc7kgz).
func (r *Reader) Enabled() bool { return true }

func (r *Reader) ReadCache() Cache { return Cache{} }

func (r *Reader) logins() map[string]bool { return map[string]bool{} }

func (r *Reader) Load(force bool) (c Cache, busy bool) { return Cache{}, false }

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
