// Package daemon watches sources and reindexes incrementally on change.
package daemon

import (
	"context"
	"log"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/veridit/hug/internal/fsnotify"

	"github.com/veridit/hug/muninn/internal/app"
	"github.com/veridit/hug/muninn/internal/index"
	"github.com/veridit/hug/muninn/internal/project"
)

// nativeDir is the folder the native store changes in: memories.json's, or in
// files mode (NativePath empty) the folder of the memory files, where the
// journal .changes is appended. It is created when missing.
func nativeDir(o index.Options) string {
	dir := o.FilesRoot
	if dir == "" {
		dir = filepath.Dir(o.NativePath)
	}
	os.MkdirAll(dir, 0o700)
	return dir
}

// Watch reindexes (debounced) whenever a watched source changes. Directories
// are watched, not files, because harnesses replace files atomically.
func Watch(ctx context.Context, a *app.App, mu *sync.Mutex, logf func(string, ...any)) error {
	w, err := fsnotify.NewWatcher()
	if err != nil {
		return err
	}
	defer w.Close()
	o := a.IndexOptions()
	dirs := map[string]bool{}
	add := func(p string) {
		if fi, err := os.Stat(p); err == nil {
			if !fi.IsDir() {
				p = filepath.Dir(p)
			}
			if !dirs[p] {
				dirs[p] = true
				if err := w.Add(p); err != nil {
					logf("watch %s: %v", p, err)
				}
			}
		}
	}
	for _, j := range o.Jcode {
		add(j.Dir)
		add(filepath.Join(j.Dir, "projects"))
	}
	add(nativeDir(o))
	for _, f := range index.MarkdownFiles(o.NotesRoots) {
		add(f)
	}
	logf("watching %d directories", len(dirs))

	run := func() {
		mu.Lock()
		defer mu.Unlock()
		st, err := a.Reindex(ctx)
		if err != nil {
			logf("reindex: %v", err)
			return
		}
		if st.Added+st.Changed+st.Removed > 0 {
			logf("reindex: %s", st)
		}
		if err := a.RebuildLegacyFolders(ctx); err != nil {
			logf("legacy folder cache: %v", err)
		}
	}
	run()
	var timer *time.Timer
	maintenance := time.NewTicker(5 * time.Minute)
	defer maintenance.Stop()
	for {
		select {
		case <-ctx.Done():
			return nil
		case <-maintenance.C:
			run()
			dreamWhenQuiet(ctx, a, mu, logf)
		case ev, ok := <-w.Events:
			if !ok {
				return nil
			}
			if filepath.Base(ev.Name) == project.LegacyCacheFile || strings.HasPrefix(filepath.Base(ev.Name), ".legacy-folders-") {
				continue
			}
			if filepath.Ext(ev.Name) != ".json" && filepath.Ext(ev.Name) != ".md" {
				continue
			}
			if timer != nil {
				timer.Stop()
			}
			timer = time.AfterFunc(500*time.Millisecond, run)
		case err, ok := <-w.Errors:
			if !ok {
				return nil
			}
			logf("watcher: %v", err)
		}
	}
}

// StdLog adapts log.Printf.
func StdLog(format string, args ...any) { log.Printf(format, args...) }
