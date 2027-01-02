// Project only the local terrain and nearby objects into each pilot's feed.
package main

import "math"

const (
	viewWidth  = 172
	viewHeight = 98
	// viewMargin keeps objects just outside the crop so they slide in smoothly.
	viewMargin = 4
	// Pilots and sites within these radii (tiles) of the focus are sent.
	siteVisibleRadius  = 155
	pilotVisibleRadius = 190
)

type frame struct {
	Return    *returnQuote   `json:",omitempty"`
	Case      *caseView      `json:",omitempty"`
	SectorID  string         `json:",omitempty"`
	Entryways []entryway     `json:",omitempty"`
	Surge     *surgeView     `json:",omitempty"`
	Anomaly   *anomalyView   `json:",omitempty"`
	Deep      *deepView      `json:",omitempty"`
	Op        *operationView `json:",omitempty"`
	DigHint   string         `json:",omitempty"`
	Tier      int
	Fluids    []strip   `json:",omitempty"`
	Sources   []emitter `json:",omitempty"`
	weatherView
	stationState
	Action      *stationAction `json:",omitempty"`
	Power       *powerCell     `json:",omitempty"`
	Boss        *BossHUD
	Signals     []SignalPing       `json:",omitempty"`
	Events      []DynamicEventView `json:",omitempty"`
	Charges     []RemoteChargeView `json:",omitempty"`
	ScanUntil   int                `json:",omitempty"`
	Pack        *packView          `json:",omitempty"`
	Containers  []containerView    `json:",omitempty"`
	Flares      []flareView        `json:",omitempty"`
	Smokes      []smokeView        `json:",omitempty"`
	Contacts    []contactView      `json:",omitempty"`
	Pact        *pactView          `json:",omitempty"`
	TruceOffers []truceOfferView   `json:",omitempty"`
	BountyZones []bountyZoneView   `json:",omitempty"`
	Downed      *downedView        `json:",omitempty"`
	Pines       []Pine
	Chunks      []Chunk

	Shots   []Shot
	Blasts  []Blast
	Gore    []GoreEvent
	Compact bool
	Real    bool
	Biomes  []string
	Sites   []Site
	Online  int

	Caches                            []Cache
	Reach                             float64
	Cores                             []Point
	Torches                           []Point `json:",omitempty"`
	CoreValue, ChargeTicks, DashDelay int

	ID                   string
	Seed                 uint64
	Rows                 []string
	Sky                  string `json:",omitempty"`
	CoreHint, Carrier    *Point
	Drones               []Drone
	Ore                  []Point
	Players              map[string]*Pilot
	Exit                 Gate
	CanExtract           bool
	Origin, Size         Point
	Gates                []Gate
	Hz, HoldTicks, Ticks int
}

func visible(points []Point, x, y int) []Point {
	out := make([]Point, 0, 16)
	for _, p := range points {
		if math.Abs(p.X-float64(x+viewWidth/2)) < viewWidth/2+viewMargin && math.Abs(p.Y-float64(y+viewHeight/2)) < viewHeight/2+viewMargin {
			out = append(out, p)
		}
	}
	return out
}

// skyMask reports per visible column whether every cell above row y is open air.
// Scanning upward from y-1 exits in a few rows underground once rock covers columns.
func (r *Raid) skyMask(x, y, cols int) string {
	if r.Compact || cols <= 0 {
		return ""
	}
	mask := make([]byte, cols)
	var active [viewWidth]int
	for i := range cols {
		mask[i] = '1'
		active[i] = i
	}
	open := cols
	for ry := y - 1; ry >= 0 && open > 0; ry-- {
		row := r.Rows[ry]
		for k := 0; k < open; {
			col := active[k]
			if row[x+col] != '.' {
				mask[col] = '0'
				open--
				active[k] = active[open]
				continue
			}
			k++
		}
	}
	return string(mask)
}

