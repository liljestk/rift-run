// Field Pact co-op extraction bonuses and shared Guardian/Elite kill credit.
package main

import (
	"strconv"
	"strings"
)

const (
	coopExtractWindowTicks    = 30 * hz
	coopNearExitRange         = 20.0
	standingCoopExtractReward = 10
	pactCreditRange           = 48.0
	pactSupportWindowTicks    = 10 * hz
)

func init() {
	hookRecordPactExtract = recordPactExtract
	hookPilotPactView = pilotPactView
	hookTruceOffers = truceOffersFor
}

func pruneExpiredExtracts(r *Raid) {
	for k, exp := range r.raidM4.pactExtracts {
		if r.Ticks <= exp {
			delete(r.raidM4.pactExtracts, k)
		}
	}
	for k, exp := range r.raidM4.pactSupport {
		if r.Ticks <= exp {
			delete(r.raidM4.pactSupport, k)
		}
	}
}

func (r *Raid) recordPactTargetHit(d *Drone, source *Pilot) {
	if r == nil || d == nil || source == nil || d.ID <= 0 || (!isGuardian(d.Kind) && d.Elite == "") {
		return
	}
	sourceID := r.pilotID(source)
	if sourceID == "" {
		return
	}
	if r.raidM4.targetDamagers == nil {
		r.raidM4.targetDamagers = make(map[string]bool)
	}
	r.raidM4.targetDamagers[strconv.Itoa(d.ID)+":"+sourceID] = true
}

func recordPactSupport(r *Raid, helperID, recipientID string) {
	if r == nil || helperID == "" || recipientID == "" || helperID == recipientID {
		return
	}
	if r.raidM4.pactSupport == nil {
		r.raidM4.pactSupport = make(map[string]int)
	}
	r.raidM4.pactSupport[helperID+"->"+recipientID] = r.Ticks - pactSupportWindowTicks
}

func hasPactSupport(r *Raid, helperID, recipientID string) bool {
	if r == nil || len(r.raidM4.pactSupport) == 0 {
		return false
	}
	exp, ok := r.raidM4.pactSupport[helperID+"->"+recipientID]
	return ok && r.Ticks > exp
}

func clearTargetDamagers(r *Raid, targetID int) {
	if r == nil || targetID <= 0 || len(r.raidM4.targetDamagers) == 0 {
		return
	}
	prefix := strconv.Itoa(targetID) + ":"
	for k := range r.raidM4.targetDamagers {
		if strings.HasPrefix(k, prefix) {
			delete(r.raidM4.targetDamagers, k)
		}
	}
}

func recordPactExtract(r *Raid, p *Pilot, exitID int) {
	if !isTrackedPvPRaid(r) || p == nil || exitID == 0 {
		return
	}
	myID := r.pilotID(p)
	pactID := r.raidM4.pacts[myID]
	if myID == "" || pactID <= 0 {
		return
	}
	if r.raidM4.pactExtracts == nil {
		r.raidM4.pactExtracts = make(map[string]int)
	}
	exitPos, ok := exitPoint(r, exitID)
	award := hasRecentPactExtract(r, pactID, exitID, myID) || (ok && hasNearPactPartner(r, pactID, myID, exitPos))
	key := strconv.Itoa(pactID) + ":" + strconv.Itoa(exitID) + ":" + myID
	r.raidM4.pactExtracts[key] = r.Ticks - coopExtractWindowTicks
	if award {
		awardCoopExtract(p)
	}
}

func exitPoint(r *Raid, exitID int) (Point, bool) {
	for _, group := range [][]Gate{r.Gates, r.exits} {
		for _, g := range group {
			if g.ID == exitID {
				return g.Point, true
			}
		}
	}
	return Point{}, false
}

func hasRecentPactExtract(r *Raid, pactID, exitID int, myID string) bool {
	prefix := strconv.Itoa(pactID) + ":" + strconv.Itoa(exitID) + ":"
	for k, exp := range r.raidM4.pactExtracts {
		if r.Ticks > exp && strings.HasPrefix(k, prefix) && strings.TrimPrefix(k, prefix) != myID {
			return true
		}
	}
	return false
}

func hasNearPactPartner(r *Raid, pactID int, myID string, at Point) bool {
	for _, allyID := range livePactMembers(r, pactID) {
		if allyID == myID {
			continue
		}
		ally := r.Players[allyID]
		if ally != nil && ally.pilotM4.downedTicks == 0 && ally.distance(at) <= coopNearExitRange {
			return true
		}
	}
	return false
}

func awardCoopExtract(p *Pilot) {
	if p.pilotM4.coopAwarded {
		return
	}
	p.pilotM4.coopAwarded = true
	p.pilotM4.standingGain += standingCoopExtractReward
}

func (r *Raid) sharePactBossCredit(at Point, kind string, credited []string) {
	if len(r.raidM4.pacts) == 0 {
		return
	}
	seen := make(map[string]bool, len(credited))
	for _, id := range credited {
		seen[id] = true
	}
	for _, id := range credited {
		pactID := r.raidM4.pacts[id]
		for _, allyID := range livePactMembers(r, pactID) {
			if seen[allyID] {
				continue
			}
			ally := r.Players[allyID]
			assisted := r.bossDamage[allyID] > 0 || hasPactSupport(r, allyID, id)
			if assisted && ally.pilotM4.downedTicks == 0 && ally.distance(at) <= pactCreditRange {
				seen[allyID] = true
				ally.credits.guardian = true
				hookRecordEnemyKill(ally, kind)
			}
		}
	}
}

func (r *Raid) sharePactEliteCredit(eliteID int, at Point, source *Pilot) {
	defer clearTargetDamagers(r, eliteID)
	if source == nil || len(r.raidM4.pacts) == 0 {
		return
	}
	sourceID := r.pilotID(source)
	pactID := r.raidM4.pacts[sourceID]
	prefix := strconv.Itoa(eliteID) + ":"
	for _, allyID := range livePactMembers(r, pactID) {
		if allyID == sourceID {
			continue
		}
		ally := r.Players[allyID]
		hitTarget := eliteID > 0 && r.raidM4.targetDamagers[prefix+allyID]
		assisted := hitTarget || hasPactSupport(r, allyID, sourceID)
		if assisted && ally.pilotM4.downedTicks == 0 && ally.distance(at) <= pactCreditRange {
			ally.credits.elite = true
			ally.record.EliteKills++
			ally.Kills++
		}
	}
}

func pilotPactView(r *Raid, p *Pilot) *pactView {
	if !isTrackedPvPRaid(r) || p == nil {
		return nil
	}
	pactID := r.raidM4.pacts[r.pilotID(p)]
	members := livePactMembers(r, pactID)
	if len(members) < 2 {
		return nil
	}
	return &pactView{ID: pactID, Members: members}
}

func truceOffersFor(r *Raid, p *Pilot) []truceOfferView {
	if !isTrackedPvPRaid(r) || p == nil || len(r.raidM4.truceOffers) == 0 {
		return nil
	}
	myID := r.pilotID(p)
	var out []truceOfferView
	for _, o := range r.raidM4.truceOffers {
		if o.ToID == myID && r.Ticks > o.ExpiresTick {
			sec := max(1, (r.Ticks-o.ExpiresTick+hz-1)/hz)
			out = append(out, truceOfferView{FromID: o.FromID, FromName: o.FromName, Sec: sec})
		}
	}
	return out
}
