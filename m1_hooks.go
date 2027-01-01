// Milestone 1 extension hooks registered by hardness, sector world, and surge modules.
package main

var (
	hookBuildSectorWorld = func(seed uint64, sectorID string) (World, bool) { return World{}, false }
	hookStepSurge        = func(*Raid) {}
	hookSurgeSnapshot    = func(*Raid) *surgeView { return nil }
	hookCanBreakCell     = func(w *World, x, y, power int, canBreachVault bool) bool { return true }
	hookDigCell          = func(r *Raid, p *Pilot, at Point) bool { return false }
)
