//go:build !js

// SQLite persistence for Server-Wide Community Projects (Schema v7):
// frozen 7-day active Real target, exact-once run contributions, restart survival,
// temporary non-destructive failure consequences, and idempotent reward claims.
package main

import (
	"database/sql"
	"errors"
	"strconv"
)

type communityStore interface {
	communityState(key string, now int64) *communityView
}

type projectRow struct {
	cycle, startUnix, endUnix, consequenceUntil int64
	defID, status                               string
	activePilots, target, progress              int
}

func ensureCommunityProjectTx(tx *sql.Tx, now int64) (projectRow, error) {
	if err := resolveExpiredProjectsTx(tx, now); err != nil {
		return projectRow{}, err
	}
	cycle := now / projectCycleSec
	row, err := loadProjectRowTx(tx, cycle)
	if err == nil {
		refreshActiveConsequenceTx(tx, now)
		return row, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return projectRow{}, err
	}
	row, err = createProjectRowTx(tx, cycle)
	if err != nil {
		return projectRow{}, err
	}
	refreshActiveConsequenceTx(tx, now)
	return row, nil
}

func loadProjectRowTx(tx *sql.Tx, cycle int64) (projectRow, error) {
	var r projectRow
	const q = `SELECT cycle,def_id,start_unix,end_unix,active_pilots,target,progress,status,consequence_until
		FROM community_projects WHERE cycle=?`
	err := tx.QueryRow(q, cycle).Scan(
		&r.cycle, &r.defID, &r.startUnix, &r.endUnix, &r.activePilots, &r.target, &r.progress, &r.status, &r.consequenceUntil,
	)
	return r, err
}

func createProjectRowTx(tx *sql.Tx, cycle int64) (projectRow, error) {
	startUnix := cycle * projectCycleSec
	endUnix := startUnix + projectCycleSec
	var count int
	if err := tx.QueryRow("SELECT COUNT(*) FROM profile_activity WHERE last_real_unix>=?", startUnix-activeWindowSec).Scan(&count); err != nil {
		return projectRow{}, err
	}
	active := max(1, count)
	def := projectDefForCycle(cycle)
	target := max(1, def.BasePerPilot*active)
	const ins = `INSERT INTO community_projects(cycle,def_id,start_unix,end_unix,active_pilots,target,progress,status,consequence_until)
		VALUES(?,?,?,?,?,?,0,'active',0)`
	if _, err := tx.Exec(ins, cycle, def.ID, startUnix, endUnix, active, target); err != nil {
		return projectRow{}, err
	}
	return projectRow{
		cycle: cycle, defID: def.ID, startUnix: startUnix, endUnix: endUnix,
		activePilots: active, target: target, status: "active",
	}, nil
}

func resolveExpiredProjectsTx(tx *sql.Tx, now int64) error {
	rows, err := tx.Query("SELECT cycle,def_id,end_unix,target,progress FROM community_projects WHERE status='active' AND end_unix<=?", now)
	if err != nil {
		return err
	}
	type expired struct {
		cycle, endUnix   int64
		defID            string
		target, progress int
	}
	var list []expired
	for rows.Next() {
		var e expired
		if err := rows.Scan(&e.cycle, &e.defID, &e.endUnix, &e.target, &e.progress); err != nil {
			rows.Close()
			return err
		}
		list = append(list, e)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return err
	}
	if err := rows.Close(); err != nil {
		return err
	}
	for _, e := range list {
		status := "failed"
		var consUntil int64
		if e.progress >= e.target {
			status = "succeeded"
		} else if def, ok := projectDefByID(e.defID); ok {
			consUntil = e.endUnix + def.ConsequenceSec
		}
		if _, err := tx.Exec("UPDATE community_projects SET status=?,consequence_until=? WHERE cycle=?", status, consUntil, e.cycle); err != nil {
			return err
		}
	}
	return nil
}

func refreshActiveConsequenceTx(tx *sql.Tx, now int64) {
	var defID string
	var until int64
	const q = `SELECT def_id,consequence_until FROM community_projects
		WHERE status='failed' AND consequence_until>? ORDER BY cycle DESC LIMIT 1`
	if err := tx.QueryRow(q, now).Scan(&defID, &until); err != nil {
		setActiveConsequence("", 0)
		return
	}
	if def, ok := projectDefByID(defID); ok {
		setActiveConsequence(def.ConsequenceKind, until)
		return
	}
	setActiveConsequence("", 0)
}

