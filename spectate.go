// Death attribution, spectator camera focus and post-run debrief receipts.
package main

import "slices"

type RunReport struct {
	Breakdown *xpLines   `json:",omitempty"`
	Claim     *claim     `json:",omitempty"`
	Retreat   bool       `json:",omitempty"`
	Broken    []breakage `json:",omitempty"`
	fieldRecord
	Parts             parts
	PackedArmor       []int
	Real, Grapple     bool
	Headlamp          bool         `json:",omitempty"`
	PackLoot          []packItem   `json:",omitempty"`
	SecureLoot        []packItem   `json:",omitempty"`
	ExtractedMods     []moddedCopy `json:",omitempty"`
	LiquidatedAmber   int          `json:",omitempty"`
	LiquidatedWeapons []int        `json:",omitempty"`
	Gadget            int          `json:",omitempty"`
	GadgetCharges     int          `json:",omitempty"`
	StartLevel        int
	XP                int
	Outcome           string
	Cause             string
	KillerID          string
	KillerGear        int
	Amber             int
	Bonus             int
	SecondBonus       int    `json:",omitempty"`
	ChapterStage      int    `json:",omitempty"`
	ChapterDone       bool   `json:",omitempty"`
	SectorID          string `json:",omitempty"`
	CoreBonus         int    `json:",omitempty"`
	Compact           bool   `json:",omitempty"`
	StandingDelta     int    `json:",omitempty"`
	BountyAmber       int    `json:",omitempty"`
	CoopExtract       bool   `json:",omitempty"`
	CoopXPBonus       int    `json:",omitempty"`
	ReparationDone    bool   `json:",omitempty"`
	AlloyBonus        int    `json:",omitempty"`
	RiftRank          int    `json:",omitempty"`
	RiftUnlocked      int    `json:",omitempty"`
	OpID              uint8  `json:",omitempty"`
	OpStage           uint8  `json:",omitempty"`
	OpDone            bool   `json:",omitempty"`
	OpCompleted       bool   `json:",omitempty"`
	OpRewardAmber     int    `json:",omitempty"`
	OpRewardXP        int    `json:",omitempty"`
	ProjectContrib    int    `json:",omitempty"`
	ProjectCycle      int64  `json:",omitempty"`
	Cores             int
	Weapons           []int
	Armor             outfit
	Kills             int
}

type deathState struct {
	release    *bool
	Report     *RunReport `json:"-"`
	WatchID    string     `json:",omitempty"`
	lastCause  string
	killerID   string
	killerGear int
	lostArmor  outfit
	broken     []breakage
}

type breakage struct {
	Item  int
	Cause string
}

func (p *Pilot) markHit(cause, killerID string, killerGear int) {
	p.lastCause = cause
	p.killerID = killerID
	p.killerGear = killerGear
}

func (r *Raid) pilotID(target *Pilot) string {
	for id, p := range r.Players {
		if p == target {
			return id
		}
	}
	return ""
}

func (p *Pilot) extraction() RunReport {
	return RunReport{
		fieldRecord: p.fieldReceipt(), Real: p.permit != nil, Grapple: p.Grapple,
		Gadget: p.Gadget, GadgetCharges: p.GadgetCharges, Parts: p.Parts,
		Outcome:      "extracted",
		Amber:        p.Cargo,
		Bonus:        p.Bonus,
		SecondBonus:  p.pilotM3.secondBonus,
		ChapterStage: p.pilotM3.chapterStage,
		ChapterDone:  p.pilotM3.chapterDone,
		SectorID:     p.pilotM3.sectorID,
		Compact:      p.pilotM4.compactRun,
		CoopExtract:  p.pilotM4.coopAwarded,
		RiftRank:     p.pilotM5.riftRank,
		OpID:         p.pilotM5.opID,
		OpStage:      p.pilotM5.opStage,
		OpDone:       p.pilotM5.opDone,
		Cores:        p.Cores,
		Armor:        p.Armor,
		Kills:        p.Kills,
	}
}

