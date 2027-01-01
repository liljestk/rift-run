// Damage focuses a hostile on one live deployment. Squad alerts only share a position.
package main

const (
	retaliationTicks = 6 * hz
	trackingRange    = 200.0
	retaliationRange = 100.0 // tiles, within the lifetime of the slowest straight bolt
	chaseSpeed       = 1.3   // tiles/tick, faster than Fast running but slower than boosting
	realChaseSpeed   = 0.62  // tiles/tick, faster than Real walking and slightly above sprinting
)

func (r *Raid) updateAttacker(b *Drone) {
	p := b.attacker
	if p == nil {
		return
	}
	if b.retaliation > 0 && r.canRetaliate(b, p) {
		b.retaliation--
		return
	}
	b.attacker = nil
	b.retaliation = 0
}

func (r *Raid) canRetaliate(b *Drone, p *Pilot) bool {
	if b.Kind == outpostTurretKind {
		return false
	}
	if p.Status != "live" || p.HP <= 0 || b.distance(p.Point) > trackingRange {
		return false
	}
	if isGuardian(b.Kind) && !r.Compact && p.distance(b.home) > bossLeash {
		return false
	}
	// A disconnected pilot can still have live status. Rejoining creates a new deployment.
	for _, active := range r.Players {
		if active == p {
			return true
		}
	}
	return false
}

func (b *Drone) combatSpec(dist float64, real bool) enemySpec {
	s := specFor(b.Kind)
	chase := chaseSpeed
	if real {
		chase = realChaseSpeed
	}
	if b.attacker != nil {
		switch b.Kind {
		case "mite", "scout", "leaper", "stalker", "sweeper", "digger":
			if dist > 5 || b.attacker.vx*b.attacker.vx+b.attacker.vy*b.attacker.vy > .25 {
				s.Speed = chase
				s.Accel = .12
			}
		case "sniper":
			s.AttackRange = trackingRange
		case "turret":
			s.AttackRange = 140 // 78 ticks at 1.9 tiles/tick
		case "colossus":
			// Mortars have a shorter ballistic reach. Advance until a lob is possible.
			if dist > s.AttackRange {
				s.Speed = .55
			}
		default:
			s.AttackRange = retaliationRange
			if dist > s.AttackRange && !isGuardian(b.Kind) {
				s.Speed = chase
				s.Accel = .12
			}
		}
	}
	if b.Chill > 0 {
		s.Speed *= enemyChillSpeed
	} else if b.Wet > 0 {
		s.Speed *= enemyWetSpeed
	}
	return s
}
