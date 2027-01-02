// Per-stratum container quotas, POI theme mapping, and native material guarantee.
package main

import (
	"math/rand/v2"
	"slices"
)

var (
	stratum2Kinds = []string{"toolbox", "medical_pouch", "ammo_tin", "ore_seam"}
	stratum3Kinds = []string{"ore_seam", "armory_case", "server_rack", "medical_pouch", "toolbox"}
	stratum4Kinds = []string{"ore_seam", "armory_case", "server_rack"}
)

func poiContainerKind(siteID string, rng *rand.Rand) string {
	switch siteID {
	case "sunken_armory", "viaduct_fortress":
		return "armory_case"
	case "signal_bunker", "radar_array", "relay_station", "research_bunker", "switching_house":
		return "server_rack"
	case "mycology_lab", "timber_lodge", "ranger_tower":
		return "medical_pouch"
	case "rail_checkpoint", "freight_yard", "freight_bridge", "machine_depot":
		if rng.IntN(2) == 0 {
			return "ammo_tin"
		}
		return "toolbox"
	default:
		if rng.IntN(2) == 0 {
			return "toolbox"
		}
		return "ore_seam"
	}
}

type sectorQuotas struct {
	poi, entry, s2, s3, s4 int
}

func computeSectorQuotas(target, chapter int) sectorQuotas {
	if chapter >= 2 {
		q := sectorQuotas{poi: 3, entry: 2, s2: 2, s3: 2, s4: 2}
		if target >= 13 {
			q.s2++
		}
		if target >= 14 {
			q.poi++
		}
		if target >= 15 {
			q.s3++
		}
		return q
	}
	q := sectorQuotas{poi: 3, entry: 2, s2: 3, s3: 2, s4: 2}
	if target >= 13 {
		q.poi++
	}
	if target >= 14 {
		q.s3++
	}
	if target >= 15 {
		q.s4++
	}
	return q
}

func populateSectorContainers(w *World, rng *rand.Rand, sec sectorDef) {
	if !w.Real || w.W == 0 || w.H == 0 {
		return
	}
	target := containerMinCount + rng.IntN(containerMaxCount-containerMinCount+1)
	q := computeSectorQuotas(target, sec.Chapter)
	if sec.Chapter >= 2 {
		w.placeSectorVaultSafe(rng, sec)
	}
	w.placeThemedPOIContainers(rng, sec, q.poi)
	w.placeShuffledEntrywayContainers(rng, sec, q.entry)
	w.placeBandQuota(rng, sec, stratum2Y+25, stratum3Y-12, q.s2, stratum2Kinds)
	w.placeBandQuota(rng, sec, stratum3Y+25, stratum4Y-12, q.s3, stratum3Kinds)
	w.placeBandQuota(rng, sec, stratum4Y+25, w.H-12, q.s4, stratum4Kinds)
	w.topUpSectorContainers(rng, sec, containerMinCount)
	if sec.Chapter >= 2 && !hasLockedVaultSafe(w.containers) {
		w.forceFallbackVaultSafe(rng, sec)
	}
	w.ensureNativeSectorMaterial(rng, sec)
	if sec.Chapter >= 2 {
		w.ensureVaultKeycard()
	}
}

func (w *World) placeThemedPOIContainers(rng *rand.Rand, sec sectorDef, quota int) {
	type siteZone struct {
		zone int
		site landmark
	}
	var all []siteZone
	for zi, area := range w.Chart {
		for _, site := range area.Sites {
			all = append(all, siteZone{zi, site})
		}
	}
	rng.Shuffle(len(all), func(i, j int) { all[i], all[j] = all[j], all[i] })
	usedZone := map[int]bool{}
	placed := 0
	for _, pass := range []bool{true, false} {
		for _, sz := range all {
			if placed >= quota {
				return
			}
			if pass && usedZone[sz.zone] {
				continue
			}
			if !pass && !usedZone[sz.zone] {
				continue
			}
			x, y := int(sz.site.Panel.X), int(sz.site.Panel.Y)
			if pt, ok := w.scanWithFallback(rng, x-22, x+22, max(20, y-12), min(stratum2Y-2, y+8), 3); ok {
				kind := poiContainerKind(sz.site.ID, rng)
				if w.appendContainer(pt, kind, false, "", rollContainerItems(w, rng, sec, kind)) {
					usedZone[sz.zone] = true
					placed++
				}
			}
		}
	}
}

func (w *World) placeShuffledEntrywayContainers(rng *rand.Rand, sec sectorDef, quota int) {
	order := rng.Perm(len(w.Entryways))
	placed := 0
	for _, idx := range order {
		if placed >= quota {
			return
		}
		e := w.Entryways[idx]
		pt, ok := w.scanWithFallback(rng, e.BottomX-24, e.BottomX+24, max(stratum2Y, e.BottomY-18), min(w.H-6, e.BottomY+12), 3)
		if !ok {
			continue
		}
		kind := entryContainerKinds[rng.IntN(len(entryContainerKinds))]
		if w.appendContainer(pt, kind, false, "", rollContainerItems(w, rng, sec, kind)) {
			placed++
		}
	}
}

func (w *World) placeBandQuota(rng *rand.Rand, sec sectorDef, minY, maxY, quota int, kinds []string) {
	order := rng.Perm(sectorZones)
	placed := 0
	for _, zi := range order {
		if placed >= quota {
			return
		}
		ox := zi * district
		pt, ok := w.scanWithFallback(rng, ox+100, ox+district-100, minY, maxY, 7)
		if !ok {
			continue
		}
		kind := kinds[rng.IntN(len(kinds))]
		if w.appendContainer(pt, kind, false, "", rollContainerItems(w, rng, sec, kind)) {
			placed++
		}
	}
}

func (w *World) topUpSectorContainers(rng *rand.Rand, sec sectorDef, minCount int) {
	bands := [3][2]int{
		{stratum2Y + 25, stratum3Y - 12},
		{stratum3Y + 25, stratum4Y - 12},
		{stratum4Y + 25, w.H - 12},
	}
	for _, zi := range rng.Perm(sectorZones) {
		if len(w.containers) >= minCount {
			return
		}
		band := bands[zi%len(bands)]
		ox := zi * district
		pt, ok := w.scanContainerSpot(rng, ox+60, ox+district-60, band[0], band[1], 6, containerFallbackSpacing, 0, false)
		if ok {
			w.appendContainer(pt, "ore_seam", false, "", rollContainerItems(w, rng, sec, "ore_seam"))
		}
	}
}

func (w *World) ensureNativeSectorMaterial(rng *rand.Rand, sec sectorDef) {
	mats := sectorNativeLootIDs(sec.ID, "material")
	if len(mats) == 0 {
		return
	}
	for _, c := range w.containers {
		if c.Locked {
			continue
		}
		for _, it := range c.Items {
			if slices.Contains(mats, it.DefID) {
				return
			}
		}
	}
	item := makeLootPackItem(mats[rng.IntN(len(mats))], 1)
	for i := range w.containers {
		c := &w.containers[i]
		if c.Locked {
			continue
		}
		if len(c.Items) < containerMaxItems {
			c.Items = append(c.Items, item)
		} else {
			c.Items[0] = item
		}
		return
	}
}
