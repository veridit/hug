package ingest

import "errors"

// FileStore keeps one memory per file: Root/<2 chars of shortid.Full(ID)>/<ID>.md
// (fr2205). The folder is a hash of the ID, so a memory never moves when it
// is edited. Not wired to any caller yet.
type FileStore struct{ Root string }

// beforeRename runs inside Write, after the temp file is written and before
// the rename; tests stop a writer there.
var beforeRename = func(string) {}

var errNotBuilt = errors.New("file store not built")

// Path is where the memory with this id lives. An id outside [A-Za-z0-9_-]+ is refused.
func (s FileStore) Path(id string) (string, error) { return "", errNotBuilt }

// Write stores m atomically (temp file in the folder, then rename). Fields an
// older or newer hug wrote that this one does not know survive a rewrite.
func (s FileStore) Write(m NativeMemory) error { return errNotBuilt }

// Read returns the memory with this id; a missing one is os.ErrNotExist.
func (s FileStore) Read(id string) (NativeMemory, error) { return NativeMemory{}, errNotBuilt }

// List reads every memory file (migration, export and repair only: it is slow).
func (s FileStore) List() ([]NativeMemory, error) { return nil, errNotBuilt }

// AppendJournal records changed ids in Root/.changes, one line each, O_APPEND,
// no lock. Line 1 is "gen <id>"; the file is never truncated.
func (s FileStore) AppendJournal(ids ...string) error { return errNotBuilt }

// JournalFrom returns the generation and the ids written after byte offset
// off, and the offset to continue from. A missing journal is generation "".
func (s FileStore) JournalFrom(off int64) (gen string, ids []string, next int64, err error) {
	return "", nil, 0, errNotBuilt
}

// LockText serializes writers of the same text: keyed by a hash of scope,
// category and text. Always taken before LockID.
func (s FileStore) LockText(scope, category, text string) (func(), error) { return nil, errNotBuilt }

// LockID serializes read-modify-write of one memory by folder stripe
// (Root/.locks/AB). A new memory takes none.
func (s FileStore) LockID(id string) (func(), error) { return nil, errNotBuilt }
