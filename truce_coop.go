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
)

func init() {
	hookRecordPactExtract = recordPactExtract
}

func pruneExpiredExtracts(r *Raid) {
	for k, exp := range r.raidM4.pactExtracts {
		if r.Ticks <= exp {
			delete(r.raidM4.pactExtracts, k)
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
	baseExitXP, _ := p.extraction().returnXP(p.Bonus > 0)
	p.pilotM4.coopXPBonus = max(1, (baseExitXP+3)/4)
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
			if ally.pilotM4.downedTicks == 0 && ally.distance(at) <= pactCreditRange {
				seen[allyID] = true
				ally.credits.guardian = true
				hookRecordEnemyKill(ally, kind)
			}
		}
	}
}

func (r *Raid) sharePactEliteCredit(at Point, source *Pilot) {
	if source == nil || len(r.raidM4.pacts) == 0 {
		return
	}
	sourceID := r.pilotID(source)
	pactID := r.raidM4.pacts[sourceID]
	for _, allyID := range livePactMembers(r, pactID) {
		if allyID == sourceID {
			continue
		}
		ally := r.Players[allyID]
		if ally.pilotM4.downedTicks == 0 && ally.distance(at) <= pactCreditRange {
			ally.credits.elite = true
			ally.record.EliteKills++
			ally.Kills++
		}
	}
}
