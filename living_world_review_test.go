// TDD regression tests for all Critical and Important findings from the Whole-Branch Code Review.
package main

import (
	"math/rand/v2"
	"testing"
)

// C1: NPC-vs-NPC melee kill at rivalIdx < i must not corrupt cooldowns or double-tick attacker.
func TestReviewC1HuntMeleeNoDoubleTick(t *testing.T) {
	r := auditLab(200, 100)
	for x := 10; x < 190; x++ {
		r.Rows[60][x] = '#'
	}
	p := deploy(Input{}, Profile{})
	p.Point = Point{90, 20}
	r.Players["p"] = &p

	v1 := spawnDrone(Point{80, 57}, "walker")
	v1.ID, v1.Faction, v1.HP, v1.Grounded = 1, factionSyndicate, 2, true
	v2 := spawnDrone(Point{81, 57}, "walker")
	v2.ID, v2.Faction, v2.HP, v2.Grounded = 2, factionSyndicate, 2, true
	atk := spawnDrone(Point{82, 57}, "walker")
	atk.ID, atk.Faction, atk.Grounded = 3, factionReclaimers, true
	r.Drones = []Drone{v1, v2, atk}

	r.hunt()
	// At most ONE victim should die in a single tick, and attacker must have cool > 0.
	if len(r.Drones) < 2 {
		t.Fatalf("attacker double-ticked and wiped multiple rivals in 1 tick: remaining=%d", len(r.Drones))
	}
	idx, got := r.findDroneByID(3)
	if idx < 0 || got.cool == 0 {
		t.Fatalf("attacker cooldown corrupted after melee kill: idx=%d cool=%d", idx, got.cool)
	}
}

// C2: Deferred spawns must never mutate the last existing drone; Fast caves must start populated.
func TestReviewC2DeferredSpawnNoCorruptionAndFastCaves(t *testing.T) {
	w := buildWorld(7, false, false, 8)
	skitters, wraiths := 0, 0
	for _, d := range w.Drones {
		if d.Scale > 5.0 {
			t.Fatalf("drone %s compounded scale=%.2f from deferred mutation", d.Kind, d.Scale)
		}
		if d.Kind == "skitter" {
			skitters++
		}
		if d.Kind == "wraith" {
			wraiths++
		}
	}
	if skitters == 0 || wraiths == 0 {
		t.Fatalf("Fast Frontier caves missing live underground fauna: skitters=%d wraiths=%d", skitters, wraiths)
	}
}

// C3: stepNPCCombat must not hijack wyrm/digger/repair_drone or skip wraith cloak / shieldDown.
func TestReviewC3SpecialUnitsBypassNPCCombatHijack(t *testing.T) {
	r := auditLab(200, 500)
	for y := 380; y < 440; y++ {
		for x := 10; x < 190; x++ {
			r.Rows[y][x] = '#'
		}
	}
	rival := spawnDrone(Point{110, 377}, "walker")
	rival.ID, rival.Faction, rival.Grounded = 1, factionSyndicate, true

	wy := spawnDrone(Point{100, 410}, "wyrm")
	wy.ID, wy.Faction = 2, factionFauna
	initWyrmSegments(&wy)

	sc := spawnDrone(Point{96, 377}, "shield_carrier")
	sc.ID, sc.Faction, sc.shieldDown = 3, factionReclaimers, 10

	rd := spawnDrone(Point{90, 370}, "repair_drone")
	rd.ID, rd.Faction = 4, factionReclaimers
	hurt := spawnDrone(Point{94, 377}, "walker")
	hurt.ID, hurt.Faction, hurt.HP = 5, factionReclaimers, 20

	r.Drones = []Drone{rival, wy, sc, rd, hurt}
	r.stepEnemy(&r.Drones[1], nil, 0)
	if r.Drones[1].Y < 395 {
		t.Fatalf("wyrm was hijacked by air flight/clearEnemy out of solid rock: Y=%.1f", r.Drones[1].Y)
	}
	r.stepEnemy(&r.Drones[2], nil, 0)
	if r.Drones[2].shieldDown != 9 {
		t.Fatalf("shield_carrier shieldDown stalled during NPC combat: got %d want 9", r.Drones[2].shieldDown)
	}
	r.stepEnemy(&r.Drones[3], nil, 0)
	if r.Drones[3].RepairTarget != hurt.ID {
		t.Fatalf("repair_drone abandoned healing ally %d for NPC combat (got RepairTarget=%d)", hurt.ID, r.Drones[3].RepairTarget)
	}
}

