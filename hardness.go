// Stratified rock hardness, vault alloy ('v') seals, and Real-mode dig/blast/beam filtering.
package main

import "math"

const (
	stratum2Y             = 300
	stratum3Y             = 580
	stratum4Y             = 880
	vaultAlloy       byte = 'v'
	digAlertRadius        = 28.0
	digAlertMemory        = 8 * hz
	digHintDuration       = 2 * hz
	digChipRadius         = 3
	hardness1HP           = 1
	hardness2HP           = 2
	hardness3HP           = 4
	hardness4HP           = 8
	stdBlastPower         = 2
	breachBlastPower      = 8
	novaBeamBase          = 3
	vaultSealHint         = "Vault Seal · Mk III or Breaching Charge"
	deepBasaltHint        = "Deep Basalt · Mk II+ Cutter required"
	hardRockHint          = "Hard Rock · Mk II+ recommended"
)

func init() {
	hookCanBreakCell = canBreakCell
	hookDigCell = digCell
}

func hardnessHP(h int) int {
	switch h {
	case 1:
		return hardness1HP
	case 2:
		return hardness2HP
	case 3:
		return hardness3HP
	default:
		return hardness4HP
	}
}

func (w World) inBounds(x, y int) bool {
	return x >= 0 && x < w.W && y >= 0 && y < w.H
}

func (w World) cellHardness(x, y int) int {
	if !w.Real || w.Compact || !w.inBounds(x, y) {
		return 1
	}
	mat := w.Rows[y][x]
	if mat == '.' {
		return 1
	}
	if mat == vaultAlloy || y >= stratum4Y {
		return 4
	}
	if y >= stratum3Y {
		return 3
	}
	if y >= stratum2Y {
		if mat == 'b' {
			return 3
		}
		return 2
	}
	return 1
}

func (w World) isHardAnchored(c cell) bool {
	return w.Real && !w.Compact && w.inBounds(c.x, c.y) && w.cellHardness(c.x, c.y) >= 4
}

func canBreakCell(w *World, x, y, power int, canBreachVault bool) bool {
	if !w.Real || w.Compact || !w.inBounds(x, y) {
		return true
	}
	mat := w.Rows[y][x]
	if mat == vaultAlloy && !canBreachVault {
		return false
	}
	return !(w.cellHardness(x, y) == 4 && power < 2)
}

func blockedCellHint(mat byte, h, power int, canBreachVault bool) (bool, string) {
	if mat == vaultAlloy && !canBreachVault {
		return true, vaultSealHint
	}
	if h == 4 && power < 2 {
		return true, deepBasaltHint
	}
	return false, ""
}

func preferDigHint(cur string, mat byte, next string) string {
	if next == "" {
		return cur
	}
	if cur == "" || mat == vaultAlloy {
		return next
	}
	return cur
}

func (w *World) hitCell(x, y, power int, canBreachVault bool) (broken bool, bounced bool, hint string) {
	if !w.inBounds(x, y) || w.Rows[y][x] == '.' {
		return false, false, ""
	}
	if !w.Real || w.Compact {
		w.Rows[y][x] = '.'
		w.wake(x, y-1)
		return true, false, ""
	}
	mat := w.Rows[y][x]
	h := w.cellHardness(x, y)
	if blocked, msg := blockedCellHint(mat, h, power, canBreachVault); blocked {
		return false, true, msg
	}
	c := cell{x, y}
	dmg := int(w.rockDamage[c]) + max(1, power)
	if dmg >= hardnessHP(h) {
		delete(w.rockDamage, c)
		w.Rows[y][x] = '.'
		w.wake(x, y-1)
		return true, false, ""
	}
	if w.rockDamage == nil {
		w.rockDamage = make(map[cell]uint8)
	}
	w.rockDamage[c] = uint8(min(255, dmg))
	if h == 3 && power == 1 {
		return false, false, hardRockHint
	}
	return false, false, ""
}

func cutterPower(p *Pilot) (power int, canBreachVault bool) {
	if p == nil || p.pilotM2.pack.CutterTier <= 1 {
		return 1, false
	}
	if p.pilotM2.pack.CutterTier == 2 {
		return 2, false
	}
	return 3, true
}

func blastBreakPower(gear int, isBreachCharge bool) (power int, canBreachVault bool) {
	if isBreachCharge || gear == landlordID || gear == lastAvalancheID {
		return breachBlastPower, true
	}
	return stdBlastPower, false
}

func drillBeamPower(gear int) (power int, canBreachVault bool) {
	if gear >= 0 && gear < len(tools) && (tools[gear].Base == novaBeamBase || tools[gear].Blast >= 4) {
		return 2, false
	}
	return 1, false
}

