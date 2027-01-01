// Cave darkness stealth, illumination sources, and extinguishable wall torches.
package main

import "slices"

const (
	darkSightScale     = 0.52
	muzzleFlashTicks   = hz
	torchHitRadius     = 1.8
	gunshotNoiseRadius = 28.0
)

func (r *Raid) alertGunshotNoise(p *Pilot) {
	if r == nil || p == nil {
		return
	}
	r.alertNearby(p.Point, p.Point, hookWeaponModNoise(p, gunshotNoiseRadius))
}

func (w World) inDarkZone(at Point) bool {
	if w.Compact {
		return false
	}
	if int(at.Y) >= content.Caves.cavernLine() {
		return true
	}
	return w.biomeAt(int(at.X)) == biomeCavern && int(at.Y) >= roadY-20
}

func (r *Raid) pilotIlluminated(p *Pilot) bool {
	if p.Cores > 0 || p.Burn > 0 || p.Heat > 0 || p.flashTicks > 0 {
		return true
	}
	lightR := content.Caves.Lighting.TorchLight
	for _, t := range r.Torches {
		if p.distance(t) <= lightR {
			return true
		}
	}
	for _, f := range r.flares {
		if f.Ticks > 0 && p.distance(f.Point) <= chemFlareLightRadius {
			return true
		}
	}
	return false
}

func (r *Raid) inSmokeCloud(at Point) bool {
	for _, s := range r.smokes {
		if s.Ticks > 0 && at.distance(s.Point) <= s.Radius {
			return true
		}
	}
	return false
}

func (r *Raid) darknessSightScale(p *Pilot) float64 {
	if r.inDarkZone(p.Point) && !r.pilotIlluminated(p) {
		return darkSightScale
	}
	return 1.0
}

func (r *Raid) movementDetectScale(p *Pilot) float64 {
	return silentTreadScale(p)
}

func (r *Raid) updateStealth(p *Pilot) {
	p.Hidden = r.inDarkZone(p.Point) && !r.pilotIlluminated(p)
}

func (r *Raid) extinguishTorches(at Point, radius float64) int {
	if len(r.Torches) == 0 || radius < 0 {
		return 0
	}
	before := len(r.Torches)
	r.Torches = slices.DeleteFunc(r.Torches, func(t Point) bool {
		return t.distance(at) <= radius
	})
	return before - len(r.Torches)
}
