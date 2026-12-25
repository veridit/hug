package store

import (
	"database/sql"
	"errors"
	"fmt"
	"net/url"
	"os"
	"strings"
)

// ForgetRow is one forget an older hug recorded in memory_fixes (muninn.db is
// shared by every version): the memory's short id, when, and where its file
// may be: the keys of the units the files index knows for that sid.
type ForgetRow struct {
	SID  string
	AtNs int64
	Keys []string
}

// ForgetsSince lists the forget rows after atNs, oldest first (fr2205: an
// older hug that forgets after the switch finds no memories.json and only
// leaves this row behind). A store with no muninn.db has none.
func ForgetsSince(memPath string, atNs int64) ([]ForgetRow, error) {
	if _, err := os.Stat(memPath); errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	db, err := sql.Open("sqlite", "file:"+(&url.URL{Path: memPath}).EscapedPath()+"?mode=ro&_pragma=busy_timeout(5000)")
	if err != nil {
		return nil, err
	}
	defer db.Close()
	rows, err := db.Query(`SELECT f.at_ns, f.sid FROM memory_fixes f WHERE f.action='forget' AND f.at_ns>? ORDER BY f.at_ns, f.rowid`, atNs)
	if err != nil {
		if strings.Contains(err.Error(), "no such table") {
			return nil, nil // no memory_fixes table: nothing was ever forgotten here
		}
		return nil, fmt.Errorf("reading the forget rows of %s: %w\nfix: hug mem store --check (a busy database is retried by the next run)", memPath, err)
	}
	var out []ForgetRow
	for rows.Next() {
		var r ForgetRow
		if err := rows.Scan(&r.AtNs, &r.SID); err != nil {
			rows.Close()
			return nil, err
		}
		out = append(out, r)
	}
	err = rows.Err()
	rows.Close()
	if err != nil || len(out) == 0 {
		return out, err
	}
	if idx, closeIdx, err := ReadOnly(memPath); err == nil { // the files index, when there is one
		defer closeIdx()
		for i := range out {
			ks, err := idx.Query(`SELECT key FROM units WHERE sid=?`, out[i].SID)
			if err != nil {
				continue
			}
			for ks.Next() {
				var k string
				if ks.Scan(&k) == nil {
					out[i].Keys = append(out[i].Keys, k)
				}
			}
			ks.Close()
		}
	}
	return out, nil
}