func setDigHint(p *Pilot, hint string) {
	if p != nil && hint != "" {
		p.DigHint = hint
		p.digHintTicks = digHintDuration
	}
}

func digCell(r *Raid, p *Pilot, at Point) bool {
	if !r.Real || r.Compact {
		return false
	}
	power, canBreach := cutterPower(p)
	r.digArea(p, at, power, canBreach, false)
	return true
}

func (r *Raid) digForBeam(at Point, p *Pilot) {
	if !r.Real || r.Compact {
		r.digBy(at, p)
		return
	}
	power, canBreach := drillBeamPower(p.Gear)
	r.digArea(p, at, power, canBreach, true)
}

func (r *Raid) craterForBeam(at Point, radius int, p *Pilot) {
	power, canBreach := drillBeamPower(p.Gear)
	hint := r.craterWithPower(at, radius, p, hookSkillDemolition(p), power, canBreach, true)
	setDigHint(p, hint)
}

func (r *Raid) digForShot(at Point, s *Shot) bool {
	if !r.Real || r.Compact {
		r.digBy(at, s.owner)
		return true
	}
	power, canBreach := blastBreakPower(s.Gear, false)
	cx, cy := int(at.X), int(at.Y)
	if !canBreach && r.inBounds(cx, cy) && r.cellHardness(cx, cy) >= 4 {
		msg := deepBasaltHint
		if r.Rows[cy][cx] == vaultAlloy {
			msg = vaultSealHint
		}
		setDigHint(s.owner, msg)
		return false
	}
	r.digArea(s.owner, at, power, canBreach, !canBreach)
	return !r.solid(at.X, at.Y)
}

func (r *Raid) digForEnemy(at Point) bool {
	if !r.Real || r.Compact {
		r.dig(at)
		return true
	}
	if r.isHardAnchored(cell{int(at.X), int(at.Y)}) {
		return false
	}
	r.digArea(nil, at, stdBlastPower, false, true)
	return !r.solid(at.X, at.Y)
}

func (r *Raid) craterHitCell(x, y int, m byte, power int, canBreach, blockH4 bool, wakeR int, tally *materialTally) (bool, string) {
	if r.Real && !r.Compact && blockH4 && !canBreach && r.cellHardness(x, y) >= 4 {
		msg := deepBasaltHint
		if m == vaultAlloy {
			msg = vaultSealHint
		}
		return false, msg
	}
	broken, bounced, hint := r.hitCell(x, y, power, canBreach)
	if !broken {
		if bounced {
			return false, hint
		}
		return false, ""
	}
	tally.record(r, x, y, m)
	for i := -wakeR; i <= wakeR; i++ {
		r.wake(x+i, y-1)
	}
	return true, ""
}

func (r *Raid) digArea(p *Pilot, at Point, power int, canBreach, blockH4 bool) {
	brokeAny, loudH3, hint := false, false, ""
	for y := max(0, int(at.Y)-digChipRadius); y <= min(r.H-1, int(at.Y)+digChipRadius); y++ {
		for x := max(0, int(at.X)-digChipRadius); x <= min(r.W-1, int(at.X)+digChipRadius); x++ {
			if math.Hypot(float64(x)+.5-at.X, float64(y)+.5-at.Y) >= digChipRadius || r.Rows[y][x] == '.' {
				continue
			}
			broke, loud, cellHint := r.digOneCell(x, y, power, canBreach, blockH4)
			brokeAny = brokeAny || broke
			loudH3 = loudH3 || loud
			hint = preferDigHint(hint, r.Rows[y][x], cellHint)
		}
	}
	setDigHint(p, hint)
	if loudH3 {
		r.alertDigNoise(at)
	}
	if brokeAny {
		r.fractureBy(at, digChipRadius, p)
	}
}

func (r *Raid) digOneCell(x, y, power int, canBreach, blockH4 bool) (broke, loudH3 bool, hint string) {
	mat := r.Rows[y][x]
	h := r.cellHardness(x, y)
	loudH3 = h == 3 && power == 1
	if blockH4 && !canBreach && h >= 4 {
		msg := deepBasaltHint
		if mat == vaultAlloy {
			msg = vaultSealHint
		}
		return false, loudH3, msg
	}
	broken, _, ch := r.hitCell(x, y, power, canBreach)
	if broken {
		for i := -1; i <= 1; i++ {
			r.wake(x+i, y-1)
		}
	}
	return broken, loudH3, ch
}

func (r *Raid) alertDigNoise(at Point) {
	reach := digAlertRadius * r.biomeEchoScale(at)
	for i := range r.Drones {
		d := &r.Drones[i]
		if d.Neutral || d.zone == "approach" || isGuardian(d.Kind) || d.distance(at) > reach {
			continue
		}
		d.lastSeen = at
		d.memory = max(d.memory, digAlertMemory)
	}
}
