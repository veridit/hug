package app

import (
	"context"
	"errors"
	"fmt"
	"os"
	"slices"
	"time"

	"github.com/veridit/hug/muninn/internal/extract"
	"github.com/veridit/hug/muninn/internal/ingest"
	"github.com/veridit/hug/muninn/internal/project"
	"github.com/veridit/hug/muninn/internal/store"
	"github.com/veridit/hug/muninn/internal/trigger"
)

// Capture on memory files (fr2205). Each apply writes its memory whole and
// journaled, one at a time, one text lock at most; the batch keeps nothing
// of the store in memory. A memory a candidate retires is retired after the
// new one is written, so a kill between them leaves both active (a
// duplicate, never a loss) and the repeat finishes the retire. Receipts
// make a repeat idempotent: the row in capture_receipts is written before
// the file, and the file's CaptureEvents say whether it landed.

// exactFiles is exactIn for memory files: the first active, unsuppressed
// native memory with exactly the text that the binding may write.
func exactFiles(b Binding, a *App, candidate extract.Candidate) (CaptureAction, bool) {
	rows, err := a.DB.Query(`SELECT u.id FROM units u JOIN sources s ON s.id=u.source_id WHERE s.kind='native' AND u.kind='memory' AND u.active=1 AND u.body=? ORDER BY u.id`, candidate.Content)
	if err != nil {
		return CaptureAction{}, false
	}
	var ids []int64
	for rows.Next() {
		var id int64
		if rows.Scan(&id) == nil {
			ids = append(ids, id)
		}
	}
	rows.Close()
	for _, id := range ids {
		u, err := a.DB.GetUnit(id)
		if err != nil || a.DB.IsSuppressed(u.SID) {
			continue
		}
		if _, err := b.WriteScope(u.Scope); err != nil {
			continue
		}
		candidate.Supersedes = ""
		return CaptureAction{Candidate: candidate, Action: "reinforce", Reason: "exact duplicate in native chunk snapshot", Target: u.SID, Score: 1}, true
	}
	return CaptureAction{}, false
}

// receiptOwner is the memory this capture event created or reinforced for
// origin: found through the index and the journal tail, each file read.
func receiptOwner(a *App, origin, receipt string) (ingest.NativeMemory, bool) {
	fs, fi := filesStore(), a.filesIndex()
	ids, err := fs.Candidates(fi, func() ([]string, error) { return fi.ByOrigin(origin) })
	if err != nil {
		return ingest.NativeMemory{}, false
	}
	for _, id := range ids {
		if m, err := fs.Read(id); err == nil && m.Origin == origin && slices.Contains(m.CaptureEvents, receipt) {
			return m, true
		}
	}
	return ingest.NativeMemory{}, false
}

// receiptApplied: the row names a file and the file holds the receipt.
func receiptApplied(ctx context.Context, a *App, receipt string) bool {
	var id string
	if err := a.DB.QueryRowContext(ctx, `SELECT id FROM capture_receipts WHERE receipt=?`, receipt).Scan(&id); err != nil {
		return false
	}
	m, err := filesStore().Read(id)
	return err == nil && slices.Contains(m.CaptureEvents, receipt)
}

func recordReceipt(ctx context.Context, a *App, receipt, id string) error {
	_, err := a.DB.ExecContext(ctx, `INSERT OR IGNORE INTO capture_receipts(receipt,id,at_ns) VALUES(?,?,?)`, receipt, id, time.Now().UnixNano())
	return err
}

