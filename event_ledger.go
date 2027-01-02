//go:build !js

package main

import (
	"database/sql"
	"errors"
	"time"
)

func (h *hub) currentTime() int64 {
	if h.clock != nil {
		return h.clock()
	}
	return time.Now().Unix()
}
func (h *hub) checkBoard() {
	now := h.currentTime()
	if h.board == nil || now >= h.board.Current.End || now < h.board.Current.Start {
		h.board = news(now)
		h.dirty = true
	}
}
func (h *hub) dispatch(s *session, r *Raid) []wireMessage {
	h.checkBoard()
	f := &s.feed
	p := r.Players[s.id]
	if p.Status != "live" && p.Status != "spectating" && (f.post != h.board.Current.ID || f.status != p.Status || f.failure != "") {
		f.board = news(h.currentTime())
		f.post = f.board.Current.ID
	}
	msgs := f.publish(r, s.id, &s.profile, s.real, s.compact)
	if n := len(msgs); n > 0 && (msgs[n-1].Type == "lobby" || msgs[n-1].Type == "enter") {
		if msgs[n-1].Type == "lobby" {
			msgs[n-1].SectorPop = h.pool.sectorPopBands()
		}
		if cs, ok := h.store.(communityStore); ok {
			msgs[n-1].Community = cs.communityState(s.key, h.currentTime())
		}
	}
	return msgs
}
func (h *hub) eventJoin(s *session, in Input) (posting, bool) {
	if in.Real {
		return posting{}, true
	}
	h.checkBoard()
	post := h.board.Current
	if in.Posting != post.ID {
		s.feed.failure = "New hourly prize. Review the current posting and deploy again."
		h.dirty = true
		return posting{}, false
	}
	return post, true
}
func payPrize(tx *sql.Tx, p *Profile, run string, real bool, rep *RunReport) error {
	c := rep.Claim
	if c == nil {
		return nil
	}
	if real || rep.Outcome != "extracted" || rep.Cause != "" || !c.Reward.valid() || c.ID == "" || c.Posting == "" {
		return errors.New("invalid prize claim")
	}
	insert, err := tx.Exec("INSERT INTO prize_claims(id,run) VALUES(?,?) ON CONFLICT(id) DO NOTHING", c.ID, run)
	if err != nil {
		return err
	}
	n, err := insert.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		rep.Claim = nil
		return nil
	}
	v := c.Reward
	switch v.Kind {
	case "weapon":
		p.Stash[v.Item]++
	case "armor":
		p.Locker[v.Item-1]++
	case "alloy":
		p.Career.MatBank[matIndex("abyssal_alloy")] += v.Amount
	case "amber":
		p.Bank += v.Amount
	}
	return nil
}
