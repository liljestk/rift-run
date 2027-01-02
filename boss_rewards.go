package main

import (
	"math"
	"math/rand/v2"
	"slices"
)

func (r *Raid) creditBoss(p *Pilot, amount int) {
	if p == nil || p.Status != "live" || p.HP <= 0 || amount <= 0 {
		return
	}
	id := r.pilotID(p)
	if id == "" {
		return
	}
	if r.bossDamage == nil {
		r.bossDamage = make(map[string]int)
	}
	r.bossDamage[id] += amount
}

// Sort IDs so ties and seeded gear rolls never depend on map iteration.
func (r *Raid) contributors() ([]string, int, string) {
	var ids []string
	total := 0
	for id, n := range r.bossDamage {
		p := r.Players[id]
		if p != nil && p.Status == "live" && p.HP > 0 && n > 0 {
			ids = append(ids, id)
			total += n
		}
	}
	slices.Sort(ids)
	ids = slices.DeleteFunc(ids, func(id string) bool { return r.bossDamage[id]*20 < total })
	top := ""
	sum := 0
	for _, id := range ids {
		sum += r.bossDamage[id]
		if r.bossDamage[id] > r.bossDamage[top] {
			top = id
		}
	}
	return ids, sum, top
}

func (r *Raid) bossWreck(at Point) {
	r.bossWreckKind(at, guardianForFormat(r.Compact).Kind)
}

func (r *Raid) bossWreckKind(at Point, kind string) {
	rng := rand.New(rand.NewPCG(r.Seed, bossLootStream))
	ids, total, top := r.contributors()
	for _, id := range ids {
		r.Players[id].credits.guardian = true
		hookRecordEnemyKill(r.Players[id], kind)
		r.bossShare(r.Players[id], float64(r.bossDamage[id])/float64(total), id == top, rng)
	}
	r.sharePactBossCredit(at, kind, ids)
	r.bossDamage = nil
	r.emitBlast(at, 15, "metal")
	wreckGear := hookGuardianWreckWeapon(r, rng)
	if wreckGear <= 0 {
		wreckGear = r.bossGear(4, rng)
	}
	r.bossCache(Cache{Point: Point{at.X - 3, at.Y}, Gear: wreckGear})
	r.bossPlate(Point{at.X + 3, at.Y}, rng.IntN(3), 5)
	r.Cores = append(r.Cores, at)
	hookGuardianExtraDrops(r, at, rng)
	for i := range 6 {
		a := float64(i) * math.Pi / 3
		r.Ore = append(r.Ore, Point{at.X + 5*math.Cos(a), at.Y + 5*math.Sin(a)})
	}
}

func (r *Raid) bossGear(grade int, rng *rand.Rand) int {
	// Roll any family in the raid rotation at the earned tier.
	family := 0
	if len(r.rotation) > 0 {
		family = (r.rotation[rng.IntN(len(r.rotation))] - legacy) / (patterns * perks)
	}
	return legacy + (family*patterns+r.rewardGrade(grade))*perks + rng.IntN(perks)
}

func (r *Raid) bossCache(c Cache) {
	if len(r.Caches) < maxDrops {
		c.ref = r.newCopy()
		r.Caches = append(r.Caches, c)
	}
}

func (r *Raid) bossPlate(at Point, slot, grade int) {
	id := armorID(slot, r.rewardGrade(grade-1)+1)
	r.bossCache(Cache{Point: at, Gear: -1, Armor: id, Strength: armorShop[id-1].Strength})
}

func (r *Raid) bossShare(p *Pilot, share float64, top bool, rng *rand.Rand) {
	pool := 36.
	if r.Compact {
		pool = 24
	}
	cores := 1
	if top || share >= .4 {
		cores++
	}
	p.receiveCores(cores, r.Real)
	p.Cargo += max(2, int(math.Round(pool*share)))
	p.reward()
	grade := 2
	if top || share >= .35 {
		grade = 4
	} else if share >= .2 {
		grade = 3
	}
	if r.Real && p.permit != nil && grade < 4 && rng.IntN(100) < pilotLevelBonus(p.permit.level(), r.Tier) {
		grade++
	}
	gear := r.bossGear(grade, rng)
	if p.packSize() < bagLimit {
		p.takeWeapon(Cache{Gear: gear, ref: r.newCopy()})
		hookRecordWeaponSeen(p, gear)
		p.Finds++
	} else {
		r.bossCache(Cache{Point: p.Point, Gear: gear})
	}
	if slot := slices.Index(p.Armor[:], 0); slot >= 0 {
		tier := 3 + rng.IntN(2)
		if top {
			tier++
		}
		r.bossPlate(p.Point, slot, tier)
	}
}
