package main

type caseView struct {
	Point
	Posting, State, Carrier, Winner string
	Opens                           int
	Reward                          prize
}
type competition struct {
	caseView
	home    Point
	id      string
	closed  bool
	release *bool
}

func (r *Raid) caseMarker() *caseView {
	if r.contest == nil {
		return nil
	}
	v := r.contest.caseView
	return &v
}
func (r *Raid) accepts(post string) bool {
	return r.contest == nil || !r.contest.closed && r.contest.Posting == post
}
func (r *Raid) beginContest(post posting, id string) {
	if r.Real || r.contest != nil {
		return
	}
	x, y := r.W/2+216, roadY
	delay := min(45, formatFor(false).Seconds*45/420)
	if r.Compact {
		x, y, delay = 180, 95, 15
	}
	home := Point{float64(x) + .5, float64(y) - bodyHeight}
	c := &competition{id: id, home: home}
	c.caseView = caseView{Point: home, Posting: post.ID, State: "guarded", Opens: hz * delay, Reward: post.Reward}
	r.contest = c
	r.casePad()
	for _, side := range []float64{-1, 1} {
		at := c.Point
		at.X += side * 7
		r.addEnemy(at, "scout", "case")
	}
}

func (r *Raid) advanceCase() {
	c := r.contest
	if c == nil || c.State == "paid" || c.State == "saving" || c.State == "expired" {
		return
	}
	if r.Ticks <= 0 {
		c.State = "expired"
		return
	}
	if p := r.Players[c.Carrier]; p != nil && p.Case {
		c.Point = p.Point
		return
	}
	if c.Opens > 0 {
		c.Opens--
		if c.Opens == 0 {
			c.State = "available"
		}
	}
	r.casePad()
	if c.Opens > 0 || c.release != nil && !*c.release {
		return
	}
	r.takeCase(c)
}
func (r *Raid) takeCase(c *competition) {
	for _, id := range r.liveIDs() {
		p := r.Players[id]
		if p.HP > 0 && p.distance(c.Point) < 4 && r.clearLine(p.Point, c.Point) {
			c.closed, c.State, c.Carrier = true, "carried", id
			c.Point, p.Case, p.contest = p.Point, true, c
			return
		}
	}
}
func (r *Raid) releaseCase(p *Pilot) {
	if !p.Case {
		return
	}
	c := r.contest
	p.Case = false
	c.Carrier, c.Point, c.release = "", p.Point, p.release
	if c.State != "expired" {
		c.State = "dropped"
	}
	r.casePad()
}
func (r *Raid) reserveCase(p *Pilot) {
	if p.Case {
		r.contest.State = "saving"
		r.contest.Carrier = ""
	}
}
func (r *Raid) safeCaseSpot(pt Point) bool {
	if pt.Y < 3 || pt.X < 4 || pt.X > float64(r.W-4) || pt.Y > r.contest.home.Y+16 {
		return false
	}
	for dy := -2; dy <= 1; dy++ {
		at := Point{pt.X, pt.Y + float64(dy)}
		if r.solid(at.X, at.Y) || r.substance(tile(at)) != 0 {
			return false
		}
	}
	floor := Point{pt.X, pt.Y + bodyHeight}
	return r.solid(floor.X, floor.Y) && r.substance(tile(floor)) == 0
}

// Reuse the same object and timer if the ground is breached or flooded.
func (r *Raid) casePad() {
	c := r.contest
	if r.safeCaseSpot(c.Point) {
		return
	}
	for dx := range 44 {
		for _, side := range []int{-1, 1} {
			at := Point{c.home.X + float64(dx*side), c.home.Y}
			if r.safeCaseSpot(at) {
				c.Point = at
				return
			}
		}
	}
	// The entire approach collapsed. Place a short rescue platform above it.
	c.Point = Point{c.home.X, c.home.Y - 8}
	x, y := int(c.Point.X), int(c.Point.Y+bodyHeight)
	for i := x - 4; i <= x+4; i++ {
		for j := y - 7; j <= y; j++ {
			r.change(cell{i, j}, 0, 0)
		}
		if !r.protected(cell{i, y}) {
			r.beam(i, i, y)
		}
	}
	r.clearBox(x-4, x+4, y-7, y-1)
}
