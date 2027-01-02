// Colossal subterranean Dune wyrm: breach telegraph, permanent 3-tile tunnel carving
// (including Stratum 4 H4 basalt), 12-segment follow-the-leader body, and weak-point math.
package main

import "math"

const (
	wyrmSegmentCount   = 12
	wyrmSegmentSpacing = 2.4
	wyrmBreachWindup   = 36
	wyrmBreachDuration = 60
)

func initWyrmSegments(b *Drone) {
	if len(b.Segments) == wyrmSegmentCount {
		return
	}
	b.Segments = make([]Point, wyrmSegmentCount)
	cx, cy := math.Cos(b.Angle), math.Sin(b.Angle)
	for i := range wyrmSegmentCount {
		b.Segments[i] = Point{
			X: b.X - cx*wyrmSegmentSpacing*float64(i),
			Y: b.Y - cy*wyrmSegmentSpacing*float64(i),
		}
	}
}

func updateWyrmSegments(b *Drone) {
	initWyrmSegments(b)
	b.Segments[0] = b.Point
	for i := 1; i < len(b.Segments); i++ {
		prev, cur := b.Segments[i-1], b.Segments[i]
		dx, dy := cur.X-prev.X, cur.Y-prev.Y
		d := math.Hypot(dx, dy)
		if d > 0.01 {
			b.Segments[i] = Point{
				X: prev.X + dx/d*wyrmSegmentSpacing,
				Y: prev.Y + dy/d*wyrmSegmentSpacing,
			}
		}
	}
}

func (r *Raid) wyrmStep(b *Drone, target *Pilot, dist float64) {
	initWyrmSegments(b)
	spec := b.combatSpec(dist, r.Real)
	goal, spd := r.wyrmSelectGoal(b, target, spec)
	r.wyrmAdvance(b, goal, spd)
	r.wyrmCheckBite(b, target, dist)
}

func (r *Raid) wyrmSelectGoal(b *Drone, target *Pilot, spec enemySpec) (Point, float64) {
	if b.attacker != nil && b.attacker.Status == "live" {
		b.State = "breach"
		return b.attacker.Point, spec.Speed
	}
	if vib, ok := r.strongestVibration(b); ok {
		return r.wyrmTrackVibration(b, target, vib, spec)
	}
	b.windup, b.burst = 0, 0
	b.State = "patrol"
	if b.roamRadius < 120 {
		b.roamCenter = b.home
		b.roamRadius = 220
	}
	goal, _ := r.stepRoamGoal(b, false)
	if r.H > stratum2Y+40 && goal.Y < float64(stratum2Y+30) {
		goal.Y = float64(stratum2Y + 80)
	}
	return goal, spec.Speed * 0.55
}

func (r *Raid) wyrmTrackVibration(b *Drone, target *Pilot, vib vibration, spec enemySpec) (Point, float64) {
	if b.windup > 0 {
		b.windup--
		b.State = "windup"
		if b.windup == 0 {
			b.burst = wyrmBreachDuration
			b.State = "breach"
		}
		return vib.Point, spec.Speed * 0.25
	}
	if b.burst > 0 {
		b.burst--
		b.State = "breach"
		if target != nil && target.distance(vib.Point) < 16 {
			return target.Point, spec.Speed
		}
		return vib.Point, spec.Speed
	}
	if b.distance(vib.Point) < 26 {
		b.windup = wyrmBreachWindup
		b.State = "windup"
		return vib.Point, spec.Speed * 0.25
	}
	b.State = "alert"
	return vib.Point, spec.Speed * 0.78
}

func (r *Raid) wyrmAdvance(b *Drone, goal Point, spd float64) {
	dx, dy := goal.X-b.X, goal.Y-b.Y
	if math.Hypot(dx, dy) > 0.4 {
		b.Angle = turnToward(b.Angle, math.Atan2(dy, dx), 0.16)
	}
	b.Facing = faceToward(b.X, b.X+math.Cos(b.Angle))
	next := Point{b.X + math.Cos(b.Angle)*spd, b.Y + math.Sin(b.Angle)*spd}
	if r.wyrmProtectedPoint(next) {
		var ok bool
		if next, ok = r.wyrmDetour(b, spd); !ok {
			return
		}
	}
	b.X, b.Y = next.X, next.Y
	r.carveWyrmTunnel(b.Point)
	updateWyrmSegments(b)
}