func recordCommunityRunTx(tx *sql.Tx, key, run string, real bool, rep *RunReport, now int64) error {
	if !real || rep == nil {
		return nil
	}
	if rep.ActiveTicks > 0 {
		const up = `INSERT INTO profile_activity(owner,last_real_unix) VALUES(?,?)
			ON CONFLICT(owner) DO UPDATE SET last_real_unix=MAX(last_real_unix,excluded.last_real_unix)`
		if _, err := tx.Exec(up, key, now); err != nil {
			return err
		}
	}
	row, err := ensureCommunityProjectTx(tx, now)
	if err != nil {
		return err
	}
	def, ok := projectDefByID(row.defID)
	if !ok {
		return nil
	}
	pts := computeProjectContribution(def, *rep)
	if pts <= 0 {
		return nil
	}
	res, err := tx.Exec(
		"INSERT OR IGNORE INTO community_contributions(run,cycle,owner,amount) VALUES(?,?,?,?)",
		run, row.cycle, key, pts,
	)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil || n == 0 {
		return err
	}
	const upd = `UPDATE community_projects SET progress=progress+?,
		status=CASE WHEN progress+?>=target THEN 'succeeded' ELSE status END WHERE cycle=?`
	if _, err := tx.Exec(upd, pts, pts, row.cycle); err != nil {
		return err
	}
	rep.ProjectContrib = pts
	rep.ProjectCycle = row.cycle
	return nil
}

func claimCommunityProjectTx(tx *sql.Tx, key, target string, p *Profile, now int64) (bool, error) {
	cycle, err := strconv.ParseInt(target, 10, 64)
	if err != nil || cycle < 0 {
		return false, nil
	}
	if _, err := ensureCommunityProjectTx(tx, now); err != nil {
		return false, err
	}
	row, err := loadProjectRowTx(tx, cycle)
	if err != nil || row.status != "succeeded" {
		return false, nil
	}
	var contrib int
	const qContrib = "SELECT COALESCE(SUM(amount),0) FROM community_contributions WHERE cycle=? AND owner=?"
	if err := tx.QueryRow(qContrib, cycle, key).Scan(&contrib); err != nil || contrib <= 0 {
		return false, err
	}
	res, err := tx.Exec("INSERT OR IGNORE INTO community_claims(cycle,owner) VALUES(?,?)", cycle, key)
	if err != nil {
		return false, err
	}
	n, err := res.RowsAffected()
	if err != nil || n == 0 {
		return false, err
	}
	def, ok := projectDefByID(row.defID)
	if !ok {
		return false, nil
	}
	applyProjectReward(p, def.Reward)
	return true, nil
}

func (l *ledger) communityState(key string, now int64) *communityView {
	var view *communityView
	_ = l.transact(func(tx *sql.Tx) error {
		row, err := ensureCommunityProjectTx(tx, now)
		if err != nil {
			return err
		}
		def, ok := projectDefByID(row.defID)
		if !ok {
			return nil
		}
		var myContrib int
		_ = tx.QueryRow("SELECT COALESCE(SUM(amount),0) FROM community_contributions WHERE cycle=? AND owner=?", row.cycle, key).Scan(&myContrib)
		v := &communityView{
			Cycle: row.cycle, DefID: def.ID, Name: def.Name, Detail: def.Detail, Event: def.Event,
			StartUnix: row.startUnix, EndUnix: row.endUnix, ActivePilots: row.activePilots,
			Target: row.target, Progress: row.progress, Status: row.status, MyContrib: myContrib,
			Reward: def.Reward,
		}
		if ck, cu := currentConsequence(now); ck != "" {
			v.ConsequenceKind = ck
			v.ConsequenceUntil = cu
			for _, pr := range content.Endgame.Projects {
				if pr.ConsequenceKind == ck {
					v.ConsequenceDetail = pr.ConsequenceDetail
					break
				}
			}
		}
		v.Claimable = loadClaimableProjectsTx(tx, key)
		view = v
		return nil
	})
	return view
}

func loadClaimableProjectsTx(tx *sql.Tx, key string) []communityClaimable {
	const q = `SELECT p.cycle,p.def_id FROM community_projects p
		WHERE p.status='succeeded'
		AND EXISTS(SELECT 1 FROM community_contributions c WHERE c.cycle=p.cycle AND c.owner=? AND c.amount>0)
		AND NOT EXISTS(SELECT 1 FROM community_claims cl WHERE cl.cycle=p.cycle AND cl.owner=?)
		ORDER BY p.cycle DESC LIMIT 4`
	rows, err := tx.Query(q, key, key)
	if err != nil {
		return nil
	}
	defer rows.Close()
	var out []communityClaimable
	for rows.Next() {
		var cycle int64
		var defID string
		if err := rows.Scan(&cycle, &defID); err != nil {
			continue
		}
		if def, ok := projectDefByID(defID); ok {
			out = append(out, communityClaimable{Cycle: cycle, DefID: def.ID, Name: def.Name, Reward: def.Reward})
		}
	}
	return out
}
