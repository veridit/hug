package project

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/veridit/hug/muninn/internal/ingest"
	"github.com/veridit/hug/muninn/internal/trigger"
)

// Line is one memory in .muninn-notes/memories.jsonl. The file is sorted by id
// and holds one object per line, so git diffs and merges stay line-based.
type Line struct {
	ID       string    `json:"id"`
	Title    string    `json:"title,omitempty"`
	Content  string    `json:"content"`
	Category string    `json:"category,omitempty"`
	Tags     []string  `json:"tags,omitempty"`
	Active   bool      `json:"active"`
	Created  time.Time `json:"created"`
	Updated  time.Time `json:"updated"`
	// Trigger is the memory's when-then trigger (jrj1vq); absent for a plain
	// memory, so its line is unchanged. A hug that does not know the key
	// drops it on rewrite; reading such a line never clears a trigger.
	Trigger *trigger.Trigger `json:"trigger,omitempty"`
}

// secretRe mirrors scripts/check-secrets.sh: a memory that looks like it
// holds a credential is never written into a repository. The sk- prefix must
// start a token: "task-636-..." links in seid memories are not API keys.
var secretRe = regexp.MustCompile(`((?:^|[^A-Za-z0-9])sk-(proj-|ant-|or-)?[A-Za-z0-9_-]{20,}|gh[pousr]_[A-Za-z0-9]{30,}|github_pat_[A-Za-z0-9_]{40,}|AKIA[0-9A-Z]{16}|xox[abprs]-[A-Za-z0-9-]{10,}|AIza[0-9A-Za-z_-]{35}|-----BEGIN [A-Z ]*PRIVATE KEY-----|(API_KEY|SECRET|TOKEN|PASSWORD)[A-Z_]*=[^\s<$"'{]{8,})`)

// LooksSecret reports whether text matches a credential pattern or holds a
// capability URL. Used where text leaves the machine for a shared repository.
func LooksSecret(text string) bool { return SecretHint(text) != "" }

// SecretHint is the cheap check that prompts a judgment, it does not decide.
// It names what looked secret ("" when nothing did). The writer, a person or
// an agent, confirms the text is safe to store (browser keys that ship in
// public bundles, references like secrets.NAME, and placeholders are safe).
func SecretHint(text string) string {
	if secretRe.MatchString(text) || namedSecret(text) {
		return "a credential-shaped token (API key, access token, password or private key)"
	}
	if capabilityURLs(text) != text {
		return "a URL whose random path may be its access key"
	}
	return ""
}

// HasCredential reports a credential-shaped token.
func HasCredential(text string) bool { return secretRe.MatchString(text) || namedSecret(text) }

// MaskCredentials replaces credential-shaped tokens with a marker. Capture uses
// it only for text sent to the extraction provider, never for stored memories.
func MaskCredentials(text string) string {
	return secretRe.ReplaceAllStringFunc(text, func(m string) string {
		// The sk- alternative may include one leading boundary character.
		if i := strings.Index(m, "sk-"); i == 1 && !strings.HasPrefix(m, "sk-") {
			return m[:1] + "[possible secret]"
		}
		return "[possible secret]"
	})
}

// Capability URLs: an http(s) URL whose path holds a random-looking segment
// may be a bearer secret; anyone with the URL has access.

func capabilityURLs(text string) string {
	return urlRe.ReplaceAllStringFunc(text, func(u string) string {
		for _, seg := range strings.Split(u, "/")[3:] {
			for _, part := range strings.FieldsFunc(seg, func(r rune) bool { return r == '-' || r == '_' || r == '.' }) {
				if isCapabilityToken(part) {
					return "[capability URL withheld]"
				}
			}
		}
		return u
	})
}

var urlRe = regexp.MustCompile(`https?://[^\s<>"'` + "`" + `)\]]+`)

// isCapabilityToken: 24+ alphanumerics with both letters and digits and
// mixed character classes, the shape of a random bearer path, not a word.
func isCapabilityToken(s string) bool {
	if len(s) < 24 {
		return false
	}
	var letters, digits, upper, lower, nonhex int
	for _, r := range s {
		switch {
		case r >= '0' && r <= '9':
			digits++
		case r >= 'a' && r <= 'z':
			letters++
			lower++
			if r > 'f' {
				nonhex++
			}
		case r >= 'A' && r <= 'Z':
			letters++
			upper++
			nonhex++
		default:
			return false
		}
	}
	// Lowercase hex (commit and content hashes) is public, not a key.
	if nonhex == 0 {
		return false
	}
	return letters > 0 && digits > 0 && (upper > 0 && lower > 0 || digits >= 4)
}

