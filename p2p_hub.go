// Pure-Go offline P2P room coordinator capped at 10 pilots with no progression persistence.
package main

import (
	"encoding/json"
	"errors"
)

const p2pCapacity = 10

type p2pPeer struct {
	id      string
	compact bool
	profile Profile
	pending *Input
}

type p2pHub struct {
	raid  *Raid
	vault *Raid
	peers map[string]*p2pPeer
	dirty bool
}

func newP2PHub(seed uint64) *p2pHub {
	return &p2pHub{
		raid:  newRaid(seed),
		peers: make(map[string]*p2pPeer),
		dirty: true,
	}
}

func (h *p2pHub) roomFor(s *p2pPeer) *Raid {
	if s.compact && h.vault != nil {
		return h.vault
	}
	return h.raid
}

func (h *p2pHub) addPeer(id, name string) error {
	if id == "" {
		return errors.New("invalid peer id")
	}
	if _, exists := h.peers[id]; exists {
		return errors.New("peer already joined")
	}
	if len(h.peers) >= p2pCapacity {
		return errors.New("room full (10/10)")
	}
	call := cleanName(name)
	if call == "" {
		call = callsign("", id)
	}
	h.peers[id] = &p2pPeer{id: id, profile: Profile{Name: call}}
	h.raid.Players[id] = &Pilot{Status: "ready", Name: call}
	h.dirty = true
	return nil
}

func (h *p2pHub) removePeer(id string) {
	s, ok := h.peers[id]
	if !ok {
		return
	}
	r := h.roomFor(s)
	if p := r.Players[id]; p != nil {
		if p.Status == "live" {
			r.drop(p)
		}
		delete(r.Players, id)
		if finished(r) {
			r.Ticks = 0
		}
	}
	delete(h.peers, id)
	h.dirty = true
}

func (h *p2pHub) submit(id string, in Input) {
	s, ok := h.peers[id]
	if !ok {
		return
	}
	copyIn := in
	s.pending = &copyIn
}

func (h *p2pHub) step() map[string][]byte {
	if len(h.peers) == 0 {
		return nil
	}
	h.resetExpired()
	for _, s := range h.peers {
		if s.pending != nil {
			in := *s.pending
			s.pending = nil
			h.command(s, in)
		}
	}
	var active []*Raid
	for _, r := range []*Raid{h.raid, h.vault} {
		if r != nil && !finished(r) {
			active = append(active, r)
			r.step()
		}
	}
	var frames map[string][]byte
	if len(active) > 0 || h.dirty {
		frames = h.publish()
		h.dirty = false
	}
	for _, r := range active {
		if finished(r) {
			r.Ticks = 0
		}
	}
	return frames
}

func (h *p2pHub) resetExpired() {
	for _, r := range []*Raid{h.raid, h.vault} {
		if r != nil && r.Ticks <= 0 {
			fresh := room(r.Seed+1, r.Compact)
			fresh.Players = r.Players
			*r = *fresh
			h.dirty = true
		}
	}
}

func (h *p2pHub) command(s *p2pPeer, in Input) {
	r := h.roomFor(s)
	p := r.Players[s.id]
	if p == nil {
		return
	}
	if p.Status == "live" {
		p.input = in
		return
	}
	if p.Status == "spectating" {
		h.spectate(r, p, in)
		return
	}
	if in.Buy > 0 || in.BuyArmor > 0 || !in.Join {
		return
	}
	h.deployPeer(s, r, p, in)
}

func (h *p2pHub) deployPeer(s *p2pPeer, r *Raid, p *Pilot, in Input) {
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
	// P2P has no progression: enforce loaner weapons and empty armor.
	if in.Gear < 0 || in.Gear >= 2 {
		in.Gear = 0
	}
	in.Armor = outfit{}
	pilot := deploy(in, Profile{Name: s.profile.Name})
	pilot.Name = s.profile.Name
	delete(r.Players, s.id)
	s.compact = target.Compact
	pilot.Point = target.start()
	pilot.input = in
	pilot.home = pilot.Point
	target.Players[s.id] = &pilot
}

func (h *p2pHub) spectate(r *Raid, p *Pilot, in Input) {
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

func (h *p2pHub) publish() map[string][]byte {
	for id, s := range h.peers {
		p := h.roomFor(s).Players[id]
		if p != nil && p.Status == "secured" {
			recordExtract(p)
			p.Status = "banked"
		}
	}
	out := make(map[string][]byte, len(h.peers))
	for id, s := range h.peers {
		data, err := json.Marshal(h.roomFor(s).snapshot(id, s.profile))
		if err != nil {
			continue
		}
		out[id] = data
	}
	return out
}
