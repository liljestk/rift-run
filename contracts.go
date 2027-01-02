// Server-owned catalog and per-drop choices. Inventory copies leave storage before deployment.
package main

type Contract struct {
	ID, Objective string
	Name, Goal    string
	Target, Bonus int
	// Site names a landmark for site contracts. Fallback replaces it when unavailable.
	Site           string `json:",omitempty"`
	Fallback       string `json:",omitempty"`
	TierTag        string `json:",omitempty"`
	StandingMin    int    `json:",omitempty"`
	StandingMax    int    `json:",omitempty"`
	StandingReward int    `json:",omitempty"`
	AlloyReward    int    `json:",omitempty"`
}
type Suit struct{ Name, Detail string }
type kit struct {
	Bag                    []int
	Mission, Gear, Suit    int
	Progress, Bonus, Finds int
	// Standby reports that a contract switched to its fallback objective.
	Standby bool `json:",omitempty"`
	// Cell reports a carried High Voltage power cell token.
	Cell bool `json:",omitempty"`
	campaignRun
	arsenal
	picking bool
	credits missionCredits
}

var contracts = content.Missions.Entries
var suits = []Suit{
	{"Scout", "Stealth signature · faster climb & dash"},
	{"Vanguard", "135 HP · resists knockback"},
}

const (
	baseHP          = 100
	vanguardSuit    = 1
	vanguardHPBonus = 35
)

// maxHP is the full health for a suit. Vanguard starts with extra plating.
func maxHP(suit int) int {
	if suit == vanguardSuit {
		return baseHP + vanguardHPBonus
	}
	return baseHP
}

func deploy(in Input, profile Profile) Pilot {
	p := Pilot{Point: Point{spawnX, spawnY}, HP: baseHP, Status: "live"}
	if in.Real {
		p.initRealDeploy(in, profile.Career)
	} else if in.Gadget > 0 && in.Gadget <= gadgetSlots {
		p.Gadget = in.Gadget
		p.GadgetCharges = gadgetMaxCharges(in.Gadget)
	}
	if in.Real {
		p.initDeployWeaponMod(in, profile)
	}
	p.equipStarter(in, profile)
	p.selectDeployMission(in, profile.Career)
	if in.Suit == vanguardSuit {
		p.Suit = vanguardSuit
		p.HP = maxHP(vanguardSuit)
	}
	p.fit(in.Armor, profile)
	if in.Real {
		p.initDeployArmorLinings(profile.Career)
	}
	p.Stage = min(max(profile.Campaign, 0), len(campaign))
	return p
}

func (p *Pilot) selectDeployMission(in Input, c career) {
	if in.Mission >= 0 && in.Mission < len(contracts) {
		p.Mission = in.Mission
	}
	if in.Mode == modeVault && contracts[p.Mission].TierTag != "" {
		p.Mission = 0
	}
	if in.Real && in.Mode != modeVault && contractStandingLock(c, p.Mission) != "" {
		p.Mission = 0
	}
	if task := contracts[p.Mission]; in.Mode == modeVault && task.Fallback != "" {
		p.useBackup(task)
	}
	if in.Real {
		p.initM3Deploy(in, c)
	}
}

func (p *Pilot) initRealDeploy(in Input, c career) {
	p.permit = &c
	p.skills = c.Skills
	p.Grapple = in.Grapple && c.Hooks > 0 && p.canUse("hook")
	if in.Gadget > 0 && in.Gadget <= gadgetSlots && c.Gadgets[in.Gadget-1] > 0 && p.canUse(gadgetKey(in.Gadget)) {
		p.Gadget = in.Gadget
		p.GadgetCharges = gadgetMaxCharges(in.Gadget)
	}
	headlamp, belt, _, startAmmo, _ := buildDeployPack(in, c)
	p.pilotM2.pack = initPilotPack(c, headlamp, belt, startAmmo)
}

func (p *Pilot) initM3Deploy(in Input, c career) {
	p.pilotM3.chapterStage = int(c.ChapterStage)
	p.pilotM3.sectorID = in.SectorID
	hookInitM5Pilot(p, in, c)
	if c.stationLv(stationSurvey) < maxStationLv || in.SecondMission <= 0 || in.SecondMission > len(contracts) {
		return
	}
	second := in.SecondMission
	standby := false
	if task := contracts[second-1]; in.Mode == modeVault {
		if task.TierTag != "" {
			return
		}
		if task.Fallback != "" {
			second = backupMission(task.Fallback) + 1
			standby = true
		}
	}
	if second-1 == p.Mission || (in.Mode != modeVault && contractStandingLock(c, second-1) != "") {
		return
	}
	p.pilotM3.secondMission = second
	p.pilotM3.secondStandby = standby
}

func sanitizeVaultContracts(in *Input) {
	if in.Mission >= 0 && in.Mission < len(contracts) && contracts[in.Mission].TierTag != "" {
		in.Mission = 0
	}
	if in.SecondMission > 0 && in.SecondMission <= len(contracts) && contracts[in.SecondMission-1].TierTag != "" {
		in.SecondMission = 0
	}
}

func (r *Raid) equipment(p *Pilot) {
	pick := p.input.Pick && !p.picking
	p.picking = p.input.Pick && p.picking
	if pick || p.input.Assist {
		before := len(r.Caches)
		r.pickup(p)
		p.picking = before > len(r.Caches)
	}
	r.contractProgress(p)
	r.campaignProgress(p)
}

func (w World) nearbyCaches(x, y int) []Cache {
	result := make([]Cache, 0, 8)
	for _, c := range w.Caches {
		if c.X >= float64(x-4) && c.X <= float64(x+viewWidth+4) && c.Y >= float64(y-4) && c.Y <= float64(y+viewHeight+4) {
			result = append(result, c)
		}
	}
	return result
}
