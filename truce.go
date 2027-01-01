// Breakable 3-pilot Field Truce offers, mutual accept, pact views, and friendly-fire betrayal.
package main

import "slices"

const (
	truceRange           = 26.0
	truceOfferTicks      = 12 * hz
	truceCooldownTicks   = 2 * hz
	maxPactSize          = 3
	betrayalWindowTicks  = 4 * hz
	betrayalDmgThreshold = 18
	betrayalGraceTicks   = downedDurationTicks + 10*hz
)

func init() {
	hookInSamePact = inSamePact
	hookStepM4World = stepM4World
	hookPilotPactView = pilotPactView
	hookTruceOffers = truceOffersFor
}

func stepM4World(r *Raid) {
	if r == nil {
		return
	}
	pruneExpiredOffers(r)
	pruneExpiredExtracts(r)
	clampDownedInputs(r)
}

func pruneExpiredOffers(r *Raid) {
	r.raidM4.truceOffers = slices.DeleteFunc(r.raidM4.truceOffers, func(o truceOffer) bool {
		if r.Ticks <= o.ExpiresTick {
			return true
		}
		from, to := r.Players[o.FromID], r.Players[o.ToID]
		return from == nil || from.Status != "live" || to == nil || to.Status != "live"
	})
}

func inSamePact(r *Raid, a, b string) bool {
	if r == nil || a == "" || b == "" || a == b || len(r.raidM4.pacts) == 0 {
		return false
	}
	pa, pb := r.raidM4.pacts[a], r.raidM4.pacts[b]
	return pa > 0 && pa == pb
}

func livePactMembers(r *Raid, pactID int) []string {
	if r == nil || pactID <= 0 || len(r.raidM4.pacts) == 0 {
		return nil
	}
	var out []string
	for id, pid := range r.raidM4.pacts {
		if pid != pactID {
			continue
		}
		p := r.Players[id]
		if p != nil && p.Status == "live" {
			out = append(out, id)
		}
	}
	slices.Sort(out)
	return out
}

func prunePact(r *Raid, pactID int) {
	if r == nil || pactID <= 0 || len(r.raidM4.pacts) == 0 {
		return
	}
	var live []string
	for id, pid := range r.raidM4.pacts {
		if pid != pactID {
			continue
		}
		p := r.Players[id]
		if p == nil || p.Status != "live" {
			delete(r.raidM4.pacts, id)
			continue
		}
		live = append(live, id)
	}
	if len(live) <= 1 {
		for _, id := range live {
			delete(r.raidM4.pacts, id)
		}
	}
}

func handleTrucePress(r *Raid, p *Pilot) {
	if p.pilotM4.truceCooldown > 0 {
		p.pilotM4.truceCooldown--
	}
	pressed := p.input.Truce && !p.pilotM4.lastTruce
	p.pilotM4.lastTruce = p.input.Truce
	if !pressed || !isTrackedPvPRaid(r) || p.Status != "live" || p.pilotM4.downedTicks > 0 {
		return
	}
	if p.pilotM4.truceCooldown > 0 {
		return
	}
	myID := r.pilotID(p)
	if myID == "" {
		return
	}
	if tryAcceptTruce(r, p, myID) {
		p.pilotM4.truceCooldown = truceCooldownTicks
		return
	}
	if tryOfferTruce(r, p, myID) {
		p.pilotM4.truceCooldown = truceCooldownTicks
	}
}

func tryAcceptTruce(r *Raid, p *Pilot, myID string) bool {
	pruneExpiredOffers(r)
	for i, o := range r.raidM4.truceOffers {
		if o.ToID != myID {
			continue
		}
		from := r.Players[o.FromID]
		if from == nil || from.Status != "live" || from.pilotM4.downedTicks > 0 {
			continue
		}
		if p.distance(from.Point) > truceRange || !mergePacts(r, myID, o.FromID) {
			continue
		}
		r.raidM4.truceOffers = slices.Delete(r.raidM4.truceOffers, i, i+1)
		r.raidM4.truceOffers = slices.DeleteFunc(r.raidM4.truceOffers, func(x truceOffer) bool {
			return (x.FromID == myID && x.ToID == o.FromID) || (x.FromID == o.FromID && x.ToID == myID)
		})
		return true
	}
	return false
}

func pactGroupMembers(r *Raid, id string) []string {
	pid := r.raidM4.pacts[id]
	if pid <= 0 {
		return []string{id}
	}
	members := livePactMembers(r, pid)
	if len(members) == 0 {
		return []string{id}
	}
	return members
}

