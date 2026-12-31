//go:build !js

package main

import (
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// profileKeyHexLen is the hex length of a 32-byte profile key.
const profileKeyHexLen = 64

func validKey(key string) bool {
	_, err := hex.DecodeString(key)
	return len(key) == profileKeyHexLen && err == nil
}

// Keep the original file and a byte-for-byte backup alongside the imported row.
// An invalid save rolls back the entire import, including the version marker.
func importProfiles(tx *sql.Tx, dir string) error {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return err
	}
	for _, entry := range entries {
		key, ok := strings.CutSuffix(entry.Name(), ".json")
		if !ok || !validKey(key) || !entry.Type().IsRegular() {
			continue
		}
		raw, err := os.ReadFile(filepath.Join(dir, entry.Name()))
		if err != nil {
			return err
		}
		p, err := decodeLegacy(raw)
		if err != nil {
			return fmt.Errorf("invalid legacy profile %s…: %w", key[:4], err)
		}
		body, err := json.Marshal(p)
		if err != nil {
			return err
		}
		_, err = tx.Exec("INSERT INTO profiles(id,body,legacy_backup) VALUES(?,?,?)", strings.ToLower(key), body, raw)
		if err != nil {
			return err
		}
	}
	return nil
}

// migrateMissionRecords rewrites every profile in the open transaction, so a
// failure leaves the version marker and all bodies unchanged.
func migrateMissionRecords(tx *sql.Tx) error {
	rows, err := tx.Query("SELECT id, body FROM profiles")
	if err != nil {
		return err
	}
	type row struct {
		id string
		p  Profile
	}
	var all []row
	for rows.Next() {
		var id string
		var raw []byte
		if err = rows.Scan(&id, &raw); err != nil {
			return errors.Join(err, rows.Close())
		}
		var p Profile
		if err = json.Unmarshal(raw, &p); err != nil {
			return errors.Join(fmt.Errorf("profile %s…: %w", id[:min(4, len(id))], err), rows.Close())
		}
		all = append(all, row{id, p})
	}
	if err = errors.Join(rows.Err(), rows.Close()); err != nil {
		return err
	}
	for _, r := range all {
		r.p.migrateCompleted()
		if err = saveProfile(tx, r.id, r.p); err != nil {
			return err
		}
	}
	return nil
}

func decodeLegacy(raw []byte) (Profile, error) {
	var old *struct {
		Profile
		Stash  []int
		Locker []int
	}
	if err := json.Unmarshal(raw, &old); err != nil {
		return Profile{}, err
	}
	if old == nil || len(old.Stash) > inventorySize || len(old.Locker) > len(old.Profile.Locker) {
		return Profile{}, errors.New("unsupported inventory")
	}
	p := old.Profile
	copy(p.Stash[:], old.Stash)
	copy(p.Locker[:], old.Locker)
	if min(p.XP, p.Earned, p.Bank, p.Runs, p.Completed, p.Unlocked, p.Campaign) < 0 {
		return p, errors.New("negative progress")
	}
	for i, n := range p.Stash {
		// The legacy unlock mask only covered the original pulse gear.
		if i >= loanerWeapons && i < legacy && p.Unlocked&(1<<i) != 0 {
			p.Stash[i]++
		}
		if n < 0 || p.Stash[i] < 0 {
			return p, errors.New("invalid weapon count")
		}
	}
	for _, n := range p.Locker {
		if n < 0 {
			return p, errors.New("invalid armor count")
		}
	}
	p.Unlocked = 0
	p.Earned = max(p.Earned, p.Bank)
	return p, nil
}
