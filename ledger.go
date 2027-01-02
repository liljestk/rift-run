//go:build !js

// A single local host owns the database. All balance changes and expedition
// transitions share the same transaction and a single SQLite connection.
package main

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	_ "modernc.org/sqlite"
)

type repository interface {
	load(string) (Profile, error)
	resume(string) (Profile, *RunReport, error)
	shop(string, Input) (Profile, error)
	begin(string, string, Profile, reservation) (Profile, error)
	settle(string, string, outcome) (Profile, RunReport, error)
	abandon(string, string) (Profile, RunReport, error)
}

type ledger struct{ db *sql.DB }

// Schema 7 adds Community Projects tables and 7-day Real activity tracking.
const (
	schemaVersion         = 7
	missionRecordSchema   = 3
	journalBackfillSchema = 6
	ledgerFile            = "rift.db"
	ledgerDirMode         = 0o700
)

const schema = `
PRAGMA locking_mode=EXCLUSIVE;
PRAGMA synchronous=FULL;
CREATE TABLE IF NOT EXISTS profiles (
 id TEXT PRIMARY KEY, body BLOB NOT NULL, legacy_backup BLOB
);
CREATE TABLE IF NOT EXISTS expeditions (
 id TEXT PRIMARY KEY, owner TEXT NOT NULL, reserved BLOB NOT NULL, pending BLOB, receipt BLOB
);
CREATE UNIQUE INDEX IF NOT EXISTS one_active ON expeditions(owner) WHERE receipt IS NULL;
CREATE TABLE IF NOT EXISTS item_moves (
 token TEXT NOT NULL, source TEXT NOT NULL, run TEXT NOT NULL,
 kind TEXT NOT NULL, item INTEGER NOT NULL, action TEXT NOT NULL,
 PRIMARY KEY(token,source)
);
CREATE INDEX IF NOT EXISTS moves_by_run ON item_moves(run,action);
CREATE TABLE IF NOT EXISTS work_orders (
 owner TEXT NOT NULL,request TEXT NOT NULL,action TEXT NOT NULL,target TEXT NOT NULL,success INTEGER NOT NULL,
 PRIMARY KEY(owner,request)
);
CREATE TABLE IF NOT EXISTS prize_claims (id TEXT PRIMARY KEY, run TEXT NOT NULL UNIQUE);
CREATE TABLE IF NOT EXISTS recoveries (owner TEXT PRIMARY KEY, run TEXT NOT NULL);
CREATE TABLE IF NOT EXISTS profile_activity (owner TEXT PRIMARY KEY, last_real_unix INTEGER NOT NULL);
CREATE TABLE IF NOT EXISTS community_projects (
 cycle INTEGER PRIMARY KEY, def_id TEXT NOT NULL, start_unix INTEGER NOT NULL,
 end_unix INTEGER NOT NULL, active_pilots INTEGER NOT NULL, target INTEGER NOT NULL,
 progress INTEGER NOT NULL DEFAULT 0, status TEXT NOT NULL DEFAULT 'active',
 consequence_until INTEGER NOT NULL DEFAULT 0
);
CREATE TABLE IF NOT EXISTS community_contributions (
 run TEXT PRIMARY KEY, cycle INTEGER NOT NULL, owner TEXT NOT NULL, amount INTEGER NOT NULL
);
CREATE INDEX IF NOT EXISTS contrib_by_cycle ON community_contributions(cycle,owner);
CREATE TABLE IF NOT EXISTS community_claims (
 cycle INTEGER NOT NULL, owner TEXT NOT NULL, PRIMARY KEY(cycle,owner)
);
`

func openLedger(dir string) (*ledger, error) {
	if err := os.MkdirAll(dir, ledgerDirMode); err != nil {
		return nil, err
	}
	db, err := sql.Open("sqlite", filepath.Join(dir, ledgerFile))
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	l := &ledger{db}
	if _, err = db.Exec(schema); err == nil {
		err = l.transact(func(tx *sql.Tx) error {
			return initLedgerSchema(tx, dir)
		})
	}
	if err != nil {
		return nil, errors.Join(err, db.Close())
	}
	return l, nil
}

