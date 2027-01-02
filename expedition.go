//go:build !js

package main

import (
	"database/sql"
	"encoding/json"
	"errors"
)

// Only checked-out copies are recoverable after a crash. A loss must commit
// before its drops become collectible, so a transfer can never be refunded.
// Fast XP awards. Amber and contract bonus add one XP each on extraction.
const (
	xpPerFind      = 1
	xpPerKill      = 2
	xpExtractBonus = 1
)

// Server-only hook registered by journal.go in WP5.
var hookApplyJournal = func(*Profile, reservation, outcome) {}

type reservation struct {
	Real         bool
	Gear         int
	Armor        outfit
	Grapple      bool
	Gadget       int           `json:",omitempty"`
	Headlamp     bool          `json:",omitempty"`
	DeployBelt   [3]uint8      `json:",omitempty"`
	DeployAmmo   [4]uint8      `json:",omitempty"`
	WeaponMod    *moddedCopy   `json:",omitempty"`
	ArmorLinings [3]moddedCopy `json:",omitempty"`
}

type outcome struct {
	Moves          []itemMove
	Report         RunReport
	Finds, Mission int
	MissionID      string
	Stage          int
	StageDone      bool
	Journal        journalDelta `json:",omitempty"`
}

func (p Profile) checkout(items reservation) (Profile, error) {
	if !items.Real {
		return p, nil
	}
	next := p
	if err := next.checkoutUtilities(items); err != nil {
		return p, err
	}
	if items.Gear != 0 {
		if !p.Career.eligible(weaponKey(items.Gear)) || p.Stash[items.Gear] <= 0 {
			return p, errors.New("weapon unavailable")
		}
		next.Stash[items.Gear]--
	}
	for slot, id := range items.Armor {
		if id == 0 {
			continue
		}
		if !p.Career.eligible(plateKey(id)) || armorShop[id-1].Slot != slot || p.Locker[id-1] <= 0 {
			return p, errors.New("armor unavailable")
		}
		next.Locker[id-1]--
	}
	checkoutModCopies(&next, items.WeaponMod, items.ArmorLinings, items.Gear, items.Armor)
	return next, nil
}

func (p *Profile) checkoutUtilities(items reservation) error {
	if items.Grapple {
		if p.Career.Hooks < 1 || !p.Career.eligible("hook") {
			return errors.New("hook unavailable")
		}
		p.Career.Hooks--
	}
	if items.Gadget > 0 {
		if items.Gadget > gadgetSlots || p.Career.Gadgets[items.Gadget-1] < 1 || !p.Career.eligible(gadgetKey(items.Gadget)) {
			return errors.New("gadget unavailable")
		}
		p.Career.Gadgets[items.Gadget-1]--
	}
	return checkoutM2Loadout(p, items.Headlamp, items.DeployBelt, items.DeployAmmo)
}

func (l *ledger) begin(key, id string, expected Profile, items reservation) (Profile, error) {
	if items.Real && items.WeaponMod == nil && items.ArmorLinings == ([armorSlots]moddedCopy{}) {
		items.WeaponMod, items.ArmorLinings = peekModCopies(expected.Career, items.Gear, items.Armor)
	}
	next, err := expected.checkout(items)
	if err != nil {
		return expected, err
	}
	err = l.transact(func(tx *sql.Tx) error {
		current, err := loadProfile(tx, key)
		if err != nil {
			return err
		}
		if current != expected {
			return errors.New("profile changed before deployment")
		}
		raw, err := json.Marshal(items)
		if err != nil {
			return err
		}
		if _, err = tx.Exec("INSERT INTO expeditions(id,owner,reserved) VALUES(?,?,?)", id, key, raw); err != nil {
			return err
		}
		if _, err = tx.Exec("DELETE FROM recoveries WHERE owner=?", key); err != nil {
			return err
		}
		if err = reserveCopies(tx, id, items); err != nil {
			return err
		}
		return saveProfile(tx, key, next)
	})
	if err != nil {
		return expected, err
	}
	return next, nil
}

// restore returns copies to storage. IDs outside the catalog are ignored so a
// corrupt journal cannot crash recovery.
func (p *Profile) restore(weapons []int, armor outfit) {
	for _, id := range weapons {
		if physicalWeapon(id) {
			p.Stash[id]++
		}
	}
	for _, id := range armor {
		if id > 0 && id <= len(p.Locker) {
			p.Locker[id-1]++
		}
	}
}

