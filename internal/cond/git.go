package cond

import (
	"errors"
	"os/exec"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/veridit/hug/internal/gitbin"
)

// LoadAverage is the 5-minute load average of this machine; tests replace
// it to inject a load.
var LoadAverage = systemLoad

// MemoFor is how long a Local state keeps a git answer: one command asks
// once, and a long-lived TUI sees a merge within this time.
var MemoFor = 10 * time.Second

type answer struct {
	ok, known bool
	failed    bool // git itself failed: not an answer, so not kept (v7yz67)
	why       string
	at        time.Time
}

// Local is the State of the git checkout at dir and this machine: the load
// average, branches merged into the main branch (mainBranch names it, asked
// once and only when a branch is asked about; checked locally and on
// origin), and tags. Git is asked lazily, at most
// once per question within MemoFor, and never over the network: a tag or
// merge other clones made shows after the next fetch (hug fetches in the
// background on reads).
func Local(dir string, mainBranch func() string) State {
	var mainOnce sync.Once
	var main string
	var mu sync.Mutex
	memo := map[string]answer{}
	ask := func(key string, f func() answer) answer {
		mu.Lock()
		defer mu.Unlock()
		if a, ok := memo[key]; ok && time.Since(a.at) < MemoFor {
			return a
		}
		a := f()
		a.at = time.Now()
		if !a.failed {
			memo[key] = a
		}
		return a
	}
	// git runs git at dir. Its exit 1 is an answer (no: rev-parse --verify
	// --quiet found nothing, merge-base --is-ancestor said not an ancestor);
	// any other failure is not one and comes back as fail (v7yz67).
	git := func(args ...string) (out string, yes bool, fail string) {
		c := exec.Command(gitbin.Path(), append([]string{"-C", dir}, args...)...)
		c.Env = append(c.Environ(), "GIT_OPTIONAL_LOCKS=0", "GIT_TERMINAL_PROMPT=0")
		var stderr strings.Builder
		c.Stderr = &stderr
		o, err := c.Output()
		out = strings.TrimSpace(string(o))
		if err == nil {
			return out, true, ""
		}
		var ee *exec.ExitError
		if errors.As(err, &ee) && ee.ExitCode() == 1 {
			return out, false, ""
		}
		msg, _, _ := strings.Cut(strings.TrimSpace(stderr.String()), "\n")
		if msg == "" {
			msg = err.Error()
		}
		code := "could not run"
		if ee != nil {
			code = "exit " + strconv.Itoa(ee.ExitCode())
		}
		return "", false, "git failed: " + code + ": " + msg
	}
	tip := func(ref string) (commit, fail string) {
		out, ok, fail := git("rev-parse", "--verify", "--quiet", ref+"^{commit}")
		if !ok {
			return "", fail
		}
		return out, ""
	}
	return State{
		Load: LoadAverage,
		Branch: func(name, at string) (bool, string, bool) {
			a := ask("branch\x00"+name+"\x00"+at, func() answer {
				mainOnce.Do(func() {
					if mainBranch != nil {
						main = mainBranch()
					}
				})
				if main == "" {
					return answer{why: "no main branch here"}
				}
				if name == main {
					return answer{why: name + " is the main branch"}
				}
				// The recorded tip, when this clone has it (a wait written in
				// another clone may name a commit not fetched here), else
				// the branch as it is now.
				commit, fail := "", ""
				if at != "" {
					if commit, fail = tip(at); fail != "" {
						return answer{failed: true, why: fail}
					}
				}
				if commit == "" {
					if commit, fail = tip("refs/heads/" + name); fail != "" {
						return answer{failed: true, why: fail}
					}
					if commit == "" {
						if commit, fail = tip("refs/remotes/origin/" + name); fail != "" {
							return answer{failed: true, why: fail}
						}
					}
				}
				if commit == "" {
					return answer{why: "no branch " + name + " in this clone"}
				}
				var mains []string
				for _, ref := range []string{"refs/heads/" + main, "refs/remotes/origin/" + main} {
					c, fail := tip(ref)
					if fail != "" {
						return answer{failed: true, why: fail}
					}
					if c != "" {
						mains = append(mains, ref)
					}
				}
				if len(mains) == 0 {
					return answer{why: "no branch " + main + " in this clone"}
				}
				for _, m := range mains {
					_, ok, fail := git("merge-base", "--is-ancestor", commit, m)
					if fail != "" {
						return answer{failed: true, why: fail}
					}
					if ok {
						return answer{ok: true, known: true, why: "branch " + name + " is merged into " + main}
					}
				}
				return answer{known: true, why: "branch " + name + " is not merged into " + main}
			})
			return a.ok, a.why, a.known
		},
		Tag: func(name string) (bool, string, bool) {
			a := ask("tag\x00"+name, func() answer {
				if _, ok, fail := git("rev-parse", "--git-dir"); !ok {
					if fail == "" {
						fail = "not in a git checkout"
					}
					return answer{failed: true, why: fail}
				}
				c, fail := tip("refs/tags/" + name)
				if fail != "" {
					return answer{failed: true, why: fail}
				}
				return answer{ok: c != "", known: true}
			})
			return a.ok, a.why, a.known
		},
	}
}

// Tip is the commit a branch points at in the checkout at dir (locally, else
// on origin), or empty: recorded with a branch condition when it is written.
func Tip(dir, name string) string {
	for _, ref := range []string{"refs/heads/" + name, "refs/remotes/origin/" + name} {
		c := exec.Command(gitbin.Path(), "-C", dir, "rev-parse", "--verify", "--quiet", ref+"^{commit}")
		c.Env = append(c.Environ(), "GIT_OPTIONAL_LOCKS=0")
		if out, err := c.Output(); err == nil {
			if s := strings.TrimSpace(string(out)); s != "" {
				return s[:min(12, len(s))]
			}
		}
	}
	return ""
}
