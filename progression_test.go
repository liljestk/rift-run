package main

import (
	"errors"
	"testing"
	"time"
)

type faultStore struct {
	repository
	failed bool
}

func (f *faultStore) settle(key, id string, result outcome) (Profile, RunReport, error) {
	if f.failed {
		return Profile{}, RunReport{}, errors.New("test disk unavailable")
	}
	return f.repository.settle(key, id, result)
}

func TestPendingDisconnect(t *testing.T) {
	l := testLedger(t)
	f := &faultStore{l, true}
	s := &session{id: "1", key: "one"}
	h := hub{pool: newRooms(3), store: f, clients: map[string]*session{s.id: s}}
	h.pool.lobby.Players[s.id] = &Pilot{Status: "ready"}
	h.command(s, Input{Join: true, Real: true})
	p := h.roomFor(s).Players[s.id]
	p.Cargo = 9
	p.Status = "secured"
	h.publish()
	if p.Status != "retrying save" || p.Report != nil || s.profile.Bank != 0 {
		t.Fatal("uncommitted payout")
	}
	h.command(s, Input{Join: true, Posting: news(h.currentTime()).Current.ID})
	if h.roomFor(s).Players[s.id] != p {
		t.Fatal("deployed with unresolved receipt")
	}
	h.remove(s)
	f.failed = false
	for range hz + 2 {
		h.tick()
	}
	saved, err := l.load(s.key)
	if err != nil || saved.Bank != 9 || saved.Runs != 1 || len(h.clients) != 0 {
		t.Fatal("detached payout", err)
	}
}

func TestLossTransfer(t *testing.T) {
	stock := qualified(Profile{})
	stock.Stash[2] = 1
	stock.Locker[0] = 1
	l := fundedLedger(t, stock)
	f := &faultStore{l, true}
	h := hub{pool: newRooms(3), store: f, clients: make(map[string]*session)}
	a, b := &session{key: "test"}, &session{key: "rival"}
	h.add(a)
	h.add(b)
	h.command(a, Input{Join: true, Real: true, Gear: 2, Armor: outfit{1}, SectorID: "outer_ridge"})
	h.command(b, Input{Join: true, Real: true, SectorID: "outer_ridge"})
	r := h.roomFor(a)
	r.Caches = nil
	rival := r.Players[b.id]
	rival.Point = r.Players[a.id].Point
	h.remove(a)
	r.pickup(rival)
	if len(rival.Bag) != 0 || rival.Armor[0] != 0 {
		t.Fatal("took refundable equipment")
	}
	f.failed = false
	a.retry = 0
	h.publish()
	r.pickup(rival)
	r.pickup(rival)
	rival.Status = "secured"
	h.publish()
	if a.profile.Locker[0] != 0 || a.profile.Stash[2] != 0 || b.profile.Stash[2] != 1 || b.profile.Locker[0] != 1 {
		t.Fatal("incorrect transfer")
	}
	if err := l.transact(recoverActive); err != nil {
		t.Fatal(err)
	}
	saved, err := l.load(a.key)
	if err != nil || saved != a.profile {
		t.Fatal("refunded settled items", err)
	}
}

func TestAsyncSettlement(t *testing.T) {
	l := testLedger(t)
	h := hub{pool: newRooms(3), store: l, clients: make(map[string]*session)}
	s := &session{key: "one"}
	h.add(s)
	duplicate := &session{key: s.key, updates: make(chan []byte)}
	h.add(duplicate)
	if _, ok := <-duplicate.updates; ok {
		t.Fatal("duplicate profile allowed")
	}
	h.command(s, Input{Join: true, Posting: news(h.currentTime()).Current.ID})
	p := h.roomFor(s).Players[s.id]
	h.completed = make(chan func(), capacity)
	p.Status = "secured"
	h.publish()
	if p.Status != "saving" || p.Report != nil {
		t.Fatal("premature receipt")
	}
	select {
	case done := <-h.completed:
		done()
	case <-time.After(5 * time.Second):
		t.Fatal("settlement stalled")
	}
	if p.Status != "banked" || s.profile.XP != 1 {
		t.Fatal("missing async award")
	}
}

func TestSlowSocketGetsLastUpdate(t *testing.T) {
	s := session{updates: make(chan []byte, 3)}
	s.deliver([]wireMessage{{Type: "raid"}})
	s.deliver([]wireMessage{{Type: "raid"}})
	s.deliver([]wireMessage{{Type: "receipt"}, {Type: "lobby"}})
	if s.stalled || len(s.updates) != 3 {
		t.Fatal("dropped reliable messages")
	}
	s.deliver([]wireMessage{{Type: "profile"}})
	if !s.stalled {
		t.Fatal("unbounded queue")
	}
}

type custodyFault struct{ repository }

func (custodyFault) settle(string, string, outcome) (Profile, RunReport, error) {
	return Profile{}, RunReport{}, errCustody
}

// A haul that fails custody can never commit, so the hub refunds the checkout
// and frees the disconnected session instead of retrying forever.
func TestCustodyFailureRefunds(t *testing.T) {
	stock := qualified(Profile{})
	stock.Stash[2] = 1
	l := fundedLedger(t, stock)
	s := &session{id: "1", key: "test"}
	h := hub{pool: newRooms(3), store: custodyFault{l}, clients: map[string]*session{s.id: s}}
	h.pool.lobby.Players[s.id] = &Pilot{Status: "ready"}
	s.profile = stock
	h.command(s, Input{Join: true, Real: true, Gear: 2})
	p := h.roomFor(s).Players[s.id]
	p.Status = "secured"
	h.publish()
	h.remove(s)
	for range 3 {
		h.tick()
	}
	saved, err := l.load(s.key)
	if err != nil || saved.Stash[2] != 1 || len(h.clients) != 0 {
		t.Fatal("custody failure kept the session or lost the checkout", err, saved.Stash[2], len(h.clients))
	}
}

func TestRetryBackoff(t *testing.T) {
	if retryDelay(0) != hz || retryDelay(1) != 2*hz || retryDelay(10) != maxRetrySeconds*hz {
		t.Fatal("unexpected backoff", retryDelay(0), retryDelay(1), retryDelay(10))
	}
}
