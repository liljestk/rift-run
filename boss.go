package main

import "math"

const (
	leviathan    = "leviathan"
	bossLeash    = 220
	slamRange    = 16
	siegeGravity = .055
	beamSpeed    = 8
)

type BossHUD struct {
	Point
	Kind             string `json:",omitempty"`
	Name             string `json:",omitempty"`
	WeakPoint        *Point `json:",omitempty"`
	WeakKind         string `json:",omitempty"`
	HP, MaxHP, Phase int
	State            string
}

func (w *World) spawnBoss() {
	x, y := district+baseX, spawnY-28
	if w.Compact {
		x, y = 180, 54
	}
	w.clearBox(x-9, x+9, y-9, y+9)
	w.addEnemy(Point{float64(x), float64(y)}, content.Guardian, "boss")
	b := &w.Drones[len(w.Drones)-1]
	if w.Compact {
		b.HP, b.MaxHP = 750, 750
	}
	b.phase = 0 // Alternates barrage and beam independently of close-range slams.
	b.cool = hz
}

func (b Drone) bossPhase() int {
	if b.HP*2 < b.MaxHP {
		return 2
	}
	return 1
}

func (r *Raid) bossHUD() *BossHUD {
	for i := len(r.Drones) - 1; i >= 0; i-- {
		b := &r.Drones[i]
		if b.Kind == leviathan {
			return &BossHUD{Point: b.Point, Kind: leviathan, Name: "Leviathan", HP: b.HP, MaxHP: b.MaxHP, Phase: b.bossPhase(), State: b.State}
		}
	}
	return nil
}

func (r *Raid) bossTarget(b *Drone) (*Pilot, float64) {
	if b.attacker != nil {
		return b.attacker, b.distance(b.attacker.Point)
	}
	var target *Pilot
	best := specFor(leviathan).SightRange
	for _, p := range r.Players {
		if p.Status != "live" || p.HP <= 0 || (!r.Compact && p.distance(b.home) > bossLeash) {
			continue
		}
		if d := b.distance(p.Point); d <= best {
			best, target = d, p
		}
	}
	return target, best
}

func (r *Raid) stepBoss(b *Drone) {
	if b.windup > 0 || b.burst > 0 {
		r.bossAttack(b)
		return
	}
	target, dist := r.bossTarget(b)
	spec := b.combatSpec(dist, r.Real)
	b.cool = max(0, b.cool-1)
	goal := b.home
	b.State = "patrol"
	if target != nil {
		b.State = "pursuit"
		goal = Point{target.X, target.Y - spec.MinRange - 6}
		b.Angle = math.Atan2(target.Y-b.Y, target.X-b.X)
		if b.cool == 0 && dist <= spec.AttackRange {
			b.windup = hz
			b.State = "windup"
			lock := Point{target.X + target.vx*spec.LeadFactor*6, target.Y + target.vy*spec.LeadFactor*6}
			if dist < slamRange {
				b.State = "slam"
				lock = b.Point
			} else if b.phase%2 == 1 {
				b.State = "beam"
			}
			b.Lock = &lock
			b.Angle = math.Atan2(lock.Y-b.Y, lock.X-b.X)
			return
		}
	}
	goal.Y += 2 * math.Sin(float64(r.Ticks)*.045)
	goal.Y = min(goal.Y, b.home.Y+24)
	r.hoverBoss(b, goal, spec)
}

func (r *Raid) bossClear(b *Drone, p Point) bool {
	if !r.Compact && (p.distance(b.home) > bossLeash || r.nearSpawn(p)) {
		return false
	}
	if p.X < 8 || p.Y < 8 || p.X > float64(r.W-8) || p.Y > float64(r.H-8) {
		return false
	}
	for y := int(p.Y - b.Radius); y <= int(p.Y+b.Radius); y++ {
		for x := int(p.X - b.Radius); x <= int(p.X+b.Radius); x++ {
			if r.Rows[y][x] != '.' && p.distance(Point{float64(x) + .5, float64(y) + .5}) <= b.Radius+.6 {
				return false
			}
		}
	}
	return true
}

func (r *Raid) hoverBoss(b *Drone, goal Point, s enemySpec) {
	dist := max(1, b.distance(goal))
	b.VX = .9*b.VX + s.Accel*(goal.X-b.X)/dist
	b.VY = .9*b.VY + s.Accel*(goal.Y-b.Y)/dist
	speed := min(s.Speed, math.Hypot(b.VX, b.VY))
	angle := math.Atan2(b.VY, b.VX)
	for _, turn := range [...]float64{0, .65, -.65, 1.35, -1.35, 1.8, -1.8} {
		dx, dy := speed*math.Cos(angle+turn), speed*math.Sin(angle+turn)
		next := Point{b.X + dx, b.Y + dy}
		if r.bossClear(b, next) {
			b.Point, b.VX, b.VY = next, dx, dy
			return
		}
	}
	b.VX, b.VY = 0, 0
}

func (r *Raid) bossAttack(b *Drone) {
	b.windup = max(0, b.windup-1)
	if b.windup > 0 {
		return
	}
	phase := b.bossPhase()
	switch b.State {
	case "slam":
		r.hostileImpact(b.Point, &Shot{Style: "slam", blast: 10, damage: 22, cause: leviathan})
	case "windup":
		r.barrage(b, phase)
		b.phase++
	case "beam", "fire":
		if b.State == "beam" {
			b.burst = 3 + 2*phase
		}
		b.State = "fire"
		angle := math.Atan2(b.Lock.Y-b.Y, b.Lock.X-b.X)
		b.Angle = angle + float64(2+phase-b.burst)*.105
		r.spawnHostileTyped(b.Point, b.Angle, beamSpeed, 16, 0, 4, "beam", leviathan)
		b.burst--
		if b.burst > 0 {
			b.windup = 3
			return
		}
		b.phase++
	}
	b.cool = 2 * hz
	if phase == 2 {
		b.cool = hz
	}
	b.State, b.Lock = "recover", nil
}

func (r *Raid) barrage(b *Drone, phase int) {
	// Compensate for discrete gravity over the flight to the locked point.
	ticks := max(8, b.distance(*b.Lock)/2.5)
	vx := (b.Lock.X - b.X) / ticks
	vy := (b.Lock.Y-b.Y)/ticks - siegeGravity*(ticks+1)/2
	angle := math.Atan2(vy, vx)
	for i := -phase; i <= phase; i++ {
		r.spawnHostileTyped(b.Point, angle+.19*float64(i), math.Hypot(vx, vy), 24, siegeGravity, 5+2*phase, "siege", leviathan)
	}
}

// Each bolt can cut through three layers. Limit travel even in empty sky.
func (r *Raid) advanceBeam(s *Shot) bool {
	const steps = beamSpeed * 2
	for range steps {
		s.X += s.VX / steps
		s.Y += s.VY / steps
		if r.solid(s.X, s.Y) {
			r.hostileImpact(s.Point, s)
			s.banks++
			if s.banks >= 3 {
				return true
			}
		} else if r.hitPilotHostile(s) {
			return true
		}
	}
	return s.Age >= 14
}
