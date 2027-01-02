//go:build !js

// The hub owns all simulations and moves lobby sessions between them on deployment.
package main

import (
	"crypto/rand"
	"errors"
	"log"
)

func (h *hub) roomFor(s *session) *Raid {
	return h.pool.locate(s.id)
}
func (h *hub) remove(s *session) {
	if s.id == "" {
		return
	}
	s.gone = true
	if s.busy || s.pending != nil {
		return
	}
	r := h.roomFor(s)
	p := r.Players[s.id]
	if p != nil && p.Status == "live" {
		r.recordLoss(p, "disconnect")
		r.drop(p)
		h.settleRun(s, p)
		return
	}
	delete(r.Players, s.id)
	delete(h.clients, s.id)
	h.pool.prune()
	h.dirty = true
}

func (h *hub) tick() {
	if len(h.clients) == 0 {
		return
	}
	h.checkBoard()
	h.inputs()
	if h.pool.step() || h.dirty {
		h.dirty = false
		h.publish()
	}
	h.pool.prune()
}

func (h *hub) command(s *session, in Input) {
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
	if s.busy || s.pending != nil {
		return
	}
	if in.Buy > 0 || in.BuyArmor > 0 || in.Work != "" {
		h.submit(s, func() func() {
			next, err := h.store.shop(s.key, in)
			return func() {
				s.feed.ack = in.Request
				if errors.Is(err, errUnavailable) {
					s.feed.failure = "Requirements changed. Check your level, research and balance."
					return
				}
				if err != nil {
					log.Print("shop: ", err)
					s.feed.failure = "Profile save failed on the server. Try again."
					p.Status = "save failed"
					return
				}
				s.profile = next
				if p.Status == "save failed" {
					p.Status = "ready"
				}
			}
		})
		return
	}
	if in.Join {
		h.deploy(s, p, in)
	}
}

func makeReservation(in Input, before Profile, pilot *Pilot) reservation {
	headlamp, _, usedBelt, _, usedAmmo := buildDeployPack(in, before.Career)
	wMod, aLin := peekModCopies(before.Career, pilot.primary(), pilot.Armor)
	return reservation{
		Real: in.Real, Gear: pilot.primary(), Armor: pilot.Armor, Grapple: pilot.Grapple, Gadget: pilot.Gadget,
		Headlamp: headlamp, DeployBelt: usedBelt, DeployAmmo: usedAmmo,
		WeaponMod: wMod, ArmorLinings: aLin,
	}
}

func (h *hub) canDeploySector(s *session, in *Input) bool {
	if !in.Real {
		return true
	}
	if hasOverflow(s.profile.Career) {
		s.feed.failure = "Clear Post-Raid Recovery Tray before deploying"
		h.dirty = true
		return false
	}
	if in.Mode == modeVault {
		in.RiftRank = 0
		sanitizeVaultContracts(in)
		return true
	}
	if reason := contractDeployLock(s.profile.Career, *in); reason != "" {
		s.feed.failure = reason
		h.dirty = true
		return false
	}
	if in.RiftRank > 0 {
		if ok, reason := riftRankUnlocked(s.profile.Career, in.RiftRank, false); !ok {
			s.feed.failure = reason
			h.dirty = true
			return false
		}
		if !deepSectorValid(in.SectorID) {
			in.SectorID = defaultDeepSector(s.profile.Career)
		}
	}
	if in.SectorID == "" {
		in.SectorID = defaultSectorForCareer(s.profile.Career)
	}
	if ok, reason := sectorUnlocked(s.profile.Career, in.SectorID, false); !ok {
		s.feed.failure = reason
		h.dirty = true
		return false
	}
	return true
}

func (h *hub) deploy(s *session, p *Pilot, in Input) {
	post, ok := h.eventJoin(s, in)
	if !ok || !h.canDeploySector(s, &in) {
		return
	}
	in.Posting = post.ID
	before := s.profile
	stock := before
	if !in.Real {
		stock = fastLoaners()
		stock.Campaign = before.Campaign
	}
	pilot := deploy(in, stock)
	pilot.Name = callsign(before.Name, s.key)
	if !in.Real {
		pilot.Mastery = (1 + before.XP/10) / 5
	}
	id := rand.Text()
	items := makeReservation(in, before, &pilot)
	h.submit(s, func() func() {
		next, err := h.store.begin(s.key, id, before, items)
		return func() {
			if err != nil {
				log.Print("checkout: ", err)
				s.feed.failure = "Profile save failed on the server. Try again."
				p.Status = "save failed"
				return
			}
			s.profile = next
			s.expedition = id
			if s.gone {
				s.abandon = true
				s.pending = &outcome{Report: RunReport{Outcome: "interrupted"}}
				h.settleRun(s, p)
				return
			}
			s.real = in.Real
			s.compact = in.Mode == modeVault
			pilot.release = new(bool)
			h.pool.join(s.id, &pilot, in)
			if in.Real {
				h.roomFor(s).track(&pilot, id)
			} else {
				h.roomFor(s).beginContest(post, rand.Text())
			}
		}
	})
}
func (h *hub) spectate(r *Raid, p *Pilot, in Input) {
	if r.spectateCommand(p, in) {
		h.dirty = true
	}
}

func (h *hub) inputs() {
	for _, s := range h.clients {
		if s.retry > 0 {
			s.retry--
			if s.retry == 0 {
				h.dirty = true
			}
		}
		if s.busy || s.gone {
			continue
		}
		if in, ok := s.nextInput(); ok {
			h.command(s, in)
		}
	}
}

// Coalesce queued movement updates within one tick so bursts never build lag,
// while preserving discrete commands and short button pulses for the next tick.
func (s *session) nextInput() (Input, bool) {
	var cur Input
	if s.deferred != nil {
		cur = *s.deferred
		s.deferred = nil
	} else {
		select {
		case cur = <-s.inputs:
		default:
			return Input{}, false
		}
	}
	if !cur.movementOnly() {
		return cur, true
	}
	for {
		select {
		case next := <-s.inputs:
			if !next.movementOnly() || dropsPulse(cur, next) {
				s.deferred = &next
				return cur, true
			}
			cur = next
		default:
			return cur, true
		}
	}
}
