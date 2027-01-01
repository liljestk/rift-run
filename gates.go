// Reinforced extraction gates: heavy physics bodies with high blast resistance.
package main

import (
	"math"
	"slices"
)

const (
	gateMaxHP        = 600
	gateArmor        = 20
	gateHalfW        = 3.0
	gateBaseY        = 4.0
	gateTopY         = 4.5
	gateGravity      = 0.082
	gateMaxSpeed     = 2.2
	gateImpulseScale = 0.28
	gateImpactSpeed  = 1.6
	gateMinCraterR   = 5
)

type Gate struct {
	Kind   string `json:",omitempty"`
	Wait   int    `json:",omitempty"`
	hidden bool
	Point
	HP, MaxHP int
	ID        int
	Angle     float64
	vx, vy    float64
	spin      float64
}

func newGate(x, y float64, id int) Gate {
	return Gate{Point: Point{X: x, Y: y}, HP: gateMaxHP, MaxHP: gateMaxHP, ID: id}
}

func (r *Raid) updateGates() {
	for i := len(r.Gates) - 1; i >= 0; i-- {
		g := &r.Gates[i]
		r.applyGateImpulses(g)
		r.stepGate(g)
		if g.HP <= 0 && len(r.Gates) > 1 {
			r.destroyGate(i)
		}
	}
}

func (r *Raid) applyGateImpulses(g *Gate) {
	for _, b := range r.impulses {
		if math.Abs(b.X-g.X) > b.reach+gateHalfW {
			continue
		}
		d := b.distance(g.Point)
		if d >= b.reach+gateHalfW {
			continue
		}
		force := 1 - d/(b.reach+gateHalfW)
		push := force * (g.X - b.X) / max(1, d) * gateImpulseScale
		g.vx += push
		g.vy -= force * gateImpulseScale * 0.9
		g.spin += push * 0.14
	}
}

func (r *Raid) gateSupport(g Gate) (left, mid, right bool) {
	y := g.Y + gateBaseY + 0.15
	return r.solid(g.X-2.5, y), r.solid(g.X, y), r.solid(g.X+2.5, y)
}

func (r *Raid) stepGate(g *Gate) {
	left, mid, right := r.gateSupport(*g)
	supported := left || mid || right
	if g.vx == 0 && g.vy == 0 && supported {
		r.settleGateTilt(g, left, mid, right)
		return
	}
	g.vy = min(gateMaxSpeed, max(-gateMaxSpeed, g.vy+gateGravity))
	g.vx = min(gateMaxSpeed, max(-gateMaxSpeed, g.vx)) * 0.96
	g.Angle = max(-0.45, min(0.45, g.Angle+g.spin))
	g.spin *= 0.88
	r.moveGate(g)
}

func (r *Raid) settleGateTilt(g *Gate, left, mid, right bool) {
	if left && !mid && !right {
		g.vx += 0.06
		g.spin += 0.018
		return
	}
	if right && !mid && !left {
		g.vx -= 0.06
		g.spin -= 0.018
		return
	}
	g.Angle *= 0.82
	g.spin *= 0.7
	if math.Abs(g.Angle) < 0.005 {
		g.Angle = 0
	}
}

func (r *Raid) moveGate(g *Gate) {
	steps := max(1, math.Ceil(2*max(math.Abs(g.vx), math.Abs(g.vy))))
	// A falling gate hurts each pilot once per tick, not once per sub-step.
	crushed := map[*Pilot]bool{}
	for range int(steps) {
		dx, dy := g.vx/steps, g.vy/steps
		if !r.gateBlockedX(g.X+dx, g.Y) {
			g.X += dx
		} else {
			g.vx *= -0.22
			g.spin *= -0.4
		}
		if r.gateBlockedY(g.X, g.Y+dy, dy) {
			r.landGate(g, dy)
			break
		}
		g.Y += dy
		if g.vy > 0.7 {
			r.crushUnderGate(*g, crushed)
		}
	}
	if math.Abs(g.vx)+math.Abs(g.vy) < 0.025 {
		g.vx, g.vy = 0, 0
	}
}

func (r *Raid) gateBlockedX(x, y float64) bool {
	if x < gateHalfW || x >= float64(r.W)-gateHalfW {
		return true
	}
	return r.solid(x-gateHalfW, y) || r.solid(x+gateHalfW, y) ||
		r.solid(x-gateHalfW, y+gateBaseY-1) || r.solid(x+gateHalfW, y+gateBaseY-1)
}

func (r *Raid) gateBlockedY(x, y, dy float64) bool {
	if dy > 0 {
		bottom := y + gateBaseY
		return bottom >= float64(r.H)-1 || r.solid(x-2.5, bottom) || r.solid(x, bottom) || r.solid(x+2.5, bottom)
	}
	top := y - gateTopY
	return top < 1 || r.solid(x-2.2, top) || r.solid(x+2.2, top)
}

