// Pure-Go offline P2P room coordinator capped at 10 pilots with no progression persistence.
package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
)

const (
	p2pCapacity  = 10
	p2pLootLimit = 8
)

type p2pPeer struct {
	feed          feed
	action        *Input
	loot          []Input
	id            string
	compact, real bool
	profile       Profile
	pending       *Input
	deferred      *Input
}

type p2pHub struct {
	pool  roomPool
	peers map[string]*p2pPeer
	dirty bool
}

func newP2PHub(seed uint64) *p2pHub {
	return &p2pHub{
		pool:  newRooms(seed),
		peers: make(map[string]*p2pPeer),
		dirty: true,
	}
}

func (h *p2pHub) roomFor(s *p2pPeer) *Raid {
	return h.pool.locate(s.id)
}

func (h *p2pHub) addPeer(id, name string) error {
	if id == "" {
		return errors.New("invalid peer id")
	}
	if _, exists := h.peers[id]; exists {
		return errors.New("peer already joined")
	}
	if len(h.peers) >= p2pCapacity {
		return fmt.Errorf("room full (%d/%d)", p2pCapacity, p2pCapacity)
	}
	call := cleanName(name)
	if call == "" {
		call = callsign("", id)
	}
	h.peers[id] = &p2pPeer{id: id, profile: Profile{Name: call}}
	h.pool.lobby.Players[id] = &Pilot{Status: "ready", Name: call}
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

	}
	delete(h.peers, id)
	h.pool.prune()
	h.dirty = true
}

func (h *p2pHub) submit(id string, in Input) {
	s, ok := h.peers[id]
	if !ok {
		return
	}
	if in.Join || in.Leave || in.Watch != 0 {
		// A state change discards movement and loot queued for the previous state.
		s.action = &in
		s.loot = nil
		s.pending = nil
		s.deferred = nil
		return
	}
	if in.LootAction != "" {
		if len(s.loot) < p2pLootLimit {
			s.loot = append(s.loot, in)
		}
		return
	}
	if s.pending != nil && dropsPulse(*s.pending, in) {
		s.deferred = &in
		return
	}
	s.pending = &in
	s.deferred = nil
}

func (h *p2pHub) step() map[string][]json.RawMessage {
	if len(h.peers) == 0 {
		return nil
	}
	for _, s := range h.peers {
		if s.action != nil {
			h.command(s, *s.action)
			s.action = nil
		}
		loot := s.loot
		s.loot = nil
		for _, act := range loot {
			h.command(s, act)
		}
		if s.pending != nil {
			in := *s.pending
			s.pending = s.deferred
			s.deferred = nil
			h.command(s, in)
		}
	}
	var frames map[string][]json.RawMessage
	if h.pool.step() || h.dirty {
		frames = h.publish()
		h.dirty = false
	}
	h.pool.prune()
	return frames
}

func (h *p2pHub) command(s *p2pPeer, in Input) {
	r := h.roomFor(s)
	p := r.Players[s.id]
	if p == nil {
		return
	}
	if p.Status == "live" {
		if in.LootAction != "" {
			if hookHandleLootAction(r, p, in) {
				h.dirty = true
			}
			return
		}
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
	h.deployPeer(s, in)
}

func (h *p2pHub) deployPeer(s *p2pPeer, in Input) {
	h.dirty = true
	// P2P has no progression: enforce loaner weapons and empty armor.
	if in.Gear < 0 || in.Gear >= loanerWeapons {
		in.Gear = 0
	}
	in.Armor = outfit{}
	if in.Real {
		in.Gadget = 0
		if in.Mode == modeVault {
			in.RiftRank = 0
		} else if in.RiftRank > 0 && !deepSectorValid(in.SectorID) {
			in.SectorID = "blackout_citadel"
		}
		if in.Mode != modeVault && in.SectorID != "" {
			if ok, _ := sectorUnlocked(s.profile.Career, in.SectorID, true); !ok {
				in.SectorID = ""
			}
		}
	} else {
		in.RiftRank = 0
	}
	pilot := deploy(in, Profile{Name: s.profile.Name})
	pilot.Stage = len(campaign)
	pilot.Name = s.profile.Name
	s.real = in.Real
	s.compact = in.Mode == modeVault
	in.Posting = "local"
	h.pool.join(s.id, &pilot, in)
	h.roomFor(s).beginContest(posting{ID: "local", Reward: prize{Kind: "practice", Amount: 1}}, "")
}

func (h *p2pHub) spectate(r *Raid, p *Pilot, in Input) {
	if r.spectateCommand(p, in) {
		h.dirty = true
	}
}

func (h *p2pHub) publish() map[string][]json.RawMessage {
	for id, s := range h.peers {
		p := h.roomFor(s).Players[id]
		if p != nil && p.Status == "secured" {
			recordExtract(p)
			if p.Case {
				p.contest.State = "paid"
				p.contest.Winner = p.Name
			}
			p.Status = "banked"
		}
	}
	out := make(map[string][]json.RawMessage, len(h.peers))
	pop := h.pool.sectorPopBands()
	for id, s := range h.peers {
		messages := s.feed.publish(h.roomFor(s), id, &s.profile, s.real, s.compact)
		if len(messages) == 0 {
			continue
		}
		if n := len(messages); messages[n-1].Type == "lobby" {
			messages[n-1].SectorPop = pop
		}
		data, err := encodeBatch(messages)
		if err != nil {
			log.Print("encoding P2P feed: ", err)
			continue
		}
		out[id] = data
	}
	return out
}
