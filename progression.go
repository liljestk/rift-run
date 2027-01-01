//go:build !js

package main

import (
	"errors"
	"log"
)

// Storage retries back off from one second up to maxRetrySeconds.
const maxRetrySeconds = 30

// retryDelay doubles per failed attempt, in ticks.
func retryDelay(attempts int) int {
	return hz * min(maxRetrySeconds, 1<<min(attempts, 5))
}

// At most one operation per connected profile. Workers only use immutable
// requests. The hub applies completions. Tests can drive the hub synchronously.
func (h *hub) submit(s *session, work func() func()) {
	s.busy = true
	finish := func(apply func()) {
		s.busy = false
		apply()
		h.dirty = true
		if s.gone {
			h.remove(s)
		}
	}
	if h.completed == nil {
		finish(work())
		return
	}
	go func() {
		apply := work()
		h.completed <- func() { finish(apply) }
	}()
}

// Keep the terminal result until the transaction commits. The same expedition
// ID is retried even when its socket closes or its original room regenerates.
func (h *hub) settleRun(s *session, p *Pilot) {
	if s.expedition == "" || s.busy || s.retry > 0 {
		return
	}
	if s.pending == nil {
		if p.Status == "secured" {
			p.pilotM4.compactRun = p.pilotM4.compactRun || s.compact
			recordExtract(p)
		}
		if p.Report == nil {
			return
		}
		s.pending = &outcome{Report: *p.Report, Finds: p.Finds, Mission: p.Mission, Moves: p.transfers(),
			MissionID: contracts[p.Mission].ID, Stage: p.Stage, StageDone: p.StageDone, Journal: p.runJournal}
		if p.Status == "secured" {
			p.Status = "saving"
			p.Report = nil
		}
	}
	id, result := s.expedition, *s.pending
	abandon := s.abandon
	h.submit(s, func() func() {
		settle := h.store.settle
		if abandon {
			// The haul failed custody checks and can never commit. Refund the
			// original checkout exactly like crash recovery would.
			settle = func(key, id string, _ outcome) (Profile, RunReport, error) { return h.store.abandon(key, id) }
		}
		next, rep, err := settle(s.key, id, result)
		return func() {
			if err != nil {
				h.settleFailed(s, p, err)
				return
			}
			s.profile = next
			s.expedition = ""
			s.pending = nil
			s.abandon = false
			s.attempts = 0
			p.announce(rep)
			p.Report = &rep
			if p.release != nil {
				*p.release = true
			}
			if rep.Outcome == "extracted" {
				p.Status = "banked"
			} else if p.Status != "spectating" {
				p.Status = "lost"
			}
		}
	})
}

// settleFailed schedules the next attempt. A custody mismatch is permanent,
// so the next attempt refunds the checkout instead of retrying the haul.
func (h *hub) settleFailed(s *session, p *Pilot, err error) {
	if errors.Is(err, errCustody) && !s.abandon {
		log.Print("run failed custody checks, refunding checkout: ", err)
		s.abandon = true
		s.retry = 1
		s.feed.failure = "Run could not be verified. Your loadout was refunded."
		return
	}
	log.Print("saving run, will retry: ", err)
	s.retry = retryDelay(s.attempts)
	s.attempts++
	s.feed.failure = "Save failed. The server will retry automatically."
	if p.Status != "spectating" {
		p.Status = "retrying save"
	}
}