func (p *Profile) apply(items reservation, result outcome) RunReport {
	rep := result.Report
	switch {
	case rep.Outcome == "interrupted":
		if items.Real {
			p.restore([]int{items.Gear}, items.Armor)
			if items.Grapple {
				p.Career.Hooks++
			}
			if items.Gadget > 0 && items.Gadget <= gadgetSlots {
				p.Career.Gadgets[items.Gadget-1]++
			}
			refundM2Loadout(p, items.Headlamp, items.DeployBelt, items.DeployAmmo)
			restoreModCopies(p, items.WeaponMod, items.ArmorLinings)
		}
	case rep.Cause == "disconnect":
		// Voluntary disconnect forfeits the loadout and grants no XP, but still settles Standing penalties.
		if items.Real && !rep.Compact {
			rep.Real = true
			hookSettleStanding(p, &rep)
		}
	case !items.Real:
		rep.XP = result.Finds*xpPerFind + xpPerKill*rep.Kills
		if rep.Outcome == "extracted" {
			rep.XP += rep.Amber + rep.Bonus + xpExtractBonus
		}
		p.XP += rep.XP
	default:
		p.applyReal(&rep, items, result)
	}
	hookApplyJournal(p, items, result)
	p.advanceCampaign(result.Stage, result.StageDone, rep.Outcome == "extracted" && rep.Cause != "disconnect")
	return rep
}

// missionID resolves a journaled result. Older journals only stored an index.
func (o outcome) missionID() string {
	if o.MissionID != "" {
		return o.MissionID
	}
	if o.Mission >= 0 && o.Mission < len(contracts) {
		return contracts[o.Mission].ID
	}
	return ""
}

func (l *ledger) settle(key, id string, result outcome) (Profile, RunReport, error) {
	// Journal the server's frozen result first. A crash between this commit
	// and the payout resumes settlement instead of refunding the loadout.
	raw, err := json.Marshal(result)
	if err != nil {
		return Profile{}, RunReport{}, err
	}
	if err = l.stage(key, id, result, raw); err != nil {
		return Profile{}, RunReport{}, err
	}
	return l.finish(key, id)
}

// abandon closes an expedition without a journaled result. finishRun then
// refunds the reserved checkout, the same path crash recovery takes.
func (l *ledger) abandon(key, id string) (Profile, RunReport, error) {
	return l.finish(key, id)
}

func (l *ledger) finish(key, id string) (Profile, RunReport, error) {
	var next Profile
	var rep RunReport
	err := l.transact(func(tx *sql.Tx) error {
		var err error
		next, rep, err = finishRun(tx, key, id)
		return err
	})
	return next, rep, err
}

func finishRun(tx *sql.Tx, key, id string) (Profile, RunReport, error) {
	var reserved, pending, receipt []byte
	var rep RunReport
	p, err := loadProfile(tx, key)
	if err != nil {
		return p, rep, err
	}
	err = tx.QueryRow("SELECT reserved,pending,receipt FROM expeditions WHERE id=? AND owner=?", id, key).Scan(&reserved, &pending, &receipt)
	if err != nil {
		return p, rep, err
	}
	if receipt != nil {
		err = json.Unmarshal(receipt, &rep)
		return p, rep, err
	}
	var items reservation
	if err = json.Unmarshal(reserved, &items); err != nil {
		return p, rep, err
	}
	result := outcome{Report: RunReport{Outcome: "interrupted"}}
	if pending != nil {
		if err = json.Unmarshal(pending, &result); err != nil {
			return p, rep, err
		}
	}
	if pending == nil {
		if err = refundCopies(tx, id, items); err != nil {
			return p, rep, err
		}
	}
	if err = payPrize(tx, &p, id, items.Real, &result.Report); err != nil {
		return p, rep, err
	}
	rep = p.apply(items, result)
	if err = recordCommunityRunTx(tx, key, id, items.Real, &rep, communityClock()); err != nil {
		return p, rep, err
	}
	if len(rep.LiquidatedWeapons) > 0 {
		if err = markLiquidatedWeapons(tx, id, rep.LiquidatedWeapons); err != nil {
			return p, rep, err
		}
	}
	if err = saveProfile(tx, key, p); err != nil {
		return p, rep, err
	}
	raw, err := json.Marshal(rep)
	if err != nil {
		return p, rep, err
	}
	_, err = tx.Exec("UPDATE expeditions SET pending=NULL,receipt=? WHERE id=?", raw, id)
	return p, rep, err
}

func recoverActive(tx *sql.Tx) error {
	for {
		var key, id string
		err := tx.QueryRow("SELECT owner,id FROM expeditions WHERE receipt IS NULL LIMIT 1").Scan(&key, &id)
		if errors.Is(err, sql.ErrNoRows) {
			return nil
		}
		if err != nil {
			return err
		}
		if _, err = tx.Exec("INSERT OR REPLACE INTO recoveries(owner,run) VALUES(?,?)", key, id); err != nil {
			return err
		}
		_, _, err = finishRun(tx, key, id)
		if err != nil {
			return err
		}
	}
}
