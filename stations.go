// The survey is immutable. A room shares one completion bit per site, including
// both ways into it. Only the interacting pilot carries the resulting amber.
package main

const (
	stationRange = 4
	stationTicks = hz
	stationAmber = 2
)

type stationState struct {
	CompletedSites uint16 `json:",omitempty"`
	FallenSites    uint16 `json:",omitempty"`
}

type stationHold struct {
	target Point
	ticks  int
}

type stationAction struct {
	Point
	Label               string
	Ticks, Total, Amber int
}

func (r *Raid) canReach(p *Pilot, at Point) bool {
	return p.distance(at) <= stationRange && !r.solid(at.X, at.Y) && !r.solid(p.X, p.Y) && r.clearLine(p.Point, at)
}

func (r *Raid) stationFor(p *Pilot) (*landmark, Point) {
	index := int(p.X) / district
	if p.Status != "live" || p.HP <= 0 || index < 0 || index >= len(r.Chart) || r.atGate(p) {
		return nil, Point{}
	}
	sites := r.Chart[index].Sites
	for i := range sites {
		s := &sites[i]
		if r.stations.CompletedSites&s.Bit != 0 {
			continue
		}
		fallen := r.stations.FallenSites&s.Bit != 0
		if !fallen && r.canReach(p, s.Panel) {
			return s, s.Panel
		}
		if s.Backup != nil && (fallen || len(s.Cuts) == 0) && r.canReach(p, *s.Backup) {
			return s, *s.Backup
		}
	}
	return nil, Point{}
}

func (r *Raid) prompt(p *Pilot) *stationAction {
	if lift := r.liftControl(p); lift != nil {
		return &stationAction{lift.Point, "Call lift (loud)", p.work.progress(lift.Point), stationTicks, 0}
	}
	site, at := r.stationFor(p)
	if site == nil {
		return nil
	}
	label := site.Action
	if site.ID == "research_bunker" && at != site.Panel {
		label = "Override hatch"
	}
	if r.Real && p.Cores > 0 && !p.Jammed && !p.HunterCleared {
		label += " + jam hunter"
	}
	return &stationAction{at, label, p.work.progress(at), stationTicks, stationAmber}
}

func (work stationHold) progress(at Point) int {
	if work.target != at {
		return 0
	}
	return work.ticks
}

func (p *Pilot) operateAt(at Point) bool {
	p.work = stationHold{at, p.work.progress(at) + 1}
	if p.work.ticks < stationTicks {
		return false
	}
	p.work = stationHold{}
	return true
}

func (r *Raid) operate(p *Pilot) {
	if !p.input.Use {
		p.work = stationHold{}
		return
	}
	if lift := r.liftControl(p); lift != nil {
		if p.operateAt(lift.Point) {
			wait := liftDelay
			if !r.Compact {
				wait = hookTrustedLiftDelay(p, liftDelay)
			}
			lift.Wait = wait
			r.alertLiftCall(lift.Point)
		}
		return
	}
	s, at := r.stationFor(p)
	if s == nil {
		p.work = stationHold{}
		return
	}
	if !p.operateAt(at) {
		return
	}
	r.stations.CompletedSites |= s.Bit
	r.creditSite(p, s.Bit, at)
	p.Cargo += stationAmber
	if r.Real && p.Cores > 0 && !p.Jammed && !p.HunterCleared {
		p.Hunter = nil
		p.Jammed = true
		p.record.Jammed = true
	}
	if r.Tier >= mines && s.ID == "machine_depot" {
		p.Parts.Circuits++
	}
	if s.ID == "relay_station" {
		r.revealDistrictHatches(int(s.X) / district)
	}
	if s.ID == "research_bunker" {
		r.openHatch(int(s.X))
	}
	r.awardBreachBonus(p, s, at)
	r.applyFieldResupply(p, s, at)
}

func (r *Raid) revealDistrictHatches(idx int) {
	for i := range r.exits {
		g := &r.exits[i]
		if g.Kind == maintenanceExit && int(g.X)/district == idx {
			g.hidden = false
		}
	}
}

// Alternate breach or collapsed-deck routes reward extra Workshop parts in Real
// without altering the base station amber payout.
func (r *Raid) awardBreachBonus(p *Pilot, s *landmark, at Point) {
	if !r.Real || at == s.Panel {
		return
	}
	if r.Tier >= mines && (s.ID == "mining_camp" || s.ID == "research_bunker") {
		p.Parts.Circuits++
		return
	}
	if s.ID == "mining_camp" {
		p.Parts.Scrap += 2
		return
	}
	p.Parts.Scrap++
}