func recordExtract(p *Pilot) {
	rep := p.extraction()
	rep.Broken = slices.Clone(p.broken)
	rep.PackedArmor = slices.Clone(p.PackedArmor)
	rep.Weapons = slices.Clone(p.Bag)
	rep.Claim = p.winningCase()
	if p.permit != nil {
		rep.PackLoot, rep.SecureLoot, rep.Headlamp = collectExtractPackLoot(p)
		rep.ExtractedMods = collectExtractedMods(p)
	}
	applyStandingContractRewards(p, &rep)
	populateStandingReport(p, &rep)
	p.Report = &rep
}

func (r *Raid) recordLoss(p *Pilot, cause string) {
	killerID, killerGear := p.killerID, p.killerGear
	if cause != "" {
		// Timeout and disconnect are not kills, even after earlier combat.
		killerID, killerGear = "", 0
	}
	if cause == "" {
		cause = p.lastCause
	}
	if cause == "" {
		cause = "unknown"
	}
	lostArmor := p.Armor
	for i, id := range p.lostArmor {
		if lostArmor[i] == 0 && id != 0 {
			lostArmor[i] = id
		}
	}
	var secureLoot []packItem
	if p.permit != nil && len(p.pilotM2.pack.Secure) > 0 {
		secureLoot = slices.Clone(p.pilotM2.pack.Secure)
	}
	p.Report = &RunReport{
		Broken:      slices.Clone(p.broken),
		fieldRecord: p.fieldReceipt(), Real: p.permit != nil, Grapple: p.Grapple, SecureLoot: secureLoot,
		Gadget: p.Gadget, GadgetCharges: p.GadgetCharges, Parts: p.Parts, PackedArmor: slices.Clone(p.PackedArmor),
		Outcome:    "lost",
		Cause:      cause,
		KillerID:   killerID,
		KillerGear: killerGear,
		Amber:      p.Cargo,
		Cores:      p.Cores,
		Compact:    r.Compact,
		Weapons:    slices.Clone(p.Bag),
		Armor:      lostArmor,
		Kills:      p.Kills,
	}
	populateStandingReport(p, p.Report)
}

func (r *Raid) eliminate(p *Pilot) {
	if p.Status != "live" {
		return
	}
	hookOnPilotKilled(r, p, p.killerID)
	r.bleed(p, p.vx*0.8, p.vy*0.4-1.4, 48, true)
	r.recordLoss(p, "")
	r.drop(p)
	if r.Ticks > r.endTick() {
		p.Status = "spectating"
		p.WatchID = r.initialWatch(p)
	}
}

func (r *Raid) liveIDs() []string {
	var ids []string
	for id, p := range r.Players {
		if p.Status == "live" {
			ids = append(ids, id)
		}
	}
	slices.Sort(ids)
	return ids
}

func (r *Raid) initialWatch(p *Pilot) string {
	if p.killerID != "" {
		if killer := r.Players[p.killerID]; killer != nil && killer.Status == "live" {
			return p.killerID
		}
	}
	if ids := r.liveIDs(); len(ids) > 0 {
		return ids[0]
	}
	return ""
}

func (r *Raid) resolveWatch(p *Pilot) Point {
	if p.WatchID != "" {
		if target := r.Players[p.WatchID]; target != nil && target.Status == "live" {
			return target.Point
		}
	}
	if ids := r.liveIDs(); len(ids) > 0 {
		p.WatchID = ids[0]
		return r.Players[p.WatchID].Point
	}
	p.WatchID = ""
	return p.Point
}

func (r *Raid) cycleWatch(p *Pilot, step int) {
	ids := r.liveIDs()
	if len(ids) == 0 {
		p.WatchID = ""
		return
	}
	idx := slices.Index(ids, p.WatchID)
	if idx < 0 {
		p.WatchID = ids[0]
		return
	}
	next := (idx + step) % len(ids)
	if next < 0 {
		next += len(ids)
	}
	p.WatchID = ids[next]
}

// spectateCommand applies a spectator's Leave or Watch intent. Both hosts share it.
// It reports whether the published view changed.
func (r *Raid) spectateCommand(p *Pilot, in Input) bool {
	if in.Leave {
		p.Status = "lost"
		p.WatchID = ""
		if finished(r) {
			r.Ticks = r.endTick()
		}
		return true
	}
	if in.Watch != 0 {
		r.cycleWatch(p, in.Watch)
		return true
	}
	return false
}
