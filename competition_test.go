//go:build !js

package main

import (
	"encoding/json"
	"slices"
	"testing"
)

func contestRoom(t *testing.T, compact bool) (*Raid, *Pilot, *Pilot) {
	t.Helper()
	r := room(32, compact)
	r.beginContest(postFor(4), "prize")
	a := deploy(Input{}, Profile{})
	b := deploy(Input{Mission: 1}, Profile{})
	a.Point, b.Point = r.contest.Point, r.contest.Point
	r.Players["b"], r.Players["a"] = &b, &a
	return r, &a, &b
}
func TestGuardedCase(t *testing.T) {
	for _, vault := range []bool{false, true} {
		for seed := range uint64(30) {
			r := room(seed, vault)
			r.beginContest(postFor(2), "a")
			r.beginContest(postFor(5), "b")
			c := r.contest
			if c.id != "a" || !r.safeCaseSpot(c.Point) || !slices.ContainsFunc(r.Drones, func(d Drone) bool { return d.zone == "case" }) {
				t.Fatal("missing AI or case", seed, vault, c)
			}
			expected := 45 * hz
			if vault {
				expected = 15 * hz
			}
			if c.Opens != expected {
				t.Fatal("opening time", c)
			}
		}
	}
}
func TestCaseContest(t *testing.T) {
	r, a, b := contestRoom(t, false)
	c := r.contest
	for range bagLimit {
		a.pack(2, nil)
	}
	c.Opens = 2
	r.advanceCase()
	if a.Case || b.Case {
		t.Fatal("early pickup")
	}
	r.advanceCase()
	if !a.Case || b.Case || a.packSize() != bagLimit || r.accepts(c.Posting) {
		t.Fatal("race", c)
	}
	a.release = new(bool)
	r.eliminate(a)
	r.advanceCase()
	if b.Case || c.State != "dropped" {
		t.Fatal("loss leaked before commit")
	}
	*a.release = true
	r.advanceCase()
	if !b.Case || !b.canExtractLoot() {
		t.Fatal("theft", c)
	}
	finishCase(t, r, b, c)
}
func finishCase(t *testing.T, r *Raid, b *Pilot, c *competition) {
	r.Drones = nil
	b.Point = r.Gates[0].Point
	b.input = Input{Use: true}
	for range holdTicks {
		r.step()
	}
	if b.Status != "secured" || c.State != "saving" {
		t.Fatal(b.Status, b.Hold, c)
	}
	recordExtract(b)
	b.announce(*b.Report)
	if b.Report.Claim.ID != c.id || c.State != "paid" {
		t.Fatal("wrong winner")
	}
}
func TestCaseRescue(t *testing.T) {
	r, a, b := contestRoom(t, true)
	c := r.contest
	for _, k := range []int{water, frost, lava, 0} {
		pt := c.Point
		if k > 0 {
			r.change(tile(pt), k, hz)
		} else {
			r.crater(pt, 6)
		}
		r.advanceCase()
		if c.Point == pt || !r.safeCaseSpot(c.Point) || r.contest != c {
			t.Fatal("pad rescue", k, c)
		}
	}
	a.Point = c.Point
	c.Opens = 1
	r.advanceCase()
	r.recordLoss(a, "disconnect")
	r.drop(a)
	b.Point = c.Point
	r.advanceCase()
	if !b.Case {
		t.Fatal("disconnect")
	}
	r.Ticks = 1
	b.Hold = holdTicks
	b.Point = r.Gates[0].Point
	b.input.Use = true
	r.step()
	if c.State != "expired" || b.Report == nil || b.Report.Claim != nil {
		t.Fatal("timeout", c)
	}
}
func TestEventRollover(t *testing.T) {
	now := int64(3600*12 - 1)
	h := hub{clock: func() int64 { return now }, pool: newRooms(3), store: testLedger(t), clients: map[string]*session{}}
	for _, id := range []string{"a", "b", "c"} {
		h.add(&session{key: id})
	}
	h.publish()
	a, b, late := h.clients["1"], h.clients["2"], h.clients["3"]
	first := news(now)
	h.command(a, Input{Join: true, Posting: first.Current.ID})
	r := h.roomFor(a)
	r.contest.Opens = 1
	r.Players[a.id].Point = r.contest.Point
	r.advanceCase()
	h.command(b, Input{Join: true, Posting: first.Current.ID})
	if h.roomFor(b) == r || h.roomFor(b).contest.id == r.contest.id {
		t.Fatal("late entry")
	}
	now++
	h.tick()
	if late.feed.post != first.Next.ID || news(now).Current != first.Next || r.contest.Posting != first.Current.ID || r.contest.Carrier != a.id {
		t.Fatal("rollover", late.feed.post, r.contest)
	}
	h.command(late, Input{Join: true, Posting: first.Current.ID})
	if late.expedition != "" || late.feed.failure == "" {
		t.Fatal("stale posting accepted")
	}
	h.command(late, Input{Join: true, Posting: first.Next.ID})
	if h.roomFor(late) == h.roomFor(b) || h.roomFor(late).contest.Reward != first.Next.Reward {
		t.Fatal("crossed hours")
	}
}

