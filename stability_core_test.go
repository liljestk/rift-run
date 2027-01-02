//go:build !js

package main

import (
	"encoding/json"
	"math"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
)

func TestStaleOwnerNoGhostCredit(t *testing.T) {
	r := auditLab(140, 100)
	for x := 5; x < 130; x++ {
		r.Rows[60][x] = '#'
	}
	p := deploy(Input{Mission: siteContract(t, "bounty")}, Profile{})
	p.Point = Point{20, 58}
	r.Players["p"] = &p
	elite := spawnDrone(Point{45, 58}, "walker")
	elite.Elite = "Frostjaw"
	elite.HP = 5
	elite.Burn = hz
	elite.burnSource = &p
	r.Drones = []Drone{elite}
	// Pilot disconnects/dies before burn finishes the Elite.
	r.drop(&p)
	delete(r.Players, "p")
	r.tick = 15
	r.tickEnemyHazard(0)
	if len(r.Drones) != 0 || p.credits.elite || p.Kills != 0 {
		t.Fatalf("stale owner received ghost credit: drones=%d elite=%v kills=%d",
			len(r.Drones), p.credits.elite, p.Kills)
	}
}

func TestSpecialistWeaponsEffective(t *testing.T) {
	// Disco Inferno (family 15, prism) clears 2 walkers cleanly after tight straight split fix.
	prism := legacy + 15*patterns*perks + 0*perks + 1
	if ttk := simFamily(prism, false); ttk >= 140 {
		t.Fatalf("Disco Inferno too weak against 2 walkers: ttk=%d", ttk)
	}
	// Bath Bomb (family 12, bubble) excels from below against hovering aerial striker.
	bubble := legacy + 12*patterns*perks + 0*perks + 1
	r := auditLab(140, 100)
	for x := 5; x < 130; x++ {
		r.Rows[60][x] = '#'
	}
	p := deploy(Input{}, Profile{})
	p.Point = Point{30, 58.5}
	p.Grounded = true
	p.pack(bubble, nil)
	r.Players["p"] = &p
	r.Drones = []Drone{spawnDrone(Point{48, 42}, "striker")}
	for tick := range 10 * hz {
		_ = tick
		if len(r.Drones) == 0 {
			break
		}
		p.input = Input{Fire: true, Aim: Point{r.Drones[0].X, r.Drones[0].Y + 9}}
		r.step()
	}
	if len(r.Drones) != 0 {
		t.Fatalf("Bath Bomb failed against overhead aerial target: hp=%d", r.Drones[0].HP)
	}
}

func TestMultiTierWorldStabilitySweep(t *testing.T) {
	for _, tier := range []int{foothills, mines, depths} {
		for seed := range uint64(8) {
			w := buildRegion(seed, roomKey{true, false, tier, "", 0}, 4)
			for _, d := range w.Drones {
				if d.zone != "approach" && w.quietRoad(d.Point) {
					t.Fatalf("tier %d seed %d placed %s on quiet road %v", tier, seed, d.Kind, d.Point)
				}
				if tier == mines && !d.Neutral && w.wet(d.Point) {
					t.Fatalf("mines seed %d placed submerged guard %s at %v", seed, d.Kind, d.Point)
				}
			}
		}
	}
	// Vault Run at all three Real tiers generates valid spawns, dry exits and guards.
	for _, tier := range []int{foothills, mines, depths} {
		w := buildRegion(17, roomKey{true, true, tier, "", 0}, 4)
		if len(w.Gates) != 2 || len(w.Drones) == 0 {
			t.Fatalf("invalid Real Vault Run at tier %d: gates=%d drones=%d", tier, len(w.Gates), len(w.Drones))
		}
	}
}

