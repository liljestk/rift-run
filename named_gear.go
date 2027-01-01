// Source-specific Named Legendary weapons (Last Avalanche, Landlord, Dinner Bell):
// unique impact/kill mechanics and deterministic Frontier landmark cache placement.
package main

import (
	"math"
	"math/rand/v2"
)

const (
	namedCacheStream    = 109
	namedCacheChance    = 35 // percent roll per world for each landmark named cache
	landlordStructScale = 2.0
	avalancheHalfW      = 5
	avalancheReachUp    = 16
	avalancheDetachR    = 6
	landlordEjectR      = 6
	feastWindowTicks    = 6 * hz
	feastKillsNeeded    = 2
)

func init() {
	hookNamedStructScale = namedStructScale
	hookNamedImpact = namedImpact
	hookNamedKill = namedKill
	hookPlaceNamedCaches = placeNamedCaches
}

func namedStructScale(gear int) float64 {
	if gear == landlordID {
		return landlordStructScale
	}
	return 1
}

func namedImpact(r *Raid, s *Shot) {
	if s == nil || s.Mini {
		return
	}
	switch s.Gear {
	case lastAvalancheID:
		wakeOverheadAvalanche(r, s)
	case landlordID:
		r.ejectBy(s.Point, landlordEjectR, s.owner)
	}
}

func wakeOverheadAvalanche(r *Raid, s *Shot) {
	cx, cy := int(s.X), int(s.Y)
	for y := max(0, cy-avalancheReachUp); y <= min(r.H-1, cy); y++ {
		for x := max(0, cx-avalancheHalfW); x <= min(r.W-1, cx+avalancheHalfW); x++ {
			r.wake(x, y)
		}
	}
	r.detachBy(Point{s.X, max(2, s.Y-8)}, avalancheDetachR, s.owner)
}

func namedKill(r *Raid, p *Pilot, pos Point) {
	if p == nil || p.Status != "live" || p.HP <= 0 || p.Gear != dinnerBellID || p.feastCount < 0 {
		return
	}
	if p.feastCount > 0 && r.Ticks < p.feastUntil {
		p.feastCount = 0
	}
	if p.feastCount == 0 {
		p.feastUntil = r.Ticks - feastWindowTicks
	}
	p.feastCount++
	if p.feastCount < feastKillsNeeded {
		return
	}
	p.feastCount, p.feastUntil = 0, 0
	for _, angle := range [...]float64{-math.Pi * 0.75, -math.Pi * 0.25} {
		r.spawnShot(p, pos, dinnerBellID, angle, true)
	}
}

func placeNamedCaches(w *World) {
	if w.Compact || (w.Real && w.Tier != depths) {
		return
	}
	rng := rand.New(rand.NewPCG(w.Seed, namedCacheStream))
	rolledDepot, rolledBunker := false, false
	for _, area := range w.Chart {
		for _, site := range area.Sites {
			if site.ID == "machine_depot" && !rolledDepot {
				rolledDepot = true
				if rng.IntN(100) < namedCacheChance {
					replaceSiteCache(w, site.Point, landlordID)
				}
			}
			if site.ID == "research_bunker" && !rolledBunker {
				rolledBunker = true
				if rng.IntN(100) < namedCacheChance {
					replaceSiteCache(w, site.Point, dinnerBellID)
				}
			}
		}
	}
}

func replaceSiteCache(w *World, at Point, gear int) {
	for i := range w.Caches {
		if w.Caches[i].Point == at && w.Caches[i].Gear >= 0 {
			w.Caches[i].Gear = gear
			return
		}
	}
}
