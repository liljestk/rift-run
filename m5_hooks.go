// Milestone 5 (Endgame & Living World) catalog, state, wire views and safe default hooks.
package main

import "math/rand/v2"

const (
	maxRiftRank         = 5
	deepFrontierSeconds = 480 // 8-minute Deep Frontier incursion
	deepFrontierAdmit   = 360 // 6-minute admission floor
	opStageCount        = 3
	wardenApexFlag      = 1 << 9
)

type riftRankDef struct {
	Rank           int
	ID, Code, Name string
	Detail         string
	YieldPct       int
	ExtraElites    int
	BossHPMult     float64
	BossCoolScale  float64
	BossLeashBonus float64
	Anomalies      int
	RestrictExits  bool
	WaveScale      float64
	ApexBoss       bool
	BonusRelics    int
}

type opStageReward struct {
	Amber  int
	XP     int
	Alloy  int `json:",omitempty"`
	Cores  int `json:",omitempty"`
	Shards int `json:",omitempty"`
}

type operationDef struct {
	ID, Name, SectorID string
	MinRank            int
	MinSurveyLv        int
	Detail             string
	Stages             [opStageCount]string
	StageRewards       [opStageCount]opStageReward
}

type projectReward struct {
	Amber  int
	Alloy  int `json:",omitempty"`
	Cores  int `json:",omitempty"`
	Shards int `json:",omitempty"`
	Cryo   int `json:",omitempty"`
	Basalt int `json:",omitempty"`
}

type projectDef struct {
	ID, Name, Detail  string
	Event             string
	BasePerPilot      int
	Reward            projectReward
	ConsequenceKind   string
	ConsequenceDetail string
	ConsequenceSec    int64
}

type endgameCatalog struct {
	Version    int
	RiftRanks  []riftRankDef
	Operations []operationDef
	Projects   []projectDef
}

type deepView struct {
	Rank          int
	Code, Name    string
	YieldPct      int
	RestrictExits bool
	ApexBoss      bool
	Anomalies     []anomalyView `json:",omitempty"`
}

type operationView struct {
	OpID         int
	ID, Name     string
	SectorID     string
	Stage        int
	StageGoal    string
	Done         bool
	Located      bool
	HoldPct      int    `json:",omitempty"`
	Target       *Point `json:",omitempty"`
	TargetLabel  string `json:",omitempty"`
	SectorActive bool
}

type communityClaimable struct {
	Cycle  int64
	DefID  string
	Name   string
	Reward projectReward
}

type communityView struct {
	Cycle             int64
	DefID, Name       string
	Detail, Event     string
	StartUnix         int64
	EndUnix           int64
	ActivePilots      int
	Target            int
	Progress          int
	Status            string
	MyContrib         int
	Reward            projectReward
	ConsequenceKind   string               `json:",omitempty"`
	ConsequenceDetail string               `json:",omitempty"`
	ConsequenceUntil  int64                `json:",omitempty"`
	Claimable         []communityClaimable `json:",omitempty"`
}

type worldM5 struct {
	riftRank     int
	opFacility   Point
	opHasTarget  bool
	opDefensesUp bool
}

type raidM5 struct {
	riftRank     int
	extraAnomaly *anomalyView
	opDefended   bool
	earlySurge   bool
}

type pilotM5 struct {
	riftRank   int
	opID       uint8
	opStage    uint8
	opLocated  bool
	opDone     bool
	opHoldTick int
}

var (
	hookInitM5Raid         = func(*Raid) {}
	hookInitM5Pilot        = func(*Pilot, Input, career) {}
	hookStepM5Pilot        = func(*Raid, *Pilot) {}
	hookStepM5World        = func(*Raid) {}
	hookSettleM5           = func(*Profile, *RunReport) {}
	hookApplyM5Work        = func(*Profile, Input) bool { return false }
	hookDeepSnapshot       = func(*Raid) *deepView { return nil }
	hookOpSnapshot         = func(*Raid, *Pilot) *operationView { return nil }
	hookGuardianHPMult     = func(*Raid) float64 { return 1 }
	hookGuardianLeashBonus = func(*Raid) float64 { return 0 }
	hookWardenCool         = func(_ *Raid, base int) int { return base }
	hookWardenApexPhase    = func(*Raid, *Drone) bool { return false }
	hookGuardianExtraDrops = func(*Raid, Point, *rand.Rand) {}
	hookCommunityFeeScale  = func() float64 { return 1 }
	hookCommunityEarly     = func() bool { return false }
	hookCommunityTremor    = func() bool { return false }
)
