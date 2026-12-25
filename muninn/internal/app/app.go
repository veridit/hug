// Package app wires configuration, storage, embedding, indexing and recall.
package app

import (
	"context"
	"errors"
	"fmt"
	"github.com/veridit/hug/internal/env"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/veridit/hug/muninn/internal/config"
	"github.com/veridit/hug/muninn/internal/embed"
	"github.com/veridit/hug/muninn/internal/harness"
	"github.com/veridit/hug/muninn/internal/index"
	"github.com/veridit/hug/muninn/internal/ingest"
	"github.com/veridit/hug/muninn/internal/recall"
	"github.com/veridit/hug/muninn/internal/search"
	"github.com/veridit/hug/muninn/internal/store"
)

// App is an opened muninn instance.
type App struct {
	sourceMu    sync.Mutex
	sourceRoots map[string]sourceBoundary
	Cfg         config.Config
	DB          *store.DB
	Embedder    embed.Embedder // nil = keyword-only
	EmbedNote   string         // which embedder was chosen and why
	Indexer     *index.Indexer
	Searcher    *search.Searcher
	Recall      *recall.Engine
}

// NativePath is muninn's own memory file.
func NativePath() string { return filepath.Join(config.DataDir(), "memories.json") }

// Open loads config, opens the database and probes Ollama.
func Open(ctx context.Context) (*App, error) {
	cfg, err := config.Load()
	if err != nil {
		return nil, err
	}
	db, err := store.Open(config.DBPath())
	if err != nil {
		return nil, err
	}
	a := &App{Cfg: cfg, DB: db}
	a.Embedder, a.EmbedNote = pickEmbedder(ctx, cfg)
	a.Indexer = &index.Indexer{DB: db, Embedder: a.Embedder}
	a.Searcher = &search.Searcher{DB: db, Embedder: a.Embedder}
	minSem, minFull := cfg.RecallMinSemantic, cfg.RecallMinSemanticFull
	if a.Embedder != nil && a.Embedder.Model() == embed.Builtin.Name {
		minSem, minFull = cfg.BuiltinMinSemantic, cfg.BuiltinMinSemanticFull
	}
	a.Recall = &recall.Engine{DB: db, Searcher: a.Searcher, Options: a.RecallOptions(),
		RelativeFloor: cfg.RelativeFloor, MinSemantic: minSem, MinSemanticFull: minFull, SkipRecordsAbove: cfg.SkipRecordsAbove}
	return a, nil
}

// PickEmbedder is pickEmbedder, for a hook that opened the store without
// one and needs it only sometimes (tool-call recall, n7jbmx).
func PickEmbedder(ctx context.Context, cfg config.Config) (embed.Embedder, string) {
	return pickEmbedder(ctx, cfg)
}

// pickEmbedder resolves cfg.Embedder. For the built-in model it prefers a
// running `hug mem serve` (model already loaded) over loading it in-process.
func pickEmbedder(ctx context.Context, cfg config.Config) (embed.Embedder, string) {
	if env.Get(env.NoEmbed) != "" || cfg.Embedder == "none" {
		return nil, "keyword-only (embedder disabled)"
	}
	ollama := func() embed.Embedder {
		o := embed.NewOllama(cfg.OllamaURL, cfg.EmbedModel, time.Duration(cfg.EmbedDelayMS)*time.Millisecond)
		if o.Available(ctx) {
			return o
		}
		return nil
	}
	builtin := func() (embed.Embedder, string) {
		if env.Get(env.Serve) == "" {
			if r := embed.DialRemote(ctx, cfg.ListenAddr, embed.Builtin.Name); r != nil {
				return r, "built-in model via hug mem serve"
			}
		}
		l, err := embed.NewLocal(config.DataDir())
		if err != nil {
			return nil, err.Error()
		}
		return l, "built-in model (in-process)"
	}
	switch cfg.Embedder {
	case "ollama":
		if o := ollama(); o != nil {
			return o, "ollama " + cfg.EmbedModel
		}
		return nil, "keyword-only (Ollama not reachable at " + cfg.OllamaURL + ")"
	case "builtin":
		return builtin()
	default: // auto
		if o := ollama(); o != nil {
			return o, "ollama " + cfg.EmbedModel
		}
		if e, note := builtin(); e != nil {
			return e, note
		}
		return nil, "keyword-only (no Ollama, built-in model not downloaded: run `hug mem model download`)"
	}
}

