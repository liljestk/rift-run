package main

import (
	"errors"
	"testing"
)

func TestResaleSingleItemsAndRejection(t *testing.T) {
	p := Profile{}
	// Common (2), Uncommon (6), Rare (10), Epic (14), Legendary (18), Named (lastAvalancheID)
	weapons := []struct {
		id, price int
	}{{2, 1}, {6, 2}, {10, 5}, {14, 10}, {18, 20}, {lastAvalancheID, 20}, {pulseCopy, 1}}
	for _, w := range weapons {
		p.Stash[w.id] = 1
	}
	// Armor grades 1..5 (Helmet slots a1..a5)
	armors := []struct {
		id, price int
	}{{1, 1}, {2, 2}, {3, 4}, {4, 8}, {5, 14}}
	for _, a := range armors {
		p.Locker[a.id-1] = 1
	}
	p.Career.Gadgets = [gadgetSlots]int{1, 1, 1}
	l := fundedLedger(t, p)

	wantBank := 0
	for _, w := range weapons {
		got, err := l.shop("test", order("sell", weaponKey(w.id), "sw-"+weaponKey(w.id)))
		wantBank += w.price
		if err != nil || got.Bank != wantBank || got.Stash[w.id] != 0 {
			t.Fatalf("sell weapon %d: err=%v bank=%d want=%d stash=%d", w.id, err, got.Bank, wantBank, got.Stash[w.id])
		}
	}
	for _, a := range armors {
		got, err := l.shop("test", order("sell", plateKey(a.id), "sa-"+plateKey(a.id)))
		wantBank += a.price
		if err != nil || got.Bank != wantBank || got.Locker[a.id-1] != 0 {
			t.Fatalf("sell armor %d: err=%v bank=%d want=%d", a.id, err, got.Bank, wantBank)
		}
	}
	for g := 1; g <= gadgetSlots; g++ {
		got, err := l.shop("test", order("sell", gadgetKey(g), "sg-"+gadgetKey(g)))
		wantBank += 2
		if err != nil || got.Bank != wantBank || got.Career.Gadgets[g-1] != 0 {
			t.Fatalf("sell gadget %d: err=%v bank=%d want=%d", g, err, got.Bank, wantBank)
		}
	}
	testResaleRejections(t, l, wantBank)
}

func testResaleRejections(t *testing.T, l *ledger, wantBank int) {
	t.Helper()
	// Loaners, handgun, unowned items and out-of-range IDs must be rejected.
	for i, bad := range []string{"w0", "w1", "w340", "w2", "w999", "a0", "a1", "a16", "g0", "g1", "g4"} {
		if _, err := l.shop("test", order("sell", bad, "bad-"+string(rune('a'+i)))); !errors.Is(err, errUnavailable) {
			t.Fatalf("accepted invalid sell %q: %v", bad, err)
		}
	}
	// Idempotent replay of an earlier sell must NOT double-pay.
	replay, err := l.shop("test", order("sell", "w18", "sw-w18"))
	if err != nil || replay.Bank != wantBank {
		t.Fatalf("sell replay changed bank: err=%v bank=%d want=%d", err, replay.Bank, wantBank)
	}
}

func TestFavoritesAndSellDuplicates(t *testing.T) {
	p := Profile{}
	p.Stash[2] = 3  // Common: 2 dupes -> 2 amber
	p.Stash[10] = 2 // Rare: favorited -> 0 sold!
	p.Stash[14] = 1 // Epic: only 1 copy -> 0 sold
	p.Locker[0] = 4 // Common helmet: 3 dupes -> 3 amber
	p.Locker[2] = 3 // Rare helmet: favorited -> 0 sold!
	p.Career.Gadgets[0] = 3
	l := fundedLedger(t, p)

	got, err := l.shop("test", order("fav", "w10", "fav1"))
	if err != nil || !got.Career.Favorites[10] {
		t.Fatalf("fav weapon failed: err=%v", err)
	}
	got, err = l.shop("test", order("fav", "a3", "fav2"))
	if err != nil || !got.Career.ArmorFav[2] {
		t.Fatalf("fav armor failed: err=%v", err)
	}
	for _, bad := range []string{"w0", "w1", "w340", "a0", "a16"} {
		if _, err = l.shop("test", order("fav", bad, "badfav-"+bad)); !errors.Is(err, errUnavailable) {
			t.Fatalf("accepted invalid fav %q: %v", bad, err)
		}
	}

	got, err = l.shop("test", order("sell", "dupes", "dupes1"))
	if err != nil || got.Bank != 5 {
		t.Fatalf("sell dupes failed: err=%v bank=%d want=5", err, got.Bank)
	}
	verifyPostDupes(t, l, got)
}

