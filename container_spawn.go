// Sector-matched grounded multi-item container placement.
package main

import "math/rand/v2"

const (
	containerMinCount   = 18
	containerMaxCount   = 24
	containerStartClear = 16.0
	containerSpacing    = 6.0
	containerMaxItems   = 4
)

var (
	surfaceContainerKinds = []string{"toolbox", "armory_case", "server_rack", "medical_pouch", "ammo_tin"}
	entryContainerKinds   = []string{"toolbox", "medical_pouch", "ammo_tin", "armory_case"}
	deepContainerKinds    = []string{"ore_seam", "toolbox", "medical_pouch", "ammo_tin", "server_rack"}
)

func populateSectorContainers(w *World, rng *rand.Rand, sec sectorDef) {
	if !w.Real || w.W == 0 || w.H == 0 {
		return
	}
	target := containerMinCount + rng.IntN(containerMaxCount-containerMinCount+1)
	if sec.Chapter >= 2 {
		w.placeSectorVaultSafe(rng, sec)
	}
	w.placePOIContainers(rng, sec, target)
	w.placeEntrywayContainers(rng, sec, target)
	w.placeStrataContainers(rng, sec, target)
	if sec.Chapter >= 2 && !hasLockedVaultSafe(w.containers) {
		w.forceFallbackVaultSafe(rng, sec)
	}
	if sec.Chapter >= 2 {
		w.ensureVaultKeycard()
	}
}

func hasLockedVaultSafe(list []lootContainer) bool {
	for _, c := range list {
		if c.Kind == "vault_safe" && c.Locked {
			return true
		}
	}
	return false
}

func hasUnlockedVaultKeycard(list []lootContainer) bool {
	for _, c := range list {
		if c.Locked {
			continue
		}
		for _, it := range c.Items {
			if it.DefID == "vault_keycard" && it.Qty > 0 {
				return true
			}
		}
	}
	return false
}

func (w *World) ensureVaultKeycard() {
	if hasUnlockedVaultKeycard(w.containers) {
		return
	}
	best := pickKeycardHost(w.containers)
	if best < 0 {
		return
	}
	key := makeLootPackItem("vault_keycard", 1)
	if len(w.containers[best].Items) < containerMaxItems {
		w.containers[best].Items = append(w.containers[best].Items, key)
		return
	}
	w.containers[best].Items[len(w.containers[best].Items)-1] = key
}

func pickKeycardHost(list []lootContainer) int {
	fallback, anyUnlocked := -1, -1
	for i, c := range list {
		if c.Locked {
			continue
		}
		if anyUnlocked < 0 {
			anyUnlocked = i
		}
		if len(c.Items) >= containerMaxItems {
			continue
		}
		if c.Kind == "server_rack" {
			return i
		}
		if fallback < 0 {
			fallback = i
		}
	}
	if fallback >= 0 {
		return fallback
	}
	return anyUnlocked
}

func (w *World) appendContainer(pt Point, kind string, locked bool, keyID string, items []packItem) bool {
	if len(items) == 0 || len(w.containers) >= maxContainers {
		return false
	}
	w.nextContainerID++
	w.containers = append(w.containers, lootContainer{
		ID:     w.nextContainerID,
		Kind:   kind,
		Point:  pt,
		Locked: locked,
		KeyID:  keyID,
		Items:  items,
	})
	return true
}

func (w *World) placeSectorVaultSafe(rng *rand.Rand, sec sectorDef) {
	for _, zi := range []int{1, 3, 5} {
		cx := zi*district + 480
		if pt, ok := w.scanContainerSpot(cx-8, cx+8, stratum4Y+158, stratum4Y+172, 2); ok {
			w.appendContainer(pt, "vault_safe", true, "vault_keycard", rollContainerItems(w, rng, sec, "vault_safe"))
			return
		}
	}
}

