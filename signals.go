// Informal alliance quick signals: 4 kinds, 3s lifetime, 2s per-pilot cooldown, 160-tile visibility.
package main

import "slices"

const (
	signalFriendly     = 1
	signalDanger       = 2
	signalHelp         = 3
	signalExtract      = 4
	signalDuration     = 3 * hz
	signalCooldown     = 2 * hz
	signalVisibleRange = 160.0
)

func init() {
	hookStepSignals = stepSignals
	hookVisibleSignals = visibleSignals
}

func stepSignals(r *Raid) {
	for i := len(r.signals) - 1; i >= 0; i-- {
		r.signals[i].Ticks--
		if r.signals[i].Ticks <= 0 {
			r.signals = slices.Delete(r.signals, i, i+1)
		}
	}
	for _, id := range r.liveIDs() {
		p := r.Players[id]
		if p.signalCool > 0 {
			p.signalCool--
		}
		kind := p.input.Signal
		p.input.Signal = 0
		if kind < signalFriendly || kind > maxSignalKind || p.signalCool > 0 {
			continue
		}
		r.emitSignal(SignalPing{
			ID:    id,
			Name:  p.Name,
			Kind:  kind,
			Point: p.Point,
			Ticks: signalDuration,
		})
		p.signalCool = signalCooldown
	}
}

func (r *Raid) emitSignal(ping SignalPing) {
	for i := range r.signals {
		if r.signals[i].ID == ping.ID {
			r.signals[i] = ping
			return
		}
	}
	r.signals = append(r.signals, ping)
}

func visibleSignals(r *Raid, focus Point) []SignalPing {
	return visibleSignalsFor(r, "", focus)
}

func visibleSignalsFor(r *Raid, viewerID string, focus Point) []SignalPing {
	if len(r.signals) == 0 {
		return nil
	}
	var out []SignalPing
	for _, s := range r.signals {
		if s.Ticks <= 0 {
			continue
		}
		pact := viewerID != "" && hookInSamePact(r, viewerID, s.ID)
		if pact || s.distance(focus) <= signalVisibleRange {
			s.Pact = pact
			out = append(out, s)
		}
	}
	return out
}
