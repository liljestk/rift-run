// Exercise simulated contacts and persistence without browser timing.
package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func rig() *Raid {
	r := &Raid{World: World{W: 80, H: 80, anchors: map[cell]bool{{40, 60}: true}}}
	for range r.H {
		r.Rows = append(r.Rows, bytes.Repeat([]byte("."), r.W))
	}
	for y := 60; y < 70; y++ {
		for x := 10; x < 70; x++ {
			r.Rows[y][x] = '#'
		}
	}
	return r
}
func TestSeverAndImpact(t *testing.T) {
	r := rig()
	for y := 10; y <= 14; y++ {
		for x := 34; x <= 44; x++ {
			r.Rows[y][x] = '#'
		}
	}
	for y := 15; y < 60; y++ {
		r.Rows[y][39] = '#'
	}
	r.dig(Point{39, 20})
	if r.solid(38, 11) || !r.solid(39, 35) || len(r.rubble) == 0 {
		t.Fatal("detachment")
	}
	for range 55 {
		r.debris()
	}
	if bytes.Count(r.Rows[60], []byte("#")) >= 60 {
		t.Fatal("lower island undamaged")
	}
}
func TestStructures(t *testing.T) {
	r := rig()
	r.build(40, 60, false)
	for i := 25; i <= 55; i++ {
		r.Rows[60][i] = 'b'
	}
	r.pines = map[int][]Pine{14: {{Point{14.5, 60}, 9}}}
	r.crater(Point{40, 48}, 3)
	if len(r.Sites) != 1 {
		t.Fatal("small hit")
	}
	r.crater(Point{45, 48}, 6)
	if len(r.Sites) > 0 || r.solid(30, 48) || len(r.rubble) == 0 {
		t.Fatal("shelter survived")
	}
	hit := Point{14.5, 53}
	if !r.trunk(hit) {
		t.Fatal("missing tree")
	}
	r.crater(hit, 5)
	if r.trunk(hit) || r.rubble[len(r.rubble)-1].Kind != "wood" {
		t.Fatal("tree intact")
	}
}
func TestLootMotion(t *testing.T) {
	r := rig()
	r.Ore = []Point{{35, 40}}
	r.Cores = []Point{{38, 40}}
	r.Caches = []Cache{{Point: Point{42, 40}}}
	for range 80 {
		r.loose()
	}
	for _, p := range []Point{r.Ore[0], r.Cores[0], r.Caches[0].Point} {
		if p.Y < 58 || p.Y >= 60 {
			t.Fatal("incorrect resting height", p)
		}
	}
	before := r.Caches[0].Y
	r.crater(Point{38, 56}, 3)
	r.loose()
	if r.Caches[0].X <= 42 || r.Caches[0].Y >= before {
		t.Fatal("no impulse", r.Caches)
	}
}
func TestArmorLifecycle(t *testing.T) {
	l := fundedLedger(t, qualified(Profile{Bank: workshop.Supply[plateKey(1)]}))
	stock, err := l.shop("test", Input{BuyArmor: 1})
	if err != nil || stock.Bank != 0 {
		t.Fatal(stock.Bank, err)
	}
	pilot := deploy(Input{Armor: outfit{1, 1, 1000}}, stock)
	if pilot.Plates != (outfit{12, 0, 0}) {
		t.Fatal(pilot.Plates)
	}
	empty, err := l.begin("test", "run", stock, reservation{Real: true, Armor: pilot.Armor})
	if err != nil || empty.Locker[0] != 0 {
		t.Fatal(err)
	}
	r := rig()
	r.track(&pilot, "run")
	pilot.Point = Point{40, 42}
	r.Players = map[string]*Pilot{"1": &pilot}
	r.fragment(Point{40, 36}, Point{}, "rock", 1)
	for range 20 {
		r.debris()
	}
	if pilot.HP != 100 || pilot.Plates[0] >= 12 || pilot.Plates[0] == 0 {
		t.Fatal(pilot.HP, pilot.Plates)
	}
	commitDrop(t, l, r, &pilot, "test", "run")
	other := deploy(Input{}, empty)
	beginEmpty(t, l, "other", "receive")
	r.track(&other, "receive")
	other.Point = pilot.Point
	r.pickup(&other)
	recordExtract(&other)
	restored, _, err := l.settle("other", "receive", outcome{Report: *other.Report, Moves: other.transfers()})
	if err != nil || restored.Locker[0] != 1 || len(r.Caches) != 0 {
		t.Fatal("armor recovery", err)
	}
	other.hurt(other.Plates[0] + 7)
	if other.HP != 93 || other.Armor[0] != 0 {
		t.Fatal("overflow")
	}
}
func TestShatterAndDroneCrush(t *testing.T) {
	r := rig()
	r.Drones = []Drone{spawnDrone(Point{25, 50}, "scout")}
	r.fragment(Point{25, 38}, Point{0, .5}, "slab", 2.2)
	for range 16 {
		r.debris()
	}
	if len(r.Drones) != 0 {
		t.Fatal("drone survived falling slab")
	}
	r.rubble = nil
	r.fragment(Point{40, 42}, Point{0, .8}, "slab", 2.4)
	shattered := false
	for range 30 {
		r.debris()
		if len(r.rubble) >= 2 && r.rubble[0].Size < 2 {
			shattered = true
			break
		}
	}
	if !shattered {
		t.Fatal("heavy slab did not shatter on impact")
	}
}
func TestBuriedCacheAndSmartNPCs(t *testing.T) {
	r := rig()
	r.Caches = []Cache{{Point: Point{40.5, 62.5}, Gear: 2, Amber: 1}}
	p := deploy(Input{}, Profile{})
	p.Point = Point{40.5, 59.5}
	r.pickup(&p)
	if len(r.Caches) != 1 {
		t.Fatal("buried cache picked up through solid rock")
	}
	r.crater(Point{40.5, 62.5}, 3)
	r.pickup(&p)
	if len(r.Caches) != 0 || p.Finds != 1 {
		t.Fatal("exposed cache not collected")
	}
	p.Cores = 1
	r.Players = map[string]*Pilot{"1": &p}
	r.Drones = []Drone{spawnDrone(Point{26, 56}, "striker")}
	locked := false
	for range 45 {
		r.Ticks++
		r.hunt()
		if r.Drones[0].Lock != nil {
			locked = true
		}
	}
	if !locked {
		t.Fatal("striker did not telegraph lock-on")
	}
}
func TestProfileCreateAndSwitchByIP(t *testing.T) {
	l := testLedger(t)
	req := httptest.NewRequest(http.MethodPost, "/profiles", strings.NewReader(`{"Name":"Alpha"}`))
	req.Header.Set("Content-Type", "application/json")
	req.RemoteAddr = "192.168.1.10:5000"
	res := httptest.NewRecorder()
	l.handleProfile(res, req)
	if res.Code != http.StatusCreated || len(res.Result().Cookies()) != 1 {
		t.Fatal(res.Code)
	}
	id := res.Result().Cookies()[0].Value
	listReq := httptest.NewRequest(http.MethodGet, "/profiles", nil)
	listReq.RemoteAddr = "192.168.1.10:5001"
	listRes := httptest.NewRecorder()
	l.handleProfile(listRes, listReq)
	var list []ProfileSummary
	if err := json.Unmarshal(listRes.Body.Bytes(), &list); err != nil || len(list) != 1 || list[0].Name != "Alpha" {
		t.Fatal(list, err)
	}
	bad := httptest.NewRequest(http.MethodPost, "/profiles", strings.NewReader(`{"ID":"`+id+`"}`))
	bad.Header.Set("Content-Type", "application/json")
	bad.RemoteAddr = "192.168.1.99:5002"
	badRes := httptest.NewRecorder()
	l.handleProfile(badRes, bad)
	if badRes.Code != http.StatusForbidden {
		t.Fatal("other IP switched profile", badRes.Code)
	}
	// A cross-site form cannot send application/json without a CORS preflight.
	form := httptest.NewRequest(http.MethodPost, "/profiles", strings.NewReader(`{"Name":"Mallory"}`))
	form.Header.Set("Content-Type", "text/plain")
	form.RemoteAddr = "192.168.1.10:5003"
	formRes := httptest.NewRecorder()
	l.handleProfile(formRes, form)
	if formRes.Code != http.StatusUnsupportedMediaType || len(formRes.Result().Cookies()) != 0 {
		t.Fatal("text/plain post created a profile", formRes.Code)
	}
}

func fundedLedger(t *testing.T, p Profile) *ledger {
	t.Helper()
	l := testLedger(t)
	if err := l.create("test", p); err != nil {
		t.Fatal(err)
	}
	return l
}
