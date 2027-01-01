//go:build !js

// Each source of a copy can be consumed once. A drop can become the next
// source only after its owner has a durable loss receipt.
package main

import (
	"database/sql"
	"encoding/json"
	"errors"
	"strings"
)

var errCustody = errors.New("equipment custody mismatch")

func writeMove(tx *sql.Tx, id string, m itemMove) error {
	const insert = "INSERT INTO item_moves(token,source,run,kind,item,action) VALUES(?,?,?,?,?,?)"
	_, err := tx.Exec(insert, m.Token, m.Source, id, m.Kind, m.Item, m.Action)
	return err
}

func reserveCopies(tx *sql.Tx, id string, items reservation) error {
	if !items.Real {
		return nil
	}
	book := startBookFull(id, items.Gear, items.Armor, items.Gadget)
	if items.Gear >= loanerWeapons {
		move := itemMove{copyRef{book.weapons[0].Token, "stash"}, "weapon", items.Gear, "checkout"}
		if err := writeMove(tx, id, move); err != nil {
			return err
		}
	}
	for i, armor := range items.Armor {
		if armor == 0 {
			continue
		}
		move := itemMove{copyRef{book.armor[i].Token, "stash"}, "armor", armor, "checkout"}
		if err := writeMove(tx, id, move); err != nil {
			return err
		}
	}
	if items.Gadget > 0 && items.Gadget <= gadgetSlots {
		move := itemMove{copyRef{book.gadget.Token, "stash"}, "gadget", items.Gadget, "checkout"}
		if err := writeMove(tx, id, move); err != nil {
			return err
		}
	}
	return nil
}

// Legacy active checkouts have no per-copy rows. Their reserved quantities
// are still restored by the original recovery path.
func refundCopies(tx *sql.Tx, id string, items reservation) error {
	if !items.Real {
		return nil
	}
	const refund = `INSERT INTO item_moves(token,source,run,kind,item,action)
 SELECT token,'checkout',run,kind,item,'refunded' FROM item_moves WHERE run=? AND source='stash'`
	_, err := tx.Exec(refund, id)
	return err
}

func (l *ledger) stage(key, id string, result outcome, raw []byte) error {
	return l.transact(func(tx *sql.Tx) error {
		var reserved []byte
		var recorded bool
		const get = "SELECT reserved,pending IS NOT NULL OR receipt IS NOT NULL FROM expeditions WHERE id=? AND owner=?"
		if err := tx.QueryRow(get, id, key).Scan(&reserved, &recorded); err != nil || recorded {
			return err
		}
		var items reservation
		if err := json.Unmarshal(reserved, &items); err != nil {
			return err
		}
		if items.Real {
			if err := recordTransfers(tx, id, result); err != nil {
				return err
			}
		}
		_, err := tx.Exec("UPDATE expeditions SET pending=? WHERE id=?", raw, id)
		return err
	})
}

func recordTransfers(tx *sql.Tx, id string, result outcome) error {
	if err := validateHaul(result); err != nil {
		return err
	}
	var remaining int
	if err := tx.QueryRow("SELECT count(*) FROM item_moves WHERE run=? AND source='stash'", id).Scan(&remaining); err != nil {
		return err
	}
	for _, m := range result.Moves {
		if err := verifySource(tx, id, m); err != nil {
			return err
		}
		if m.Source == "checkout" {
			remaining--
		}
		if err := writeMove(tx, id, m); err != nil {
			return err
		}
	}
	if remaining != 0 {
		return errCustody
	}
	return nil
}

func verifySource(tx *sql.Tx, id string, m itemMove) error {
	switch m.Source {
	case "world":
		if !strings.Contains(m.Token, "/loot/") {
			return errCustody
		}
		return nil
	case "checkout":
		const held = "SELECT 1 FROM item_moves WHERE token=? AND run=? AND kind=? AND item=? AND action='checkout'"
		var ok int
		return custodyRow(tx.QueryRow(held, m.Token, id, m.Kind, m.Item).Scan(&ok))
	default:
		donor, ok := strings.CutPrefix(m.Source, "drop/")
		if !ok || donor == id {
			return errCustody
		}
		const lost = `SELECT 1 FROM item_moves m JOIN expeditions e ON m.run=e.id
 WHERE m.token=? AND m.run=? AND m.kind=? AND m.item=? AND m.action='dropped' AND e.receipt IS NOT NULL`
		var found int
		return custodyRow(tx.QueryRow(lost, m.Token, donor, m.Kind, m.Item).Scan(&found))
	}
}

