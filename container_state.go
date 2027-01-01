// 1.5s Secure Case stow channel, dead pilot corpse pack drop, and cloned snapshot views.
package main

import (
	"math"
	"slices"
)

func lootStartStow(p *Pilot, packSlot int) bool {
	ps := &p.pilotM2.pack
	ok, reason := ps.canStowSecure(packSlot)
	if !ok {
		p.DigHint = reason
		p.digHintTicks = 2 * hz
		return false
	}
	ps.StowTicks = stowChannelTicks
	ps.StowIdx = packSlot
	ps.stowHP = p.HP
	return true
}

func cancelStow(ps *packState) bool {
	active := ps.StowTicks > 0 || ps.StowIdx >= 0
	ps.StowTicks = 0
	ps.StowIdx = -1
	ps.stowHP = 0
	return active
}

func stepM2Pilot(r *Raid, p *Pilot, from Point, hpBefore, firedBefore int) {
	if r == nil || p == nil || !r.Real || p.Status != "live" {
		return
	}
	if p.input.LootAction != "" {
		in := p.input
		p.input.LootAction = ""
		handleLootAction(r, p, in)
	}
	stepStow(p, from, hpBefore, firedBefore)
}

func stepStow(p *Pilot, from Point, hpBefore, firedBefore int) {
	ps := &p.pilotM2.pack
	if ps.StowTicks <= 0 {
		return
	}
	hurt := p.HP < hpBefore || (ps.stowHP > 0 && p.HP < ps.stowHP)
	sprinted := p.input.Boost && p.Point != from
	if p.Fired != firedBefore || hurt || p.input.Dash || sprinted {
		cancelStow(ps)
		return
	}
	ps.stowHP = p.HP
	ps.StowTicks--
	if ps.StowTicks > 0 {
		return
	}
	if ok, _ := ps.canStowSecure(ps.StowIdx); !ok {
		cancelStow(ps)
		return
	}
	if item, removed := ps.removeSlot(ps.StowIdx); removed {
		ps.Secure = append(ps.Secure, item)
	}
}

func dropPilotPack(r *Raid, p *Pilot) {
	if r == nil || p == nil || !r.Real || r.Compact {
		return
	}
	dropped, keptSecure := p.pilotM2.pack.dropOnDeath()
	p.pilotM2.pack.Secure = keptSecure
	if len(dropped) == 0 || len(r.containers) >= maxContainers {
		return
	}
	r.nextContainerID++
	r.containers = append(r.containers, lootContainer{
		ID: r.nextContainerID, Kind: "pilot_pack", Point: p.Point, Items: dropped, Corpse: true,
	})
}

func visibleContainers(r *Raid, focus Point) []containerView {
	if r == nil || len(r.containers) == 0 {
		return nil
	}
	var out []containerView
	for _, c := range r.containers {
		if math.Abs(c.X-focus.X) > viewWidth || math.Abs(c.Y-focus.Y) > viewHeight {
			continue
		}
		out = append(out, containerView{
			ID: c.ID, Kind: c.Kind, Point: c.Point, Locked: c.Locked, KeyID: c.KeyID,
			Items: slices.Clone(c.Items), Corpse: c.Corpse,
		})
	}
	return out
}

func pilotPackView(p *Pilot) *packView {
	if p == nil || p.pilotM2.pack.Capacity <= 0 {
		return nil
	}
	ps := &p.pilotM2.pack
	return &packView{
		Capacity: ps.Capacity, Items: slices.Clone(ps.Items),
		SecureCap: ps.SecureCap, Secure: slices.Clone(ps.Secure),
		Belt: ps.Belt, Headlamp: ps.Headlamp, CutterTier: ps.CutterTier,
		StowTicks: ps.StowTicks, MedTicks: ps.MedTicks,
	}
}