// C5 + I6: Wyrm is fire/lava resistant, source==nil drops zero loot, and visibleDrones uses wyrm margin.
func TestReviewC5I6WyrmLavaResistanceZeroLootAndVisibility(t *testing.T) {
	r := auditLab(200, 1000)
	r.Real, r.Tier = true, depths
	r.matterField = newMatter()
	r.seedFluid(cell{100, 920}, lava)
	wy := spawnDrone(Point{100.5, 920.5}, "wyrm")
	wy.ID, wy.Faction = 1, factionFauna
	r.Drones = []Drone{wy}
	r.senseEnemyMatter(&r.Drones[0])
	if r.Drones[0].Heat != 0 || r.Drones[0].Burn != 0 {
		t.Fatalf("fire-resistant deep wyrm ignited in lava: heat=%d burn=%d", r.Drones[0].Heat, r.Drones[0].Burn)
	}
	// Unattributed (source == nil) death must drop zero passive wreck loot.
	r.Caches, r.Ore = nil, nil
	r.Drones[0].HP = 1
	r.damageDroneDirect(0, 10, 0, 0, nil, true, true)
	if len(r.Caches) != 0 || len(r.Ore) != 0 {
		t.Fatalf("unattributed source==nil kill leaked wreck loot: caches=%d ore=%d", len(r.Caches), len(r.Ore))
	}
	// visibleDrones keeps wyrm visible up to 34 tiles past viewport edge.
	edgeWyrm := spawnDrone(Point{float64(viewWidth + 24), 50}, "wyrm")
	if got := visibleDrones([]Drone{edgeWyrm}, 0, 0); len(got) != 1 {
		t.Fatalf("visibleDrones clipped wyrm prematurely at +24 tiles: got %d", len(got))
	}
}

// I7 + I8: Far-roam wyrm safety, Deep Lift clearance, and active-chase quietRoad/spawn protection.
func TestReviewI7I8WyrmFarRoamAndActiveQuietRoadSafety(t *testing.T) {
	r := auditLab(240, 1000)
	r.Real = true
	r.Starts = []Point{{40, 214}}
	r.exits = []Gate{{Point: Point{120, 700}, ID: deepLiftBaseID}}
	if !r.wyrmProtectedPoint(Point{136, 700}) {
		t.Fatal("wyrm must protect 20 tiles around Deep Lift exit (16 tiles was allowed)")
	}
	// Far-roam wyrm must update Segments and refuse vault alloy.
	wy := spawnDrone(Point{100, 620}, "wyrm")
	wy.ID, wy.Faction, wy.waypoint, wy.hasWaypoint = 1, factionFauna, Point{160, 620}, true
	initWyrmSegments(&wy)
	oldTail := wy.Segments[11]
	r.stepFarRoam(&wy)
	if wy.Segments[11] == oldTail {
		t.Fatal("5 Hz far-roam wyrm left Segments frozen behind head")
	}
	// Active search must not target inside spawnSafeRadius.
	w := spawnDrone(Point{92, 214}, "walker")
	w.ID, w.Faction, w.intelTier = 2, factionSyndicate, intelSquad
	w.lastSeen = Point{55, 214}
	w.lastVel = Point{-0.9, 0}
	w.roamCenter = Point{140, 214}
	goal := r.searchGoal(&w)
	if r.nearSpawn(goal) {
		t.Fatalf("active search extrapolated inside spawnSafeRadius: goal=%v", goal)
	}
}

