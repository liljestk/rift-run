// Generalized guardian registry, format/tier routing, participant scaling,
// weak-point multipliers, HUD projection and Wave 1 hooks.
package main

import (
	"math"
	"math/rand/v2"
)

const (
	wardenLegOffsetY  = 2.2
	wardenWeakRadius  = 2.4
	wardenAimRadius   = 2.0
	wardenLegsMult    = 1.5
	wardenReactorMult = 1.75
)

type guardianDef struct {
	Kind          string
	Name          string
	HomeLandmark  string
	BaseHP        int
	ScalePct      int
	MaxPilots     int
	EngageRadius  float64
	LeashRadius   float64
	WreckWeaponID int
}

var guardianRegistry = map[string]guardianDef{
	warden: {
		Kind: warden, Name: "The Warden", HomeLandmark: "machine_depot",
		BaseHP: 900, ScalePct: 40, MaxPilots: 4, EngageRadius: 80, LeashRadius: bossLeash, WreckWeaponID: lastAvalancheID,
	},
	leviathan: {
		Kind: leviathan, Name: "Leviathan",
		BaseHP: 750, ScalePct: 0, MaxPilots: 1, EngageRadius: 95, LeashRadius: bossLeash, WreckWeaponID: 0,
	},
}

func init() {
	hookSpawnGuardian = func(w *World) { w.spawnGuardian() }
	hookStepGuardian = func(r *Raid, b *Drone) { r.stepGuardian(b) }
	hookGuardianHUD = func(r *Raid) *BossHUD { return r.guardianHUD() }
	hookGuardianWreckWeapon = func(r *Raid, rng *rand.Rand) int { return r.guardianWreckWeapon(rng) }
	hookScaleGuardian = func(r *Raid, b *Drone) { r.wardenScaleHP(b) }
	hookWardenWeakPoint = func(r *Raid, d *Drone, at Point, dmg int, source *Pilot) int {
		return r.wardenWeakPointDamage(d, at, dmg, source)
	}
}

func guardianFor(kind string) guardianDef {
	if def, ok := guardianRegistry[kind]; ok {
		return def
	}
	return guardianRegistry[leviathan]
}

func guardianForFormat(compact bool) guardianDef {
	if compact {
		return guardianRegistry[leviathan]
	}
	return guardianRegistry[warden]
}

func (w *World) firstLandmark(id string) (landmark, bool) {
	for _, area := range w.Chart {
		for _, s := range area.Sites {
			if s.ID == id {
				return s, true
			}
		}
	}
	return landmark{}, false
}

// spawnGuardian routes Vault Run to Leviathan (750 HP) and Frontier to The Warden (900 HP).
// Real Foothills and Mines prune guardians later in tiers.go:tuneGuards.
func (w *World) spawnGuardian() {
	if w.Compact {
		w.spawnBoss()
		return
	}
	w.spawnWarden()
}

func (w *World) sectorWardenSite(home string) (landmark, bool) {
	for _, id := range []string{home, "sunken_armory", "mycology_lab", "smelter_ruins", "viaduct_fortress"} {
		if site, ok := w.firstLandmark(id); ok {
			return site, true
		}
	}
	if len(w.Chart) > 3 && len(w.Chart[3].Sites) > 0 {
		return w.Chart[3].Sites[0], true
	}
	return landmark{}, false
}

func (w *World) sectorWardenPos(home string, h enemyHull) (Point, bool) {
	site, ok := w.sectorWardenSite(home)
	if !ok {
		return Point{}, false
	}
	if site.ID == home {
		pos := Point{site.Panel.X, float64(roadY-20) - h.sole}
		if !w.quietRoad(pos) && w.fitsEnemy(h, pos.X, pos.Y) {
			return pos, true
		}
	}
	for _, dx := range []float64{22, -22, 28, -28, 34, -34, 40, -40, 46, -46, 54, -54, 62, -62} {
		spot, found := w.groundSpot(site.Panel.X+dx, float64(roadY-2))
		if !found {
			continue
		}
		pos := Point{spot.X, math.Floor(spot.Y) + 1 - h.sole}
		if !w.quietRoad(pos) && w.fitsEnemy(h, pos.X, pos.Y) {
			return pos, true
		}
	}
	for _, roofY := range []int{roadY - 12, roadY - 15, roadY - 16, roadY - 18, roadY - 20, roadY - 28, roadY - 36, roadY - 44} {
		pos := Point{site.Panel.X, float64(roofY) - h.sole}
		if !w.quietRoad(pos) && w.fitsEnemy(h, pos.X, pos.Y) {
			return pos, true
		}
	}
	return Point{site.Panel.X, float64(roadY-12) - h.sole}, true
}

