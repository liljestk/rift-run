// Milestone 4 extension state structs embedded via rc_hooks.go and safe default hooks.
package main

import "math/rand/v2"

type contactView struct {
	ID, Visor, Tier                string
	Pact, Scanned, Hostile, Downed bool
	BleedSec, RevivePct            int
}

type pactView struct {
	ID      int
	Members []string
}

type truceOfferView struct {
	FromID, FromName string
	Sec              int
}

type bountyZoneView struct {
	TargetID, Name string
	X, Y, Radius   float64
	Sec            int
}

type downedView struct {
	BleedSec, RevivePct int
	Reviver             string
}

type truceOffer struct {
	FromID, ToID, FromName string
	ExpiresTick            int // Raid.Ticks counts down; active while r.Ticks > ExpiresTick.
}

type bountyZone struct {
	TargetID    string
	Name        string
	X, Y        float64
	Radius      float64
	ExpiresTick int // Raid.Ticks counts down; active while r.Ticks > ExpiresTick.
}

type raidM4 struct {
	// aggressor/aggroDmgExp store countdown expiry ticks (r.Ticks - window); active while r.Ticks > exp.
	aggressors     map[string]int
	aggroDmg       map[string]int
	aggroDmgExp    map[string]int
	pacts          map[string]int
	nextPactID     int
	truceOffers    []truceOffer
	bountyZones    []bountyZone
	bountyTick     int
	bountyInit     bool
	bountySeq      uint64
	pactExtracts   map[string]int
	targetDamagers map[string]bool
	pactSupport    map[string]int
}

type pilotM4 struct {
	standingDelta    int
	standingGain     int
	bountyAmber      int
	pvpKills         int
	revives          int
	revived          map[string]bool
	coopAwarded      bool
	betrayedBy       string
	betrayedExp      int
	betrayedDowned   bool
	downedTicks      int
	downedHP         int
	reviveTicks      int
	revivePct        int
	reviverID        string
	reviverHP        int
	reviverFired     int
	truceCooldown    int
	lastTruce        bool
	scanTicks        map[string]int
	hostileFrom      map[string]int
	pactDmg          map[string]int
	pactDmgTick      map[string]int
	reparationReward int
	compactRun       bool
	burnSource       *Pilot
}

var (
	hookOnPilotDamage       = func(*Raid, *Pilot, string, int) {}
	hookOnPilotKilled       = func(*Raid, *Pilot, string) {}
	hookTryEnterDowned      = func(*Raid, *Pilot, string, string) bool { return false }
	hookStepM4Pilot         = func(*Raid, *Pilot) {}
	hookStepM4World         = func(*Raid) {}
	hookSettleStanding      = func(*Profile, *RunReport) {}
	hookTrustedLiftDelay    = func(_ *Pilot, base int) int { return base }
	hookStandingPrice       = func(base, _ int) int { return base }
	hookVisibleContacts     = func(*Raid, *Pilot, Point) []contactView { return nil }
	hookPilotPactView       = func(*Raid, *Pilot) *pactView { return nil }
	hookTruceOffers         = func(*Raid, *Pilot) []truceOfferView { return nil }
	hookVisibleBounties     = func(*Raid) []bountyZoneView { return nil }
	hookPilotDownedView     = func(*Pilot) *downedView { return nil }
	hookTurretTarget        = func(*Raid, *Drone) *Pilot { return nil }
	hookSpawnOutpostTurrets = func(*World, *rand.Rand, sectorDef) {}
	hookInSamePact          = func(*Raid, string, string) bool { return false }
	hookRecordPactExtract   = func(*Raid, *Pilot, int) {}
)
