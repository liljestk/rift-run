// Shared Frostline RC types, constants, catalog metadata and wave-isolated hooks.
package main

import (
	"math"
	"math/rand/v2"
	"strconv"
)

const (
	warden          = "warden"
	skillCount      = 9
	gadgetSlots     = 3
	loadoutSlots    = 3
	namedStart      = pulseCopy + 2
	lastAvalancheID = namedStart
	landlordID      = namedStart + 1
	dinnerBellID    = namedStart + 2
	gadgetInjector  = 1
	gadgetSurvey    = 2
	gadgetCharge    = 3
	maxSignalKind   = 4
)

type pilotRC struct {
	Gadget        int `json:",omitempty"`
	GadgetCharges int `json:",omitempty"`
	skills        [skillCount]uint8
	gadgetCool    int
	signalCool    int
	scanUntil     int
	feastCount    int
	feastUntil    int
	runJournal    journalDelta
}

type droneRC struct {
	ShieldHP     int     `json:",omitempty"`
	ShieldMax    int     `json:",omitempty"`
	ShieldAngle  float64 `json:",omitempty"`
	RepairTarget int     `json:",omitempty"`
	shieldDown   int
	scaled       bool
	weakPoint    *Point
	weakKind     string
}

type queuedEncounter struct {
	at     Point
	kind   string
	zone   string
	budget int
}

type worldEvent struct {
	ID, Kind, Title string
	Point
	Radius      float64
	State       string
	TriggerTick int
	EndTick     int
	Activated   bool
}

type remoteCharge struct {
	ID    int
	Owner string
	Point
	Angle float64
	Armed bool
}

type worldRC struct {
	deferred []queuedEncounter
}

type raidRC struct {
	signals      []SignalPing
	events       []worldEvent
	eventsInit   bool
	charges      []remoteCharge
	chargeSerial int
}

type savedKit struct {
	Name    string
	Gear    int
	Armor   outfit
	Suit    int
	Grapple bool
	Gadget  int
}

type journalRecord struct {
	Enemies     uint32
	Landmarks   uint32
	Events      uint32
	WeaponsSeen [12]uint32
	BestAmber   int
	BestKills   int
	BossKills   int
}

type journalDelta struct {
	Enemies     uint32     `json:",omitempty"`
	Landmarks   uint32     `json:",omitempty"`
	Events      uint32     `json:",omitempty"`
	WeaponsSeen [12]uint32 `json:",omitempty"`
}

func (j *journalRecord) markWeapon(id int) {
	if id >= 0 && id/32 < len(j.WeaponsSeen) {
		j.WeaponsSeen[id/32] |= 1 << uint(id%32)
	}
}

func (j journalRecord) hasWeapon(id int) bool {
	if id < 0 || id/32 >= len(j.WeaponsSeen) {
		return false
	}
	return j.WeaponsSeen[id/32]&(1<<uint(id%32)) != 0
}

func (j *journalDelta) markWeapon(id int) {
	if id >= 0 && id/32 < len(j.WeaponsSeen) {
		j.WeaponsSeen[id/32] |= 1 << uint(id%32)
	}
}

type skillDef struct {
	Index        int
	Tree, ID     string
	Name, Detail string
	MaxRank      int
	PerRank      string
}

type gadgetDef struct {
	ID        int
	Key, Name string
	Detail    string
	Charges   int
}

type namedDef struct {
	ID                   int
	Name, Source, Detail string
}

type SignalPing struct {
	ID, Name string
	Kind     int
	Point
	Ticks int
}

type DynamicEventView struct {
	ID, Kind, Title string
	Point
	Radius float64
	State  string
	Timer  int
}

type RemoteChargeView struct {
	ID    int
	Owner string
	Point
	Angle float64
	Armed bool
}

func isGuardian(kind string) bool {
	return kind == leviathan || kind == warden
}

func gadgetKey(id int) string {
	return "g" + strconv.Itoa(id)
}

func gadgetMaxCharges(id int) int {
	for _, g := range catalogGadgets() {
		if g.ID == id {
			return g.Charges
		}
	}
	return 0
}

func namedWeapons() []Tool {
	return []Tool{
		{
			Name: "Last Avalanche", Kind: "meteor", Grade: "Legendary", Color: "#ffad42",
			Detail: "Seismic slug · dislodges loose snow and overhangs above impact",
			Effect: "avalanche", Reach: 76, Interval: 18, Damage: 48, Clip: 4, Reload: 45, Blast: 6, Pattern: 4, Base: namedStart,
		},
		{
			Name: "Landlord", Kind: "rocket", Grade: "Legendary", Color: "#ffad42",
			Detail: "Demolition cannon · 2× structural damage and debris ejection",
			Effect: "demolish", Reach: 72, Interval: 20, Damage: 42, Clip: 4, Reload: 50, Blast: 8, Pattern: 4, Base: namedStart + 1,
		},
		{
			Name: "Dinner Bell", Kind: "chicken", Grade: "Legendary", Color: "#ffad42",
			Detail: "Mechanical launcher · consecutive kills release explosive chickens",
			Effect: "feast", Reach: 68, Interval: 14, Damage: 36, Clip: 6, Reload: 38, Blast: 4, Pattern: 4, Base: namedStart + 2,
		},
	}
}

