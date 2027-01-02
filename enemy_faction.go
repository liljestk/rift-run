// Faction allegiance, hostility matrix, active-bubble gating, NPC-vs-NPC combat, and loot anti-farm.
package main

import "slices"

const (
	factionNone       uint8 = 0
	factionSyndicate  uint8 = 1
	factionRemnant    uint8 = 2
	factionReclaimers uint8 = 3
	factionFauna      uint8 = 4
	factionNeutral    uint8 = 5
	factionHub        uint8 = 6

	roleSolo       uint8 = 0
	roleLeader     uint8 = 1
	roleFlanker    uint8 = 2
	roleSuppressor uint8 = 3
	roleAnchor     uint8 = 4

	activeBubbleRadius = 220.0
	npcDamageScale     = 0.65
)

type droneLiving struct {
	Faction       uint8   `json:",omitempty"`
	Variant       uint8   `json:",omitempty"`
	Alert         uint8   `json:",omitempty"`
	Cloak         uint8   `json:",omitempty"`
	Segments      []Point `json:",omitempty"`
	squadID       int
	role          uint8
	homeSiteID    int
	roamCenter    Point
	roamRadius    float64
	waypoint      Point
	hasWaypoint   bool
	pauseTicks    int
	intelTier     uint8
	relocateCool  int
	targetDroneID int
	lastVel       Point
	stuckTicks    int
	lastPos       Point
	cloakBreak    int
	skipDrop      bool
}

func factionsHostile(a, b uint8) bool {
	if a == b || a == factionNone || b == factionNone || a == factionNeutral || b == factionNeutral || a == factionHub || b == factionHub {
		return false
	}
	return a >= factionSyndicate && a <= factionFauna && b >= factionSyndicate && b <= factionFauna
}

func isFactionProtected(d *Drone) bool {
	if d == nil {
		return true
	}
	if isGuardian(d.Kind) || d.Elite != "" || d.zone == "surge" || d.zone == "approach" || d.Kind == outpostTurretKind {
		return true
	}
	return d.Faction == factionNone || d.Faction == factionHub || d.Faction == factionNeutral
}

func (r *Raid) inActiveBubble(at Point) bool {
	if len(r.Players) == 0 {
		return true
	}
	for _, p := range r.Players {
		if p.Status == "live" && p.distance(at) <= activeBubbleRadius {
			return true
		}
	}
	return false
}

func (r *Raid) damageDroneNPC(i, dmg int, ix, iy float64) bool {
	if i < 0 || i >= len(r.Drones) {
		return false
	}
	scaled := max(1, int(float64(dmg)*npcDamageScale+0.5))
	r.Drones[i].skipDrop = true
	killed := r.damageDroneDirect(i, scaled, ix, iy, nil, false, false)
	if !killed && i < len(r.Drones) {
		r.Drones[i].skipDrop = false
	}
	return killed
}

func (r *Raid) acquireRivalDrone(b *Drone) (*Drone, float64) {
	if isFactionProtected(b) {
		return nil, 0
	}
	reach := specFor(b.Kind).SightRange
	var best *Drone
	bestDist := reach + 1
	r.forEachDroneX(b.X-reach, b.X+reach, func(_ int, o *Drone) bool {
		if o.ID == b.ID || o.HP <= 0 || isFactionProtected(o) || !factionsHostile(b.Faction, o.Faction) {
			return true
		}
		if r.quietRoad(o.Point) || (!r.Compact && r.nearSpawn(o.Point)) {
			return true
		}
		if d := b.distance(o.Point); d < bestDist {
			bestDist, best = d, o
		}
		return true
	})
	return best, bestDist
}

func (r *Raid) findDroneByID(id int) (int, *Drone) {
	if id <= 0 {
		return -1, nil
	}
	for i := range r.Drones {
		if r.Drones[i].ID == id {
			return i, &r.Drones[i]
		}
	}
	return -1, nil
}

// onEnemyDestroyed resolves wreck drops (suppressed on NPC-vs-NPC kills to block passive farming).
func (r *Raid) onEnemyDestroyed(pos Point, kind string, source *Pilot, skipDrop bool) {
	if r.handleSpecialWreck(pos, kind) {
		return
	}
	if !skipDrop {
		if r.Tier >= mines && kind != "drifter" && kind != "wyrm" && len(r.Caches) < maxDrops {
			r.Caches = append(r.Caches, Cache{Gear: -1, Point: pos, Parts: parts{Circuits: 1}})
		}
		if kind == "drifter" || kind == "colossus" {
			drops := 1
			if kind == "colossus" {
				drops = 3
			}
			for k := range drops {
				r.dropOre(pos, (float64(k)-float64(drops-1)/2)*oreDropSpacing)
			}
		}
		if kind == "wyrm" {
			r.dropWyrmLoot(pos)
		}
	}
	if source != nil && !specFor(kind).Neutral {
		r.onKill(source, pos)
	}
}

func (r *Raid) dropWyrmLoot(pos Point) {
	for k := range 6 {
		r.dropOre(pos, (float64(k)-2.5)*oreDropSpacing)
	}
	if len(r.Caches) < maxDrops {
		p := parts{Alloy: 2}
		if r.Real && r.Tier == mines {
			p = parts{Circuits: 2}
		} else if r.Real && r.Tier <= foothills {
			p = parts{Scrap: 2}
		}
		r.Caches = append(r.Caches, Cache{Gear: -1, Point: pos, Amber: 6, Parts: p})
	}
}

// dropOre places amber beside a wreck, falling back to the wreck itself when
// the offset is inside rock, and respects the room's ore limit.
func (r *Raid) dropOre(pos Point, dx float64) {
	if len(r.Ore) >= oreLimit {
		return
	}
	at := Point{pos.X + dx, pos.Y - 0.5}
	if r.solid(at.X, at.Y) {
		at = pos
	}
	r.Ore = append(r.Ore, at)
}

// removeDrones deletes non-durable enemies matching hit and runs their
// destruction effects (drops, kill credit for source). It returns the count.
func (r *Raid) removeDrones(source *Pilot, hit func(Drone) bool) int {
	var gone []Drone
	r.Drones = slices.DeleteFunc(r.Drones, func(d Drone) bool {
		if d.durable() || !hit(d) {
			return false
		}
		gone = append(gone, d)
		return true
	})
	for _, d := range gone {
		r.onEnemyDestroyed(d.Point, d.Kind, source, d.skipDrop || source == nil)
	}
	return len(gone)
}