// SyncStats reports one sync.
type SyncStats struct {
	Imported      ingest.ImportStats
	Written       int
	SkippedSecret int
	// Held counts the lines the placement gate kept local, by reason
	// (rnpdnm B); HeldPushed is how many of them the file held before
	// this sync, so the remote's history still has them.
	Held        map[string]int
	HeldPushed  int
	FileChanged bool
	// snapshot is the store as the file was written from it: MarkSynced
	// stamps only what still equals it (tn8bmn).
	snapshot []ingest.NativeMemory
}

func (s SyncStats) String() string {
	return fmt.Sprintf("in: %s | out: %d memories, %d withheld (look like secrets), %d held (placement), file changed=%v",
		s.Imported, s.Written, s.SkippedSecret, s.HeldTotal(), s.FileChanged)
}

// HeldTotal is how many lines the placement gate kept local.
func (s SyncStats) HeldTotal() int {
	n := 0
	for _, c := range s.Held {
		n += c
	}
	return n
}

// Sync merges the repository file into the native store (idempotent, keyed
// by the line id), then writes every memory of the project scope back to
// the file, sorted. Personal and other scopes are never written. With dry,
// nothing is written anywhere.
func Sync(p Project, nativePath string, dry bool) (SyncStats, error) {
	return syncFile(p, nativePath, dry, true, nil, nil)
}

// SyncGated is Sync with the placement gate (rnpdnm B).
func SyncGated(p Project, nativePath string, dry bool, g *Gate) (SyncStats, error) {
	return syncFile(p, nativePath, dry, true, g, nil)
}

// mergeImport is ingest.MergeImport, answering a store of memory files from
// the files index fi (nil: every file is read once).
func mergeImport(nativePath string, items []ingest.Imported, dry bool, fi *ingest.FilesIndex) (ingest.ImportStats, error) {
	if ingest.FilesMode(nativePath) {
		st, _, err := ingest.MergeImportFiles(nativePath, items, dry, fi)
		return st, err
	}
	return ingest.MergeImport(nativePath, items, dry)
}

