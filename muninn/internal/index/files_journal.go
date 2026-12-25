package index

import (
	"context"
	"errors"
	"os"
	"strconv"

	"github.com/veridit/hug/muninn/internal/ingest"
)

// Memory files and their journal (fr2205 C2). The index records the journal
// generation and the offset it has consumed (meta files_journal_gen/_off). A
// pass reads the files the journal names after that offset; a full walk runs
// when nothing is recorded, when the journal is another generation, and when
// asked (Options.FilesWalk): it is the net under a write killed before its
// journal line.

// noJournal is recorded by a walk that found no journal: every write after it
// is journalled, so the first journal is all new.
const noJournal = "none"

const (
	metaJournalGen = "files_journal_gen"
	metaJournalOff = "files_journal_off"
)

// FilesConsumed is the journal position the index has read up to.
func (ix *Indexer) FilesConsumed() (gen string, off int64) {
	gen = ix.DB.GetMeta(metaJournalGen)
	off, _ = strconv.ParseInt(ix.DB.GetMeta(metaJournalOff), 10, 64)
	return gen, off
}

// FilesStale reports whether memory files changed since the index looked:
// the journal is longer than the offset consumed, or another one. Two stats'
// worth of work: this is what recall pays per message.
func (ix *Indexer) FilesStale(fs ingest.FileStore) (bool, error) {
	gen, size, err := fs.JournalState()
	if err != nil {
		return true, err
	}
	have, off := ix.FilesConsumed()
	if gen == "" {
		return have == "", nil // no journal and a walk done: nothing was written since
	}
	if have == noJournal {
		return true, nil // the journal began after the walk: all of it is new
	}
	return gen != have || size != off, nil
}

func (ix *Indexer) recordJournal(ctx context.Context, gen string, off int64) error {
	return ix.step(ctx, func() error {
		if err := ix.DB.SetMeta(metaJournalGen, gen); err != nil {
			return err
		}
		return ix.DB.SetMeta(metaJournalOff, strconv.FormatInt(off, 10))
	})
}

// indexFilesPass is the files part of a pass: a walk, or the files the
// journal names.
//
// It returns what a prune after it must check (bkeg94): after a walk every
// source, otherwise the sources that are not memory files and the files the
// journal named. A file removed by hand is left to the next walk.
func (ix *Indexer) indexFilesPass(ctx context.Context, fs ingest.FileStore, st *Stats, walk bool) (prune pruneScope, err error) {
	have, off := ix.FilesConsumed()
	// The journal position is read before anything is indexed: a line added
	// while the pass runs is read by the next one.
	gen, ids, next, err := fs.JournalFrom(off)
	if err != nil {
		return pruneScope{}, err
	}
	scope := pruneScope{skipUnder: fs.Root + string(os.PathSeparator)}
	if !walk && gen == "" && have == noJournal {
		return scope, nil
	}
	if walk || have == "" || (gen != have && have != noJournal) {
		if _, _, err := ix.IndexFiles(ctx, fs, st); err != nil {
			return pruneScope{}, err
		}
		if gen == "" {
			gen, next = noJournal, 0
		}
		return pruneScope{}, ix.recordJournal(ctx, gen, next)
	}
	if _, _, err := ix.indexIDs(ctx, fs, ids, st); err != nil {
		return pruneScope{}, err
	}
	seen := map[string]bool{}
	for _, id := range ids {
		if path, err := fs.Path(id); err == nil && !seen[path] {
			seen[path] = true
			scope.named = append(scope.named, path)
		}
	}
	return scope, ix.recordJournal(ctx, gen, next)
}

// indexIDs indexes the memory files of ids, each as a pass does; an id with
// no file is pruned with its source later (prunedSources), a damaged file is
// named in st and its units stay.
func (ix *Indexer) indexIDs(ctx context.Context, fs ingest.FileStore, ids []string, st *Stats) (dirty, removed []int64, err error) {
	seen := map[string]bool{}
	for _, id := range ids {
		if seen[id] {
			continue
		}
		seen[id] = true
		path, err := fs.Path(id)
		if err != nil {
			continue
		}
		var readErr error
		var read ingest.NativeMemory
		d, r, err := ix.indexFile(ctx, path, "native", st, func() ([]Candidate, error) {
			m, err := fs.Read(id)
			if err != nil {
				readErr = err
				return nil, err
			}
			read = m
			return []Candidate{nativeCandidate(m)}, nil
		})
		if err == nil {
			err = ix.settleFileSID(fs, path, read)
		}
		if err != nil {
			if (readErr != nil && errors.Is(err, readErr)) || errors.Is(err, os.ErrNotExist) {
				st.Damaged = append(st.Damaged, path)
				continue
			}
			return dirty, removed, err
		}
		dirty, removed = append(dirty, d...), append(removed, r...)
	}
	return dirty, removed, nil
}

// ApplyFiles indexes the memory files a write changed, by id, and nothing
// else: the writer's own memories, as ApplyWritten does for memories.json.
// vecs are document vectors the caller embedded (by ContentHash of the
// embedding text). A unit left without a vector is embedded by Finish once
// the turn is dropped.
func (ix *Indexer) ApplyFiles(ctx context.Context, fs ingest.FileStore, ids []string, vecs map[string][]float32) error {
	if len(ids) == 0 {
		return nil
	}
	ctx = withMode(ctx, ix.generationIs(true))
	var st Stats
	dirty, _, err := ix.indexIDs(ctx, fs, ids, &st)
	if err != nil {
		return err
	}
	if _, err := ix.putGiven(dirty, vecs); err != nil {
		return err
	}
	ix.owed.Store(true)
	if ix.DB.HasTurn(ctx) {
		return nil // App.WriteTurn's release runs Finish
	}
	if _, err := ix.settle(ctx, true); err != nil && !errors.Is(err, ErrBusy) {
		return err
	}
	return nil
}
