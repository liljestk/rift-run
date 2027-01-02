package main

import "testing"

func TestBossPresence(t *testing.T) {
	for _, compact := range []bool{false, true} {
		r := room(32, compact)
		hp, kind, name := 900, warden, "The Warden"
		if compact {
			hp, kind, name = 750, leviathan, "Leviathan"
		}
		checkBossSpawn(t, r, compact, kind, hp)
		p := &Pilot{Point: r.Starts[0], Status: "live", HP: 100}
		r.Players["p"] = p
		f := r.snapshot("p")
		if f.Boss == nil || f.Boss.Kind != kind || f.Boss.Name != name || f.Boss.MaxHP != hp {
			t.Fatal(f.Boss)
		}
		for _, d := range f.Drones {
			if isGuardian(d.Kind) {
				t.Fatal("distant boss escaped crop")
			}
		}
		checkSoloBoss(t, r, hp, p)
	}
}

func checkBossSpawn(t *testing.T, r *Raid, compact bool, kind string, hp int) {
	t.Helper()
	count := 0
	for i := range r.Drones {
		b := &r.Drones[i]
		if !isGuardian(b.Kind) {
			continue
		}
		count++
		clear := r.fitsEnemy(hullFor(b), b.X, b.Y)
		if compact {
			clear = r.bossClear(b, b.Point)
		}
		if b.Kind != kind || !clear || b.HP != hp {
			t.Fatal("invalid spawn", b)
		}
	}
	if count != 1 {
		t.Fatal("guardian count", count)
	}
}
func checkSoloBoss(t *testing.T, r *Raid, hp int, p *Pilot) {
	r.damageDrone(len(r.Drones)-1, hp, p)
	r.hunt()
	if r.snapshot("p").Boss != nil {
		t.Fatal("boss persisted after death")
	}
	want := 46
	if r.Compact {
		want = 34
	}
	if p.Cargo != want || p.Cores != 2 || p.Kills != 1 {
		t.Fatal("solo payout", p)
	}
}

func TestBossShares(t *testing.T) {
	r := room(8, true)
	r.Caches, r.Ore, r.Cores = nil, nil, nil
	b := r.Drones[len(r.Drones)-1]
	r.Drones = []Drone{b}
	for _, id := range []string{"a", "b", "small", "idle", "dead", "gone", "tiny"} {
		r.Players[id] = &Pilot{Status: "live", HP: 100, Point: r.Starts[0]}
	}
	a, h, s := r.Players["a"], r.Players["b"], r.Players["small"]
	for range bagLimit {
		s.pack(legacy, nil)
	}
	a.Dash = 100
	r.damageDrone(0, 200, r.Players["dead"])
	r.Players["dead"].HP = 0
	r.damageDrone(0, 150, r.Players["gone"])
	delete(r.Players, "gone")
	r.damageDrone(0, 20, s)
	r.damageDrone(0, 10, r.Players["tiny"])
	r.damageDrone(0, 120, h)
	r.damageDroneImpulse(0, 9000, 0, 0, a, false)
	checkBossCredit(t, a, h, s)
	if a.Cargo != 25 || h.Cargo != 12 || s.Cargo != 7 {
		t.Fatal(a.Cargo, h.Cargo, s.Cargo)
	}
	for _, id := range []string{"idle", "dead", "tiny"} {
		if r.Players[id].Cargo != 0 {
			t.Fatal(id)
		}
	}
	checkBossDrops(t, r, a, s)
}
func checkBossDrops(t *testing.T, r *Raid, a, s *Pilot) {
	if len(r.Caches) != 6 || len(r.Ore) != 6 || len(r.Cores) != 1 || len(s.Bag) != 8 {
		t.Fatal("wreck or overflow", r.Caches)
	}
	if tools[r.Caches[2].Gear].Grade != "Rare" || r.Caches[2].Point != s.Point {
		t.Fatal("overflow")
	}
	if tools[r.Caches[4].Gear].Grade != "Legendary" || r.Caches[5].Armor%5 != 0 {
		t.Fatal("jackpot")
	}
	r.stepPursuit(a)
	if a.Hunter == nil {
		t.Fatal("no pursuit")
	}
	r.drop(a)
	if r.Caches[6].Amber != 25 || r.Caches[6].Remaining == nil {
		t.Fatal("lost loot")
	}
}

