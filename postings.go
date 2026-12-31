package main

import "strconv"

type prize struct {
	Kind, Target string
	Item, Amount int
}
type posting struct {
	ID         string
	Start, End int64
	Reward     prize
}
type bulletin struct {
	Now           int64
	Current, Next posting
}

var rotationPrizes = []prize{
	{"weapon", weaponKey(68), 68, 1},
	{"alloy", "", 0, 3},
	{"armor", plateKey(8), 8, 1},
	{"amber", "", 0, 24},
}

func init() {
	for _, p := range rotationPrizes {
		if !p.valid() {
			panic("invalid event reward")
		}
	}
}
func (p prize) valid() bool {
	if p.Amount < 1 || p.Amount > 100 {
		return false
	}
	switch p.Kind {
	case "weapon", "armor":
		r, ok := workshop.Recipes[p.Target]
		return ok && r.Kind == p.Kind && r.Item == p.Item && p.Amount == 1
	case "amber", "alloy":
		return p.Target == "" && p.Item == 0
	}
	return false
}
func postFor(hour int64) posting {
	n := int64(len(rotationPrizes))
	return posting{"F1-" + strconv.FormatInt(hour, 10), hour * 3600, (hour + 1) * 3600, rotationPrizes[(hour%n+n)%n]}
}
func news(now int64) *bulletin {
	hour := now / 3600
	return &bulletin{now, postFor(hour), postFor(hour + 1)}
}

type claim struct {
	ID, Posting string
	Reward      prize
}

func (p *Pilot) winningCase() *claim {
	c := p.contest
	if !p.Case || c == nil || c.State != "saving" || c.id == "" {
		return nil
	}
	return &claim{c.id, c.Posting, c.Reward}
}
func (p *Pilot) announce(rep RunReport) {
	if p.Case && p.contest != nil && rep.Claim != nil {
		p.contest.Winner = p.Name
		p.contest.State = "paid"
	}
}