// Close releases the database.
func (a *App) Close() error { return a.DB.Close() }

// Preview is an App with the config but no database or embedder: enough to
// name a binding and its places (Bound works on it) before Open, which can
// wait on a locked database, returns (hug mcp's initialize, vrx1ja).
func Preview() (*App, error) {
	cfg, err := config.Load()
	if err != nil {
		return nil, err
	}
	return &App{Cfg: cfg}, nil
}

// JcodeInstances lists the jcode installations muninn indexes and hooks.
func (a *App) JcodeInstances() []harness.JcodeInstance {
	home, _ := os.UserHomeDir()
	extra := append([]string(nil), a.Cfg.JcodeHomes...)
	if d := a.Cfg.JcodeMemoryDir; d != "" { // legacy single-dir setting
		if fi, err := os.Stat(d); err == nil && fi.IsDir() {
			extra = append(extra, filepath.Dir(d))
		}
	}
	if (a.Cfg.JcodeDiscover != nil && !*a.Cfg.JcodeDiscover) || config.Home() != "" {
		// Explicit opt-out, or an isolated HUG_HOME (tests, throwaway
		// homes): never pick up the user's real jcode installations.
		var out []harness.JcodeInstance
		for _, h := range extra {
			if fi, err := os.Stat(h); err == nil && fi.IsDir() {
				out = append(out, harness.InstanceForHome(nil, h))
			}
		}
		return out
	}
	return harness.DiscoverJcode(home, extra)
}

// IndexOptions returns the configured sources.
func (a *App) IndexOptions() index.Options {
	o := index.Options{NativePath: NativePath(), NotesRoots: a.Cfg.NotesRoots}
	// A process that stays open follows the store across a switch: the pool moves
	// to the generation the marker now names, then the mode is read once.
	_ = a.DB.Refresh()
	files := filesMode() // the one reading of the mode: sources, and the check below
	if files {
		o.NativePath, o.FilesRoot = "", filesStore().Root
	}
	// The pool's generation now, not a copy: the pass stops (ErrModeChanged, and
	// reindex runs it once more with new options) if the marker or the pool leaves
	// the mode these options were made for.
	o.Mode = func() error {
		if filesMode() != files || strings.HasPrefix(a.DB.Generation(), "files.") != files {
			return index.ErrModeChanged
		}
		return nil
	}
	for _, i := range a.JcodeInstances() {
		o.Jcode = append(o.Jcode, index.JcodeSource{Dir: filepath.Join(i.Home, "memory"), Prefix: i.Scope()})
	}
	return o
}

// Reindex runs one incremental pass as short write steps (index.Indexer.Run,
// t0qap9): each step takes the write turn for its writes only, and the
// embedder runs holding no lock, so a remember, forget or capture waits
// seconds, not a pass. A NoWait (hook) pass skips instead of queueing.
// Called with ctx carrying the turn (a write flow indexing what it wrote),
// it embeds nothing under the turn: the turn's release does that
// (WriteTurn). Lock order: index pass lock, write turn, index step mutex,
// the native store lock.
func (a *App) Reindex(ctx context.Context) (index.Stats, error) {
	return a.reindex(ctx, false)
}

// ReindexWalk is Reindex that also stats every memory file of a migrated
// store, not only the ones the journal names: the net under a write killed
// before its journal line and under a file edited by hand (fr2205). hug mem
// index and dream run it; recall never does.
func (a *App) ReindexWalk(ctx context.Context) (index.Stats, error) {
	return a.reindex(ctx, true)
}