func (w *World) forceFallbackVaultSafe(rng *rand.Rand, sec sectorDef) {
	for i := range w.containers {
		c := &w.containers[i]
		if c.Y >= stratum2Y || !w.quietRoad(c.Point) {
			c.Kind = "vault_safe"
			c.Locked = true
			c.KeyID = "vault_keycard"
			c.Items = rollContainerItems(w, rng, sec, "vault_safe")
			return
		}
	}
}

func (w *World) placePOIContainers(rng *rand.Rand, sec sectorDef, target int) {
	for _, area := range w.Chart {
		for _, site := range area.Sites {
			if len(w.containers) >= target {
				return
			}
			x := int(site.Panel.X)
			y := int(site.Panel.Y)
			kind := surfaceContainerKinds[rng.IntN(len(surfaceContainerKinds))]
			if pt, ok := w.scanContainerSpot(x-18, x+18, max(20, y-12), min(stratum2Y-2, y+8), 3); ok {
				w.appendContainer(pt, kind, false, "", rollContainerItems(w, rng, sec, kind))
			}
		}
	}
}

func (w *World) placeEntrywayContainers(rng *rand.Rand, sec sectorDef, target int) {
	for _, e := range w.Entryways {
		if len(w.containers) >= target {
			return
		}
		kind := entryContainerKinds[rng.IntN(len(entryContainerKinds))]
		if pt, ok := w.scanContainerSpot(e.BottomX-20, e.BottomX+20, max(stratum2Y, e.BottomY-18), min(w.H-6, e.BottomY+12), 3); ok {
			w.appendContainer(pt, kind, false, "", rollContainerItems(w, rng, sec, kind))
		}
	}
}

func (w *World) placeStrataContainers(rng *rand.Rand, sec sectorDef, target int) {
	bands := [3][2]int{
		{stratum2Y + 25, stratum3Y - 12},
		{stratum3Y + 25, stratum4Y - 12},
		{stratum4Y + 25, w.H - 12},
	}
	for _, band := range bands {
		w.fillStratumBand(rng, sec, band[0], band[1], target)
	}
	for zi := 0; zi < sectorZones && len(w.containers) < target; zi++ {
		ox := zi * district
		if pt, ok := w.scanContainerSpot(ox+60, ox+district-60, stratum2Y+20, w.H-12, 8); ok {
			w.appendContainer(pt, "ore_seam", false, "", rollContainerItems(w, rng, sec, "ore_seam"))
		}
	}
}

func (w *World) fillStratumBand(rng *rand.Rand, sec sectorDef, minY, maxY, target int) {
	for zi := 0; zi < sectorZones && len(w.containers) < target; zi++ {
		ox := zi * district
		pt, ok := w.scanContainerSpot(ox+140, ox+district-120, minY, maxY, 8)
		if !ok {
			continue
		}
		kind := deepContainerKinds[rng.IntN(len(deepContainerKinds))]
		if minY >= stratum4Y && rng.IntN(2) == 0 {
			kind = "ore_seam"
		}
		w.appendContainer(pt, kind, false, "", rollContainerItems(w, rng, sec, kind))
	}
}

func (w *World) scanContainerSpot(minX, maxX, minY, maxY, stepX int) (Point, bool) {
	loX, hiX := max(14, minX), min(w.W-14, maxX)
	loY, hiY := max(10, minY), min(w.H-4, maxY)
	for x := loX; x <= hiX; x += stepX {
		fx := float64(x) + 0.5
		for y := loY; y < hiY; y++ {
			pt := Point{fx, float64(y)}
			if w.validContainerSpot(pt) {
				return pt, true
			}
		}
	}
	return Point{}, false
}

func (w *World) validContainerSpot(pt Point) bool {
	if w.solid(pt.X, pt.Y) || w.solid(pt.X, pt.Y-1) || !w.solid(pt.X, pt.Y+1) {
		return false
	}
	if w.wet(pt) || w.quietRoad(pt) {
		return false
	}
	for _, s := range w.Starts {
		if pt.distance(s) < containerStartClear {
			return false
		}
	}
	for _, c := range w.containers {
		if pt.distance(c.Point) < containerSpacing {
			return false
		}
	}
	return true
}
