// Delayed 40-tile Bounty Zone pings for Marked Men and Standing-tiered contract locks/rewards.
package main

import (
	"math"
	"slices"
)

const (
	bountyIntervalTicks      = 45 * hz
	bountyZoneRadius         = 40.0
	bountyMinOffset          = 8.0
	bountyMaxOffset          = 16.0
	standingReparationReward = 15
)

func init() {
	hookVisibleBounties = visibleBounties
}

func stepBountyZones(r *Raid) {
	if !isTrackedPvPRaid(r) {
		r.raidM4.bountyZones = nil
		return
	}
	pruneBountyZones(r)
	marked := liveMarkedIDs(r)
	if !r.raidM4.bountyInit || r.Ticks <= r.raidM4.bountyTick {
		r.rebuildBountyZones(marked)
		if len(marked) > 0 {
			r.raidM4.bountyInit = true
		}
		r.raidM4.bountyTick = r.Ticks - bountyIntervalTicks
		r.raidM4.bountySeq++
	}
}

func liveMarkedIDs(r *Raid) []string {
	var out []string
	for _, id := range r.liveIDs() {
		p := r.Players[id]
		if p != nil && p.permit != nil && p.permit.Standing <= standingMarked {
			out = append(out, id)
		}
	}
	return out
}

func pruneBountyZones(r *Raid) {
	r.raidM4.bountyZones = slices.DeleteFunc(r.raidM4.bountyZones, func(z bountyZone) bool {
		p := r.Players[z.TargetID]
		return p == nil || p.Status != "live"
	})
}

func (r *Raid) rebuildBountyZones(marked []string) {
	if len(marked) == 0 {
		r.raidM4.bountyZones = nil
		return
	}
	zones := make([]bountyZone, 0, len(marked))
	exp := r.Ticks - bountyIntervalTicks
	for _, id := range marked {
		p := r.Players[id]
		center := bountyOffsetCenter(r, p.Point, r.Seed, r.raidM4.bountySeq, id)
		zones = append(zones, bountyZone{
			TargetID:    id,
			Name:        p.Name,
			X:           center.X,
			Y:           center.Y,
			Radius:      bountyZoneRadius,
			ExpiresTick: exp,
		})
	}
	r.raidM4.bountyZones = zones
}

func splitMix64(x uint64) uint64 {
	x += 0x9e3779b97f4a7c15
	x = (x ^ (x >> 30)) * 0xbf58476d1ce4e5b9
	x = (x ^ (x >> 27)) * 0x94d049bb133111eb
	return x ^ (x >> 31)
}

func bountyPulseHash(seed, seq uint64, targetID string) (uint64, uint64) {
	idHash := uint64(14695981039346656037)
	for i := range len(targetID) {
		idHash ^= uint64(targetID[i])
		idHash *= 1099511628211
	}
	h1 := splitMix64(seed ^ splitMix64(seq) ^ idHash)
	h2 := splitMix64(h1 ^ 0x517cc1b727220a95)
	return h1, h2
}

func bountyOffsetCenter(r *Raid, pt Point, seed, seq uint64, targetID string) Point {
	h1, h2 := bountyPulseHash(seed, seq, targetID)
	theta := float64(h1%1_000_000) / 1_000_000.0 * 2 * math.Pi
	dist := bountyMinOffset + float64(h2%1_000_000)/1_000_000.0*(bountyMaxOffset-bountyMinOffset)
	return clampBountyCenter(r, pt, math.Cos(theta)*dist, math.Sin(theta)*dist)
}

func bountyBounds(size float64) (float64, float64) {
	if size >= 2*bountyZoneRadius {
		return bountyZoneRadius, size - bountyZoneRadius
	}
	return 0, max(0, size)
}

func clampBountyCenter(r *Raid, pt Point, dx, dy float64) Point {
	minX, maxX := bountyBounds(float64(r.W))
	minY, maxY := bountyBounds(float64(r.H))
	candidates := [8][2]float64{
		{dx, dy}, {-dx, -dy}, {-dx, dy}, {dx, -dy},
		{bountyMinOffset, 0}, {-bountyMinOffset, 0}, {0, bountyMinOffset}, {0, -bountyMinOffset},
	}
	best := Point{max(minX, min(maxX, pt.X+dx)), max(minY, min(maxY, pt.Y+dy))}
	bestDist := -1.0
	for _, c := range candidates {
		cx := max(minX, min(maxX, pt.X+c[0]))
		cy := max(minY, min(maxY, pt.Y+c[1]))
		d := math.Hypot(cx-pt.X, cy-pt.Y)
		if d >= bountyMinOffset && d <= bountyZoneRadius {
			return Point{cx, cy}
		}
		if d >= bountyMinOffset && (bestDist < 0 || d < bestDist) {
			best, bestDist = Point{cx, cy}, d
		}
	}
	return best
}

func visibleBounties(r *Raid) []bountyZoneView {
	if !isTrackedPvPRaid(r) || len(r.raidM4.bountyZones) == 0 {
		return nil
	}
	out := make([]bountyZoneView, 0, len(r.raidM4.bountyZones))
	for _, z := range r.raidM4.bountyZones {
		p := r.Players[z.TargetID]
		if p == nil || p.Status != "live" {
			continue
		}
		sec := max(1, (r.Ticks-z.ExpiresTick+hz-1)/hz)
		out = append(out, bountyZoneView{
			TargetID: z.TargetID,
			Name:     z.Name,
			X:        z.X,
			Y:        z.Y,
			Radius:   z.Radius,
			Sec:      sec,
		})
	}
	return out
}

func contractStandingLock(c career, idx int) string {
	if idx < 0 || idx >= len(contracts) {
		return ""
	}
	task := contracts[idx]
	switch task.TierTag {
	case "vanguard":
		if c.Standing < task.StandingMin {
			return "Requires Trusted Standing (+40)"
		}
	case "reparation":
		if c.Standing > task.StandingMax {
			return "Available at Suspicious Standing (-20 or lower)"
		}
	case "outlaw":
		if c.Standing > task.StandingMax {
			return "Requires Renegade Standing (-50 or lower)"
		}
	}
	return ""
}

func contractDeployLock(c career, in Input) string {
	if reason := contractStandingLock(c, in.Mission); reason != "" {
		return reason
	}
	if in.SecondMission > 0 && in.SecondMission <= len(contracts) {
		return contractStandingLock(c, in.SecondMission-1)
	}
	return ""
}

func applyStandingContractRewards(p *Pilot, rep *RunReport) {
	if p == nil || rep == nil || !rep.Real || rep.Compact || rep.Outcome != "extracted" {
		return
	}
	if p.Bonus > 0 {
		creditStandingContract(p, rep, p.Mission)
	}
	if p.pilotM3.secondMission > 0 && p.pilotM3.secondBonus > 0 {
		creditStandingContract(p, rep, p.pilotM3.secondMission-1)
	}
}

func creditStandingContract(p *Pilot, rep *RunReport, idx int) {
	if idx < 0 || idx >= len(contracts) {
		return
	}
	if p.permit != nil && contractStandingLock(*p.permit, idx) != "" {
		return
	}
	task := contracts[idx]
	if task.StandingReward > 0 && p.pilotM4.pvpKills == 0 {
		p.pilotM4.reparationDone = true
	}
	if task.AlloyReward > 0 {
		rep.AlloyBonus += task.AlloyReward
	}
}