func (a *App) reindex(ctx context.Context, walk bool) (index.Stats, error) {
	var st index.Stats
	var err error
	for try := 0; try < 2; try++ { // a switch in the middle of a pass: once more, new options
		o := a.IndexOptions()
		o.FilesWalk = walk
		st, err = a.Indexer.Run(ctx, o)
		if !errors.Is(err, index.ErrModeChanged) {
			break
		}
	}
	if err != nil {
		if errors.Is(err, index.ErrBusy) {
			return st, err
		}
		return st, fmt.Errorf("index: %w", err)
	}
	return st, nil
}

// WriteTurn waits for this database's write turn; see store.WriteTurn. Its
// release first lets the turn go, then does the index work a pass under
// the turn left (index.Indexer.Finish: embedding and the neighbour lists
// the new vectors change), so that work never holds the turn.
func (a *App) WriteTurn(ctx context.Context) (context.Context, func(), error) {
	if a.DB.HasTurn(ctx) {
		return ctx, func() {}, nil
	}
	turnCtx, release, err := a.DB.WriteTurn(ctx)
	if err != nil {
		return turnCtx, release, err
	}
	var once sync.Once
	return turnCtx, func() {
		once.Do(func() {
			release()
			if a.Indexer != nil && a.Indexer.Owed() {
				a.Indexer.Finish(context.WithoutCancel(ctx))
			}
		})
	}, nil
}

// RecallOptions are the automatic-recall search settings.
func (a *App) RecallOptions() search.Options {
	o := search.DefaultOptions()
	o.Limit = a.Cfg.MaxResults
	o.MinScore = a.Cfg.MinScore
	o.SemanticWeight = a.Cfg.SemanticWeight
	o.SemanticFloor = a.Cfg.SemanticFloor
	o.SemanticSlots = a.Cfg.SemanticSlots
	o.BM25Scale = a.Cfg.BM25Scale
	return o
}

// Rebuild builds the whole index again beside the live one and swaps it in
// (hug mem index --rebuild, 1qe1xk; index.Rebuild).
func (a *App) Rebuild(ctx context.Context) (string, index.Stats, error) {
	return index.Rebuild(ctx, a.DB, &index.Indexer{Embedder: a.Embedder}, a.IndexOptions())
}

// MigrateToFiles moves the memories to files (hug mem store --migrate): copy,
// verify, build the files index, then the switch (ingest.MigrateToFilesWith).
func (a *App) MigrateToFiles(ctx context.Context) (ingest.MigrateReport, error) {
	rep, err := ingest.MigrateToFilesWith(NativePath(), a.buildFilesIndex(ctx))
	if err != nil {
		return rep, err
	}
	// Search must know every memory when the move says done: one normal pass.
	if _, err := a.ReindexWalk(ctx); err != nil {
		return rep, fmt.Errorf("hug: the memories are files now, but the index pass after the move failed: %w\nfix: hug mem index", err)
	}
	return rep, nil
}

// AdoptFiles writes the marker for files that are the store (hug mem store
// --adopt), after the index of the files is built.
func (a *App) AdoptFiles(ctx context.Context) (ingest.MigrateReport, error) {
	return ingest.AdoptFiles(NativePath(), a.buildFilesIndex(ctx))
}

func (a *App) buildFilesIndex(ctx context.Context) func() error {
	return func() error {
		fs := ingest.FileStore{Root: filepath.Join(filepath.Dir(NativePath()), "memories")}
		_, _, err := index.BuildFilesIndex(ctx, a.DB, a.Indexer, fs, a.IndexOptions())
		return err
	}
}

// ExportJSON writes memories.json back from the files (hug mem store
// --export-json) and ends with one normal index pass, so that search knows
// every memory when it says done (crab review 12.2).
func (a *App) ExportJSON(ctx context.Context) (int, error) {
	n, err := ingest.ExportJSON(NativePath())
	if err != nil {
		return n, err
	}
	if _, err := a.Reindex(ctx); err != nil {
		return n, fmt.Errorf("hug: memories.json is written, but the index pass after it failed: %w\nfix: hug mem index", err)
	}
	return n, nil
}