func (r *Raid) landGate(g *Gate, dy float64) {
	if dy > 0 && g.vy > gateImpactSpeed {
		r.damageGateAt(g, int((g.vy-gateImpactSpeed)*35), true)
		if len(r.blasts) < flashLimit {
			r.serial++
			r.blasts = append(r.blasts, Blast{Point: Point{g.X, g.Y + gateBaseY}, Radius: 3, ID: r.serial})
		}
	}
	g.vx *= 0.55
	g.vy *= -0.18
	g.spin *= 0.5
	if math.Abs(g.vy) < 0.12 {
		g.vy = 0
	}
}

// Crush damage per tick for a falling gate, by fall speed in tiles per tick.
const (
	gateCrushBase  = 10
	gateCrushSpeed = 18
	gateCrushMax   = 55
)

func (r *Raid) crushUnderGate(g Gate, crushed map[*Pilot]bool) {
	r.removeDrones(nil, func(d Drone) bool {
		return math.Abs(d.X-g.X) < gateHalfW+1 && d.Y > g.Y && d.Y < g.Y+gateBaseY+1.5
	})
	for _, p := range r.Players {
		if p.Status != "live" || crushed[p] {
			continue
		}
		if math.Abs(p.X-g.X) < gateHalfW+0.5 && p.Y > g.Y && p.Y < g.Y+gateBaseY+1.2 {
			crushed[p] = true
			dmg := min(gateCrushMax, int(gateCrushBase+g.vy*gateCrushSpeed))
			r.inflict(p, dmg, g.vx, g.vy, "gate", "", 0)
		}
	}
}

func (r *Raid) hitGate(p Point, rawDamage int, heavy bool) bool {
	for i := len(r.Gates) - 1; i >= 0; i-- {
		g := &r.Gates[i]
		if math.Abs(p.X-g.X) > gateHalfW+0.6 || p.Y < g.Y-gateTopY || p.Y > g.Y+gateBaseY {
			continue
		}
		r.damageGateAt(g, rawDamage, heavy)
		if g.HP <= 0 && len(r.Gates) > 1 {
			r.destroyGate(i)
		}
		return true
	}
	return false
}

func (r *Raid) damageGateAt(g *Gate, rawDamage int, heavy bool) {
	effective := rawDamage - gateArmor
	if !heavy && rawDamage < 25 {
		effective = 0
	} else if heavy && effective < 1 {
		effective = 1
	}
	if effective <= 0 {
		return
	}
	g.HP -= effective
	if g.HP < 1 && len(r.Gates) <= 1 {
		g.HP = 1
	}
}

func (r *Raid) blastGates(at Point, radius float64, rawDamage int, heavy bool) {
	r.blastGatesScaled(at, radius, rawDamage, heavy, 1)
}

func (r *Raid) blastGatesScaled(at Point, radius float64, rawDamage int, heavy bool, structScale float64) {
	scale := max(1.0, structScale)
	for i := len(r.Gates) - 1; i >= 0; i-- {
		g := &r.Gates[i]
		dist := g.distance(at)
		if dist > radius+gateHalfW {
			continue
		}
		factor := 1 - 0.5*dist/(radius+gateHalfW)
		r.damageGateAt(g, int(math.Round(float64(rawDamage)*factor*scale)), heavy)
		if g.HP <= 0 && len(r.Gates) > 1 {
			r.destroyGate(i)
		}
	}
}

func (r *Raid) shotHitsGate(s *Shot) bool {
	if s.Mini || tools[s.Gear].Blast < gateMinCraterR {
		return false
	}
	for _, g := range r.Gates {
		if math.Abs(s.X-g.X) <= gateHalfW+0.5 && s.Y >= g.Y-gateTopY && s.Y <= g.Y+gateBaseY {
			return true
		}
	}
	return false
}

func (r *Raid) crushGates(b *Chunk, speed float64) bool {
	if speed < 0.8 || b.Size < 1.4 {
		return false
	}
	for i := len(r.Gates) - 1; i >= 0; i-- {
		g := &r.Gates[i]
		if math.Abs(b.X-g.X) > gateHalfW+b.Size || b.Y < g.Y-gateTopY || b.Y > g.Y+gateBaseY {
			continue
		}
		r.damageGateAt(g, int(speed*b.Size*8), true)
		g.vx += b.velocity.X * 0.08
		if g.HP <= 0 && len(r.Gates) > 1 {
			r.destroyGate(i)
		}
		return true
	}
	return false
}

func (r *Raid) destroyGate(index int) {
	g := r.Gates[index]
	r.Gates = slices.Delete(r.Gates, index, index+1)
	if len(r.impulses) < 16 {
		r.impulses = append(r.impulses, shock{g.Point, 14})
	}
	if len(r.blasts) < flashLimit {
		r.serial++
		r.blasts = append(r.blasts, Blast{Point: g.Point, Radius: 7, ID: r.serial})
	}
	for i := range 8 {
		spread := float64(i) - 3.5
		kind := "beam"
		if i%3 == 0 {
			kind = "slab"
		} else if i%3 == 1 {
			kind = "panel"
		}
		r.fragment(Point{g.X + spread*0.6, g.Y - 1}, Point{spread * 0.36, -0.7 - float64(i%3)*0.32}, kind, 1.5+float64(i%2)*0.45)
	}
}
