package importer

import (
	"bytes"
	"errors"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/veridit/hug/huginn/internal/task"
)

// FilesVersion names the rules ImportFiles counts by; hug setup keys its
// remembered dry run on it. 2: a file already in its task's folder at any
// depth is in place, other bytes are a conflict (h8ymea). 3: copied text
// files' citations are rewritten too (a7gwcr).
const FilesVersion = 3

// FilesReport reports an import of per-task file folders.
type FilesReport struct {
	Copied    int      `json:"copied"`
	Unchanged int      `json:"unchanged"`
	Refused   []string `json:"refused,omitempty"`   // not text, or over the limit
	Unmatched []string `json:"unmatched,omitempty"` // folder names that are no task
	Citations int      `json:"citations_rewritten"`
	// Conflicts are files whose path ending the task's folder already
	// holds with other bytes: reported, never overwritten (h8ymea).
	Conflicts []string `json:"conflicts,omitempty"`
	// CitationsLeft are citations left as written: their file has no copy
	// in the task's folder (never in DIR, refused, or a conflict).
	CitationsLeft int `json:"citations_left,omitempty"`
	// FilesRewritten are copied text files whose citations were rewritten
	// (a7gwcr); their citations are counted in Citations and CitationsLeft.
	FilesRewritten int  `json:"files_rewritten,omitempty"`
	DryRun         bool `json:"dry_run,omitempty"`
}

// ImportFiles copies a folder of per-task folders into the tasks' own file
// folders: DIR/<task>/<path> becomes the task's <path>, where <task> is an
// id, prefix or alias (TASK-1966). Citations written as CITE/<task>/<path>
// (cite is DIR as tasks write it, e.g. ".backlog/evidence") become
// file:<path> in that task and task:<task>/<path> in others, in task files
// and in every copied text file (a7gwcr), whose own task is the one whose
// folder holds it. Images are copied byte-exact. Any repo's layout works;
// nothing here is specific to Backlog.md. Re-running changes nothing.
//
// A file is in place (h8ymea) when the task's folder already holds a file
// with the same bytes whose path is <path> or ends in /<path>, at any
// depth: an earlier attach may have put it under a folder of its own
// choosing (seid-lang: <task>/backlog-evidence/TASK-N/<path>). It is not
// copied again, and its citations are rewritten to where it is. With
// --cite, a text file is also in place when its bytes differ only where
// one has a citation or link and the other a citation or link (an earlier
// run rewrote it): old citations left in it are rewritten, links are kept.
// The same ending with other bytes is a conflict: reported, never
// overwritten. A citation is rewritten only to a file that is there after
// the run.
func ImportFiles(dir, cite string, dst *task.Store, dryRun bool) (FilesReport, error) {
	r := FilesReport{DryRun: dryRun}
	ts, err := dst.Tasks()
	if err != nil {
		return r, err
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return r, err
	}
	var c *citer
	if cite != "" {
		c = newCiter(cite)
	}
	// placed[task id][path in DIR/<task>/] is where that file is in the
	// task's folder after the run (slash separated, relative to the folder).
	placed := map[string]map[string]string{}
	held := map[string]*folderIndex{}
	// The citations in a copied file depend on where every file lands, so
	// nothing is written until all are placed.
	type copied struct {
		owner      task.Task
		target, at string
		b          []byte
		text, copy bool // text: rewrite its citations; copy: not yet there
	}
	var files []copied
	for _, ent := range entries {
		if !ent.IsDir() {
			continue
		}
		t, e := task.Resolve(ts, ent.Name())
		if e != nil {
			r.Unmatched = append(r.Unmatched, ent.Name())
			continue
		}
		folder := filepath.Join(dst.Root, filepath.FromSlash(task.FolderOf(t)))
		idx := held[t.ID]
		if idx == nil {
			if idx, err = indexFolder(folder); err != nil {
				return r, err
			}
			held[t.ID] = idx
			placed[t.ID] = map[string]string{}
		}
		base := filepath.Join(dir, ent.Name())
		err = filepath.WalkDir(base, func(p string, d os.DirEntry, err error) error {
			if err != nil || d.IsDir() || d.Type()&os.ModeSymlink != 0 {
				return err
			}
			rel, _ := filepath.Rel(base, p)
			rel = filepath.ToSlash(rel)
			b, err := os.ReadFile(p)
			if err != nil {
				return err
			}
			if task.CheckText(rel, b) != nil {
				r.Refused = append(r.Refused, ent.Name()+"/"+rel)
				return nil
			}
			// Text is what attach takes as text: valid UTF-8, no NUL, and no
			// image signature (CheckText passes PNG, JPEG and GIF too).
			text := c != nil && task.ImageKind(b) == ""
			same := bytes.Equal
			if text {
				same = c.sameModuloLinks
			}
			at, other, err := idx.find(rel, b, same)
			if err != nil {
				return err
			}
			switch {
			case at != "":
				r.Unchanged++
				placed[t.ID][rel] = at
				// A file this run copies (two folders naming one task) is
				// rewritten as that copy.
				if _, copying := idx.pending[at]; text && !copying {
					files = append(files, copied{owner: t, target: filepath.Join(folder, filepath.FromSlash(at)), text: true})
				}
				return nil
			case other != "":
				r.Conflicts = append(r.Conflicts, ent.Name()+"/"+rel+": task "+t.ID+" holds "+other+" with other bytes (hug task show "+t.ID+" --file "+other+")")
				return nil
			}
			r.Copied++
			placed[t.ID][rel] = rel
			idx.copy(rel, b)
			files = append(files, copied{owner: t, target: filepath.Join(folder, filepath.FromSlash(rel)), b: b, text: text, copy: true})
			return nil
		})
		if err != nil {
			return r, err
		}
	}
	sort.Strings(r.Unmatched)
	sort.Strings(r.Conflicts)
	// rewrite turns the citations in b, a file of task self, into links.
	rewrite := func(b []byte, self string) ([]byte, int) {
		n := 0
		out := c.replace(b, func(folder, cited string, m []byte) []byte {
			owner, e := task.Resolve(ts, folder)
			if e != nil {
				r.CitationsLeft++
				return m // a folder that is no task: leave the citation for lint
			}
			at, ok := placedAt(placed[owner.ID], cited)
			if !ok {
				r.CitationsLeft++
				return m // no copy to point at: a file: link would be missing
			}
			n++
			if owner.ID == self {
				return []byte("file:" + at)
			}
			return []byte("task:" + folder + "/" + at)
		})
		r.Citations += n
		return out, n
	}
	for _, f := range files {
		b := f.b
		if !f.copy {
			if b, err = os.ReadFile(f.target); err != nil {
				return r, err
			}
		}
		n := 0
		if f.text {
			b, n = rewrite(b, f.owner.ID)
			if n > 0 {
				r.FilesRewritten++
			}
		}
		if dryRun || (!f.copy && n == 0) {
			continue
		}
		if e := task.AtomicWrite(f.target, b); e != nil {
			return r, e
		}
	}
	if c == nil {
		return r, nil
	}
	for _, t := range ts {
		p := filepath.Join(dst.Root, filepath.FromSlash(t.Path))
		b, e := os.ReadFile(p)
		if e != nil || !c.ref.Match(b) {
			continue
		}
		out, n := rewrite(b, t.ID)
		if n == 0 || dryRun {
			continue
		}
		if e := task.AtomicWrite(p, out); e != nil {
			return r, e
		}
	}
	return r, nil
}

