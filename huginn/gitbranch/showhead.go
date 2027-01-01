package gitbranch

import (
	"os/exec"

	"github.com/veridit/hug/internal/gitbin"
)

// ShowHead is the bytes of path (relative to the tasks folder) in the last
// commit, exactly; ok is false when that commit has no such file (m31gkd:
// an editor that closes merges what it opened with what others committed
// meanwhile).
func (r *Repository) ShowHead(path string) (b []byte, ok bool, err error) {
	if _, e := r.git("rev-parse", "-q", "--verify", "HEAD"); e != nil {
		return nil, false, nil // no commit yet
	}
	if _, e := r.git("cat-file", "-e", "HEAD:"+path); e != nil {
		return nil, false, nil
	}
	out, e := exec.Command(gitbin.Path(), "-C", r.Dir, "cat-file", "blob", "HEAD:"+path).Output()
	if e != nil {
		return nil, false, &Error{Op: "cat-file blob HEAD:" + path, Detail: e.Error(), Fix: "git -C " + quote(r.Dir) + " cat-file -t HEAD"}
	}
	return out, true, nil
}
