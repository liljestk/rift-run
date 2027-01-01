// Only reinforced standard gates participate in gate physics. Auxiliary
// exits are fixed infrastructure, tracked separately from last-gate protection.
package main

import "math"

const (
	emergencyLift   = "lift"
	maintenanceExit = "maintenance"
	recoveryExit    = "recovery"
	liftDelay       = 10 * hz
	liftAlertRadius = 52.0   // Tiles within which an emergency lift call draws nearby patrols.
	liftAlertMemory = 8 * hz // Ticks alerted patrols search the lift pad per pulse.
	discoveryRadius = 32
	exitRadius      = 8
	inactive        = -1
	realLiftX       = 471 // Between the two landmark footprints, east of the garrison.
	deepLiftBaseID  = 100
	deepStratumY    = 380.0
	exitVerticalWt  = 2.5
)

func (w *World) placeExits() {
	for offset := 0; offset < w.W; offset += district {
		shaft := offset + 212
		// Leave the road intact above a four-tile drillable roof.
		for y := roadY; y <= roadY+3; y++ {
			w.beam(shaft-7, shaft+7, y)
		}
		w.clearBox(shaft-6, shaft+6, roadY+4, roadY+10)
		w.beam(shaft-7, shaft+7, roadY+11)
		for _, side := range []int{-7, 7} {
			w.strut(shaft+side, roadY+4, roadY+11)
		}
		id := len(w.Gates) + len(w.exits) + 1
		x := 397
		if w.Real {
			x = realLiftX
		}
		lift := newGate(float64(offset+x)+.5, roadY-bodyHeight, id)
		lift.Kind, lift.Wait = emergencyLift, inactive
		hatch := newGate(float64(shaft)+.5, roadY+11-bodyHeight, id+1)
		hatch.Kind, hatch.Wait, hatch.hidden = maintenanceExit, inactive, true
		w.exits = append(w.exits, lift, hatch)
	}
}

func (w World) validExits() bool {
	surface, deep := 0, 0
	for _, g := range w.exits {
		if w.solid(g.X, g.Y) || !w.solid(g.X, g.Y+bodyHeight) {
			return false
		}
		if g.Kind == maintenanceExit && !w.canOpenShaft(int(g.X), roadY+11) {
			return false
		}
		if g.ID >= deepLiftBaseID {
			if g.Kind != emergencyLift {
				return false
			}
			deep++
			continue
		}
		surface++
	}
	if w.SectorID != "" {
		total := len(w.Gates) + len(w.exits)
		return total >= 7 && total <= 10 && deep >= 1
	}
	return w.Tier != 0 || surface == 2*len(w.Chart)
}

func (r *Raid) alertLiftCall(at Point) {
	reach := liftAlertRadius * r.biomeEchoScale(at)
	for i := range r.Drones {
		d := &r.Drones[i]
		if d.Neutral || d.zone == "approach" || isGuardian(d.Kind) || d.distance(at) > reach {
			continue
		}
		d.lastSeen = at
		d.memory = max(d.memory, liftAlertMemory)
	}
}

func (r *Raid) stepExits() {
	if len(r.Chart) == 0 {
		return
	}
	for i := range r.exits {
		g := &r.exits[i]
		if g.Sealed {
			continue
		}
		switch g.Kind {
		case emergencyLift:
			if g.Wait > 0 {
				g.Wait--
				if g.Wait == liftDelay/2 {
					r.alertLiftCall(g.Point)
				}
			}
		case maintenanceExit:
			r.checkHatch(g)
		}
	}
}

func (r *Raid) checkHatch(g *Gate) {
	if g.hidden {
		for _, p := range r.Players {
			if p.Status == "live" && p.distance(g.Point) < discoveryRadius {
				g.hidden = false
				break
			}
		}
	}
	g.Wait = inactive
	if g.hidden {
		return
	}
	for y := roadY; y <= roadY+3; y++ {
		for dx := -1; dx <= 1; dx++ {
			if r.Rows[y][int(g.X)+dx] != '.' {
				return
			}
		}
	}
	g.Wait = 0
}

func (r *Raid) liftControl(p *Pilot) *Gate {
	if p.Status != "live" || p.HP <= 0 || len(r.exits) == 0 {
		return nil
	}
	for i := range r.exits {
		g := &r.exits[i]
		if !g.Sealed && g.Kind == emergencyLift && g.Wait == inactive && r.canReach(p, g.Point) && !r.atGate(p) {
			return g
		}
	}
	return nil
}

func (w World) knownExits() []Gate {
	gates := make([]Gate, 0, len(w.exits)+len(w.Gates))
	for _, group := range [][]Gate{w.Gates, w.exits} {
		for _, g := range group {
			if g.hidden {
				continue
			}
			if g.Wait == 0 && w.solid(g.X, g.Y) {
				g.Wait = inactive
			}
			gates = append(gates, g)
		}
	}
	return gates
}

func sameStratumAt(a, b Point, line float64) bool {
	return (a.Y < line) == (b.Y < line)
}

func exitScore(a, b Point) float64 {
	return math.Hypot(a.X-b.X, (a.Y-b.Y)*exitVerticalWt)
}

func betterExit(p Point, cand, best Gate, line float64) bool {
	if best.ID == 0 {
		return true
	}
	sameCand := sameStratumAt(p, cand.Point, line)
	sameBest := sameStratumAt(p, best.Point, line)
	if sameCand != sameBest {
		return sameCand
	}
	return exitScore(p, cand.Point) < exitScore(p, best.Point)
}

func (w World) nearest(p Point) Gate {
	best := Gate{}
	line := deepStratumY
	if w.SectorID != "" {
		line = sectorDeepStratumY
	}
	for _, group := range [][]Gate{w.Gates, w.exits} {
		for _, g := range group {
			callable := g.Kind == emergencyLift && (w.Tier > 0 || g.ID >= deepLiftBaseID)
			if g.Sealed || g.hidden || (g.Wait != 0 && !callable) || w.solid(g.X, g.Y) || w.wet(g.Point) {
				continue
			}
			if betterExit(p, g, best, line) {
				best = g
			}
		}
	}
	return best
}

// exitID returns the closest usable exit within range. Auxiliary exits need
// line of sight, so a walled-off hatch never hides an open gate behind it.
func (r *Raid) exitID(p *Pilot) int {
	if !p.canExtractLoot() || p.pilotM4.downedTicks > 0 {
		return 0
	}
	best, bestDist := 0, float64(exitRadius)
	for _, group := range [][]Gate{r.Gates, r.exits} {
		for _, g := range group {
			if g.Sealed || g.hidden || g.Wait != 0 || r.solid(g.X, g.Y) || r.wet(g.Point) {
				continue
			}
			d := p.distance(g.Point)
			if d >= bestDist || (g.Kind != "" && !r.clearLine(p.Point, g.Point)) {
				continue
			}
			best, bestDist = g.ID, d
		}
	}
	return best
}

func (r *Raid) holdExit(p *Pilot) {
	id := 0
	if p.input.Use {
		id = r.exitID(p)
	}
	if id == 0 || p.holdingID != 0 && p.holdingID != id {
		p.Hold = 0
	}
	p.holdingID = id
	if id != 0 {
		p.Hold++
	}
}

func (r *Raid) stillExtracting(p *Pilot) bool {
	if p.holdingID != 0 && p.holdingID == r.exitID(p) {
		if p.Hold >= holdTicks {
			hookRecordPactExtract(r, p, p.holdingID)
		}
		return true
	}
	p.Hold, p.holdingID = 0, 0
	return false
}
