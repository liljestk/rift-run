//go:build !js

// The hub owns both simulations and moves lobby sessions between them on deployment.
package main

import "log"

func (h *hub) roomFor(s *session) *Raid {
	if s.compact {
		return h.vault
	}
	return h.raid
}
func (h *hub) remove(s *session) {
	r := h.roomFor(s)
	if p := r.Players[s.id]; p != nil {
		if p.Status == "live" {
			r.drop(p)
		}
		delete(r.Players, s.id)
		if finished(r) {
			r.Ticks = 0
		}
	}
	delete(h.clients, s.id)
}

func (h *hub) tick() {
	if len(h.clients) == 0 {
		return
	}
	for _, r := range []*Raid{h.raid, h.vault} {
		if r != nil && r.Ticks <= 0 {
			fresh := room(r.Seed+1, r.Compact)
			fresh.Players = r.Players
			*r = *fresh
			h.dirty = true
		}
	}
	for _, s := range h.clients {
		select {
		case in := <-s.inputs:
			h.command(s, in)
		default:
		}
	}
	var active []*Raid
	for _, r := range []*Raid{h.raid, h.vault} {
		if r != nil && !finished(r) {
			active = append(active, r)
			r.step()
		}
	}
	if len(active) > 0 || h.dirty {
		h.publish()
		h.dirty = false
	}
	for _, r := range active {
		if finished(r) {
			r.Ticks = 0
		}
	}
}

func (h *hub) command(s *session, in Input) {
	r := h.roomFor(s)
	p := r.Players[s.id]
	if p.Status == "live" {
		p.input = in
		return
	}
	if p.Status == "spectating" {
		h.spectate(r, p, in)
		return
	}
	if in.Buy > 0 || in.BuyArmor > 0 {
		next, err := s.profile.order(s.path, in)
		if err != nil {
			log.Print("shop: ", err)
			p.Status = "save failed"
		}
		s.profile = next
		h.dirty = true
		return
	}
	if !in.Join {
		return
	}
	if in.Mode == 1 && h.vault == nil {
		h.vault = room(h.raid.Seed+50000, true)
	}
	target := h.raid
	if in.Mode == 1 {
		target = h.vault
	}
	h.dirty = true
	if target.Ticks <= holdTicks {
		p.Status = "closing"
		return
	}
	pilot := deploy(in, s.profile)
	pilot.Name = callsign(s.profile.Name, s.path)
	next, err := s.profile.checkout(s.path, pilot.Gear, pilot.Armor)
	if err != nil {
		log.Print("checkout: ", err)
		p.Status = "save failed"
		return
	}
	s.profile = next
	delete(r.Players, s.id)
	delete(target.bossDamage, s.id)
	s.compact = target.Compact
	pilot.Point = target.start()
	pilot.input = in
	pilot.home = pilot.Point
	target.Players[s.id] = &pilot
}
func (h *hub) spectate(r *Raid, p *Pilot, in Input) {
	if in.Leave {
		p.Status = "lost"
		p.WatchID = ""
		h.dirty = true
		if finished(r) {
			r.Ticks = 0
		}
		return
	}
	if in.Watch != 0 {
		r.cycleWatch(p, in.Watch)
		h.dirty = true
	}
}
