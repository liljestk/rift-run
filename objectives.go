// Shared objective evaluation for contracts and campaign stages. Gameplay
// events set per-pilot credit flags once; progress is always derived from
// those flags, so duplicate events or repeated frames cannot add progress.
package main

import "slices"

// Objectives that never become unavailable during a raid. Fallbacks use these.
var countedObjectives = []string{"finds", "kills", "cores"}

// Landmark objectives name a site and complete once per pilot.
var landmarkObjectives = []string{"site", "collapse"}

// Single objectives complete once per pilot and can become unavailable.
var singleObjectives = []string{"bounty", "delivery", "guardian"}

type objectiveDef struct {
	Objective, Site string
	Target          int
}

type missionCredits struct {
	site, fallen               uint16
	exposed                    int
	elite, guardian, delivered bool
}

func alwaysOpen(objective string) bool {
	return slices.Contains(countedObjectives, objective)
}

func (g objectiveDef) valid(sites map[string]bool) bool {
	switch {
	case slices.Contains(landmarkObjectives, g.Objective):
		return sites[g.Site] && g.Target == 1
	case g.Site != "":
		return false
	case slices.Contains(singleObjectives, g.Objective):
		return g.Target == 1
	case g.Objective == "exposed" || alwaysOpen(g.Objective):
		return g.Target > 0 && g.Target <= 1000
	}
	return false
}

func flag(done bool) int {
	if done {
		return 1
	}
	return 0
}

// objectiveState returns progress and whether the objective can still finish.
func (r *Raid) objectiveState(p *Pilot, g objectiveDef) (int, bool) {
	c := p.credits
	switch g.Objective {
	case "finds":
		return p.Finds, true
	case "kills":
		return p.Kills, true
	case "cores":
		return p.Cores, true
	case "site":
		return r.landmarkState(g.Site, c.site, r.stations.CompletedSites)
	case "collapse":
		return r.landmarkState(g.Site, c.fallen, r.stations.FallenSites)
	case "exposed":
		return c.exposed, c.exposed >= g.Target || r.buriedLeft()
	case "bounty":
		return flag(c.elite), c.elite || r.eliteAlive()
	case "delivery":
		return flag(c.delivered), c.delivered || r.power != nil
	case "guardian":
		return flag(c.guardian), c.guardian || r.guardianAlive()
	}
	return 0, false
}

// Any copy of the landmark counts. The objective stays open for everyone while
// at least one copy is unfinished, and for credited pilots afterwards.
func (r *Raid) landmarkState(id string, credit, done uint16) (int, bool) {
	mask := r.siteMask(id)
	if mask == 0 {
		return 0, false
	}
	if credit&mask != 0 {
		return 1, true
	}
	return 0, done&mask != mask
}
