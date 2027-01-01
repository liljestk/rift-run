// Site contracts and contract evaluation. A contract whose objective can no
// longer finish this raid (missing site, finished without this pilot, dead
// elite) switches to its always-open fallback objective and reports Standby.
package main

// Live pilots within this many tiles share credit for site and event objectives.
const shareRadius = 24

// siteMask ORs the bits of every site with this ID. Six- and eight-district
// Frontiers repeat district templates, so one ID can name several sites.
func (r *Raid) siteMask(id string) uint16 {
	var mask uint16
	for i := range r.Chart {
		for _, s := range r.Chart[i].Sites {
			if s.ID == id {
				mask |= s.Bit
			}
		}
	}
	return mask
}

func (m Contract) goal() objectiveDef {
	return objectiveDef{m.Objective, m.Site, m.Target}
}

// Backups are actual contracts. The target, reward, repeat count and receipt
// must all refer to the same job, even when a rival took the original target.
func backupMission(objective string) int {
	for i, m := range contracts {
		if m.Objective == objective {
			return i
		}
	}
	return 0
}

func (p *Pilot) useBackup(task Contract) {
	p.Mission = backupMission(task.Fallback)
	p.Standby = true
}

func (r *Raid) contractProgress(p *Pilot) {
	task := contracts[p.Mission]
	progress, open := r.objectiveState(p, task.goal())
	if !open {
		p.useBackup(task)
		task = contracts[p.Mission]
		progress, _ = r.objectiveState(p, task.goal())
		if p.pilotM3.secondMission-1 == p.Mission {
			p.clearSecondContract()
		}
	}
	p.Progress = progress
	if p.Progress >= task.Target {
		p.Bonus = task.Bonus
	}
	r.secondContractProgress(p)
}

func (p *Pilot) clearSecondContract() {
	p.pilotM3.secondMission = 0
	p.pilotM3.secondProgress = 0
	p.pilotM3.secondBonus = 0
	p.pilotM3.secondStandby = false
}

func (r *Raid) secondContractProgress(p *Pilot) {
	if p.pilotM3.secondMission <= 0 || p.pilotM3.secondMission > len(contracts) {
		return
	}
	if p.pilotM3.secondMission-1 == p.Mission {
		p.clearSecondContract()
		return
	}
	task := contracts[p.pilotM3.secondMission-1]
	progress, open := r.objectiveState(p, task.goal())
	if !open {
		backup := backupMission(task.Fallback) + 1
		if backup-1 == p.Mission {
			p.clearSecondContract()
			return
		}
		p.pilotM3.secondMission = backup
		p.pilotM3.secondStandby = true
		task = contracts[backup-1]
		progress, _ = r.objectiveState(p, task.goal())
	}
	p.pilotM3.secondProgress = progress
	if progress >= task.Target {
		p.pilotM3.secondBonus = task.Bonus
	}
}

// creditNear applies grant to every live pilot within radius of at.
func (r *Raid) creditNear(at Point, radius float64, grant func(*Pilot)) {
	for _, p := range r.Players {
		if p.Status == "live" && p.HP > 0 && p.distance(at) <= radius {
			grant(p)
		}
	}
}

// creditSite marks the operator and nearby live pilots as contributors.
func (r *Raid) creditSite(operator *Pilot, bit uint16, at Point) {
	operator.credits.site |= bit
	r.creditNear(at, shareRadius, func(p *Pilot) { p.credits.site |= bit })
}

func (m Contract) validGoal(sites map[string]bool) bool {
	if !m.goal().valid(sites) {
		return false
	}
	if alwaysOpen(m.Objective) {
		return m.Fallback == ""
	}
	return alwaysOpen(m.Fallback)
}

func siteIDs(defs []districtDef) map[string]bool {
	sites := map[string]bool{}
	for _, d := range defs {
		for _, s := range d.Sites {
			sites[s.ID] = true
		}
	}
	return sites
}