func prizeOutcome(post posting) outcome {
	return outcome{Report: RunReport{Outcome: "extracted", Amber: 200, Cores: 50, Weapons: []int{2}, Claim: &claim{"room", post.ID, post.Reward}}}
}

func TestPrizeRecovery(t *testing.T) {
	dir := t.TempDir()
	l, err := openLedger(dir)
	if err != nil {
		t.Fatal(err)
	}
	_, err = l.begin("a", "run", Profile{}, reservation{})
	result := prizeOutcome(postFor(0))
	raw, _ := json.Marshal(result)
	if err != nil || l.stage("a", "run", result, raw) != nil {
		t.Fatal("stage", err)
	}
	_, err = l.db.Exec("CREATE TRIGGER withhold BEFORE UPDATE ON profiles BEGIN SELECT RAISE(FAIL,'disk'); END")
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err = l.finish("a", "run"); err == nil {
		t.Fatal("expected rollback")
	}
	if _, err = l.db.Exec("DROP TRIGGER withhold"); err != nil {
		t.Fatal(err)
	}
	l.db.Close()
	l, err = openLedger(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer l.db.Close()
	verifyPrizeReplay(t, l, result)
}
func verifyPrizeReplay(t *testing.T, l *ledger, result outcome) {
	p, rep, err := l.resume("a")
	if err != nil || rep == nil || rep.Claim == nil || p.Stash[68] != 1 || p.Bank != 0 || p.Career.Cores != 0 || p.Stash[2] != 0 {
		t.Fatal("recovered reward", err, rep)
	}
	p, _, err = l.settle("a", "run", result)
	if err != nil || p.Stash[68] != 1 {
		t.Fatal("replay", err)
	}
	if _, err = l.begin("b", "other", Profile{}, reservation{}); err != nil {
		t.Fatal(err)
	}
	other, lost, err := l.settle("b", "other", result)
	if err != nil || lost.Claim != nil || other.Stash[68] > 0 {
		t.Fatal("duplicate payout", err)
	}
	verifyLockedPrize(t, p)
}

func verifyLockedPrize(t *testing.T, p Profile) {
	t.Helper()
	gear := reservation{Real: true, Gear: 68}
	if _, err := p.checkout(gear); err == nil {
		t.Fatal("premature use")
	}
	p.Career.RealXP = workshop.Thresholds[remapRank(6)-1]
	p.Career.Stations[stationResearch] = 2
	if _, err := p.checkout(gear); err == nil {
		t.Fatal("unresearched laser")
	}
	p.Career.Cores = 3
	if !p.craft(Input{Work: "research", Target: "w68", Request: "research"}) {
		t.Fatal("research")
	}
	next, err := p.checkout(gear)
	if err != nil || next.Stash[68] != 0 || next.Career.Cores != 0 {
		t.Fatal("owned copy", err)
	}
}

func TestPracticeCaseCannotPay(t *testing.T) {
	h := newP2PHub(45)
	if err := h.addPeer("one", "Guest"); err != nil {
		t.Fatal(err)
	}
	s := h.peers["one"]
	h.deployPeer(s, Input{Posting: postFor(3).ID, Join: true})
	r := h.roomFor(s)
	p := r.Players[s.id]
	p.Point = r.contest.Point
	r.contest.Opens = 1
	r.advanceCase()
	p.Status = "secured"
	r.reserveCase(p)
	h.publish()
	if p.Report == nil || p.Report.Claim != nil || r.contest.State != "paid" || s.profile.Bank != 0 {
		t.Fatal("offline payout")
	}
}
func TestServerPrizes(t *testing.T) {
	for i, v := range rotationPrizes {
		h := hub{clock: func() int64 { return int64(i) * 3600 }, pool: newRooms(3), store: testLedger(t), clients: map[string]*session{}}
		s := &session{key: "one"}
		h.add(s)
		h.command(s, Input{Join: true})
		if s.expedition != "" {
			t.Fatal("missing hour accepted")
		}
		h.publish()
		h.command(s, Input{Join: true, Posting: s.feed.post})
		r := h.roomFor(s)
		p := r.Players[s.id]
		if r.contest.Reward != v {
			t.Fatal("server changed posting")
		}
		p.Point = r.contest.Point
		r.contest.Opens = 1
		r.advanceCase()
		p.Point = r.Gates[0].Point
		p.input = Input{Use: true}
		r.Drones = nil
		for range holdTicks {
			h.tick()
		}
		h.publish()
		if p.Status != "banked" || p.Report.Claim == nil || p.Report.Claim.Reward != v || r.contest.State != "paid" {
			t.Fatal("unsettled", i, p.Status)
		}
		verifyBalance(t, s.profile, v)
	}
}
func verifyBalance(t *testing.T, p Profile, v prize) {
	t.Helper()
	var n int
	switch v.Kind {
	case "weapon":
		n = p.Stash[v.Item]
	case "armor":
		n = p.Locker[v.Item-1]
	case "amber":
		n = p.Bank
	case "alloy":
		n = p.Career.MatBank[matIndex("abyssal_alloy")]
	}
	if n != v.Amount {
		t.Fatal("wrong prize amount", v, n)
	}
}