func initLedgerSchema(tx *sql.Tx, dir string) error {
	var version int
	if err := tx.QueryRow("PRAGMA user_version").Scan(&version); err != nil {
		return err
	}
	if version > schemaVersion {
		return errors.New("profile schema is newer than this server")
	}
	if version == 0 {
		if err := importProfiles(tx, dir); err != nil {
			return err
		}
	}
	// Convert legacy bitmasks before recovery settles runs against those profiles.
	if version < missionRecordSchema {
		if err := migrateMissionRecords(tx); err != nil {
			return err
		}
	}
	if version < journalBackfillSchema {
		if err := migrateJournalWeapons(tx); err != nil {
			return err
		}
	}
	if err := recoverActive(tx); err != nil {
		return err
	}
	if version < schemaVersion {
		_, err := tx.Exec(fmt.Sprintf("PRAGMA user_version=%d", schemaVersion))
		return err
	}
	return nil
}

// Backfill Journal.WeaponsSeen from existing owned stash items on v5 -> v6 upgrade.
func migrateJournalWeapons(tx *sql.Tx) error {
	rows, err := tx.Query("SELECT id, body FROM profiles")
	if err != nil {
		return err
	}
	type entry struct {
		id string
		p  Profile
	}
	var list []entry
	for rows.Next() {
		var id string
		var raw []byte
		if err := rows.Scan(&id, &raw); err != nil {
			rows.Close()
			return err
		}
		var p Profile
		if err := json.Unmarshal(raw, &p); err != nil {
			rows.Close()
			return err
		}
		for w := loanerWeapons; w < storageSize; w++ {
			if physicalWeapon(w) && p.Stash[w] > 0 {
				p.Career.Journal.markWeapon(w)
			}
		}
		list = append(list, entry{id, p})
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return err
	}
	if err := rows.Close(); err != nil {
		return err
	}
	for _, e := range list {
		if err := saveProfile(tx, e.id, e.p); err != nil {
			return err
		}
	}
	return nil
}

func (l *ledger) transact(apply func(*sql.Tx) error) error {
	tx, err := l.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback() // No-op after Commit. Roll back on errors and panics.
	if err = apply(tx); err != nil {
		return err
	}
	return tx.Commit()
}

type reader interface{ QueryRow(string, ...any) *sql.Row }

func loadProfile(db reader, key string) (Profile, error) {
	var raw []byte
	var p Profile
	err := db.QueryRow("SELECT body FROM profiles WHERE id=?", key).Scan(&raw)
	if errors.Is(err, sql.ErrNoRows) {
		return p, nil
	}
	if err != nil {
		return p, err
	}
	err = json.Unmarshal(raw, &p)
	return p, err
}

func (l *ledger) load(key string) (Profile, error) {
	return loadProfile(l.db, key)
}

func saveProfile(tx *sql.Tx, key string, p Profile) error {
	raw, err := json.Marshal(p)
	if err != nil {
		return err
	}
	_, err = tx.Exec("INSERT INTO profiles(id,body) VALUES(?,?) ON CONFLICT(id) DO UPDATE SET body=excluded.body", key, raw)
	return err
}

func (l *ledger) shop(key string, in Input) (Profile, error) {
	var next Profile
	accepted := true
	err := l.transact(func(tx *sql.Tx) error {
		p, err := loadProfile(tx, key)
		if err != nil {
			return err
		}
		next = p
		var active int
		if err = tx.QueryRow("SELECT count(*) FROM expeditions WHERE owner=? AND receipt IS NULL", key).Scan(&active); err != nil {
			return err
		}
		if active != 0 {
			return errors.New("expedition active")
		}
		if in.Work != "" {
			accepted, err = workOrder(tx, key, in, &next)
			return err
		}
		next = p.order(in)
		if next == p {
			return nil
		}
		return saveProfile(tx, key, next)
	})
	if err == nil && !accepted {
		err = errUnavailable
	}
	return next, err
}

// Keep a recovered receipt visible across reconnects until the next checkout.
func (l *ledger) resume(key string) (Profile, *RunReport, error) {
	p, err := l.load(key)
	if err != nil {
		return p, nil, err
	}
	var raw []byte
	const query = `SELECT e.receipt FROM recoveries r JOIN expeditions e ON r.run=e.id AND r.owner=e.owner WHERE r.owner=?`
	err = l.db.QueryRow(query, key).Scan(&raw)
	if errors.Is(err, sql.ErrNoRows) {
		return p, nil, nil
	}
	if err != nil {
		return p, nil, err
	}
	var rep RunReport
	if err = json.Unmarshal(raw, &rep); err != nil {
		return p, nil, err
	}
	return p, &rep, nil
}