func (r *Raid) wyrmDetour(b *Drone, spd float64) (Point, bool) {
	for _, turn := range [...]float64{0.45, -0.45, 0.95, -0.95, 1.55, -1.55, 2.2, -2.2, math.Pi} {
		candA := b.Angle + turn
		cand := Point{b.X + math.Cos(candA)*spd, b.Y + math.Sin(candA)*spd}
		if !r.wyrmProtectedPoint(cand) {
			b.Angle = candA
			return cand, true
		}
	}
	return Point{}, false
}

func (r *Raid) wyrmCheckBite(b *Drone, target *Pilot, dist float64) {
	if target == nil || b.cool > 0 || (b.State != "breach" && b.attacker == nil) {
		return
	}
	if dist < b.Radius+1.8 {
		r.melee(target, 24, math.Cos(b.Angle)*2.2, math.Sin(b.Angle)*2.2-0.6, "dune wyrm")
		b.cool = 28
	}
}

func (w *World) wyrmProtectedPoint(at Point) bool {
	if at.X < 6 || at.X >= float64(w.W-6) || at.Y < 8 || at.Y >= float64(w.H-6) {
		return true
	}
	if w.H > stratum2Y+40 && at.Y < float64(stratum2Y-6) {
		return true
	}
	if w.quietRoad(at) || w.wyrmNearVaultAlloy(at) {
		return true
	}
	return w.wyrmNearAnchor(at)
}

func (w *World) wyrmNearAnchor(at Point) bool {
	for _, s := range w.Starts {
		if at.distance(s) < 20 {
			return true
		}
	}
	for _, g := range w.Gates {
		if at.distance(g.Point) < 20 {
			return true
		}
	}
	for _, g := range w.exits {
		if at.distance(g.Point) < 20 {
			return true
		}
	}
	for _, s := range w.Sites {
		span, h := float64(s.effSpan())+4, float64(s.effHeight())+4
		if math.Abs(at.X-s.X) <= span && at.Y >= s.Y-h && at.Y <= s.Y+6 {
			return true
		}
	}
	return false
}

func (w *World) wyrmNearVaultAlloy(at Point) bool {
	cx, cy := int(at.X), int(at.Y)
	for y := max(0, cy-2); y <= min(w.H-1, cy+2); y++ {
		for x := max(0, cx-2); x <= min(w.W-1, cx+2); x++ {
			if w.Rows[y][x] == vaultAlloy {
				return true
			}
		}
	}
	return false
}

// carveWyrmTunnel permanently bores a 3-tile wide cavern tunnel through Stratum 2-4
// rock (including H4 basalt at Y >= stratum4Y), strictly refusing Vault Alloy and masonry.
func (r *Raid) carveWyrmTunnel(at Point) {
	if r.wyrmProtectedPoint(at) {
		return
	}
	cx, cy := int(at.X), int(at.Y)
	for y := max(2, cy-1); y <= min(r.H-3, cy+1); y++ {
		for x := max(2, cx-1); x <= min(r.W-3, cx+1); x++ {
			m := r.Rows[y][x]
			if m == '.' || m == vaultAlloy || m == 'b' {
				continue
			}
			r.Rows[y][x] = '.'
			r.wake(x, y-1)
		}
	}
}

func (r *Raid) wyrmHitIndex(at Point, pad float64) int {
	for i := range r.Drones {
		d := &r.Drones[i]
		if d.Kind != "wyrm" || d.HP <= 0 {
			continue
		}
		if wyrmClosestDist(d, at) <= d.Radius*0.85+pad {
			return i
		}
	}
	return -1
}

func wyrmClosestDist(d *Drone, at Point) float64 {
	best := d.distance(at)
	for _, seg := range d.Segments {
		if dist := seg.distance(at); dist < best {
			best = dist
		}
	}
	return best
}

func applyWyrmWeakPoint(d *Drone, hit Point, dmg int) (int, bool) {
	if d.Kind != "wyrm" || dmg <= 0 || hit == (Point{}) {
		return dmg, false
	}
	if (d.State == "windup" || d.State == "breach") && hit.distance(d.Point) <= d.Radius+1.6 {
		return max(1, int(math.Round(float64(dmg)*1.5))), true
	}
	return dmg, false
}
