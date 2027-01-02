// Shared Community Project scoring, cycle helpers, rewards, and temporary consequence hooks.
// Compiles cleanly in both native server and WASM builds.
package main

import (
	"fmt"
	"strconv"
	"sync"
	"time"
)

const (
	defaultProjectCycleSec int64 = 72 * 3600 // 72-hour UTC cycle
	minProjectCycleSec     int64 = 60
	activeWindowSec        int64 = 7 * 86400 // Preceding 7 days of active Real profiles
)

var (
	projectCycleSec = defaultProjectCycleSec
	communityClock  = func() int64 { return time.Now().Unix() }

	consequenceMu    sync.RWMutex
	consequenceKind  string
	consequenceUntil int64
)

func init() {
	hookCommunityFeeScale = communityFeeScale
	hookCommunityEarly = communityEarlySurge
	hookCommunityTremor = communityTremorActive
}

func configureProjectSeconds(raw string) error {
	if raw == "" {
		return nil
	}
	v, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || v < minProjectCycleSec {
		return fmt.Errorf("RIFT_PROJECT_SECONDS must be an integer >= %d", minProjectCycleSec)
	}
	projectCycleSec = v
	return nil
}

func projectDefForCycle(cycle int64) projectDef {
	n := int64(len(content.Endgame.Projects))
	idx := ((cycle % n) + n) % n
	return content.Endgame.Projects[idx]
}

func projectDefByID(id string) (projectDef, bool) {
	for _, pr := range content.Endgame.Projects {
		if pr.ID == id {
			return pr, true
		}
	}
	return projectDef{}, false
}

func validClaimProjectTarget(target string) bool {
	v, err := strconv.ParseInt(target, 10, 64)
	return err == nil && v >= 0
}

func computeProjectContribution(def projectDef, rep RunReport) int {
	if !rep.Real || rep.Outcome != "extracted" || rep.Cause == "disconnect" || rep.Retreat {
		return 0
	}
	switch def.Event {
	case "relay":
		return relayContrib(rep)
	case "kills":
		return killsContrib(rep)
	case "salvage":
		return salvageContrib(rep)
	default:
		return 0
	}
}

func relayContrib(rep RunReport) int {
	pts := rep.Cores*3 + rep.Discoveries + 1
	if rep.OpDone {
		pts += 2
	}
	return pts
}

func killsContrib(rep RunReport) int {
	pts := rep.Kills/3 + rep.EliteKills*2
	if rep.Guardian {
		pts += 10
	}
	if pts == 0 && rep.Kills > 0 {
		return 1
	}
	return pts
}

func salvageContrib(rep RunReport) int {
	relics := countRelicPackItems(rep.PackLoot)
	pts := rep.Amber/5 + relics*8 + rep.Cores*2
	if pts == 0 && (rep.Amber > 0 || rep.Cores > 0) {
		return 1
	}
	return pts
}

func countRelicPackItems(items []packItem) int {
	n := 0
	for _, it := range items {
		if it.Category == "relic" {
			n += max(1, it.Qty)
		}
	}
	return n
}

func applyProjectReward(p *Profile, rew projectReward) {
	p.Bank += rew.Amber
	p.Earned += rew.Amber
	c := &p.Career
	c.Cores += rew.Cores
	if rew.Alloy > 0 {
		c.MatBank[matIndex("abyssal_alloy")] += rew.Alloy
	}
	if rew.Shards > 0 {
		c.MatBank[matIndex("rift_shards")] += rew.Shards
	}
	if rew.Cryo > 0 {
		c.MatBank[matIndex("cryo_cells")] += rew.Cryo
	}
	if rew.Basalt > 0 {
		c.MatBank[matIndex("basalt_ore")] += rew.Basalt
	}
}

func setActiveConsequence(kind string, until int64) {
	consequenceMu.Lock()
	consequenceKind = kind
	consequenceUntil = until
	consequenceMu.Unlock()
}

func currentConsequence(now int64) (string, int64) {
	consequenceMu.RLock()
	kind, until := consequenceKind, consequenceUntil
	consequenceMu.RUnlock()
	if kind == "" || until <= now {
		return "", 0
	}
	return kind, until
}

func communityFeeScale() float64 {
	if kind, _ := currentConsequence(communityClock()); kind == "supply_fee" {
		return 1.10
	}
	return 1.0
}

func communityEarlySurge() bool {
	kind, _ := currentConsequence(communityClock())
	return kind == "early_surge"
}

func communityTremorActive() bool {
	kind, _ := currentConsequence(communityClock())
	return kind == "tremor_drift"
}
