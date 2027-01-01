package main

import "slices"

const (
	pitShaft    = 32
	shaftPulses = 2
)

func (w World) validStations() bool {
	for _, area := range w.Chart {
		for _, s := range area.Sites {
			if w.solid(s.Panel.X, s.Panel.Y) || !w.solid(s.Panel.X, s.Panel.Y+bodyHeight) {
				return false
			}
			if !w.validAlternative(s) {
				return false
			}
		}
	}
	return true
}

func (w World) validAlternative(s landmark) bool {
	if s.ID == "excavation_pit" {
		return w.canOpenShaft(int(s.X)+pitShaft, roadY+16)
	}
	if s.Backup == nil {
		return w.SectorID != "" && !isLegacyStation(s.ID)
	}
	if w.solid(s.Backup.X, s.Backup.Y) {
		return false
	}
	if len(s.Cuts) > 0 {
		return len(s.Cuts) == 2 && w.suspended(s)
	}
	return w.canOpenShaft(int(s.Backup.X), int(s.Backup.Y+bodyHeight))
}

// Rehearse vertical starter cuts on a narrow terrain copy. Never wake or
// damage the room during layout checks. Allow at most two excavations
// through the roof and require a three-tile passage to the room floor.
func (w World) canOpenShaft(x, floor int) bool {
	if x < 4 || x+4 >= w.W || floor >= w.H || floor <= roadY || w.Rows[floor][x] == '.' {
		return false
	}
	cut := World{W: 9, H: floor - roadY}
	for y := roadY; y < floor; y++ {
		cut.Rows = append(cut.Rows, slices.Clone(w.Rows[y][x-4:x+5]))
	}
	shots := 0
	for y, row := range cut.Rows {
		if row[4] != '.' {
			if shots >= shaftPulses {
				return false
			}
			cut.dig(Point{4.5, float64(y)})
			shots++
		}
	}
	for _, row := range cut.Rows {
		if row[3] != '.' || row[4] != '.' || row[5] != '.' {
			return false
		}
	}
	return true
}
