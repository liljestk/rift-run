// Server-owned catalog and per-drop choices. Inventory copies leave storage before deployment.
package main

type Contract struct {
	Name, Goal    string
	Target, Bonus int
}
type Suit struct{ Name, Detail string }
type kit struct {
	Bag                    []int
	Mission, Gear, Suit    int
	Progress, Bonus, Finds int
	arsenal
	picking bool
}

var contracts = []Contract{
	{"Salvage", "Recover a field weapon", 1, 3},
	{"Blackout", "Destroy drones or hunters", 3, 6},
	{"Redline", "Steal a violet core", 1, 9},
}
var suits = []Suit{
	{"Scout", "Faster dash recharge"},
	{"Vanguard", "Start with 135 HP"},
}

const starters = 3

func deploy(in Input, profile Profile) Pilot {
	p := Pilot{Point: Point{spawnX, spawnY}, HP: 100, Status: "live"}
	if in.Gear >= 0 && in.Gear < len(tools) && (in.Gear < 2 || profile.Stash[in.Gear] > 0) {
		p.Gear = in.Gear
		if p.Gear >= 2 {
			p.pack(p.Gear, nil)
		} else {
			p.Backup = p.Gear
		}
	}
	if in.Mission >= 0 && in.Mission < len(contracts) {
		p.Mission = in.Mission
	}
	if in.Suit == 1 {
		p.Suit = 1
		p.HP = 135
	}
	p.fit(in.Armor, profile)
	return p
}

func (r *Raid) equipment(p *Pilot) {
	pick := p.input.Pick && !p.picking
	p.picking = p.input.Pick && p.picking
	if pick || p.input.Assist {
		before := len(r.Caches)
		r.pickup(p)
		p.picking = before > len(r.Caches)
	}
	switch p.Mission {
	case 0:
		p.Progress = p.Finds
	case 1:
		p.Progress = p.Kills
	case 2:
		p.Progress = p.Cores
	}
	task := contracts[p.Mission]
	if p.Progress >= task.Target {
		p.Bonus = task.Bonus
	}
}

func (w World) nearbyCaches(x, y int) []Cache {
	result := make([]Cache, 0, 8)
	for _, c := range w.Caches {
		if c.X >= float64(x-4) && c.X <= float64(x+viewWidth+4) && c.Y >= float64(y-4) && c.Y <= float64(y+viewHeight+4) {
			result = append(result, c)
		}
	}
	return result
}
