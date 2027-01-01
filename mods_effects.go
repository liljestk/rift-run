// Runtime combat, reload, magazine, spread, velocity, stealth, optic, and elemental lining modifiers.
package main

import "math"

const (
	silencerNoiseScale  = 0.55
	compensatorSpread   = 0.65
	longBarrelSpeed     = 1.20
	longBarrelDamage    = 1.08
	extendedMagScale    = 1.35
	fastDrawReload      = 0.75
	overchargeDamage    = 1.18
	thermalWeakPointAdd = 0.15
	focusSpread         = 0.75
	focusDamage         = 1.10
	masterworkDamage    = 1.10
	masterworkReload    = 0.88
	masterworkSpread    = 0.85
	liningResistScale   = 0.60
	coldChillDragScale  = 0.82
	baseChillDragScale  = 0.70
)

func weaponModDamage(p *Pilot, dmg int) int {
	if dmg <= 0 || p == nil || p.permit == nil || p.Gear == handgunID {
		return dmg
	}
	scale := 1.0
	for _, m := range p.pilotM3.weaponMods {
		switch m {
		case "long_barrel":
			scale *= longBarrelDamage
		case "overcharge_cell":
			scale *= overchargeDamage
		case "focus_emitter":
			scale *= focusDamage
		case "masterwork_frame":
			scale *= masterworkDamage
		}
	}
	if scale == 1.0 {
		return dmg
	}
	return max(1, int(math.Round(float64(dmg)*scale)))
}

func weaponModReload(p *Pilot, base int) int {
	if base <= 0 || p == nil || p.permit == nil || p.Gear == handgunID {
		return base
	}
	scale := 1.0
	for _, m := range p.pilotM3.weaponMods {
		switch m {
		case "fast_draw":
			scale *= fastDrawReload
		case "masterwork_frame":
			scale *= masterworkReload
		}
	}
	if scale == 1.0 {
		return base
	}
	return max(1, int(math.Round(float64(base)*scale)))
}

func weaponModClip(p *Pilot, base int) int {
	if base <= 0 || !hasModID(p, "extended_mag") {
		return base
	}
	return max(base+1, int(math.Ceil(float64(base)*extendedMagScale)))
}

func weaponModSpread(p *Pilot, spread float64) float64 {
	if spread <= 0 || p == nil || p.permit == nil || p.Gear == handgunID {
		return spread
	}
	scale := 1.0
	for _, m := range p.pilotM3.weaponMods {
		switch m {
		case "compensator":
			scale *= compensatorSpread
		case "focus_emitter":
			scale *= focusSpread
		case "masterwork_frame":
			scale *= masterworkSpread
		}
	}
	return spread * scale
}

func weaponModSpeed(p *Pilot, speed float64) float64 {
	if speed <= 0 || !hasModID(p, "long_barrel") {
		return speed
	}
	return speed * longBarrelSpeed
}

func weaponModNoise(p *Pilot, radius float64) float64 {
	if radius <= 0 || !hasModID(p, "silencer") {
		return radius
	}
	return radius * silencerNoiseScale
}

func weaponModWeakPoint(p *Pilot) float64 {
	if hasModID(p, "thermal_optic") {
		return thermalWeakPointAdd
	}
	return 0
}

func hasLowLightOptic(p *Pilot) bool {
	return hasModID(p, "low_light_optic")
}

func armorLiningResist(p *Pilot, kind string, dmg int) int {
	if dmg <= 0 || !hasActiveLining(p, kind) {
		return dmg
	}
	return max(1, int(math.Round(float64(dmg)*liningResistScale)))
}

func shotToolDamage(p *Pilot, gear int) int {
	if gear == handgunID {
		return tools[gear].Damage
	}
	return hookWeaponModDamage(p, tools[gear].Damage)
}

func chillDragScale(p *Pilot) float64 {
	if hasActiveLining(p, "cold") {
		return coldChillDragScale
	}
	return baseChillDragScale
}
