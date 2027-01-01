package main

import (
	"errors"
	"math"
	"slices"
)

type elementTool struct {
	ID, Name                 string
	Speed, Gravity           float64
	Radius, Cooldown, Volume int
}
type elementConfig struct {
	Version, FireTicks, IceTicks, SteamTicks, SourceDelay int
	Tools                                                 []elementTool
}

func (e elementConfig) validate() error {
	ids := []string{"water", "ice", "fire", "wind"}
	if e.Version != 1 || len(e.Tools) != len(ids) {
		return errors.New("invalid element catalog")
	}
	for _, n := range []int{e.FireTicks, e.IceTicks, e.SteamTicks, e.SourceDelay} {
		if n < 1 || n > hz*30 {
			return errors.New("invalid element lifetime")
		}
	}
	for i, t := range e.Tools {
		if t.ID != ids[i] || t.Name == "" || !t.valid() {
			return errors.New("invalid elemental projectile")
		}
	}
	return nil
}
func (t elementTool) valid() bool {
	return t.Speed > 0 && t.Speed <= 6 && t.Gravity >= 0 && t.Gravity <= .2 && t.Radius > 0 && t.Radius <= 16 &&
		t.Cooldown >= 10 && t.Volume >= 1 && t.Volume <= 64
}

type emitter struct {
	Point
	Kind, Wait int
}
type impact struct {
	at       cell
	kind, dx int
	owner    *Pilot
}

func (r *Raid) elementFire(p *Pilot) bool {
	if p.ElementWait > 0 {
		p.ElementWait--
	}
	k := p.input.Element
	if r.Real || k < water || k > gust || !p.input.Fire {
		return false
	}
	if p.ElementWait > 0 || p.cooling > 0 || len(r.shots) >= shotLimit {
		return true
	}
	def := content.Elements.Tools[k-1]
	angle := math.Atan2(p.input.Aim.Y-p.Y, p.input.Aim.X-p.X)
	r.serial++
	r.shots = append(r.shots, Shot{Point: p.Point, owner: p, Element: k, ID: r.serial, VX: math.Cos(angle) * def.Speed, VY: math.Sin(angle) * def.Speed})
	p.ElementWait = def.Cooldown
	p.cooling = 4
	p.Fired++
	p.flashTicks = muzzleFlashTicks
	return true
}

func (r *Raid) advanceElement(s *Shot) bool {
	s.Age++
	s.VY += content.Elements.Tools[s.Element-1].Gravity
	steps := math.Ceil(math.Hypot(s.VX, s.VY) * 2)
	for range int(steps) {
		next := Point{s.X + s.VX/steps, s.Y + s.VY/steps}
		if r.solid(next.X, next.Y) || s.Age >= 42 {
			r.hitElementBy(tile(s.Point), s.Element, s.VX, s.owner)
			return true
		}
		s.Point = next
		if r.elementContact(s) {
			r.hitElementBy(tile(s.Point), s.Element, s.VX, s.owner)
			return true
		}
	}
	return false
}

func (r *Raid) elementContact(s *Shot) bool {
	k := r.substance(tile(s.Point))
	if k == water || k == lava || k == flame || k == steam {
		return true
	}
	for _, p := range r.Players {
		if p != s.owner && p.Status == "live" && p.distance(s.Point) < 1.6 {
			return true
		}
	}
	for i := range r.Drones {
		if r.Drones[i].distance(s.Point) < max(1.6, r.Drones[i].Radius+0.3) {
			r.damageDrone(i, 6, s.owner)
			return true
		}
	}
	return r.hitSourceBy(s.Point, s.VX, s.owner)
}

func (r *Raid) hitElement(a cell, k int, vx float64) { r.hitElementBy(a, k, vx, nil) }

func (r *Raid) hitElementBy(a cell, k int, vx float64, owner *Pilot) {
	if r.matterField == nil || len(r.strikes) >= 64 {
		return
	}
	dir := 1
	if vx < 0 {
		dir = -1
	}
	r.strikes = append(r.strikes, impact{a, k, dir, owner})
}
func (r *Raid) hitSource(at Point, vx float64) bool { return r.hitSourceBy(at, vx, nil) }

func barrelElementMaterial(kind int) string {
	switch kind {
	case water:
		return "barrel_water"
	case frost:
		return "barrel_frost"
	case flame:
		return "barrel_fire"
	case gust:
		return "barrel_gust"
	default:
		return "metal"
	}
}

func (r *Raid) hitSourceBy(at Point, vx float64, owner *Pilot) bool {
	if r.matterField == nil {
		return false
	}
	for i, s := range r.emitters {
		if s.Wait == 0 && s.distance(at) < 1.7 {
			r.emitters[i].Wait = content.Elements.SourceDelay
			r.hitElementBy(tile(s.Point), s.Kind, vx, owner)
			hookBlastMaterial(r, s.Point, 2, barrelElementMaterial(s.Kind), owner)
			return true
		}
	}
	return false
}

func (r *Raid) triggerSources(at Point, radius int) { r.triggerSourcesBy(at, radius, nil) }

func (r *Raid) triggerSourcesBy(at Point, radius int, owner *Pilot) {
	if r.matterField == nil {
		return
	}
	for _, e := range r.emitters {
		if e.distance(at) < float64(radius)+1 {
			r.hitSourceBy(e.Point, e.X-at.X, owner)
		}
	}
}

// Resolve effects in material order so packet arrival and shot iteration
// never decide between quenching, freezing, ignition and wind.
func (r *Raid) react() {
	if r.matterField == nil {
		return
	}
	r.occupants = r.Players
	for i := range r.emitters {
		if r.emitters[i].Wait > 0 {
			r.emitters[i].Wait--
		}
	}
	slices.SortFunc(r.strikes, func(a, b impact) int {
		if a.kind != b.kind {
			return a.kind - b.kind
		}
		if a.at != b.at {
			return (a.at.y-b.at.y)*r.W + a.at.x - b.at.x
		}
		return a.dx - b.dx
	})
	for _, v := range r.strikes {
		r.applyImpact(v)
	}
	r.strikes = r.strikes[:0]
	r.blizzardQuench = r.weather.Condition == "blizzard"
	r.stepVolume()
	for _, p := range r.Players {
		if p.Status == "live" && p.HP > 0 {
			r.exposure(p)
		}
	}
	r.enemyExposure()
}
func (w World) protected(a cell) bool {
	pt := a.center()
	for _, p := range w.occupants {
		if p.Status == "live" && math.Abs(p.X-pt.X) < 1.3 && math.Abs(p.Y-pt.Y) < 1.95 {
			return true
		}
	}
	for _, g := range w.Gates {
		if g.distance(pt) < 5 {
			return true
		}
	}
	for _, g := range w.exits {
		if g.distance(pt) < 4 {
			return true
		}
	}
	return false
}