// citer finds citations of CITE/<task>/<path> (or ./CITE/...). A match
// right after a path character is part of another path (/home/x/CITE/...,
// $ROOT/CITE/...) or of a link written earlier (file:CITE/... when a task
// keeps its files under a folder named like CITE), so it is no citation.
type citer struct {
	ref *regexp.Regexp
}

// linkRef is a file: or task: link as rewrite writes one.
var linkRef = regexp.MustCompile(`(?:file|task):[A-Za-z0-9_.+,=@/-]*[A-Za-z0-9_+=@/-]`)

func newCiter(cite string) *citer {
	return &citer{regexp.MustCompile(`(?:\./)?` + regexp.QuoteMeta(filepath.ToSlash(filepath.Clean(cite))) + `/([A-Za-z0-9.@_-]+)/([A-Za-z0-9_.+,=@/-]*[A-Za-z0-9_+=@/-])`)}
}

// inPath says whether b[i] is a character a path or link runs on through.
func inPath(b []byte, i int) bool {
	if i < 0 {
		return false
	}
	ch := b[i]
	return ch >= 'a' && ch <= 'z' || ch >= 'A' && ch <= 'Z' || ch >= '0' && ch <= '9' || strings.IndexByte("_-./~$}:@", ch) >= 0
}

// replace returns b with each citation m replaced by to(task folder, cited
// path, m).
func (c *citer) replace(b []byte, to func(folder, cited string, m []byte) []byte) []byte {
	var out []byte
	last := 0
	for _, m := range c.ref.FindAllSubmatchIndex(b, -1) {
		if inPath(b, m[0]-1) {
			continue
		}
		out = append(out, b[last:m[0]]...)
		out = append(out, to(string(b[m[2]:m[3]]), string(b[m[4]:m[5]]), b[m[0]:m[1]])...)
		last = m[1]
	}
	if out == nil {
		return b
	}
	return append(out, b[last:]...)
}

