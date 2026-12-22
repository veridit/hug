package team

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/veridit/hug/huginn/internal/harness"
	"github.com/veridit/hug/internal/flock"
	"github.com/veridit/hug/internal/names"
)

// NameWindow is how long a name stays with the board after its last use
// (2z2kdh): a task it holds, or a note it wrote, in the last 30 days.
const NameWindow = 30 * 24 * time.Hour

// Live is one running `hug team run`, the file DATA/team/live/NAME.json
// (2z2kdh): pid is the run's; a dead pid is a stale file and counts for
// nothing.
type Live struct {
	Name    string `json:"-"`
	Pid     int    `json:"pid"`
	Role    string `json:"role"`
	Board   string `json:"board"`
	Started string `json:"started"`
	Pane    string `json:"pane,omitempty"`   // the tmux pane the run lives in (bzw0e0), for hug team stop
	Socket  string `json:"socket,omitempty"` // that pane's tmux server socket
}

func (c Config) liveDir() string { return filepath.Join(c.DataDir, "team", "live") }

func (c Config) now() time.Time {
	if c.Now != nil {
		return c.Now()
	}
	return time.Now()
}

// liveMembers are the runs whose pid is still that member's hug team run,
// by name (k2kvm6). A pid alone proves nothing: it is reused, and a gone run's
// pid can belong to any process now. So the process list is read once, and a
// member is live only when its pid is a hug team run that is not another
// member's (memberIn, the check hug team stop makes). A live file that fails
// it is stale and is removed. Where the process list cannot be read (Windows
// has no ps) the rule is the old one: the pid exists, and it started no later
// than the file says.
func (c Config) liveMembers() []Live {
	// Every file first, then the process list, then the judgment: a run that
	// starts after its file was read has a pid the list may not show.
	type rec struct {
		l    Live
		file string
		raw  []byte
	}
	ents, _ := os.ReadDir(c.liveDir())
	var recs []rec
	for _, e := range ents {
		n, ok := strings.CutSuffix(e.Name(), ".json")
		if !ok {
			continue
		}
		file := filepath.Join(c.liveDir(), e.Name())
		b, err := os.ReadFile(file)
		var l Live
		if err != nil || json.Unmarshal(b, &l) != nil {
			continue
		}
		l.Name = n
		recs = append(recs, rec{l, file, b})
	}
	procs, perr := c.procs()
	var out []Live
	for _, r := range recs {
		if perr == nil {
			if run, other, _ := memberIn(procs, r.l.Name, r.l.Pid); !run || other {
				// Remove it only if it is still what was judged: a new run
				// under this name may have written it since.
				if now, err := os.ReadFile(r.file); err == nil && bytes.Equal(now, r.raw) {
					os.Remove(r.file)
				}
				continue
			}
		} else if !c.sameProcess(r.l) {
			continue
		}
		out = append(out, r.l)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}

// sameProcess is the rule without a process list: l's pid exists and started
// no later than l.Started.
func (c Config) sameProcess(l Live) bool {
	at, _ := time.Parse(time.RFC3339, l.Started)
	return harness.Same(l.Pid, at, pidAlive, harness.ProcStart)
}

// Ls says, for every role, how many members of it are running and who.
func (c Config) Ls() error {
	by := map[string][]string{}
	for _, l := range c.liveMembers() {
		by[l.Role] = append(by[l.Role], l.Name)
	}
	for _, r := range c.roleNames() {
		fmt.Fprintf(c.Out, "%s  %d live", r, len(by[r]))
		if len(by[r]) > 0 {
			fmt.Fprintf(c.Out, ": %s", strings.Join(by[r], ", "))
		}
		fmt.Fprintln(c.Out)
	}
	return nil
}

// register gives the run its name, picking a free one when it has none, and
// leaves its live file; the returned func removes the file. The lock makes two
// runs started together pick two names.
func (c Config) register(role string) (Config, func(), error) {
	if err := os.MkdirAll(c.liveDir(), 0o755); err != nil {
		return c, nil, refuse("cannot make "+c.liveDir()+": "+err.Error(), "mkdir -p "+c.liveDir())
	}
	unlock, err := flock.Acquire(c.liveDir() + ".lock")
	if err != nil {
		return c, nil, refuse("cannot lock the member names: "+err.Error(), "chmod u+w "+filepath.Dir(c.liveDir()))
	}
	defer unlock()
	if c.Name == "" {
		taken := map[string]bool{}
		for _, l := range c.liveMembers() {
			taken[l.Name] = true
		}
		if c.WhoNames != nil {
			for _, n := range c.WhoNames() {
				taken[n] = true
			}
		}
		for n := range boardNames(repoRoot(c.Cwd), c.now().Add(-NameWindow)) {
			taken[n] = true
		}
		rnd := c.Rand
		if rnd == nil {
			rnd = rand.New(rand.NewSource(c.now().UnixNano()))
		}
		if c.Name, err = names.Pick(taken, rnd); err != nil {
			return c, nil, err
		}
	}
	b, _ := json.Marshal(Live{Pid: os.Getpid(), Role: role, Board: c.Board, Pane: c.Pane, Socket: c.Socket, Started: c.now().UTC().Format(time.RFC3339)})
	p := filepath.Join(c.liveDir(), c.Name+".json")
	if err := os.WriteFile(p, append(b, '\n'), 0o644); err != nil {
		return c, nil, refuse("cannot write "+p+": "+err.Error(), "chmod u+w "+c.liveDir())
	}
	return c, func() { os.Remove(p) }, nil
}

var (
	dateRe   = regexp.MustCompile(`\d{4}-\d{2}-\d{2}`)
	assignRe = regexp.MustCompile(`(?m)^(?:assignee|held_by): *\[(.*)\]`)
	nameRe   = regexp.MustCompile(`^[a-z]+$`)
)

// boardNames are the names the board used since the cutoff: the assignees
// and holders of a task whose newest date is not before it, and the author
// (the first word) of each note paragraph dated, or in a task dated, not
// before it. A task file's dates are every YYYY-MM-DD in it, because
// `updated:` is not moved by a note. root is the repository's main checkout;
// "" has no board and no names.
func boardNames(root string, since time.Time) map[string]bool {
	out := map[string]bool{}
	if root == "" {
		return out
	}
	cut := since.UTC().Format("2006-01-02")
	filepath.WalkDir(filepath.Join(root, ".hug", "tasks"), func(p string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(p, ".md") {
			return nil
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return nil
		}
		text := string(b)
		newest := ""
		for _, m := range dateRe.FindAllString(text, -1) {
			if m > newest {
				newest = m
			}
		}
		if newest >= cut {
			for _, m := range assignRe.FindAllStringSubmatch(text, -1) {
				for _, n := range strings.Split(m[1], ",") {
					addName(out, strings.Trim(strings.TrimSpace(n), `"`))
				}
			}
		}
		_, after, ok := strings.Cut(text, "\n## Notes")
		if !ok {
			return nil
		}
		notes, _, _ := strings.Cut(after, "\n## ")
		for _, para := range strings.Split(notes, "\n\n") {
			para = strings.TrimSpace(para)
			if para == "" {
				continue
			}
			day := newest
			if m := dateRe.FindString(para); m != "" {
				day = m
			}
			if day < cut {
				continue
			}
			first := strings.FieldsFunc(para, func(r rune) bool { return r == ' ' || r == ':' || r == ',' || r == '\n' })
			if len(first) > 0 {
				addName(out, first[0])
			}
		}
		return nil
	})
	return out
}

func addName(m map[string]bool, n string) {
	if nameRe.MatchString(n) {
		m[n] = true
	}
}
