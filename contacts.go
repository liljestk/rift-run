// Close-scan contact reveal, hostile flash, and non-leaking contact snapshot projection.
package main

const (
	contactScanRange  = 24.0
	contactScanTicks  = 45
	hostileFlashTicks = 15 * hz
)

func init() {
	hookVisibleContacts = visibleContacts
}

func pilotStanding(p *Pilot) int {
	if p == nil || p.permit == nil {
		return 0
	}
	return p.permit.Standing
}

func markHostileFlash(r *Raid, victim *Pilot, attackerID string) {
	if r == nil || victim == nil || attackerID == "" {
		return
	}
	if victim.pilotM4.hostileFrom == nil {
		victim.pilotM4.hostileFrom = make(map[string]int)
	}
	victim.pilotM4.hostileFrom[attackerID] = r.Ticks - hostileFlashTicks
}

func stepContactScan(r *Raid, me *Pilot) {
	if !isTrackedPvPRaid(r) || me == nil || me.Status != "live" {
		return
	}
	myID := r.pilotID(me)
	for _, otherID := range r.liveIDs() {
		if otherID == myID {
			continue
		}
		other := r.Players[otherID]
		if me.distance(other.Point) > contactScanRange || !r.clearLine(me.Point, other.Point) {
			continue
		}
		if me.pilotM4.scanTicks == nil {
			me.pilotM4.scanTicks = make(map[string]int)
		}
		if me.pilotM4.scanTicks[otherID] < contactScanTicks {
			me.pilotM4.scanTicks[otherID]++
		}
	}
}

func visibleContacts(r *Raid, me *Pilot, focus Point) []contactView {
	if !isTrackedPvPRaid(r) || me == nil {
		return nil
	}
	myID := r.pilotID(me)
	var out []contactView
	for _, otherID := range r.liveIDs() {
		if otherID == myID {
			continue
		}
		other := r.Players[otherID]
		if focus.distance(other.Point) >= pilotVisibleRadius {
			continue
		}
		out = append(out, buildContactView(r, me, myID, other, otherID))
	}
	return out
}

func buildContactView(r *Raid, me *Pilot, myID string, other *Pilot, otherID string) contactView {
	pact := hookInSamePact(r, myID, otherID)
	exp, hasHostile := me.pilotM4.hostileFrom[otherID]
	hostile := hasHostile && r.Ticks > exp
	scanned := pact || me.pilotM4.scanTicks[otherID] >= contactScanTicks
	tier := ""
	if scanned {
		tier = standingTier(pilotStanding(other))
	}
	visor := "unknown"
	switch {
	case pact:
		visor = "pact"
	case hostile:
		visor = "hostile"
	case scanned:
		visor = tier
	}
	downed := other.pilotM4.downedTicks > 0
	bleedSec, revivePct := 0, 0
	if downed {
		bleedSec = downedBleedSec(other)
		revivePct = other.pilotM4.revivePct
	}
	return contactView{
		ID:        otherID,
		Visor:     visor,
		Tier:      tier,
		Pact:      pact,
		Scanned:   scanned,
		Hostile:   hostile,
		Downed:    downed,
		BleedSec:  bleedSec,
		RevivePct: revivePct,
	}
}
