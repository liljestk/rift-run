// Grounded multi-item container placement helpers, randomized scanning, and keycard guarantees.
package main

import "math/rand/v2"

const (
	containerMinCount        = 12
	containerMaxCount        = 15
	containerStartClear      = 16.0
	containerSpacing         = 28.0
	containerFallbackSpacing = 16.0
	containerCacheClear      = 10.0
	containerMaxItems        = 4
)

var entryContainerKinds = []string{"toolbox", "medical_pouch", "ammo_tin", "armory_case"}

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
	zones := []int{1, 3, 5}
	rng.Shuffle(len(zones), func(i, j int) { zones[i], zones[j] = zones[j], zones[i] })
	for _, zi := range zones {
		cx := zi*district + 480
		if pt, ok := w.scanContainerSpot(rng, cx-8, cx+8, stratum4Y+158, stratum4Y+172, 2, containerFallbackSpacing, 0, true); ok {
			w.appendContainer(pt, "vault_safe", true, "vault_keycard", rollContainerItems(w, rng, sec, "vault_safe"))
			return
		}
	}
}

func (w *World) forceFallbackVaultSafe(rng *rand.Rand, sec sectorDef) {
	for i := len(w.containers) - 1; i >= 0; i-- {
		c := &w.containers[i]
		if c.Y >= stratum3Y || !w.quietRoad(c.Point) {
			c.Kind = "vault_safe"
			c.Locked = true
			c.KeyID = "vault_keycard"
			c.Items = rollContainerItems(w, rng, sec, "vault_safe")
			return
		}
	}
}

func (w *World) scanWithFallback(rng *rand.Rand, minX, maxX, minY, maxY, stepX int) (Point, bool) {
	if pt, ok := w.scanContainerSpot(rng, minX, maxX, minY, maxY, stepX, containerSpacing, containerCacheClear, false); ok {
		return pt, true
	}
	return w.scanContainerSpot(rng, minX, maxX, minY, maxY, stepX, containerFallbackSpacing, 0, false)
}

func (w *World) scanContainerSpot(rng *rand.Rand, minX, maxX, minY, maxY, stepX int, spacing, cacheClear float64, allowVault bool) (Point, bool) {
	loX, hiX := max(14, minX), min(w.W-14, maxX)
	loY, hiY := max(10, minY), min(w.H-4, maxY)
	if loX > hiX || loY >= hiY {
		return Point{}, false
	}
	cols := (hiX-loX)/stepX + 1
	startCol := rng.IntN(cols)
	for k := range cols {
		x := loX + ((startCol+k)%cols)*stepX
		fx := float64(x) + 0.5
		for y := loY; y < hiY; y++ {
			pt := Point{fx, float64(y)}
			if w.validContainerSpot(pt, spacing, cacheClear, allowVault) {
				return pt, true
			}
		}
	}
	return Point{}, false
}

func (w *World) validContainerSpot(pt Point, spacing, cacheClear float64, allowVault bool) bool {
	if w.solid(pt.X, pt.Y) || w.solid(pt.X, pt.Y-1) || !w.solid(pt.X, pt.Y+1) {
		return false
	}
	if !allowVault && w.Rows[int(pt.Y+1)][int(pt.X)] == vaultAlloy {
		return false
	}
	if w.wet(pt) || w.quietRoad(pt) {
		return false
	}
	if !w.containerClearOfPoints(pt, spacing, cacheClear) {
		return false
	}
	return true
}

func (w *World) containerClearOfPoints(pt Point, spacing, cacheClear float64) bool {
	for _, s := range w.Starts {
		if pt.distance(s) < containerStartClear {
			return false
		}
	}
	for _, c := range w.containers {
		if pt.distance(c.Point) < spacing {
			return false
		}
	}
	if cacheClear <= 0 {
		return true
	}
	for _, c := range w.Caches {
		if !w.isStarterCache(c) && pt.distance(c.Point) < cacheClear {
			return false
		}
	}
	return true
}