func (w *World) spawnWarden() {
	if w.SectorID != "" {
		if sec, ok := sectorByID(w.SectorID); ok && !sec.HasGuardian {
			return
		}
	}
	def := guardianFor(warden)
	probe := spawnDrone(Point{}, warden)
	h := hullFor(&probe)
	var pos Point
	grounded := false
	if w.SectorID != "" {
		var ok bool
		if pos, ok = w.sectorWardenPos(def.HomeLandmark, h); ok {
			grounded = w.solid(pos.X, pos.Y+h.sole+contactEpsilon)
		} else {
			pos = Point{2150, float64(roadY-20) - h.sole}
		}
	} else if site, ok := w.firstLandmark(def.HomeLandmark); ok {
		pos = Point{site.Panel.X, float64(roadY-20) - h.sole}
		if w.quietRoad(pos) {
			offset := (int(site.Panel.X) / district) * district
			pos = Point{float64(offset + realLiftX - safeRoadHeight - 1), float64(roadY) - h.sole}
		}
		grounded = true
	} else {
		x, y := district+baseX, spawnY-28
		w.clearBox(x-9, x+9, y-9, y+9)
		pos = Point{float64(x), float64(y)}
	}
	d := spawnDrone(pos, warden)
	if !w.fitsEnemy(h, d.X, d.Y) {
		w.clearEnemy(&d, h)
	}
	d.HP, d.MaxHP = def.BaseHP, def.BaseHP
	d.home = d.Point
	d.Grounded = grounded
	d.phase = 0
	d.cool = hz
	d.ID = len(w.Drones) + 1
	d.zone = "boss"
	w.Drones = append(w.Drones, d)
}

func (r *Raid) stepGuardian(b *Drone) {
	if b.Kind == warden {
		r.stepWarden(b)
		return
	}
	r.stepBoss(b)
}

func (r *Raid) guardianHUD() *BossHUD {
	for i := len(r.Drones) - 1; i >= 0; i-- {
		b := &r.Drones[i]
		if !isGuardian(b.Kind) {
			continue
		}
		def := guardianFor(b.Kind)
		var wp *Point
		if b.weakPoint != nil {
			pt := *b.weakPoint
			wp = &pt
		}
		return &BossHUD{
			Point: b.Point, Kind: b.Kind, Name: def.Name, WeakPoint: wp, WeakKind: b.weakKind,
			HP: b.HP, MaxHP: b.MaxHP, Phase: b.bossPhase(), State: b.State,
		}
	}
	return nil
}

func (r *Raid) guardianWreckWeapon(_ *rand.Rand) int {
	return guardianForFormat(r.Compact).WreckWeaponID
}

// wardenScaleHP locks participant HP scaling once on the first combat hit.
func (r *Raid) wardenScaleHP(b *Drone) {
	if b.Kind != warden || b.scaled {
		return
	}
	def := guardianFor(warden)
	count := 0
	for _, p := range r.Players {
		if p != nil && p.Status == "live" && p.HP > 0 && b.distance(p.Point) <= def.EngageRadius {
			count++
		}
	}
	base := int(math.Round(float64(def.BaseHP) * hookGuardianHPMult(r)))
	n := max(1, min(def.MaxPilots, count))
	bonus := (n - 1) * (base * def.ScalePct / 100)
	b.MaxHP = base + bonus
	b.HP += bonus
	b.scaled = true
}

func (r *Raid) setWardenWeakPoint(b *Drone, kind string) {
	if kind == "" {
		b.weakPoint, b.weakKind = nil, ""
		return
	}
	pt := b.Point
	if kind == "legs" {
		pt.Y += wardenLegOffsetY
	}
	b.weakPoint, b.weakKind = &pt, kind
}

func (r *Raid) wardenWeakPointDamage(d *Drone, at Point, dmg int, source *Pilot) int {
	if d.Kind != warden {
		return dmg
	}
	r.wardenScaleHP(d)
	if dmg <= 0 || d.weakPoint == nil || d.weakKind == "" || !hitsWardenWeakPoint(*d.weakPoint, at, source) {
		return dmg
	}
	mult := wardenLegsMult
	if d.weakKind == "reactor" {
		mult = wardenReactorMult
		if d.phase&wardenApexFlag != 0 {
			mult = apexReactorMult
		}
	}
	return max(1, int(math.Round(float64(dmg)*mult*(hookSkillWeakPoint(source)+hookWeaponModWeakPoint(source)))))
}

func hitsWardenWeakPoint(wp, at Point, source *Pilot) bool {
	if at != (Point{}) {
		return at.distance(wp) <= wardenWeakRadius
	}
	if source == nil || source.input.Aim == (Point{}) {
		return false
	}
	return rayDistance(source.Point, source.input.Aim, wp) <= wardenAimRadius
}

func rayDistance(origin, aim, target Point) float64 {
	dx, dy := aim.X-origin.X, aim.Y-origin.Y
	lenSq := dx*dx + dy*dy
	if lenSq < 1e-4 {
		return aim.distance(target)
	}
	t := ((target.X-origin.X)*dx + (target.Y-origin.Y)*dy) / lenSq
	if t < 0 {
		return origin.distance(target)
	}
	return Point{origin.X + t*dx, origin.Y + t*dy}.distance(target)
}
