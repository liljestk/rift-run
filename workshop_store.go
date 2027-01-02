//go:build !js

package main

import (
	"database/sql"
	"errors"
)

var errUnavailable = errors.New("workshop requirements not met")

// A retry returns the latest wallet, never an old snapshot that could roll
// back a subsequent spend. Failed requirements are also frozen per request.
func workOrder(tx *sql.Tx, key string, in Input, p *Profile) (bool, error) {
	if !in.validWorkshop() {
		return false, errUnavailable
	}
	var action, target string
	var ok bool
	const query = "SELECT action,target,success FROM work_orders WHERE owner=? AND request=?"
	err := tx.QueryRow(query, key, in.Request).Scan(&action, &target, &ok)
	if err == nil {
		return ok && action == in.Work && target == in.Target, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return false, err
	}
	if in.Work == "claim_project" {
		ok, err = claimCommunityProjectTx(tx, key, in.Target, p, communityClock())
		if err != nil {
			return false, err
		}
	} else {
		ok = p.craft(in)
	}
	const write = "INSERT INTO work_orders(owner,request,action,target,success) VALUES(?,?,?,?,?)"
	if _, err = tx.Exec(write, key, in.Request, in.Work, in.Target, ok); err != nil || !ok {
		return false, err
	}
	return true, saveProfile(tx, key, *p)
}
