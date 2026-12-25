package msg

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"sync/atomic"

	"github.com/veridit/hug/internal/gitbin"
)

// Post offices (btk63z, Jørgen 2026-12-04 19:48Z): one at each level,
// each local git, never pushed. A message is filed at the narrowest one
// both ends share.
//
//	repo:   branch hug/messages in the repository's own git (common dir)
//	client: a bare git repository <client root>/.muninn/messages
//	global: a bare git repository $HOME/.hug/messages
//
// Everything is written with git plumbing (a blob, a tree from the
// branch's tree plus the new files, a commit, update-ref against the old
// value): no working tree to dirty, no checkout, no index in the
// repository. Nothing here pushes, and hug sync pushes only hug/tasks.

// Branch is the post office branch at every level.
const Branch = "hug/messages"

const ref = "refs/heads/" + Branch

// Level names a post office level.
type Level string

const (
	Repo   Level = "repo"
	Client Level = "client"
	Global Level = "global"
)

// Office is one post office: its level and git dir.
type Office struct {
	Level  Level
	GitDir string
}

// ensure creates a client or global office (a bare repository) on first
// use; a repo office is the repository's own git and always exists.
func (o Office) ensure() error {
	if o.Level == Repo {
		return nil
	}
	if _, err := os.Stat(filepath.Join(o.GitDir, "HEAD")); err == nil {
		return nil
	}
	if err := os.MkdirAll(o.GitDir, 0o700); err != nil {
		return err
	}
	_, err := o.git(nil, "init", "-q", "--bare", "--initial-branch="+Branch)
	if err == nil {
		// Local only: an office never gets a remote, and nothing runs in it.
		o.git(nil, "config", "maintenance.auto", "false")
		o.git(nil, "config", "gc.auto", "0")
	}
	return err
}

func (o Office) git(stdin []byte, args ...string) (string, error) {
	return gitDir(o.GitDir, stdin, nil, args...)
}

// gitTrace, when set (tests), sees the arguments of every git command the
// post offices run.
var gitTrace atomic.Pointer[func(args []string)]

// gitDir runs git with --git-dir gitdir.
func gitDir(gitdir string, stdin []byte, env []string, args ...string) (string, error) {
	if f := gitTrace.Load(); f != nil {
		(*f)(args)
	}
	c := exec.Command(gitbin.Path(), append([]string{"--git-dir=" + gitdir}, args...)...)
	c.Env = append(os.Environ(), "GIT_TERMINAL_PROMPT=0")
	c.Env = append(c.Env, env...)
	if stdin != nil {
		c.Stdin = bytes.NewReader(stdin)
	}
	var out, errb bytes.Buffer
	c.Stdout, c.Stderr = &out, &errb
	if err := c.Run(); err != nil {
		return "", fmt.Errorf("git %s in %s: %v: %s", strings.Join(args, " "), gitdir, err, strings.TrimSpace(errb.String()))
	}
	return strings.TrimSpace(out.String()), nil
}

// head is the branch's commit, "" when the office has no message yet.
func (o Office) head() string {
	out, err := o.git(nil, "rev-parse", "--verify", "--quiet", ref+"^{commit}")
	if err != nil {
		return ""
	}
	return out
}