func (r *Raid) snapshot(id string) frame {
	me := r.Players[id]
	focus := r.Starts[0]
	switch me.Status {
	case "live":
		focus = me.Point
	case "spectating":
		focus = r.resolveWatch(me)
	}
	x := max(0, min(r.W-viewWidth, int(focus.X)-viewWidth/2))
	y := max(0, min(r.H-viewHeight, int(focus.Y)-viewHeight/2))
	cols, height := min(viewWidth, r.W), min(viewHeight, r.H)
	rows := make([]string, height)
	for i, row := range r.Rows[y : y+height] {
		rows[i] = string(row[x : x+cols])
	}
	var sites []Site
	for _, s := range r.Sites {
		if s.distance(focus) < siteVisibleRadius {
			sites = append(sites, s)
		}
	}
	local := map[string]*Pilot{id: r.Players[id]}
	online := 0
	for key, p := range r.Players {
		if p.Status == "live" {
			online++
			if focus.distance(p.Point) < pilotVisibleRadius {
				local[key] = p
			}
		}
	}
	shots, blasts := r.visibleShots(focus)
	return frame{Case: r.caseMarker(), SectorID: r.SectorID, Entryways: r.Entryways, Surge: hookSurgeSnapshot(r),
		Anomaly: hookRaidAnomaly(r), Deep: hookDeepSnapshot(r), Op: hookOpSnapshot(r, me),
		DigHint: me.DigHint, Tier: r.Tier, Fluids: r.nearbyMatter(x, y), Sources: r.sourceView(x, y),
		weatherView: r.weather.weatherView, stationState: r.stations, Action: r.prompt(me), Power: r.powerFor(me),
		Boss: hookGuardianHUD(r), Signals: visibleSignalsFor(r, id, focus), Events: hookVisibleEvents(r),
		Charges: hookVisibleCharges(r, focus), ScanUntil: hookScanRemaining(r, me),
		Pack: hookPackView(me), Containers: hookVisibleContainers(r, focus), Flares: hookVisibleFlares(r, focus), Smokes: hookVisibleSmokes(r, focus),
		Contacts: hookVisibleContacts(r, me, focus), Pact: hookPilotPactView(r, me),
		TruceOffers: hookTruceOffers(r, me), BountyZones: hookVisibleBounties(r), Downed: hookPilotDownedView(me),
		Pines: r.forest(x, y), Chunks: r.localChunks(focus),
		Shots: shots, Blasts: blasts, Gore: r.visibleGore(focus),
		Sites: sites, Online: online, Compact: r.Compact, Biomes: r.Biomes,
		Caches: hookNearbyCaches(r, x, y, me), CoreHint: nearestPoint(r.Cores, focus), Carrier: r.nearestCarrier(id, focus),
		Real: r.Real, Reach: me.lineReach(r.World), ID: id, Seed: r.Seed, Rows: rows, Sky: r.skyMask(x, y, cols), Origin: Point{float64(x), float64(y)},
		Size: Point{float64(r.W), float64(r.H)}, Players: local, Exit: r.nearest(focus), Gates: r.wireGates(), CanExtract: r.atGate(me),
		Cores: visible(r.Cores, x, y), Torches: visible(r.Torches, x, y), CoreValue: coreValue, ChargeTicks: chargeTicks, DashDelay: dashDelay,
		Drones: cropDrones(visibleDrones(r.Drones, x, y), focus, r.W, r.H), Ore: visible(r.Ore, x, y), Hz: hz, HoldTicks: holdTicks, Ticks: r.Ticks}
}

func cropDrones(drones []Drone, focus Point, w, h int) []Drone {
	const camHalfW, camHalfH = 80.0, 45.0
	halfW := min(camHalfW, float64(w)/2)
	halfH := min(camHalfH, float64(h)/2)
	cx := max(halfW, min(float64(w)-halfW, focus.X))
	cy := max(halfH, min(float64(h)-halfH, focus.Y))
	out := drones[:0]
	for _, d := range drones {
		margin := 6.0
		if d.Kind == "wyrm" {
			margin = 34.0
		} else if isGuardian(d.Kind) {
			margin = 12.0
		}
		if math.Abs(d.X-cx) < camHalfW+margin && math.Abs(d.Y-cy) < camHalfH+margin {
			out = append(out, d)
		}
	}
	return out
}

func nearestPoint(points []Point, focus Point) *Point {
	if len(points) == 0 {
		return nil
	}
	best := points[0]
	for _, p := range points[1:] {
		if focus.distance(p) < focus.distance(best) {
			best = p
		}
	}
	return &best
}

func (r *Raid) nearestCarrier(self string, focus Point) *Point {
	var best *Point
	for key, p := range r.Players {
		if key == self || p.Status != "live" || p.Cores == 0 {
			continue
		}
		if best == nil || focus.distance(p.Point) < focus.distance(*best) {
			pt := p.Point
			best = &pt
		}
	}
	return best
}