// custodyRow reports a missing source row as a custody mismatch, not a storage fault.
func custodyRow(err error) error {
	if errors.Is(err, sql.ErrNoRows) {
		return errCustody
	}
	return err
}

func validateHaul(result outcome) error {
	var banked, expected Profile
	if len(result.Moves) > maxDrops+bagLimit+len(outfit{})*2 {
		return errCustody
	}
	for _, m := range result.Moves {
		if !m.valid() {
			return errCustody
		}
		if m.Action != "banked" {
			continue
		}
		if m.Kind == "weapon" {
			banked.Stash[m.Item]++
		} else if m.Kind == "armor" {
			banked.Locker[m.Item-1]++
		} else if m.Kind == "gadget" {
			banked.Career.Gadgets[m.Item-1]++
		}
	}
	if result.Report.Outcome == "extracted" {
		if err := addExtractedExpected(&expected, result.Report); err != nil {
			return err
		}
	}
	if expected != banked {
		return errCustody
	}
	return nil
}

func addExtractedExpected(expected *Profile, rep RunReport) error {
	if err := checkEquipment(rep); err != nil {
		return err
	}
	expected.restore(rep.Weapons, rep.Armor)
	for _, id := range rep.PackedArmor {
		expected.Locker[id-1]++
	}
	if rep.Gadget > 0 && rep.GadgetCharges > 0 && rep.Gadget <= gadgetSlots {
		expected.Career.Gadgets[rep.Gadget-1]++
	}
	return addPackWeaponsExpected(expected, rep.PackLoot)
}

func addPackWeaponsExpected(expected *Profile, items []packItem) error {
	for _, item := range items {
		if item.ToolID > 0 {
			if !physicalWeapon(item.ToolID) {
				return errCustody
			}
			expected.Stash[item.ToolID] += item.Qty
		} else if item.ArmorID > 0 {
			if item.ArmorID > len(armorShop) {
				return errCustody
			}
			expected.Locker[item.ArmorID-1] += item.Qty
		}
	}
	return nil
}

func checkEquipment(rep RunReport) error {
	if len(rep.Weapons)+len(rep.PackedArmor) > bagLimit {
		return errCustody
	}
	for _, id := range rep.Weapons {
		if !physicalWeapon(id) {
			return errCustody
		}
	}
	for _, id := range rep.PackedArmor {
		if id <= 0 || id > len(armorShop) {
			return errCustody
		}
	}
	for slot, id := range rep.Armor {
		if id < 0 || id > len(armorShop) || id != 0 && armorShop[id-1].Slot != slot {
			return errCustody
		}
	}
	return nil
}

// maxTokenBytes bounds a journaled copy identity.
const maxTokenBytes = 128

func (m itemMove) valid() bool {
	if m.Token == "" || len(m.Token) > maxTokenBytes || !m.validAction() {
		return false
	}
	return m.Kind == "weapon" && physicalWeapon(m.Item) ||
		m.Kind == "armor" && m.Item >= 1 && m.Item <= len(armorShop) ||
		m.Kind == "gadget" && m.Item >= 1 && m.Item <= gadgetSlots
}

func (m itemMove) validAction() bool {
	switch m.Action {
	case "banked", "dropped", "discarded":
		return true
	case "sold":
		return m.Kind == "weapon"
	case "broken", "replaced":
		return m.Kind == "armor"
	case "consumed":
		return m.Kind == "gadget"
	}
	return false
}

func markLiquidatedWeapons(tx *sql.Tx, run string, ids []int) error {
	const update = `UPDATE item_moves SET action='sold' WHERE rowid IN (
		SELECT rowid FROM item_moves WHERE run=? AND kind='weapon' AND item=? AND action='banked'
		ORDER BY CASE source WHEN 'world' THEN 0 WHEN 'checkout' THEN 2 ELSE 1 END, rowid
		LIMIT 1
	)`
	for _, id := range ids {
		if _, err := tx.Exec(update, run, id); err != nil {
			return err
		}
	}
	return nil
}
