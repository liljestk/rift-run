// Enemy elemental status exposure, stealth/weather visibility modifiers, and armor-aware damage.
package main

import "math"

const (
	scoutSightScale   = 0.80
	blizzardSight     = 0.62
	blizzardCoreSight = 0.85
	enemyChillSpeed   = 0.55
	enemyWetSpeed     = 0.80
	enemyLavaDamage   = 24
	enemyBossLavaDmg  = 14
	enemyBurnDamage   = 14
	enemyFlareDamage  = 32
	enemyFreezeDamage = 24
	enemyHailDamage   = 34
)

type enemyStatus struct {
	Burn       int `json:",omitempty"`
	Wet        int `json:",omitempty"`
	Chill      int `json:",omitempty"`
	Heat       int `json:",omitempty"`
	burnSource *Pilot
}

func (w World) surfaceExposed(at Point) bool {
	if w.Compact {
		return true
	}
	return int(at.Y) < content.Caves.cavernLine()
}

func (r *Raid) sightReach(b *Drone, p *Pilot, base float64) float64 {
	if b.Kind == outpostTurretKind {
		return -1
	}
	reach := base
	if p.Cores > 0 && !b.Neutral {
		reach *= 1.5
	} else if p.Suit == 0 && !b.Neutral {
		reach *= scoutSightScale
	}
	if !b.Neutral {
		reach *= r.darknessSightScale(p) * r.movementDetectScale(p)
		if r.inSmokeCloud(p.Point) {
			reach *= smokeSightScale
		}
	}
	if r.weather.Condition == "blizzard" && r.surfaceExposed(b.Point) {
		if p.Cores > 0 {
			reach *= blizzardCoreSight
		} else {
			reach *= blizzardSight
		}
	}
	return reach
}

func (r *Raid) enemyExposure() {
	for i := len(r.Drones) - 1; i >= 0; i-- {
		d := &r.Drones[i]
		d.Wet = max(0, d.Wet-1)
		d.Chill = max(0, d.Chill-1)
		d.Heat = max(0, d.Heat-1)
		d.Burn = max(0, d.Burn-1)
		if d.Burn == 0 && d.Heat == 0 {
			d.burnSource = nil
		}
		r.senseEnemyMatter(d)
		if r.tick%15 != 0 {
			continue
		}
		r.tickEnemyHazard(i)
	}
}

func (r *Raid) senseEnemyMatter(d *Drone) {
	body := r.substance(tile(d.Point))
	feet := r.substance(tile(Point{d.X, d.Y + hullFor(d).sole - .1}))
	for _, k := range [...]int{body, feet} {
		switch k {
		case water:
			d.Wet = hz * 2
			d.Burn = 0
		case lava:
			if d.Kind != "wyrm" {
				d.Heat = hz
				d.Burn = hz * 2
			}
		case flame:
			if d.Wet == 0 && d.Kind != "wyrm" {
				d.Burn = hz*2 + 15
			}
		}
	}
}

func (r *Raid) liveOwner(p *Pilot) *Pilot {
	if p == nil || p.Status != "live" || p.HP <= 0 || r.pilotID(p) == "" {
		return nil
	}
	return p
}

func (r *Raid) tickEnemyHazard(i int) {
	d := &r.Drones[i]
	src := r.liveOwner(d.burnSource)
	d.burnSource = src
	if d.Heat > 0 {
		dmg := enemyLavaDamage
		if isGuardian(d.Kind) {
			dmg = enemyBossLavaDmg
		}
		r.damageDroneDirect(i, dmg, 0, 0, src, true, true)
		return
	}
	if d.Burn > 0 {
		r.damageDroneDirect(i, enemyBurnDamage, 0, 0, src, true, true)
	}
}

func (r *Raid) chillEnemies(at Point, radius float64, owner *Pilot) {
	for i := len(r.Drones) - 1; i >= 0; i-- {
		d := &r.Drones[i]
		if d.distance(at) > radius {
			continue
		}
		wet := d.Wet > 0
		ticks := hz * 3
		if wet {
			ticks = hz * 5
		}
		d.Chill = max(d.Chill, ticks)
		if wet {
			r.damageDroneDirect(i, enemyFreezeDamage, 0, 0, owner, true, true)
		}
	}
}

func visibleDrones(drones []Drone, x, y int) []Drone {
	out := make([]Drone, 0, 20)
	for _, d := range drones {
		margin := 6.
		if d.Kind == "wyrm" {
			margin = 34
		} else if isGuardian(d.Kind) {
			margin = 12
		}
		if math.Abs(d.X-float64(x+viewWidth/2)) < viewWidth/2+margin && math.Abs(d.Y-float64(y+viewHeight/2)) < viewHeight/2+margin {
			out = append(out, d)
		}
	}
	return out
}
