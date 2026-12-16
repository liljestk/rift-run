// Archetype tuning table: size, hitbox radius, sight/attack ranges, speed and intelligence.
package main

type enemySpec struct {
	HP          int
	Radius      float64 // collision hitbox radius in tiles
	Scale       float64 // visual size multiplier
	Mass        float64 // knockback resistance multiplier
	SightRange  float64 // target acquisition range in tiles
	AttackRange float64 // firing or lunge range in tiles
	MinRange    float64 // preferred standoff floor in tiles
	Speed       float64 // top movement speed in tiles/tick
	Accel       float64 // steering acceleration per tick
	LeadFactor  float64 // 0..1 velocity-lead accuracy for shots
	MemoryTicks int     // ticks to hunt last-known target position
	AlertRadius float64 // radius to alert nearby allies on contact
	Neutral     bool    // non-aggressive unless provoked
}

var enemySpecs = map[string]enemySpec{
	leviathan: {
		HP: 1400, Radius: 6.2, Scale: 3.8, Mass: 24,
		SightRange: 95, AttackRange: 72, MinRange: 18,
		Speed: .14, Accel: .016, LeadFactor: .78, MemoryTicks: 240, AlertRadius: 55,
	},
	"mite": {
		HP: 12, Radius: 1.05, Scale: 0.65, Mass: 0.55,
		SightRange: 24, AttackRange: 2.2, MinRange: 0,
		Speed: 0.36, Accel: 0.065, LeadFactor: 0,
		MemoryTicks: 45, AlertRadius: 18,
	},
	"scout": {
		HP: 22, Radius: 1.4, Scale: 0.85, Mass: 0.8,
		SightRange: 38, AttackRange: 2.5, MinRange: 0,
		Speed: 0.33, Accel: 0.045, LeadFactor: 0.2,
		MemoryTicks: 90, AlertRadius: 34,
	},
	"leaper": {
		HP: 30, Radius: 1.5, Scale: 0.95, Mass: 0.9,
		SightRange: 30, AttackRange: 22, MinRange: 0,
		Speed: 0.25, Accel: 0.055, LeadFactor: 0.55,
		MemoryTicks: 85, AlertRadius: 20,
	},
	"walker": {
		HP: 42, Radius: 1.75, Scale: 1.05, Mass: 1.15,
		SightRange: 38, AttackRange: 32, MinRange: 9,
		Speed: 0.19, Accel: 0.04, LeadFactor: 0.55,
		MemoryTicks: 110, AlertRadius: 26,
	},
	"digger": {
		HP: 48, Radius: 1.85, Scale: 1.1, Mass: 1.25,
		SightRange: 30, AttackRange: 2.9, MinRange: 0,
		Speed: 0.23, Accel: 0.038, LeadFactor: 0.35,
		MemoryTicks: 100, AlertRadius: 16,
	},
	"sentry": {
		HP: 40, Radius: 1.7, Scale: 1.05, Mass: 1.1,
		SightRange: 40, AttackRange: 30, MinRange: 10,
		Speed: 0.27, Accel: 0.036, LeadFactor: 0.45,
		MemoryTicks: 110, AlertRadius: 30,
	},
	"striker": {
		HP: 62, Radius: 2.3, Scale: 1.35, Mass: 1.6,
		SightRange: 46, AttackRange: 38, MinRange: 14,
		Speed: 0.24, Accel: 0.03, LeadFactor: 0.72,
		MemoryTicks: 130, AlertRadius: 32,
	},
	"sniper": {
		HP: 34, Radius: 1.6, Scale: 1.0, Mass: 0.95,
		SightRange: 64, AttackRange: 58, MinRange: 20,
		Speed: 0.18, Accel: 0.04, LeadFactor: 0.85,
		MemoryTicks: 140, AlertRadius: 28,
	},
	"turret": {
		HP: 64, Radius: 1.9, Scale: 1.15, Mass: 99,
		SightRange: 46, AttackRange: 44, MinRange: 0,
		Speed: 0, Accel: 0, LeadFactor: 0.75,
		MemoryTicks: 60, AlertRadius: 24,
	},
	"colossus": {
		HP: 140, Radius: 3.1, Scale: 1.85, Mass: 4.5,
		SightRange: 50, AttackRange: 44, MinRange: 11,
		Speed: 0.12, Accel: 0.022, LeadFactor: 0.65,
		MemoryTicks: 150, AlertRadius: 36,
	},
	"drifter": {
		HP: 32, Radius: 1.5, Scale: 0.95, Mass: 0.9,
		SightRange: 30, AttackRange: 18, MinRange: 16,
		Speed: 0.2, Accel: 0.028, LeadFactor: 0.2,
		MemoryTicks: 90, AlertRadius: 0, Neutral: true,
	},
}

func specFor(kind string) enemySpec {
	if s, ok := enemySpecs[kind]; ok {
		return s
	}
	return enemySpecs["scout"]
}
