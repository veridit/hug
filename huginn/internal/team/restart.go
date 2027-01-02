package team

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/veridit/hug/huginn/piginbox"
)

// ak2mas: hug team restart NAME. The run that is the pig's parent restarts
// it: the asker only leaves a marker, so no second process ever exists. A pig
// that ends at the end of its turn with the marker there is started again on
// its own session log, by the installed hug.

// restartAbility is what a run says in its live file: 1 reads the resume marker.
const restartAbility = 1

// ResumePath is where hug team restart leaves the resume marker of member
// c.Name, and where its pig is told to look (HUG_TEAM_RESUME).
func (c Config) ResumePath() string {
	return filepath.Join(c.DataDir, "team", "resume", c.keyed(c.Name))
}

// sessionRecord is what hug keeps of a member's last session: the path of the
// pig session log, and the task it was on.
type sessionRecord struct {
	Path string `json:"path"`
	Task string `json:"task,omitempty"`
}

func (c Config) sessionRecordPath(name string) string {
	return filepath.Join(c.DataDir, "team", "session", c.keyed(name))
}

func (c Config) writeSessionRecord(name, path, task string) error {
	p := c.sessionRecordPath(name)
	if err := os.MkdirAll(filepath.Dir(p), 0o700); err != nil {
		return err
	}
	b, _ := json.Marshal(sessionRecord{Path: path, Task: task})
	tmp := p + ".tmp"
	if err := os.WriteFile(tmp, append(b, '\n'), 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, p)
}

func (c Config) readSessionRecord(name string) (sessionRecord, bool) {
	b, err := os.ReadFile(c.sessionRecordPath(name))
	if err != nil {
		return sessionRecord{}, false
	}
	var r sessionRecord
	if json.Unmarshal(b, &r) != nil || r.Path == "" {
		return sessionRecord{}, false
	}
	return r, true
}

// SessionOfPig is the session log of the pig with this pid ("" when unknown);
// hug sets it. It reads the log of a run older than this hug, which has
// recorded nothing.
var SessionOfPig func(pid int) string

// firstDoingID is the id of the first row of rows (the member's doing tasks).
func firstDoingID(rows []byte) string {
	for _, line := range strings.Split(string(rows), "\n") {
		var r struct {
			ID string `json:"id"`
		}
		if json.Unmarshal([]byte(line), &r) == nil && r.ID != "" {
			return r.ID
		}
	}
	return ""
}

func hasDoing(rows []byte, id string) bool {
	for _, line := range strings.Split(string(rows), "\n") {
		var r struct {
			ID string `json:"id"`
		}
		if json.Unmarshal([]byte(line), &r) == nil && r.ID == id {
			return true
		}
	}
	return false
}

// RestartMember is hug team restart NAME.
func (c Config) RestartMember(name string) error {
	if !nameRe.MatchString(name) {
		return refuse(fmt.Sprintf("%q is not a member name", name), "hug team ls")
	}
	var l *Live
	for _, m := range c.liveMembers() {
		if m.Name == name && c.here(m.Board) {
			m := m
			l = &m
			break
		}
	}
	if l == nil {
		return refuse("no member "+name+" is running under hug team run", "hug team run "+name+" (it resumes its last conversation when its task is still open)")
	}
	c.Name = name
	if l.Restart < restartAbility {
		// A run older than this command reads no resume marker: nothing is
		// left for it. What hug can do is keep its session, so that the
		// person's restart goes on in it. hug team stop ends at once, in the
		// middle of a turn, so it is not offered.
		if pig, err := c.memberPig(name, l.Pid); err == nil && pig != 0 && SessionOfPig != nil {
			if s := SessionOfPig(pig); s != "" {
				task := ""
				if DoingRows != nil {
					if rows, err := DoingRows(name, c.Cwd); err == nil {
						task = firstDoingID(rows)
					}
				}
				c.writeSessionRecord(name, s, task)
			}
		}
		return refuse(name+" runs on an older hug that cannot restart itself",
			"end it at the end of a turn with /quit in its window, then: hug team run "+name+" (it resumes this conversation)")
	}
	already, err := piginbox.LeaveResume(c.ResumePath(), c.MarkerPath(), name, c.now())
	if err != nil {
		return refuse("cannot leave the restart marker: "+err.Error(), "chmod u+w "+filepath.Dir(c.ResumePath()))
	}
	if already {
		fmt.Fprintf(c.Out, "%s is already restarting: a restart is on its way, nothing changed\n", name)
		return nil
	}
	fmt.Fprintf(c.Out, "%s restarts after this turn; hug team run %s opens it\n", name, name)
	return nil
}

