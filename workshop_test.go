package main

import (
	"errors"
	"testing"
)

func order(op, key, request string) Input {
	return Input{Work: op, Target: key, Request: request}
}

func TestWorkshopWallet(t *testing.T) {
	p := Profile{Bank: 9}
	p.Career.Cores = 2
	p.Career.Scrap = 1
	l := fundedLedger(t, p)
	vest := order("build", "a6", "early")
	if _, err := l.shop("test", vest); !errors.Is(err, errUnavailable) {
		t.Fatal("built without research")
	}
	project := order("research", "a6", "project")
	next, err := l.shop("test", project)
	if err != nil || next.Career.Cores != 1 || !next.Career.eligible("a1") || !next.Career.eligible("a11") {
		t.Fatal("grade unlock", err)
	}
	for _, bad := range []Input{vest, order("research", "a1", "already"), order("sell", "core", "project")} {
		if _, err = l.shop("test", bad); !errors.Is(err, errUnavailable) {
			t.Fatal("replayed or mismatched order", err)
		}
	}
	testVestBuild(t, l, vest)
}

func testVestBuild(t *testing.T, l *ledger, vest Input) {
	t.Helper()
	vest.Request = "build"
	built, err := l.shop("test", vest)
	if err != nil || built.Bank != 5 || built.Career.Scrap != 0 || built.Locker[5] != 1 {
		t.Fatal("vest", err)
	}
	sold, err := l.shop("test", order("sell", "core", "cash"))
	if err != nil || sold.Bank != 10 || sold.Career.Cores != 0 {
		t.Fatal("sell", err)
	}
	replay, err := l.shop("test", vest)
	if err != nil || replay != sold {
		t.Fatal("stale balance", err)
	}
	if _, err = l.begin("test", "in-flight", sold, reservation{Real: true, Armor: outfit{0, 6}}); err != nil {
		t.Fatal(err)
	}
	if _, err = l.shop("test", order("pin", "hook", "new")); err == nil {
		t.Fatal("accepted workshop order in flight")
	}
}

func TestConcurrentOrders(t *testing.T) {
	p := Profile{Bank: 20}
	p.Career.Research[armorProject] = true
	p.Career.Scrap = 2
	l := fundedLedger(t, p)
	results := make(chan error, 4)
	for _, id := range []string{"same", "same", "same", "other"} {
		go func() {
			_, err := l.shop("test", order("build", "a6", id))
			results <- err
		}()
	}
	for range 4 {
		if err := <-results; err != nil {
			t.Fatal(err)
		}
	}
	saved, err := l.load("test")
	if err != nil || saved.Locker[5] != 2 || saved.Bank != 12 || saved.Career.Scrap != 0 {
		t.Fatal("concurrent build", err)
	}
}

func TestWorkshopRollback(t *testing.T) {
	p := Profile{}
	p.Career.Cores = 1
	l := fundedLedger(t, p)
	const fail = "CREATE TEMP TRIGGER fail BEFORE UPDATE ON profiles BEGIN SELECT RAISE(FAIL,'disk failure'); END"
	if _, err := l.db.Exec(fail); err != nil {
		t.Fatal(err)
	}
	request := order("research", "a6", "retry")
	if _, err := l.shop("test", request); err == nil {
		t.Fatal("expected write failure")
	}
	if saved, err := l.load("test"); err != nil || saved != p {
		t.Fatal("balance changed after failure", err)
	}
	if _, err := l.db.Exec("DROP TRIGGER fail"); err != nil {
		t.Fatal(err)
	}
	if saved, err := l.shop("test", request); err != nil || saved.Career.Cores != 0 || !saved.Career.eligible("a6") {
		t.Fatal("lost order", err)
	}
}

func TestWorkshopForgery(t *testing.T) {
	for _, raw := range []string{
		`{"V":2,"Type":"workshop","Work":"research","Request":"r","Target":"a6","Cores":99}`,
		`{"V":2,"Type":"workshop","Work":"build","Request":"x","Target":"w340"}`,
		`{"V":2,"Type":"workshop","Work":"sell","Target":"core"}`,
		`{"V":2,"Type":"move","Work":"sell","Target":"core","Request":"x"}`,
		`{"V":2,"Type":"workshop","Work":"pin","Target":"hook","Request":"x","Join":true}`,
	} {
		if _, err := decodeCommand([]byte(raw)); err == nil {
			t.Fatal("invalid order accepted", raw)
		}
	}
	p := Profile{Bank: 99}
	if p.order(Input{BuyArmor: 1}) != p || p.order(Input{Buy: 2}) != p {
		t.Fatal("shop bypassed research")
	}
	p = qualified(p)
	if p.order(Input{BuyArmor: 2}) != p || p.order(Input{Buy: 7}) != p {
		t.Fatal("non-Common shop purchase")
	}
}

func TestHookLifecycle(t *testing.T) {
	p := Profile{Bank: 12}
	p.Career = career{RealXP: workshop.Thresholds[remapRank(4)-1], Cores: 2, parts: parts{Scrap: 4, Circuits: 2}}
	l := fundedLedger(t, p)
	if _, err := l.shop("test", order("research", "hook", "study")); err != nil {
		t.Fatal(err)
	}
	stock, err := l.shop("test", order("build", "hook", "first"))
	if err != nil || stock.Career.Hooks != 1 || stock.Bank != 6 {
		t.Fatal("build", err)
	}
	pilot := deploy(Input{Real: true, Grapple: true}, stock)
	if !pilot.Grapple || pilot.lineReach(World{Real: true}) != hookReach {
		t.Fatal("grapple not active")
	}
	items := reservation{Real: true, Grapple: true}
	empty, err := l.begin("test", "run", stock, items)
	if err != nil || empty.Career.Hooks != 0 {
		t.Fatal("missing reservation", err)
	}
	lost, _, err := l.settle("test", "run", outcome{Report: RunReport{Outcome: "lost"}})
	if err != nil || lost != empty || deploy(Input{Real: true, Grapple: true}, lost).Grapple {
		t.Fatal("kept hook", err)
	}
	testHookRecovery(t, l, items)
}

func testHookRecovery(t *testing.T, l *ledger, items reservation) {
	t.Helper()
	rebuilt, err := l.shop("test", order("build", "hook", "second"))
	if err != nil || rebuilt.Career.Hooks != 1 || rebuilt.Career.Cores != 0 || rebuilt.Bank != 0 {
		t.Fatal("replacement", err)
	}
	if _, err = l.begin("test", "again", rebuilt, items); err != nil {
		t.Fatal(err)
	}
	if err = l.transact(recoverActive); err != nil {
		t.Fatal(err)
	}
	if got, err := l.load("test"); err != nil || got != rebuilt {
		t.Fatal("interrupted hook was lost", err)
	}
}

func TestSupplyOrder(t *testing.T) {
	p := Profile{Bank: 25}
	p.Career.Research[armorProject] = true
	l := fundedLedger(t, p)
	for range 2 {
		got, err := l.shop("test", order("buy", "a6", "vest"))
		if err != nil || got.Bank != 17 || got.Locker[5] != 1 {
			t.Fatal("supply order", err)
		}
	}
}

func TestOldPendingCore(t *testing.T) {
	p := Profile{XP: 13, Bank: 4}
	outcome := outcome{Report: RunReport{Outcome: "extracted", Cores: 1, Amber: 5}}
	p.apply(reservation{Real: true}, outcome)
	if p.Career.Cores != 0 || p.Bank != 9 || p.XP != 13 {
		t.Fatal("old result paid twice")
	}
}
