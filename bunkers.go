package main

// One bunker per district pair. The remote approach brings pilots to its
// airlock by lift. Only districts with an eastern overflow start need a
// separate service pickup behind the garrison.
func (w *World) pairBunkers() {
	var bunkers []Gate
	w.exits = nil
	for i, g := range w.Gates {
		if i%2 == 0 {
			bunkers = append(bunkers, g)
		} else {
			w.bunkerLift(i, exitX)
		}
	}
	w.Gates = bunkers
	for _, s := range w.Starts {
		i := int(s.X) / district
		if int(s.X)%district > baseX {
			w.bunkerLift(i, realLiftX)
		}
	}
}

func (w *World) bunkerLift(index, x int) {
	id := len(w.Chart) + len(w.exits) + 1
	g := newGate(float64(index*district+x)+.5, roadY-bodyHeight, id)
	g.Kind, g.Wait = emergencyLift, inactive
	w.exits = append(w.exits, g)
}

func (w World) gateCount() int {
	if w.SectorID != "" {
		return 2
	}
	if w.Tier > 0 && !w.Compact {
		return max(2, len(w.Chart)/2)
	}
	return len(w.Chart)
}

func (w World) escapeFor(start Point) Gate {
	if w.Tier > 0 {
		return w.nearest(start)
	}
	i := int(start.X) / district
	if i >= 0 && i < len(w.Gates) {
		return w.Gates[i]
	}
	return Gate{}
}

func (w World) validDestination(g Gate) bool {
	if g.ID == 0 || g.HP <= 0 || w.solid(g.X, g.Y) || w.wet(g.Point) {
		return false
	}
	if g.Kind == emergencyLift {
		return w.solid(g.X, g.Y+bodyHeight)
	}
	return w.solid(g.X, g.Y+gateBaseY)
}

func (r *Raid) enableRouteLifts() {
	r.exits = append([]Gate(nil), r.exits...)
	for i := range r.exits {
		if r.exits[i].Kind == emergencyLift {
			r.exits[i].Wait = 0
		}
	}
}
