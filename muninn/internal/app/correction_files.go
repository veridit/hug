package app

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/veridit/hug/muninn/internal/config"
	"github.com/veridit/hug/muninn/internal/ingest"
	"github.com/veridit/hug/muninn/internal/shortid"
	"github.com/veridit/hug/muninn/internal/store"
	"github.com/veridit/hug/muninn/internal/trigger"
)

// correctFiles is Correct on memory files (fr2205): the originals are read
// and checked under their id locks, a private backup of them is written, the
// correction is written first and the originals retired after, one journaled
// write each. A failure after that restores the originals and retires the
// correction (a file is never deleted); a kill between the two writes leaves
// both active, nothing lost.
func (b Binding) correctFiles(ctx context.Context, a *App, u store.Unit, units []store.Unit, text string) (out store.Unit, backup string, err error) {
	fs := filesStore()
	var keys []string
	for _, v := range units {
		var kind string
		if err = a.DB.QueryRow(`SELECT kind FROM sources WHERE id=?`, v.SourceID).Scan(&kind); err != nil {
			return out, "", err
		}
		if kind != "native" {
			continue
		}
		shown, ok := b.Present(v)
		if !ok {
			return out, "", fmt.Errorf("no visible memory")
		}
		if _, err = b.WriteScope(shown.Scope); err != nil {
			return out, "", err
		}
		keys = append(keys, v.Key)
	}
	originals := map[string]ingest.NativeMemory{}
	var kept *trigger.Trigger
	id := ""
	now := time.Now().UTC()
	locked := func() error {
		unlock, err := fs.LockIDs(keys...)
		if err != nil {
			return err
		}
		defer unlock()
		for _, v := range units {
			m, err := fs.Read(v.Key)
			if err != nil {
				if errors.Is(err, os.ErrNotExist) {
					continue
				}
				return err
			}
			if !m.Active || m.Content != v.Body || m.Category != v.Category || m.Scope != v.Scope {
				return fmt.Errorf("native memory changed: reindex before correcting")
			}
			if kept == nil {
				kept = trigger.Clone(m.Trigger) // the situation stays; the note changes (jrj1vq)
			}
			originals[m.ID] = m
		}
		for _, v := range units {
			if _, ok := originals[v.Key]; !ok && slicesContainsKey(keys, v.Key) {
				return fmt.Errorf("native memory missing: reindex before correcting")
			}
		}
		random := make([]byte, 16)
		if _, err := rand.Read(random); err != nil {
			return err
		}
		id = "cor_" + hex.EncodeToString(random)
		root := filepath.Join(config.DataDir(), "tidy")
		if err := os.MkdirAll(root, 0700); err != nil {
			return err
		}
		if backup, err = os.MkdirTemp(root, "correction-"); err != nil {
			return err
		}
		if err := savePrivateJSON(filepath.Join(backup, "files.json"), originals); err != nil {
			return err
		}
		sid, err := a.DB.AllocateSID(shortid.Identity(id, ""))
		if err != nil {
			return err
		}
		fresh := ingest.NativeMemory{ID: id, SID: sid, Content: text, Category: "correction", Scope: u.Scope, Active: true, Strength: 1, Created: now, Updated: now, CaptureSupersedes: u.SID, Trust: "high", Trigger: kept}
		if err := fs.WriteJournaled(fresh); err != nil {
			return err
		}
		if err := CaptureHook("correction-created"); err != nil {
			return err
		}
		var retired []ingest.NativeMemory
		for _, m := range originals {
			m.Active = false
			retired = append(retired, m)
		}
		return fs.WriteJournaled(retired...)
	}
	rollback := func() error {
		unlock, err := fs.LockIDs(append(keys, id)...)
		if err != nil {
			return err
		}
		defer unlock()
		var back []ingest.NativeMemory
		for _, m := range originals {
			back = append(back, m)
		}
		if made, err := fs.Read(id); err == nil {
			made.Active, made.Updated = false, time.Now().UTC()
			back = append(back, made)
		}
		return fs.WriteJournaled(back...)
	}
	wasSuppressed := a.DB.IsSuppressed(u.SID)
	defer func() {
		if err != nil {
			if id != "" {
				err = errors.Join(err, rollback())
			}
			if !wasSuppressed {
				_, e := a.DB.Exec(`DELETE FROM suppressed WHERE sid=?`, u.SID)
				err = errors.Join(err, e)
			}
			_, e := a.Reindex(context.WithoutCancel(ctx))
			err = errors.Join(err, e)
		}
	}()
	if err = locked(); err != nil {
		return out, backup, err
	}
	if err = a.DB.Suppress(u.SID); err != nil {
		return out, backup, err
	}
	if _, err = a.Reindex(ctx); err != nil {
		return out, backup, err
	}
	out, err = b.Resolve(a, id)
	return out, backup, err
}

func slicesContainsKey(keys []string, k string) bool {
	for _, x := range keys {
		if x == k {
			return true
		}
	}
	return false
}
