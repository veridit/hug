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
// depth is in place, other bytes are a conflict (h8ymea).
const FilesVersion = 2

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
// file:<path> in that task and task:<task>/<path> in others. Any repo's
// layout works; nothing here is specific to Backlog.md. Re-running changes
// nothing.
//
// A file is in place (h8ymea) when the task's folder already holds a file
// with the same bytes whose path is <path> or ends in /<path>, at any
// depth: an earlier attach may have put it under a folder of its own
// choosing (seid-lang: <task>/backlog-evidence/TASK-N/<path>). It is not
// copied again, and its citations are rewritten to where it is. The same
// ending with other bytes is a conflict: reported, never overwritten. A
// citation is rewritten only to a file that is there after the run.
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
	// placed[task id][path in DIR/<task>/] is where that file is in the
	// task's folder after the run (slash separated, relative to the folder).
	placed := map[string]map[string]string{}
	held := map[string]*folderIndex{}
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
			at, other, err := idx.find(rel, b)
			if err != nil {
				return err
			}
			switch {
			case at != "":
				r.Unchanged++
				placed[t.ID][rel] = at
				return nil
			case other != "":
				r.Conflicts = append(r.Conflicts, ent.Name()+"/"+rel+": task "+t.ID+" holds "+other+" with other bytes (hug task show "+t.ID+" --file "+other+")")
				return nil
			}
			r.Copied++
			placed[t.ID][rel] = rel
			if dryRun {
				return nil
			}
			target := filepath.Join(folder, filepath.FromSlash(rel))
			if e := os.MkdirAll(filepath.Dir(target), 0o755); e != nil {
				return e
			}
			idx.add(rel)
			return task.AtomicWrite(target, b)
		})
		if err != nil {
			return r, err
		}
	}
	sort.Strings(r.Unmatched)
	sort.Strings(r.Conflicts)
	if cite == "" {
		return r, nil
	}
	ref := regexp.MustCompile(regexp.QuoteMeta(filepath.ToSlash(filepath.Clean(cite))) + `/([A-Za-z0-9.@_-]+)/([A-Za-z0-9_.+,=@/-]*[A-Za-z0-9_+=@/-])`)
	for _, t := range ts {
		p := filepath.Join(dst.Root, filepath.FromSlash(t.Path))
		b, e := os.ReadFile(p)
		if e != nil || !ref.Match(b) {
			continue
		}
		n := 0
		out := ref.ReplaceAllFunc(b, func(m []byte) []byte {
			sub := ref.FindSubmatch(m)
			owner, e := task.Resolve(ts, string(sub[1]))
			if e != nil {
				r.CitationsLeft++
				return m // a folder that is no task: leave the citation for lint
			}
			at, ok := placedAt(placed[owner.ID], string(sub[2]))
			if !ok {
				r.CitationsLeft++
				return m // no copy to point at: a file: link would be missing
			}
			n++
			if owner.ID == t.ID {
				return []byte("file:" + at)
			}
			return []byte("task:" + string(sub[1]) + "/" + at)
		})
		if n == 0 {
			continue
		}
		r.Citations += n
		if !dryRun {
			if e := task.AtomicWrite(p, out); e != nil {
				return r, e
			}
		}
	}
	return r, nil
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
// path is rel or ends in /rel (whole path parts); else other is the best
// such file with other bytes, a conflict. Best is the shortest path (rel
// itself first), then the first by name.
func (x *folderIndex) find(rel string, b []byte) (at, other string, err error) {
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
	for _, c := range cands {
		old, e := os.ReadFile(filepath.Join(x.root, filepath.FromSlash(c)))
		if e != nil {
			return "", "", e
		}
		if bytes.Equal(old, b) {
			return c, "", nil
		}
	}
	if len(cands) > 0 {
		other = cands[0]
	}
	return "", other, nil
}
