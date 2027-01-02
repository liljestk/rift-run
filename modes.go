// Both hosts use the same admission policy. Only the hub mutates the pool.
// Each pilot is in exactly one map, either in the lobby or in an expedition.
package main

import "slices"

type roomKey struct {
	real, compact bool
	tier          int
	sectorID      string
	riftRank      int
}
type roomPool struct {
	lobby  *Raid
	active []*Raid
	seed   uint64
	recent map[roomKey]int
}

func newRooms(seed uint64) roomPool {
	return roomPool{lobby: newRaid(seed), seed: seed, recent: make(map[roomKey]int)}
}

func (pool *roomPool) locate(id string) *Raid {
	for _, r := range pool.active {
		if r.Players[id] != nil {
			return r
		}
	}
	return pool.lobby
}

func (pool *roomPool) step() bool {
	advanced := false
	for _, r := range pool.active {
		if !finished(r) {
			r.step()
			advanced = true
		}
	}
	return advanced
}

// Move debriefs to the lobby without retaining an empty world's terrain.
func (pool *roomPool) prune() {
	pool.active = slices.DeleteFunc(pool.active, func(r *Raid) bool {
		for id, p := range r.Players {
			if p.Status != "live" && p.Status != "spectating" {
				pool.lobby.Players[id] = p
				delete(r.Players, id)
			}
		}
		if len(r.Players) > 0 {
			return false
		}
		pool.recent[roomKey{r.Real, r.Compact, r.Tier, r.SectorID, r.raidM5.riftRank}] = r.peak
		return true
	})
}

func estimatedDistricts(population int) int {
	if population > 8 {
		return 8
	}
	return defaultDistricts
}

func (r *Raid) matchesRoom(key roomKey, post string) bool {
	return r.accepts(post) && r.Real == key.real && r.Compact == key.compact &&
		r.Tier == key.tier && r.SectorID == key.sectorID && r.raidM5.riftRank == key.riftRank
}

func (pool *roomPool) destination(key roomKey, post string) (*Raid, Point) {
	f := formatForKey(key)
	expected := pool.recent[key]
	var best *Raid
	var spawn Point
	for _, r := range pool.active {
		if !r.matchesRoom(key, post) {
			continue
		}
		expected = max(expected, r.peak)
		n := r.occupancy()
		if n == 0 || n >= f.Capacity || r.Ticks < f.AdmitSeconds*hz {
			continue
		}
		if best != nil && best.occupancy() >= n {
			continue
		}
		if spot, ok := r.freeStart(); ok {
			best = r
			spawn = spot
		}
	}
	if best != nil {
		return best, spawn
	}
	pool.seed++
	fresh := regionalRaid(pool.seed, key, estimatedDistricts(expected))
	pool.active = append(pool.active, fresh)
	return fresh, fresh.Starts[0]
}

func (r *Raid) occupancy() int {
	n := 0
	for _, p := range r.Players {
		if p.Status == "live" || p.Status == "spectating" {
			n++
		}
	}
	return n
}

func (pool *roomPool) sectorPopBands() map[string]string {
	counts := make(map[string]int, len(content.Sectors.Entries))
	for _, r := range pool.active {
		if r.Real && !r.Compact && r.SectorID != "" {
			counts[r.SectorID] += r.occupancy()
		}
	}
	bands := make(map[string]string, len(content.Sectors.Entries))
	for _, sec := range content.Sectors.Entries {
		bands[sec.ID] = fuzzyPopBand(counts[sec.ID])
	}
	return bands
}

func (pool *roomPool) join(id string, p *Pilot, in Input) {
	delete(pool.locate(id).Players, id)
	tier := p.districtTier(in.Real)
	sectorID := ""
	riftRank := 0
	if in.Real && in.Mode != modeVault {
		if in.RiftRank > 0 && in.RiftRank <= maxRiftRank {
			riftRank = in.RiftRank
		}
		if sec, ok := sectorByID(in.SectorID); ok {
			sectorID, tier = sec.ID, sec.Tier
		} else if riftRank > 0 {
			sectorID, tier = "blackout_citadel", depths
		} else {
			sectorID = defaultSectorForTier(tier)
		}
	}
	r, spot := pool.destination(roomKey{in.Real, in.Mode == modeVault, tier, sectorID, riftRank}, in.Posting)
	delete(r.bossDamage, id)
	p.Point = spot
	p.input = in
	p.home = spot
	r.Players[id] = p
	r.peak = max(r.peak, r.occupancy())
}

func (r *Raid) freeStart() (Point, bool) {
	for _, spot := range r.Starts {
		if r.solid(spot.X, spot.Y) || !r.solid(spot.X, spot.Y+4) {
			continue
		}
		occupied := false
		for _, p := range r.Players {
			if p.Status == "live" && (spot == p.home || spot.distance(p.Point) < 4) {
				occupied = true
				break
			}
		}
		if !occupied {
			return spot, true
		}
	}
	return Point{}, false
}
