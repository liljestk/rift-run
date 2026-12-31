// Systemic per-biome gameplay rules shared across native and WASM builds.
package main

const (
	canyonShotDrift    = 0.016
	canyonFireBonus    = 4
	cavernEchoScale    = 1.45
	volcanicPilotLift  = -3.35
	volcanicEnemyLift  = -3.0
	alpineWakeRadius   = 3
	ruinsFractureBonus = 2
)

func (w World) canyonWindDir(x float64) float64 {
	if w.biomeAt(int(x)) != biomeCanyon {
		return 0
	}
	if (max(0, int(x))/district)%2 == 0 {
		return 1
	}
	return -1
}

func (r *Raid) biomeShotDrift(s *Shot, weight float64) {
	if !((weight > 0 && !s.Mini) || s.Element > 0) {
		return
	}
	if dir := r.canyonWindDir(s.X); dir != 0 {
		s.VX += canyonShotDrift * dir
	}
}

func (w World) biomeFireReach(at Point, base int) int {
	if w.biomeAt(int(at.X)) == biomeCanyon {
		return base + canyonFireBonus
	}
	return base
}

func (w World) biomeEchoScale(at Point) float64 {
	if w.biomeAt(int(at.X)) == biomeCavern {
		return cavernEchoScale
	}
	return 1.0
}

func (w World) biomeSteamLift(at Point) (float64, float64) {
	if w.biomeAt(int(at.X)) == biomeVolcanic {
		return volcanicPilotLift, volcanicEnemyLift
	}
	return -2.7, -2.4
}

func (r *Raid) biomeBlastHeat(at Point, radius int) {
	if radius < 5 || r.matterField == nil || r.biomeAt(int(at.X)) != biomeVolcanic {
		return
	}
	lit := 0
	cx, baseY := int(at.X), int(at.Y)+radius
	for _, dx := range []int{-1, 1, 0} {
		if r.igniteFloorNear(cx+dx, baseY) {
			lit++
			if lit >= 2 {
				return
			}
		}
	}
}

func (r *Raid) igniteFloorNear(x, baseY int) bool {
	for _, dy := range []int{0, -1, 1, -2} {
		y := baseY + dy
		if !r.solid(float64(x), float64(y)) && r.solid(float64(x), float64(y+1)) && r.ignite(cell{x, y}) {
			return true
		}
	}
	return false
}

func (w World) biomeWakeRadius(at Point, blastRadius int) int {
	if blastRadius >= 4 && w.biomeAt(int(at.X)) == biomeAlpine {
		return alpineWakeRadius
	}
	return 1
}

func (r *Raid) wakeAlpineOverhang(i, j int) {
	if j+1 >= r.H {
		return
	}
	if i > 0 && r.Rows[j+1][i-1] != '.' {
		r.wake(i-1, j)
	}
	if i+1 < r.W && r.Rows[j+1][i+1] != '.' {
		r.wake(i+1, j)
	}
}

func (w World) biomeFractureRadius(at Point, radius int) int {
	if radius >= 3 && w.biomeAt(int(at.X)) == biomeRuins {
		return radius + ruinsFractureBonus
	}
	return radius
}