// add commits files (path -> content) in one commit with message subject,
// on top of the branch. A file already there is never replaced: add
// refuses (messages and receipts are never edited). Retried when another
// writer moved the branch meanwhile.
func (o Office) add(subject string, files map[string][]byte) error {
	if err := o.ensure(); err != nil {
		return err
	}
	paths := make([]string, 0, len(files))
	for p := range files {
		paths = append(paths, p)
	}
	sort.Strings(paths)
	blobs := map[string]string{}
	for _, p := range paths {
		h, err := o.git(files[p], "hash-object", "-w", "--stdin")
		if err != nil {
			return err
		}
		blobs[p] = h
	}
	for attempt := 0; attempt < 20; attempt++ {
		parent := o.head()
		idx, err := os.CreateTemp("", "hug-msg-index-")
		if err != nil {
			return err
		}
		idx.Close()
		os.Remove(idx.Name())
		env := []string{"GIT_INDEX_FILE=" + idx.Name()}
		run := func(stdin []byte, args ...string) (string, error) { return gitDir(o.GitDir, stdin, env, args...) }
		if parent != "" {
			if _, err := run(nil, "read-tree", parent); err != nil {
				os.Remove(idx.Name())
				return err
			}
			for _, p := range paths {
				if _, err := run(nil, "cat-file", "-e", parent+":"+p); err == nil {
					os.Remove(idx.Name())
					return fmt.Errorf("%s is already in the %s post office: a message or receipt is never rewritten", p, o.Level)
				}
			}
		}
		var info bytes.Buffer
		for _, p := range paths {
			fmt.Fprintf(&info, "100644 %s\t%s\n", blobs[p], p)
		}
		if _, err := run(info.Bytes(), "update-index", "--add", "--index-info"); err != nil {
			os.Remove(idx.Name())
			return err
		}
		tree, err := run(nil, "write-tree")
		os.Remove(idx.Name())
		if err != nil {
			return err
		}
		args := []string{"-c", "user.name=hug", "-c", "user.email=hug@localhost", "commit-tree", tree, "-m", subject}
		if parent != "" {
			args = append(args, "-p", parent)
		}
		commit, err := o.git(nil, args...)
		if err != nil {
			return err
		}
		old := parent
		if old == "" {
			old = strings.Repeat("0", len(commit))
		}
		if _, err := o.git(nil, "update-ref", ref, commit, old); err == nil {
			return nil
		}
	}
	return errors.New("the " + string(o.Level) + " post office kept changing under this send; nothing was filed")
}

// list is every file under dir/ on the branch ("" when none).
func (o Office) list(dir string) []string {
	h := o.head()
	if h == "" {
		return nil
	}
	out, err := o.git(nil, "ls-tree", "-r", "--name-only", h, "--", dir+"/")
	if err != nil || out == "" {
		return nil
	}
	return strings.Split(out, "\n")
}

// read is one file on the branch.
func (o Office) read(path string) ([]byte, error) {
	h := o.head()
	if h == "" {
		return nil, os.ErrNotExist
	}
	out, err := o.git(nil, "cat-file", "blob", h+":"+path)
	if err != nil {
		return nil, os.ErrNotExist
	}
	return []byte(out), nil
}

// readAll is every file under dir/ on the branch with its content, in
// one git call.
func (o Office) readAll(dir string) map[string][]byte {
	return o.readPaths(o.list(dir))
}

// readPaths is the named files of the branch with their content, in one
// git call (none: no call).
func (o Office) readPaths(paths []string) map[string][]byte {
	if len(paths) == 0 {
		return nil
	}
	h := o.head()
	var in bytes.Buffer
	for _, p := range paths {
		fmt.Fprintf(&in, "%s:%s\n", h, p)
	}
	if f := gitTrace.Load(); f != nil {
		(*f)([]string{"cat-file", "--batch"})
	}
	c := exec.Command(gitbin.Path(), "--git-dir="+o.GitDir, "cat-file", "--batch")
	c.Stdin = &in
	out, err := c.Output()
	if err != nil {
		return nil
	}
	files := map[string][]byte{}
	for _, p := range paths {
		nl := bytes.IndexByte(out, '\n')
		if nl < 0 {
			break
		}
		var sha, typ string
		var size int
		if _, err := fmt.Sscanf(string(out[:nl]), "%s %s %d", &sha, &typ, &size); err != nil || nl+1+size > len(out) {
			break
		}
		files[p] = out[nl+1 : nl+1+size]
		out = out[nl+1+size:]
		if len(out) > 0 && out[0] == '\n' {
			out = out[1:]
		}
	}
	return files
}
