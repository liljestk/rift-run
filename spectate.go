// Death attribution, spectator camera focus and post-run debrief receipts.
package main

import "slices"

type RunReport struct {
	Outcome    string
	Cause      string
	KillerID   string
	KillerGear int
	Amber      int
	Bonus      int
	Cores      int
	Weapons    []int
	Armor      outfit
	Kills      int
}

type deathState struct {
	Report     *RunReport `json:",omitempty"`
	WatchID    string     `json:",omitempty"`
	lastCause  string
	killerID   string
	killerGear int
	lostArmor  outfit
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

func recordExtract(p *Pilot) {
	p.Report = &RunReport{
		Outcome: "extracted",
		Amber:   p.Cargo,
		Bonus:   p.Bonus,
		Cores:   p.Cores,
		Weapons: slices.Clone(p.Bag),
		Armor:   p.Armor,
		Kills:   p.Kills,
	}
}

func (r *Raid) recordLoss(p *Pilot, cause string) {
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
	p.Report = &RunReport{
		Outcome:    "lost",
		Cause:      cause,
		KillerID:   p.killerID,
		KillerGear: p.killerGear,
		Amber:      p.Cargo,
		Cores:      p.Cores,
		Weapons:    slices.Clone(p.Bag),
		Armor:      lostArmor,
		Kills:      p.Kills,
	}
}

func (r *Raid) eliminate(p *Pilot) {
	if p.Status != "live" {
		return
	}
	r.bleed(p.Point, p.vx*0.8, p.vy*0.4-1.4, 48, true)
	r.recordLoss(p, "")
	r.drop(p)
	if r.Ticks > 0 {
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