func TestFreshCareerContinuityLoop(t *testing.T) {
	l := fundedLedger(t, Profile{})
	h := hub{store: l, pool: newRooms(19), clients: map[string]*session{}}
	s := &session{key: "rookie"}
	h.add(s)
	// Run 1: Foothills Redline -> grab starter scrap + Core -> extract cleanly.
	h.command(s, Input{Join: true, Real: true, Mission: 2})
	r := h.roomFor(s)
	p := r.Players[s.id]
	p.input = Input{Right: true, Boost: true, Assist: true}
	for range 32 * hz {
		if p.Status != "live" {
			break
		}
		if p.Cores > 0 {
			p.input = Input{Left: true, Boost: true, Use: true}
		}
		h.tick()
	}
	if p.Status != "banked" || s.profile.Career.Cores < 1 || s.profile.Career.Scrap < 1 || s.profile.Bank < 9 {
		t.Fatalf("career run 1 failed: status=%s profile=%+v", p.Status, s.profile)
	}
	// Workshop: research Grade 1 armor and craft a Vest.
	h.command(s, order("research", "a6", "r1"))
	h.command(s, order("build", "a6", "b1"))
	if s.profile.Locker[5] != 1 {
		t.Fatalf("failed to craft first vest: locker=%v bank=%d", s.profile.Locker[:8], s.profile.Bank)
	}
	runCareerVestRun(t, &h, s)
}

func runCareerVestRun(t *testing.T, h *hub, s *session) {
	t.Helper()
	// Run 2: Deploy wearing Vest, take partial chip damage, extract and confirm Vest repaired & retained.
	h.command(s, Input{Join: true, Real: true, Mission: 0, Armor: outfit{0, 6, 0}})
	p2 := h.roomFor(s).Players[s.id]
	p2.markHit("walker trooper", "", 0)
	p2.hurt(10) // Vest mitigates 10 -> 7 dmg, leaving 7/14 intact.
	if p2.Plates[1] != 7 || p2.HP != baseHP {
		t.Fatalf("unexpected vest mitigation: plates=%v hp=%d", p2.Plates, p2.HP)
	}
	p2.input = Input{Right: true, Boost: true, Assist: true, Use: true}
	for range 15 * hz {
		if p2.Status != "live" {
			break
		}
		h.tick()
	}
	if p2.Status != "banked" || s.profile.Locker[5] != 1 || s.profile.Runs < 2 {
		t.Fatalf("career run 2 failed to return repaired vest: status=%s locker=%d runs=%d",
			p2.Status, s.profile.Locker[5], s.profile.Runs)
	}
}

func TestTwentyPilotChaosBounds(t *testing.T) {
	h := hub{store: testLedger(t), pool: newRooms(77), clients: map[string]*session{}}
	post := news(h.currentTime()).Current.ID
	for i := range capacity {
		id := strconv.Itoa(i)
		s := &session{id: id, key: id}
		h.clients[id] = s
		h.pool.lobby.Players[id] = &Pilot{Status: "ready"}
		h.command(s, Input{Join: true, Suit: i % 2, Gear: legacy + (i%16)*patterns*perks + (i%5)*perks + (i % 4), Posting: post})
	}
	for tick := range 120 {
		for _, r := range h.pool.active {
			if tick == 40 {
				r.weather.Condition = "seismic"
				r.weather.next = r.Ticks
			}
			for _, p := range r.Players {
				if p.Status != "live" {
					continue
				}
				p.input = Input{Right: tick%40 < 20, Left: tick%40 >= 20, Boost: true,
					Fire: true, Element: (tick / 30) % 5, Dash: tick%35 == 0,
					Aim: Point{p.X + 25, p.Y + float64(tick%11-5)}}
			}
		}
		h.tick()
		checkChaosInvariants(t, h.pool.active)
	}
}

func checkChaosInvariants(t *testing.T, rooms []*Raid) {
	t.Helper()
	for _, r := range rooms {
		if len(r.shots) > shotLimit || len(r.blasts) > flashLimit || len(r.rubble) > chunkLimit ||
			len(r.gore) > goreLimit || (r.matterField != nil && len(r.volume) > maxVolume) {
			t.Fatalf("queue exceeded bound: shots=%d blasts=%d rubble=%d gore=%d",
				len(r.shots), len(r.blasts), len(r.rubble), len(r.gore))
		}
		for _, p := range r.Players {
			if math.IsNaN(p.X) || math.IsNaN(p.Y) || math.IsInf(p.X, 0) || math.IsInf(p.Y, 0) {
				t.Fatalf("non-finite pilot position: %+v", p.Point)
			}
		}
	}
}

type blockingBeginStore struct {
	*ledger
	started chan struct{}
	release chan struct{}
}

