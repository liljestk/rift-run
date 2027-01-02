// Shared Frostline RC types, constants, catalog metadata and wave-isolated hooks.
package main

import (
	"math"
	"math/rand/v2"
	"strconv"
)

const (
	warden          = "warden"
	skillCount      = 15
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
	pilotM2
	pilotM3
	pilotM4
	pilotM5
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
	at         Point
	kind       string
	zone       string
	budget     int
	faction    uint8
	cloak      uint8
	homeSiteID int
	roamRadius float64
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
	worldM2
	worldM5
	deferred   []queuedEncounter
	rockDamage map[cell]uint8
}

type raidRC struct {
	raidM2
	raidM3
	raidM4
	raidM5
	signals      []SignalPing
	events       []worldEvent
	eventsInit   bool
	charges      []remoteCharge
	chargeSerial int
	vibrations   []vibration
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
	Pact  bool `json:",omitempty"`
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
	Ticks int `json:",omitempty"`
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

func (r *Raid) applyRCDroneDamage(i int, d *Drone, hit Point, dmg int, source *Pilot, pierce bool) (int, bool) {
	if dmg > 0 {
		hookScaleGuardian(r, d)
	}
	if source == nil || pierce {
		if dmg > 0 && source != nil {
			r.recordPactTargetHit(d, source)
		}
		return dmg, false
	}
	origin := hit
	if origin == (Point{}) || origin.distance(d.Point) < 0.15 {
		origin = source.Point
	}
	adj, blocked := hookShieldAbsorb(r, i, origin, dmg, source, pierce)
	if blocked {
		return 0, true
	}
	final := hookWardenWeakPoint(r, d, hit, adj, source)
	if final > 0 {
		r.recordPactTargetHit(d, source)
	}
	return final, false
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
	hookScaleGuardian        = func(*Raid, *Drone) {}
	hookWardenWeakPoint      = func(_ *Raid, _ *Drone, _ Point, dmg int, _ *Pilot) int { return dmg }
	hookRealLootTune         = func(*World) {}
	hookUndergroundExplore   = func(*World) {}
	hookEnemyWreck           = func(*Raid, Point, string) {}
	hookBlastMaterial        = func(*Raid, Point, int, string, *Pilot) {}
)
