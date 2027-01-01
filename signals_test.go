// Tests for Quick Alliance Signals: kinds 1..4, 3s duration, 2s cooldown and 160-tile visibility.
package main

import "testing"

func TestSignalsLifecycleAndCooldown(t *testing.T) {
	r := newRaid(3)
	r.Drones = nil
	p := &Pilot{Name: "Vanguard", Point: Point{120, 210}, Status: "live", HP: 100}
	r.Players["p1"] = p

	p.input.Signal = 5
	hookStepSignals(r)
	if len(r.signals) != 0 {
		t.Fatalf("invalid signal 5 should be ignored: %+v", r.signals)
	}
	p.input.Signal = signalFriendly
	hookStepSignals(r)
	if len(r.signals) != 1 || r.signals[0].Kind != signalFriendly || r.signals[0].Ticks != 3*hz || p.signalCool != 2*hz {
		t.Fatalf("unexpected initial signal state: sig=%+v cool=%d", r.signals, p.signalCool)
	}
	// Spam during 2s cooldown is ignored.
	p.input.Signal = signalDanger
	hookStepSignals(r)
	if len(r.signals) != 1 || r.signals[0].Kind != signalFriendly {
		t.Fatalf("signal during cooldown should be blocked: %+v", r.signals)
	}
	for range 2*hz - 1 {
		hookStepSignals(r)
	}
	p.input.Signal = signalDanger
	hookStepSignals(r)
	if len(r.signals) != 1 || r.signals[0].Kind != signalDanger || r.signals[0].Ticks != 3*hz {
		t.Fatalf("expected Danger signal after cooldown: %+v", r.signals)
	}
}

func TestSignalsExpiryAndVisibilityRange(t *testing.T) {
	r := newRaid(4)
	r.Drones = nil
	sender := &Pilot{Name: "Scout", Point: Point{200, 210}, Status: "live", HP: 100}
	near := &Pilot{Name: "Near", Point: Point{350, 210}, Status: "live", HP: 100}
	far := &Pilot{Name: "Far", Point: Point{370, 210}, Status: "live", HP: 100}
	r.Players["s"], r.Players["n"], r.Players["f"] = sender, near, far

	for kind := 1; kind <= maxSignalKind; kind++ {
		sender.signalCool = 0
		sender.input.Signal = kind
		hookStepSignals(r)
		visNear := r.snapshot("n").Signals
		visFar := r.snapshot("f").Signals
		if len(visNear) != 1 || visNear[0].Kind != kind || len(visFar) != 0 {
			t.Fatalf("kind %d visibility mismatch: near=%+v far=%+v", kind, visNear, visFar)
		}
	}
	for range 3 * hz {
		hookStepSignals(r)
	}
	if len(r.signals) != 0 {
		t.Fatalf("signal did not expire after 3s: %+v", r.signals)
	}
}