// sessionProject reads the folder a pig session log was made in: the cwd of
// its first line.
func sessionCwd(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	line, err := bufio.NewReaderSize(f, 1<<20).ReadBytes('\n')
	if err != nil && len(line) == 0 {
		return "", err
	}
	var h struct {
		Cwd string `json:"cwd"`
	}
	if json.Unmarshal(line, &h) != nil {
		return "", errors.New("its first line is not a pig session header")
	}
	return h.Cwd, nil
}

func (c Config) inProject(cwd string) bool {
	if c.Board == "" || cwd == "" {
		return false
	}
	root, d := canonicalPath(filepath.Dir(c.Board)), canonicalPath(cwd)
	if d == root || strings.HasPrefix(d, root+string(filepath.Separator)) {
		return true
	}
	return boardOf(cwd) == c.Board
}

// checkSession says why the pig session log path may not be resumed by this
// run, "" when it may: readable, of this project, and held by no live run.
func (c Config) checkSession(path string) error {
	cwd, err := sessionCwd(path)
	if err != nil {
		return refuse("session "+path+" cannot be read ("+err.Error()+")", "hug team run "+c.Name+" --new (starts fresh), or name a session log of this project")
	}
	if !c.inProject(cwd) {
		return refuse("session "+path+" belongs to "+cwd+", not to this project", "hug team run "+c.Name+" --new (starts fresh), or name a session log of this project")
	}
	for _, m := range c.liveMembers() {
		if m.Name == c.Name {
			continue
		}
		if r, ok := c.readSessionRecord(m.Name); ok && r.Path == path {
			return refuse("session "+path+" is in use by "+m.Name, "hug team stop "+m.Name+", or start fresh: hug team run "+c.Name+" --new")
		}
	}
	return nil
}

const resumedMsg = "hug team run: you were started again on your own session log; continue where you were."

// startSession decides, before the first pig, whether this run resumes a
// session (--session FILE, or the last one of a named member) and sets
// c.Resume for Fork. The foreman always resumes; a member resumes while its
// last session's task is still its own and not finished.
func (c *Config) startSession(role string, given bool) error {
	if c.Session != "" {
		if err := c.checkSession(c.Session); err != nil {
			return err
		}
		c.Resume, c.ResumeMsg = c.Session, resumedMsg
		fmt.Fprintf(c.Out, "hug team run: %s resumes the session %s\n", c.Name, c.Session)
		return nil
	}
	if c.New || !given || c.carried != nil {
		return nil
	}
	rec, ok := c.readSessionRecord(c.Name)
	if !ok {
		return nil
	}
	if _, err := os.Stat(rec.Path); err != nil {
		return nil
	}
	if c.checkSession(rec.Path) != nil {
		return nil
	}
	fresh := func(why string) {
		fmt.Fprintf(c.Out, "hug team run: %s: starting fresh from the base (%s)\n  to go on in the old conversation: hug team run %s --session %s\n", c.Name, why, c.Name, rec.Path)
	}
	if role != Foreman {
		var rows []byte
		if DoingRows != nil {
			rows, _ = DoingRows(c.Name, c.Cwd)
		}
		switch {
		case rec.Task == "" || !hasDoing(rows, rec.Task):
			if rec.Task != "" {
				fresh("its last session's task " + rec.Task + " is finished")
			} else {
				fresh("its last session was on no task")
			}
			return nil
		case c.Task != "" && c.Task != rec.Task:
			fresh("you asked for task " + c.Task + ", its last session is on " + rec.Task)
			return nil
		}
	}
	c.Resume, c.ResumeMsg = rec.Path, resumedMsg
	fmt.Fprintf(c.Out, "hug team run: resuming %s's last session %s (--new starts fresh)\n", c.Name, rec.Path)
	return nil
}