func catalogSkills() []skillDef {
	return []skillDef{
		{0, "Excavator", "cutting_edge", "Cutting Edge", "Faster terrain excavation", 3, "-1 tick dig delay"},
		{1, "Excavator", "reinforced_suit", "Reinforced Suit", "Reduced blast damage taken", 3, "-5% blast damage"},
		{2, "Excavator", "demolition", "Demolition", "Stronger structural collapse and cuts", 3, "+10% structural power"},
		{3, "Ranger", "rope_handling", "Rope Handling", "Faster rope throw and payout", 3, "+8% rope speed"},
		{4, "Ranger", "sure_footing", "Sure Footing", "Higher safe landing speed", 3, "+5% safe fall limit"},
		{5, "Ranger", "ascender", "Ascender", "Faster vertical rope climbing", 3, "+8% climb speed"},
		{6, "Enforcer", "quick_hands", "Quick Hands", "Faster weapon magazine reloads", 3, "-5% reload time"},
		{7, "Enforcer", "reinforcement", "Reinforcement", "Higher deployed armor plate strength", 3, "+5% plate strength"},
		{8, "Enforcer", "targeting", "Targeting", "Higher damage against exposed weak points", 3, "+5% weak-point damage"},
	}
}

func catalogGadgets() []gadgetDef {
	return []gadgetDef{
		{gadgetInjector, "g1", "Medical Injector", "Restore 30 HP (refuses at full HP)", 2},
		{gadgetSurvey, "g2", "Survey Pulse", "Reveal buried caches, ore and hatches for 6s", 3},
		{gadgetCharge, "g3", "Remote Charge", "Stick directional breach charge and detonate with G", 2},
	}
}

func catalogNamed() []namedDef {
	return []namedDef{
		{lastAvalancheID, "Last Avalanche", "The Warden wreckage", "Triggers overhead avalanche and overhang fracture"},
		{landlordID, "Landlord", "Machine depot cache", "2× structural collapse, masonry breach and gate damage"},
		{dinnerBellID, "Dinner Bell", "Research bunker cache", "2 kills within 6s spawn explosive mechanical chickens"},
	}
}

func (w *World) clearLine(a, b Point) bool {
	steps := int(math.Ceil(a.distance(b) * 1.5))
	for i := 1; i < steps; i++ {
		t := float64(i) / float64(steps)
		if w.solid(a.X+(b.X-a.X)*t, a.Y+(b.Y-a.Y)*t) {
			return false
		}
	}
	return true
}

func (r *Raid) applyRCDroneDamage(i int, d *Drone, dmg int, source *Pilot, pierce bool) (int, bool) {
	if source == nil || pierce {
		return dmg, false
	}
	adj, blocked := hookShieldAbsorb(r, i, source.Point, dmg, source, pierce)
	if blocked {
		return 0, true
	}
	return hookWardenWeakPoint(r, d, source.Point, adj, source), false
}

// Wave-isolated hooks registered by WP1–WP5 in init(). Defaults preserve baseline behavior.
var (
	hookStepDirector         = func(*Raid) {}
	hookStepEvents           = func(*Raid) {}
	hookStepSignals          = func(*Raid) {}
	hookStepGadgets          = func(*Raid, *Pilot) {}
	hookDropGadget           = func(*Raid, *Pilot) {}
	hookPickupGadget         = func(*Raid, *Pilot, Cache) bool { return false }
	hookNamedImpact          = func(*Raid, *Shot) {}
	hookNamedStructScale     = func(int) float64 { return 1 }
	hookNamedKill            = func(*Raid, *Pilot, Point) {}
	hookPlaceNamedCaches     = func(*World) {}
	hookPlaceRecorder        = func(*World) {}
	hookSkillDigInterval     = func(*Pilot) int { return digInterval }
	hookSkillBlastMitigation = func(_ *Pilot, dmg int) int { return dmg }
	hookSkillDemolition      = func(*Pilot) float64 { return 1 }
	hookSkillWeakPoint       = func(*Pilot) float64 { return 1 }
	hookApplyInventory       = func(*Profile, Input) bool { return false }
	hookApplySkill           = func(*Profile, Input) bool { return false }
	hookApplyLoadout         = func(*Profile, Input) bool { return false }
	hookRecordEnemyKill      = func(*Pilot, string) {}
	hookRecordWeaponSeen     = func(*Pilot, int) {}
	hookObserveFastLandmarks = func(*Raid, *Pilot) {}
	hookSpawnGuardian        = func(w *World) { w.spawnBoss() }
	hookStepGuardian         = func(r *Raid, b *Drone) { r.stepBoss(b) }
	hookStepSupportEnemy     = func(*Raid, *Drone, *Pilot, float64) bool { return false }
	hookGuardianHUD          = func(r *Raid) *BossHUD { return r.bossHUD() }
	hookGuardianWreckWeapon  = func(*Raid, *rand.Rand) int { return 0 }
	hookVisibleSignals       = func(*Raid, Point) []SignalPing { return nil }
	hookVisibleEvents        = func(*Raid) []DynamicEventView { return nil }
	hookVisibleCharges       = func(*Raid, Point) []RemoteChargeView { return nil }
	hookScanRemaining        = func(*Raid, *Pilot) int { return 0 }
	hookNearbyCaches         = func(r *Raid, x, y int, _ *Pilot) []Cache { return r.nearbyCaches(x, y) }
	hookShieldAbsorb         = func(_ *Raid, _ int, _ Point, dmg int, _ *Pilot, _ bool) (int, bool) { return dmg, false }
	hookWardenWeakPoint      = func(_ *Raid, _ *Drone, _ Point, dmg int, _ *Pilot) int { return dmg }
)
