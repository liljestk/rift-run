// Client mirrors of Go limits and tiny shared numeric helpers. No DOM access, so node unit tests can import it.
// Each constant names its Go counterpart. Change both sides together.

// Snapshot window in tiles. Matches viewWidth / viewHeight in snapshot.go.
export const viewTilesW = 172;
export const viewTilesH = 98;
// Half extents of the snapshot window, used to cull world props around its centre.
export const viewHalfW = viewTilesW / 2;
export const viewHalfH = viewTilesH / 2;

// Matches bagLimit in inventory.go.
export const bagLimit = 8;
// Matches capacity in raid.go: pilots per server room.
export const serverCapacity = 20;
// Matches p2pCapacity in p2p_hub.go: host plus local WebRTC peers.
export const p2pCapacity = 10;
// Match armorSlots / armorGrades in armor.go. The armor catalog is slot-major: id - 1 = slot * armorGrades + grade.
export const armorSlots = 3;
export const armorGrades = 5;
// Matches loanerWeapons in arsenal.go: free starter tools at IDs 0 and 1.
export const loanerWeapons = 2;

// Match baseHP, vanguardSuit and vanguardHPBonus in contracts.go.
const baseHP = 100;
const vanguardSuit = 1;
const vanguardHPBonus = 35;

// Mirrors maxHP in contracts.go: full health for a suit.
export function maxHP(suit: number) {
  return suit === vanguardSuit ? baseHP + vanguardHPBonus : baseHP;
}

export function clamp(v: number, lo: number, hi: number) {
  return Math.max(lo, Math.min(hi, v));
}

// Fraction in [0, 1]. A non-positive or missing total reads as `empty`.
export function ratio(value: number, total: number, empty = 0) {
  return total > 0 ? clamp(value / total, 0, 1) : empty;
}