func verifyPostDupes(t *testing.T, l *ledger, got Profile) {
	t.Helper()
	if got.Stash[2] != 1 || got.Stash[10] != 2 || got.Stash[14] != 1 {
		t.Fatalf("unexpected weapon counts: %d,%d,%d", got.Stash[2], got.Stash[10], got.Stash[14])
	}
	if got.Locker[0] != 1 || got.Locker[2] != 3 || got.Career.Gadgets[0] != 3 {
		t.Fatalf("unexpected armor/gadget counts: locker=%d,%d g=%d", got.Locker[0], got.Locker[2], got.Career.Gadgets[0])
	}
	// Replay must be idempotent; a fresh dupes request with 0 dupes left must fail.
	if replay, err := l.shop("test", order("sell", "dupes", "dupes1")); err != nil || replay.Bank != 5 {
		t.Fatalf("dupes replay minted amber: err=%v bank=%d", err, replay.Bank)
	}
	if _, err := l.shop("test", order("sell", "dupes", "dupes2")); !errors.Is(err, errUnavailable) {
		t.Fatalf("expected errUnavailable with 0 dupes left, got %v", err)
	}
}

func TestResaleStrictlyBelowCraftPrice(t *testing.T) {
	for key, r := range workshop.Recipes {
		sell := 0
		switch r.Kind {
		case "weapon":
			sell = weaponSellPrice(r.Item)
		case "armor":
			sell = armorSellPrice(r.Item)
		case "gadget":
			sell = gadgetSellValue
		default:
			continue
		}
		if sell <= 0 || sell >= r.Amber {
			t.Fatalf("recipe %s sell=%d craft=%d violates no-mint invariant", key, sell, r.Amber)
		}
	}
}

func TestSavedLoadouts(t *testing.T) {
	l := fundedLedger(t, Profile{})
	raw := `{"V":2,"Type":"loadout","Request":"k1","KitSlot":1,"KitName":"  Boss\nKit  ","Gear":20,"Armor":[1,6,11],"Suit":1,"Grapple":true,"Gadget":2}`
	in, err := decodeCommand([]byte(raw))
	if err != nil {
		t.Fatalf("valid loadout command rejected: %v", err)
	}
	got, err := l.shop("test", in)
	if err != nil {
		t.Fatalf("save loadout failed: %v", err)
	}
	want := savedKit{Name: "BossKit", Gear: 20, Armor: outfit{1, 6, 11}, Suit: 1, Grapple: true, Gadget: 2}
	if got.Career.Loadouts[1] != want {
		t.Fatalf("saved kit mismatch:\n got=%+v\nwant=%+v", got.Career.Loadouts[1], want)
	}
	// Invalid loadout payloads must be rejected.
	for _, bad := range []string{
		`{"V":2,"Type":"loadout","Request":"b1","KitSlot":3,"KitName":"Bad"}`,
		`{"V":2,"Type":"loadout","Request":"b2","KitSlot":0,"Gear":1}`,
		`{"V":2,"Type":"loadout","Request":"b3","KitSlot":0,"Gear":340}`,
		`{"V":2,"Type":"loadout","Request":"b4","KitSlot":0,"Suit":2}`,
		`{"V":2,"Type":"loadout","Request":"b5","KitSlot":0,"Armor":[6,0,0]}`,
		`{"V":2,"Type":"loadout","Request":"b6","KitSlot":0,"Gadget":4}`,
	} {
		if _, err := decodeCommand([]byte(bad)); err == nil {
			t.Fatalf("invalid loadout accepted: %s", bad)
		}
	}
}