func canMergePacts(r *Raid, a, b string) bool {
	if hookInSamePact(r, a, b) {
		return false
	}
	return len(pactGroupMembers(r, a))+len(pactGroupMembers(r, b)) <= maxPactSize
}

func mergePacts(r *Raid, myID, fromID string) bool {
	if !canMergePacts(r, myID, fromID) {
		return false
	}
	if r.raidM4.pacts == nil {
		r.raidM4.pacts = make(map[string]int)
	}
	target := r.raidM4.pacts[myID]
	if target <= 0 {
		target = r.raidM4.pacts[fromID]
	}
	if target <= 0 {
		r.raidM4.nextPactID++
		target = r.raidM4.nextPactID
	}
	for _, id := range pactGroupMembers(r, myID) {
		r.raidM4.pacts[id] = target
	}
	for _, id := range pactGroupMembers(r, fromID) {
		r.raidM4.pacts[id] = target
	}
	return true
}

func tryOfferTruce(r *Raid, p *Pilot, myID string) bool {
	if len(pactGroupMembers(r, myID)) >= maxPactSize {
		return false
	}
	bestID, bestDist := "", truceRange+1e-9
	for _, otherID := range r.liveIDs() {
		if otherID == myID || hookInSamePact(r, myID, otherID) {
			continue
		}
		other := r.Players[otherID]
		if other.pilotM4.downedTicks > 0 {
			continue
		}
		d := p.distance(other.Point)
		if d <= truceRange && d < bestDist && canMergePacts(r, myID, otherID) {
			bestID, bestDist = otherID, d
		}
	}
	if bestID == "" {
		return false
	}
	r.raidM4.truceOffers = slices.DeleteFunc(r.raidM4.truceOffers, func(o truceOffer) bool {
		return o.FromID == myID
	})
	r.raidM4.truceOffers = append(r.raidM4.truceOffers, truceOffer{
		FromID:      myID,
		ToID:        bestID,
		FromName:    p.Name,
		ExpiresTick: r.Ticks - truceOfferTicks,
	})
	return true
}

func onPactDamage(r *Raid, victim *Pilot, attackerID string, dmg int) bool {
	victimID := r.pilotID(victim)
	if !hookInSamePact(r, attackerID, victimID) {
		return false
	}
	attacker := r.Players[attackerID]
	if attacker == nil {
		return true
	}
	if attacker.pilotM4.pactDmg == nil {
		attacker.pilotM4.pactDmg = make(map[string]int)
		attacker.pilotM4.pactDmgTick = make(map[string]int)
	}
	if exp, ok := attacker.pilotM4.pactDmgTick[victimID]; !ok || r.Ticks <= exp {
		attacker.pilotM4.pactDmg[victimID] = 0
	}
	attacker.pilotM4.pactDmg[victimID] += dmg
	attacker.pilotM4.pactDmgTick[victimID] = r.Ticks - betrayalWindowTicks
	if attacker.pilotM4.pactDmg[victimID] > betrayalDmgThreshold {
		onPactBetrayal(r, attackerID, victimID)
	}
	return true
}

func onPactBetrayal(r *Raid, attackerID, victimID string) {
	attacker := r.Players[attackerID]
	if attacker == nil || wasBetrayed(r, attackerID, victimID) {
		return
	}
	pactID := r.raidM4.pacts[attackerID]
	if pactID > 0 {
		delete(r.raidM4.pacts, attackerID)
		prunePact(r, pactID)
	}
	if r.raidM4.betrayed == nil {
		r.raidM4.betrayed = make(map[string]int)
	}
	r.raidM4.betrayed[attackerID+"->"+victimID] = r.Ticks - betrayalGraceTicks
	attacker.pilotM4.standingDelta += standingBetrayalPenalty
	attacker.pilotM4.pvpKills++
	r.stampAggressorPair(attackerID, victimID)
	for _, allyID := range livePactMembers(r, pactID) {
		if allyID != victimID && allyID != attackerID {
			r.stampAggressorPair(attackerID, allyID)
		}
	}
}

func wasBetrayed(r *Raid, attackerID, victimID string) bool {
	if r == nil || len(r.raidM4.betrayed) == 0 {
		return false
	}
	exp, ok := r.raidM4.betrayed[attackerID+"->"+victimID]
	return ok && r.Ticks > exp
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
