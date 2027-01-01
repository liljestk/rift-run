// Milestone 2 extension state structs embedded via rc_hooks.go and safe default hooks.
package main

import "math/rand/v2"

type activeFlare struct {
	ID int
	Point
	VX, VY float64
	Ticks  int
}

type activeSmoke struct {
	ID int
	Point
	Radius float64
	Ticks  int
}

type breachCharge struct {
	ID    int
	Owner string
	Point
	Ticks int
}

type worldM2 struct {
	containers      []lootContainer
	nextContainerID int
}

type raidM2 struct {
	flares   []activeFlare
	smokes   []activeSmoke
	charges2 []breachCharge
	fxSerial int
}

type pilotM2 struct {
	pack          packState
	lastBelt      int
	lastUseGadget bool
	lastHeadlamp  bool
	medSlot       int
	medHP         int
	scanCool      int
}

var (
	hookPopulateContainers = func(*World, *rand.Rand, sectorDef) {}
	hookHandleLootAction   = func(*Raid, *Pilot, Input) bool { return false }
	hookStepM2Pilot        = func(*Raid, *Pilot, Point, int, int) {}
	hookStepM2World        = func(*Raid) {}
	hookDropPilotPack      = func(*Raid, *Pilot) {}
	hookConsumePackAmmo    = func(*Pilot, string, int) int { return 0 }
	hookSettlePackLoot     = func(*Profile, *RunReport) int { return 0 }
	hookVisibleContainers  = func(*Raid, Point) []containerView { return nil }
	hookVisibleFlares      = func(*Raid, Point) []flareView { return nil }
	hookVisibleSmokes      = func(*Raid, Point) []smokeView { return nil }
	hookPackView           = func(*Pilot) *packView { return nil }
)