func (c *captureBatch) applyFiles(ctx context.Context, b Binding, a *App, scope string, action *CaptureAction, receipt string) error {
	ctx, release, err := a.WriteTurn(ctx)
	if err != nil {
		return err
	}
	defer release()
	b = b.Refresh(a)
	path, fs := NativePath(), filesStore()
	// A retried model may pick a different place. The persisted receipt owns the
	// original destination and supersede intent, just as it owns the content.
	owner, hasOwner := receiptOwner(a, action.Origin, receipt)
	if hasOwner {
		scope = owner.Scope
		action.Scope = scope
		action.Place = b.PlaceForScope(scope).Name
		action.PlaceHint = b.PlacementHint(action.Content, scope)
	}
	if _, err := b.WriteScope(scope); err != nil {
		return err
	}
	if project.LooksSecret(action.Content) && action.SafeReason == "" {
		return fmt.Errorf("secret candidate refused")
	}
	now := time.Now().UTC()
	h := captureHash(action.Origin + "\x00" + scope)
	id := "cap_" + h[:16]
	existing, err := fs.Read(id)
	hasExisting := err == nil
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	if hasOwner && owner.Scope == scope && !hasExisting {
		existing, hasExisting = owner, true
	}
	retireTarget := ""
	if hasExisting {
		if existing.Origin != action.Origin || existing.Scope != scope {
			return fmt.Errorf("capture native id collision")
		}
		// Recovery must replay the stored intent, not a regenerated model's
		// potentially different target at the same deterministic position.
		retireTarget = existing.CaptureSupersedes
	} else if !c.receipts[receipt] && !hasOwner && action.Action == "supersede" && action.Trust == "high" && action.Category == "correction" {
		retireTarget = action.Target
	}
	var retireKeys []string
	if retireTarget != "" {
		// Revalidate all owned mirrors before any file mutation. Upstream stores are
		// never written. Retirement follows the new memory, below.
		targetPresent := true
		if hasExisting {
			if err := a.DB.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM units WHERE sid=?)`, retireTarget).Scan(&targetPresent); err != nil {
				return err
			}
		}
		var units []store.Unit
		if targetPresent {
			if units, err = b.resolveRaw(a, retireTarget); err != nil {
				return err
			}
		}
		mirrors := false
		for n, u := range units {
			var kind string
			if err := a.DB.QueryRowContext(ctx, `SELECT kind FROM sources WHERE id=?`, u.SourceID).Scan(&kind); err != nil {
				return err
			}
			if kind != "native" {
				mirrors = true
				if n > 0 {
					continue
				}
			}
			shown, ok := b.Present(u)
			if !ok {
				return fmt.Errorf("no visible memory")
			}
			if _, err := b.WriteScope(shown.Scope); err != nil {
				return err
			}
			if kind == "native" {
				retireKeys = append(retireKeys, u.Key)
			}
		}
		c.retire[retireTarget] = mirrors
	}
	retireNow := func() error {
		if err := CaptureHook("created"); err != nil {
			return err
		}
		for _, key := range retireKeys {
			if _, _, _, err := ingest.UpdateFile(path, key, func(m *ingest.NativeMemory) (bool, error) {
				if !m.Active {
					return false, nil
				}
				m.Active, m.Updated = false, now
				return true, nil
			}); err != nil {
				return err
			}
		}
		return nil
	}
	if hasExisting {
		if !slices.Contains(existing.CaptureEvents, receipt) {
			if err := recordReceipt(ctx, a, receipt, existing.ID); err != nil {
				return err
			}
			if _, _, _, err := ingest.UpdateFile(path, existing.ID, func(m *ingest.NativeMemory) (bool, error) {
				m.CaptureEvents = append(m.CaptureEvents, receipt)
				return true, nil
			}); err != nil {
				return err
			}
		}
		c.receipts[receipt] = true
		if err := retireNow(); err != nil {
			return err
		}
		action.Action = "skip"
		action.Reason = "capture id already persisted before checkpoint"
		action.Target = retireTarget
		return nil
	}
	if c.receipts[receipt] || receiptApplied(ctx, a, receipt) {
		action.Action = "skip"
		action.Reason = "receipt already persisted before checkpoint"
		return nil
	}
	if action.Action == "reinforce" {
		u, err := b.Resolve(a, action.Target)
		if err != nil {
			return err
		}
		if _, err := b.WriteScope(u.Scope); err != nil {
			action.Action = "skip"
			action.Reason = "duplicate outside writable scope"
			return nil
		}
		var kind string
		if err := a.DB.QueryRowContext(ctx, `SELECT kind FROM sources WHERE id=?`, u.SourceID).Scan(&kind); err != nil {
			return err
		}
		if kind != "native" {
			c.reinforce[receipt] = u.SID
			return nil
		}
		if err := recordReceipt(ctx, a, receipt, u.Key); err != nil {
			return err
		}
		_, ok, _, err := ingest.ReinforceFile(path, u.Key, receipt, now)
		if err != nil {
			return err
		}
		if !ok {
			action.Action = "skip"
			action.Reason = "target retired in current chunk"
			return nil
		}
		c.receipts[receipt] = true
		return nil
	}
	if action.Action == "skip" {
		return nil
	}
	// The extractor's trigger proposal (jrj1vq) is kept only when capture
	// asked for it; Parse already dropped it on other types.
	var tr *trigger.Trigger
	if a.Cfg.Extract.Triggers {
		tr = action.Candidate.Trigger()
	}
	var tags []string
	if a.Cfg.Extract.WidePlaces && scope == PersonalScope && action.Candidate.Place == extract.OtherPlace && action.PlaceName != "" {
		tags = []string{AboutTag(action.PlaceName)}
	}
	m := ingest.NativeMemory{ID: id, Origin: action.Origin, Content: action.Content, Category: action.Category, Type: NormalType(action.Type), Trust: action.Trust, Tags: tags, Scope: scope, Active: true, Strength: 1, Created: now, Updated: now, CaptureEvents: []string{receipt}, CaptureSupersedes: retireTarget, Updates: action.Updates, SafeReason: action.SafeReason, Branch: b.workBranch(), Trigger: tr}
	if err := recordReceipt(ctx, a, receipt, id); err != nil {
		return err
	}
	got, _, _, err := ingest.CreateFile(path, m, receipt, a.filesIndex())
	if err != nil {
		return err
	}
	if got.ID != id {
		// The text was another active memory, which took the event: the row
		// names the file that holds the receipt.
		if _, err := a.DB.ExecContext(ctx, `UPDATE capture_receipts SET id=? WHERE receipt=?`, got.ID, receipt); err != nil {
			return err
		}
	}
	c.receipts[receipt] = true
	return retireNow()
}