func TestBossAttacks(t *testing.T) {
	r := room(5, true)
	b := &r.Drones[len(r.Drones)-1]
	b.cool = 0
	p := &Pilot{Point: Point{180, 91}, Status: "live", HP: 100}
	r.Players["p"] = p
	r.stepBoss(b)
	if b.State != "windup" || b.Lock == nil {
		t.Fatal("no warning")
	}
	for range hz {
		r.stepBoss(b)
	}
	if len(r.shots) != 3 || r.shots[0].blast != 7 {
		t.Fatal("salvo")
	}
	b.HP, b.cool = 374, 0
	r.shots = nil
	for range hz + 19 {
		r.stepBoss(b)
	}
	if len(r.shots) != 7 || r.shots[0].Style != "beam" || b.cool != hz {
		t.Fatal("sweep", b, len(r.shots))
	}
	r.shots = nil
	b.Lock = &p.Point
	r.barrage(b, 2)
	if len(r.shots) != 5 || r.shots[0].blast != 9 {
		t.Fatal("enraged salvo")
	}
	p.Point = Point{b.X + 6, b.Y}
	b.cool = 0
	for range hz + 1 {
		r.stepBoss(b)
	}
	if p.HP != 78 || p.vx <= 0 {
		t.Fatal("slam", p)
	}
}

func TestBossExcavation(t *testing.T) {
	r := room(4, true)
	r.clearBox(140, 200, 30, 90)
	for x := 155; x < 190; x++ {
		for y := 40; y < 85; y++ {
			r.Rows[y][x] = '#'
		}
	}
	s := Shot{Point: Point{150, 60}, VX: 8, Hostile: true, Style: "beam", blast: 4, damage: 16, cause: leviathan}
	for range 4 {
		if r.advance(&s) {
			break
		}
	}
	if r.solid(155, 60) || r.solid(163, 60) || len(r.blasts) < 3 {
		t.Fatal("beam stopped early")
	}
	r.hostileImpact(Point{180, 100}, &Shot{blast: 9, damage: 24, cause: leviathan})
	if r.solid(180, 105) {
		t.Fatal("siege did not crater platform")
	}
}

func checkBossCredit(t *testing.T, a, h, s *Pilot) {
	if a.Dash != 0 || a.Kills != 1 || h.Kills != 1 || s.Kills != 1 || a.Finds != 1 {
		t.Fatal("incorrect credit")
	}
	if tools[a.Gear].Grade != "Legendary" || tools[h.Gear].Grade != "Epic" {
		t.Fatal("wrong tier")
	}
}

func TestBossLeashAndDamagePaths(t *testing.T) {
	r := newRaid(7)
	b := r.Drones[len(r.Drones)-1]
	r.Drones = []Drone{b}
	p := &Pilot{Point: Point{b.X + 8, b.Y}, HP: 100, Status: "live"}
	r.Players["p"] = p
	p.input.Aim = b.Point
	r.pulse(p)
	if r.bossDamage["p"] != tools[0].Damage {
		t.Fatal("missing pulse credit")
	}
	r.splash(&Shot{owner: p, Point: b.Point}, 5, tools[legacy])
	if r.bossDamage["p"] != b.MaxHP-r.Drones[0].HP {
		t.Fatal("missing projectile credit")
	}
	r.killEffect(p, b.Point, "arc")
	if len(r.Drones) != 1 {
		t.Fatal("chain kill bypassed boss HP")
	}
	b.X = b.home.X + bossLeash - 1
	p.X = b.X + 5
	if target, _ := r.bossTarget(&b); target != nil {
		t.Fatal("pursued beyond leash")
	}
	if r.bossClear(&b, p.Point) {
		t.Fatal("left arena")
	}
	r.drop(p)
	if len(r.bossDamage) != 0 {
		t.Fatal("deployment retained credit")
	}
}
