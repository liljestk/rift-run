// Authoritative run-discovery bitmasks shared by native server and WASM builds.
package main

import "slices"

// Stable bit positions (0..16) matching content/enemies.json IDs.
var journalEnemies = []string{
	"mite",
	"scout",
	"leaper",
	"walker",
	"digger",
	"sentry",
	"striker",
	"sniper",
	"turret",
	"colossus",
	"drifter",
	"leviathan",
	"shield_carrier",
	"repair_drone",
	"warden",
	"sweeper",
	"stalker",
	"outpost_turret",
	"skitter",
	"wraith",
	"wyrm",
}

// Stable bit positions (0..5) matching content/districts.json landmark IDs.
var journalLandmarks = []string{
	"relay_station",
	"mining_camp",
	"freight_bridge",
	"machine_depot",
	"research_bunker",
	"excavation_pit",
}

// Stable bit positions (0..2) matching Frontier dynamic event kinds.
var journalEvents = []string{
	"supply_drop",
	"exposed_vault",
	"escaped_elite",
}

func init() {
	hookRecordEnemyKill = recordEnemyKill
	hookRecordWeaponSeen = recordWeaponSeen
	hookObserveFastLandmarks = observeFastLandmarks
}

func journalEnemyBit(kind string) uint32 {
	if idx := slices.Index(journalEnemies, kind); idx >= 0 {
		return 1 << uint(idx)
	}
	return 0
}

func journalLandmarkBit(id string) uint32 {
	if idx := slices.Index(journalLandmarks, id); idx >= 0 {
		return 1 << uint(idx)
	}
	return 0
}

func journalEventBit(kind string) uint32 {
	if idx := slices.Index(journalEvents, kind); idx >= 0 {
		return 1 << uint(idx)
	}
	return 0
}

func recordEnemyKill(p *Pilot, kind string) {
	if p == nil {
		return
	}
	p.runJournal.Enemies |= journalEnemyBit(kind)
}

func recordWeaponSeen(p *Pilot, gearID int) {
	if p == nil || gearID < 0 || gearID >= storageSize {
		return
	}
	p.runJournal.markWeapon(gearID)
}

// observeFastLandmarks records landmark visits for Journal in Fast Frontier
// without mutating Real visited bits or Real active time.
func observeFastLandmarks(r *Raid, p *Pilot) {
	if r == nil || r.Real || r.Compact || p == nil || p.HP <= 0 || p.Status != "live" {
		return
	}
	d := int(p.X) / district
	if d < 0 || d >= len(r.Chart) {
		return
	}
	for _, site := range r.Chart[d].Sites {
		if p.distance(site.Point) <= landmarkRadius || p.distance(site.Panel) <= landmarkRadius {
			p.runJournal.Landmarks |= journalLandmarkBit(site.ID)
		}
	}
}

func mergeJournalDelta(dst *journalRecord, src journalDelta) {
	dst.Enemies |= src.Enemies
	dst.Landmarks |= src.Landmarks
	dst.Events |= src.Events
	for i := range dst.WeaponsSeen {
		dst.WeaponsSeen[i] |= src.WeaponsSeen[i]
	}
}
