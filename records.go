// Contract completion records keyed by stable mission IDs. Profiles stay
// comparable with ==, so records use a fixed array instead of a map.
package main

// maxMissionRecords bounds both the contract catalog and saved records.
const maxMissionRecords = 16

type missionRecord struct {
	ID    string `json:",omitempty"`
	Count int    `json:",omitempty"`
}

// recordMission adds one completion. Content validation keeps the catalog
// within the record limit, so a full table means corrupt data and is ignored.
func (p *Profile) recordMission(id string) {
	if id == "" {
		return
	}
	for i := range p.Missions {
		switch p.Missions[i].ID {
		case id:
			p.Missions[i].Count++
			return
		case "":
			p.Missions[i] = missionRecord{id, 1}
			return
		}
	}
}

func (p Profile) missionCount(id string) int {
	for _, m := range p.Missions {
		if m.ID == id {
			return m.Count
		}
	}
	return 0
}

// completedMask projects records onto current catalog positions for the client.
func (p Profile) completedMask() int {
	return p.completionMask(1)
}

func (p *Profile) completionMask(minimum int) int {
	mask := 0
	for i, c := range contracts {
		if p.missionCount(c.ID) >= minimum {
			mask |= 1 << i
		}
	}
	return mask
}

// migrateCompleted converts the legacy index bitmask into ID records once.
// Bits that no longer name a contract are dropped.
func (p *Profile) migrateCompleted() {
	for i, c := range contracts {
		if p.Completed&(1<<i) != 0 && p.missionCount(c.ID) == 0 {
			p.recordMission(c.ID)
		}
	}
	p.Completed = 0
}