func (b blockingBeginStore) begin(key, id string, expected Profile, items reservation) (Profile, error) {
	close(b.started)
	<-b.release
	return b.ledger.begin(key, id, expected, items)
}

func TestDisconnectDuringDeployRefundsLoadout(t *testing.T) {
	l := testLedger(t)
	var start Profile
	start.Career.RealXP = 400
	for i := range start.Career.Research {
		start.Career.Research[i] = true
	}
	start.Stash[6] = 1
	start.Locker[5] = 1
	start.Career.Hooks = 1
	if err := l.create("pilot", start); err != nil {
		t.Fatal(err)
	}
	wrap := blockingBeginStore{ledger: l, started: make(chan struct{}), release: make(chan struct{})}
	h := hub{store: wrap, completed: make(chan func(), 4), pool: newRooms(23), clients: map[string]*session{}}
	s := &session{id: "1", key: "pilot", profile: start}
	h.clients["1"] = s
	h.pool.lobby.Players["1"] = &Pilot{Status: "ready"}
	h.command(s, Input{Join: true, Real: true, Gear: 6, Armor: outfit{0, 6, 0}, Grapple: true})
	<-wrap.started
	h.remove(s) // Disconnect before checkout completes.
	close(wrap.release)
	for range 2 {
		(<-h.completed)()
	}
	if len(h.clients) != 0 || len(h.pool.active) != 0 {
		t.Fatalf("disconnected session leaked: clients=%d rooms=%d", len(h.clients), len(h.pool.active))
	}
	got, err := l.load("pilot")
	if err != nil || got.Stash[6] != 1 || got.Locker[5] != 1 || got.Career.Hooks != 1 {
		t.Fatalf("checkout was not refunded on pre-join disconnect: err=%v stash=%d locker=%d hooks=%d",
			err, got.Stash[6], got.Locker[5], got.Career.Hooks)
	}
	var active int
	if err := l.db.QueryRow("SELECT count(*) FROM expeditions WHERE receipt IS NULL").Scan(&active); err != nil || active != 0 {
		t.Fatalf("expedition left open after pre-join disconnect: active=%d err=%v", active, err)
	}
}

func TestCreateProfileClaimsUnboundStarterAndNormalizesSwitch(t *testing.T) {
	l := testLedger(t)
	starter, err := newProfileKey()
	if err != nil {
		t.Fatal(err)
	}
	if err := l.create(starter, Profile{Bank: 42}); err != nil {
		t.Fatal(err)
	}
	createReq := httptest.NewRequest(http.MethodPost, "/profiles", strings.NewReader(`{"Name":"Alt"}`))
	createReq.Header.Set("Content-Type", "application/json")
	createReq.RemoteAddr = "192.168.1.10:5000"
	createReq.AddCookie(&http.Cookie{Name: pilotCookie, Value: starter})
	createRes := httptest.NewRecorder()
	l.handleProfile(createRes, createReq)
	if createRes.Code != http.StatusCreated || len(createRes.Result().Cookies()) != 1 {
		t.Fatalf("create failed: code=%d", createRes.Code)
	}
	alt := createRes.Result().Cookies()[0].Value
	listReq := httptest.NewRequest(http.MethodGet, "/profiles", nil)
	listReq.RemoteAddr = "192.168.1.10:5001"
	listReq.AddCookie(&http.Cookie{Name: pilotCookie, Value: alt})
	listRes := httptest.NewRecorder()
	l.handleProfile(listRes, listReq)
	var list []ProfileSummary
	if err := json.Unmarshal(listRes.Body.Bytes(), &list); err != nil || len(list) != 2 {
		t.Fatalf("starter profile lost after creating alt: list=%+v err=%v", list, err)
	}
	swReq := httptest.NewRequest(http.MethodPost, "/profiles", strings.NewReader(`{"ID":"`+strings.ToUpper(starter)+`"}`))
	swReq.Header.Set("Content-Type", "application/json")
	swReq.RemoteAddr = "192.168.1.10:5002"
	swRes := httptest.NewRecorder()
	l.handleProfile(swRes, swReq)
	if swRes.Code != http.StatusNoContent || swRes.Result().Cookies()[0].Value != starter {
		t.Fatalf("switch back to starter failed: code=%d cookies=%+v", swRes.Code, swRes.Result().Cookies())
	}
}