func syncFile(p Project, nativePath string, dry, mark bool, gate *Gate, fi *ingest.FilesIndex) (SyncStats, error) {
	var st SyncStats
	lines, err := ReadFile(p.File())
	if err != nil && !os.IsNotExist(err) {
		return st, err
	}
	items := make([]ingest.Imported, 0, len(lines))
	inFile := make(map[string]bool, len(lines))
	for _, l := range lines {
		inFile[l.ID] = true
		items = append(items, ingest.Imported{Origin: originFor(p, l.ID), ID: l.ID, Title: l.Title, Content: l.Content,
			Category: l.Category, Tags: l.Tags, Scope: p.Scope(), Active: l.Active, Created: l.Created, Updated: l.Updated, Trigger: l.Trigger})
	}
	if st.Imported, err = mergeImport(nativePath, items, dry, fi); err != nil {
		return st, err
	}
	mems, err := ingest.ScopeMemories(nativePath, p.Scope(), fi)
	if err != nil {
		return st, err
	}
	st.snapshot = mems
	heldIDs := map[string]bool{}
	var out []Line
	for _, m := range mems {
		if m.Scope != p.Scope() {
			continue
		}
		// A shared repository is wider than the store, and its secret gate would
		// refuse the line: text that looks secret stays local even when judged safe.
		if LooksSecret(m.Title) || LooksSecret(m.Content) {
			st.SkippedSecret++
			continue
		}
		id := lineID(p, m) // keep the file's own id
		// The placement gate (rnpdnm B): a line that names a home folder,
		// another place or the person, or is a preference, stays local.
		if reason, _ := gate.Hold(m, id); reason != "" {
			if st.Held == nil {
				st.Held = map[string]int{}
			}
			st.Held[reason]++
			heldIDs[m.ID] = true
			if inFile[id] {
				st.HeldPushed++
			}
			continue
		}
		out = append(out, Line{ID: id, Title: m.Title, Content: m.Content, Category: m.Category, Tags: m.Tags,
			Active: m.Active, Created: m.Created.UTC(), Updated: m.Updated.UTC(), Trigger: m.Trigger})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	if len(heldIDs) > 0 {
		// A held line was not written: MarkSynced must not stamp it as
		// synced, so its OriginHash keeps meaning it reached the file once.
		kept := make([]ingest.NativeMemory, 0, len(mems))
		for _, m := range mems {
			if !heldIDs[m.ID] {
				kept = append(kept, m)
			}
		}
		st.snapshot = kept
	}
	st.Written = len(out)
	var buf bytes.Buffer
	for _, l := range out {
		b, err := json.Marshal(l)
		if err != nil {
			return st, err
		}
		buf.Write(b)
		buf.WriteByte('\n')
	}
	old, _ := os.ReadFile(p.File())
	st.FileChanged = !bytes.Equal(old, buf.Bytes())
	if dry {
		return st, nil
	}
	if st.FileChanged {
		if err := os.MkdirAll(filepath.Dir(p.File()), 0o755); err != nil {
			return st, err
		}
		tmp := p.File() + ".tmp"
		if err := os.WriteFile(tmp, buf.Bytes(), 0o644); err != nil {
			return st, err
		}
		if err := os.Rename(tmp, p.File()); err != nil {
			return st, err
		}
	}
	if !mark {
		return st, nil
	}
	return st, markSynced(p, nativePath, st)
}

// markSynced stamps the memories the file was written from as synced; one
// changed since keeps its old hash and goes out on the next pass (tn8bmn).
var markSynced = func(p Project, nativePath string, st SyncStats) error {
	return ingest.MarkSynced(nativePath, p.Scope(), func(id string) string { return originFor(p, id) }, st.snapshot)
}

// OriginForScope is the repo origin a memory in scope gets when it is synced
// to its project's notes file, or nil when scope is no project's. remember
// sets it at write time, so the short id it prints (derived from the origin)
// is the one every clone derives and a later sync never changes (tn8bmn).
func OriginForScope(scope string) func(id string) string {
	var p Project
	if id, ok := strings.CutPrefix(scope, "project:"); ok && id != "" && !strings.Contains(id, ":") {
		p.ID = id
	} else if rest, ok := strings.CutPrefix(scope, "client:"); ok {
		client, id, ok := strings.Cut(rest, ":")
		if !ok || client == "" || id == "" || strings.Contains(id, ":") {
			return nil // a client's own scope or one of its folders: not synced
		}
		p.Client, p.ID = client, id
	} else {
		return nil
	}
	return func(id string) string { return originFor(p, id) }
}

// originFor keys a repository memory by project and line id, so the same
// line in every clone maps to the same native memory.
func originFor(p Project, id string) string {
	if p.Client != "" {
		return "repo:client:" + p.Client + ":" + p.ID + "/" + id
	}
	return "repo:" + p.ID + "/" + id
}

// ReadFile parses a memories.jsonl file. Blank lines are ignored; a broken
// line is an error that names its line number (merge conflicts show here).
func ReadFile(path string) ([]Line, error) {
	info, err := os.Lstat(path)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() {
		return nil, fmt.Errorf("project memory file must be a regular file: %s", path)
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	var out []Line
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 1<<20), 16<<20)
	for n := 1; sc.Scan(); n++ {
		t := strings.TrimSpace(sc.Text())
		if t == "" {
			continue
		}
		var l Line
		if err := json.Unmarshal([]byte(t), &l); err != nil {
			return nil, fmt.Errorf("%s:%d: %w", path, n, err)
		}
		if l.ID == "" {
			return nil, fmt.Errorf("%s:%d: memory without id", path, n)
		}
		out = append(out, l)
	}
	return out, sc.Err()
}

// namedSecretRe finds NAME=VALUE where the name says secret; namedSecret
// accepts it only when the value looks like a key: at least 12 characters
// mixing letters and digits (2026-11-16: "aws_secret_access_key=..." was
// missed; names alone flagged sudoers NOPASSWD lines and env-var names).
var namedSecretRe = regexp.MustCompile(`(?i)[a-z0-9_]*(?:secret|password|api[_ -]?key|access[_ -]?token|auth[_ -]?token|private[_ -]?key)[a-z0-9_]*\s*[:=]\s*["']?([A-Za-z0-9+/_=.-]{12,})`)

func namedSecret(text string) bool {
	for _, m := range namedSecretRe.FindAllStringSubmatch(text, -1) {
		v := m[1]
		if strings.ContainsAny(v, "0123456789") && strings.IndexFunc(v, func(r rune) bool { return r >= 'A' && r <= 'Z' || r >= 'a' && r <= 'z' }) >= 0 {
			return true
		}
	}
	return false
}
