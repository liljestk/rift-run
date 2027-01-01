// Milestone 3 extension state structs embedded via rc_hooks.go and safe default hooks.
package main

type anomalyView struct {
	ID, Name, Detail string
	YieldPct         int
	EndsUnix         int64
}

type raidM3 struct {
	anomaly *anomalyView
}

type pilotM3 struct {
	weaponMods     [4]string
	armorLinings   [armorSlots]string
	chapterStage   int
	chapterDone    bool
	deepVisited    bool
	sectorID       string
	secondMission  int
	secondProgress int
	secondBonus    int
	secondStandby  bool
}

var (
	hookActiveAnomalies   = func() map[string]anomalyView { return nil }
	hookRaidAnomaly       = func(*Raid) *anomalyView { return nil }
	hookSectorSurveyLock  = func(career, sectorDef) string { return "" }
	hookApplyM3Work       = func(*Profile, Input) bool { return false }
	hookWeaponModDamage   = func(_ *Pilot, dmg int) int { return dmg }
	hookWeaponModReload   = func(_ *Pilot, base int) int { return base }
	hookWeaponModNoise    = func(_ *Pilot, radius float64) float64 { return radius }
	hookArmorLiningResist = func(_ *Pilot, _ string, dmg int) int { return dmg }
	hookStepChapter       = func(*Raid, *Pilot) {}
	hookSettleM3          = func(*Profile, *RunReport) {}
)