// sameModuloLinks says whether a and b are the same text where every
// citation and every file:/task: link counts as one and the same word.
func (c *citer) sameModuloLinks(a, b []byte) bool {
	if bytes.Equal(a, b) {
		return true
	}
	norm := func(x []byte) []byte {
		x = c.replace(x, func(string, string, []byte) []byte { return []byte{0} })
		return linkRef.ReplaceAll(x, []byte{0})
	}
	return bytes.Equal(norm(a), norm(b))
}

// placedAt is where a cited path is in its task's folder: a file's own
// place, or for a folder (cited with or without its trailing slash) the
// one folder all its files sit under. ok is false when a file has no copy
// or a folder's files are not all under one folder.
func placedAt(placed map[string]string, cited string) (string, bool) {
	if at, ok := placed[cited]; ok {
		return at, true
	}
	dir := strings.TrimSuffix(cited, "/") + "/"
	prefix, found := "", false
	for rel, at := range placed {
		if !strings.HasPrefix(rel, dir) {
			continue
		}
		p := strings.TrimSuffix(at, rel)
		if found && p != prefix {
			return "", false
		}
		prefix, found = p, true
	}
	if !found {
		return "", false
	}
	return prefix + cited, true
}

// folderIndex lists the files in one task's folder, at any depth, by
// base name.
type folderIndex struct {
	root   string
	byBase map[string][]string // base name: slash paths relative to root
	// pending are files this run copies, by path, before they are written.
	pending map[string][]byte
}

func indexFolder(root string) (*folderIndex, error) {
	idx := &folderIndex{root: root, byBase: map[string][]string{}}
	err := filepath.WalkDir(root, func(p string, d os.DirEntry, err error) error {
		if err != nil {
			if p == root && errors.Is(err, fs.ErrNotExist) {
				return filepath.SkipDir
			}
			return err
		}
		if d.IsDir() || d.Type()&os.ModeSymlink != 0 {
			return nil
		}
		rel, _ := filepath.Rel(root, p)
		idx.add(filepath.ToSlash(rel))
		return nil
	})
	return idx, err
}

// copy lists rel with the bytes this run will write there.
func (x *folderIndex) copy(rel string, b []byte) {
	if x.pending == nil {
		x.pending = map[string][]byte{}
	}
	x.pending[rel] = b
	x.add(rel)
}

func (x *folderIndex) add(rel string) {
	base := path.Base(rel)
	for _, have := range x.byBase[base] {
		if have == rel {
			return
		}
	}
	x.byBase[base] = append(x.byBase[base], rel)
}

// find looks for rel in the folder: at is a file with these bytes whose
// path is rel or ends in /rel (whole path parts); else at is such a file
// the same by same (a copy rewritten earlier); else other is the best such
// file with other bytes, a conflict. Best is the shortest path (rel itself
// first), then the first by name.
func (x *folderIndex) find(rel string, b []byte, same func(a, b []byte) bool) (at, other string, err error) {
	var cands []string
	for _, have := range x.byBase[path.Base(rel)] {
		if have == rel || strings.HasSuffix(have, "/"+rel) {
			cands = append(cands, have)
		}
	}
	// rel itself is shorter than any path ending in /rel, so it comes first.
	sort.Slice(cands, func(i, j int) bool {
		if len(cands[i]) != len(cands[j]) {
			return len(cands[i]) < len(cands[j])
		}
		return cands[i] < cands[j]
	})
	held := make([][]byte, len(cands))
	for i, c := range cands {
		old, ok := x.pending[c]
		if !ok {
			var e error
			if old, e = os.ReadFile(filepath.Join(x.root, filepath.FromSlash(c))); e != nil {
				return "", "", e
			}
		}
		if bytes.Equal(old, b) {
			return c, "", nil
		}
		held[i] = old
	}
	for i, c := range cands {
		if same(held[i], b) {
			return c, "", nil
		}
	}
	if len(cands) > 0 {
		other = cands[0]
	}
	return "", other, nil
}