// I9 + I10 + I11: Projectile/beam AlarmPos hits, Fast base homeSiteID, abandoned fort clearing, spectator bubble.
func TestReviewI9I10I11FortCombatAndLifecycle(t *testing.T) {
	r := auditLab(240, 140)
	r.Real = true
	for y := 90; y < 130; y++ {
		for x := 10; x < 230; x++ {
			r.Rows[y][x] = '#'
		}
	}
	rng := rand.New(rand.NewPCG(9, 19))
	site := r.buildFort(rng, 120, 90, 3, factionSyndicate, false)
	site.ID = 1
	r.Sites = []Site{site}
	p := deploy(Input{Real: true}, Profile{})
	p.Point = Point{site.AlarmPos.X - 6, site.AlarmPos.Y}
	r.Players["p"] = &p

	// Standard projectile touches open-air AlarmPos in flight.
	shot := &Shot{Point: site.AlarmPos, Gear: 2, owner: &p}
	if !r.touches(shot) {
		t.Fatal("standard projectile passed through open-air AlarmPos")
	}
	// Beam strike destroys open-air AlarmPos.
	if !r.strike(&p, site.AlarmPos, 1) || r.Sites[0].AlarmPos != (Point{}) {
		t.Fatal("beam strike failed to destroy open-air AlarmPos")
	}
	// Previously defended fort clears to neutral factionNone when cleared of defenders & turrets.
	r.Sites[0].Faction = factionSyndicate
	def := spawnDrone(Point{118, 87}, "walker")
	def.ID, def.Faction, def.homeSiteID = 5, factionSyndicate, 1
	r.Drones = []Drone{def}
	r.stepForts()
	r.Drones = nil
	r.stepForts()
	if r.Sites[0].Faction != factionNone {
		t.Fatalf("cleared fort did not become neutral (factionNone): got %d", r.Sites[0].Faction)
	}
	// All-spectating room must not run active bubble map-wide.
	p.Status = "spectating"
	if r.inActiveBubble(Point{120, 90}) {
		t.Fatal("all-spectating room returned inActiveBubble=true")
	}
	// Fast Frontier base turrets must have homeSiteID > 0.
	fw := buildWorld(7, false, false, 6)
	turretLinked := false
	for _, d := range fw.Drones {
		if d.Kind == "turret" && d.homeSiteID > 0 {
			turretLinked = true
			break
		}
	}
	if !turretLinked {
		t.Fatal("Fast Frontier base turrets missing homeSiteID linkage")
	}
}

// I12: WyrmKills grants Explore returnXP tier; Breaching Charge & mortar emit vibrations; stationary Shift emits 0.
func TestReviewI12WyrmReturnXPAndVibrations(t *testing.T) {
	rep := RunReport{Real: true, Outcome: "extracted", Kills: 1, fieldRecord: fieldRecord{WyrmKills: 1}}
	ext, con := rep.returnXP(false)
	if ext != exploreXP || con != exploreXP {
		t.Fatalf("wyrm kill returnXP=%d/%d want %d/%d", ext, con, exploreXP, exploreXP)
	}
	r := auditLab(160, 120)
	for x := 10; x < 150; x++ {
		r.Rows[80][x] = '#'
	}
	p := deploy(Input{Real: true, Boost: true}, Profile{})
	p.Point = Point{60, 78}
	p.Grounded = true
	p.vx = 0 // holding Shift while standing still!
	r.emitPilotStepVibration(&p)
	if len(r.vibrations) != 0 {
		t.Fatalf("stationary pilot holding Shift emitted %d vibrations", len(r.vibrations))
	}
	detonateBreachCharge(r, breachCharge{Point: Point{80, 79}, Owner: ""})
	if len(r.vibrations) == 0 {
		t.Fatal("Breaching Charge detonation emitted zero vibrations")
	}
	r.vibrations = nil
	r.hostileSplash(Point{90, 79}, &Shot{Point: Point{90, 79}, blast: 2, damage: 18, Style: "mortar"})
	if len(r.vibrations) == 0 {
		t.Fatal("Colossus mortar hostileSplash emitted zero vibrations")
	}
}
