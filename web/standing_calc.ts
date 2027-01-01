// Pure Milestone 4 PvPvE Standing, contact visor, contract gate, and bounty helpers.
// Zero DOM, Three.js, or CSS imports so Node unit tests import this directly.

export type ContactView = {
  ID: string;
  Visor: string;
  Tier: string;
  Pact: boolean;
  Scanned: boolean;
  Hostile: boolean;
  Downed: boolean;
  BleedSec: number;
  RevivePct: number;
};

export type PactView = {
  ID: number;
  Members: string[];
};

export type TruceOfferView = {
  FromID: string;
  FromName: string;
  Sec: number;
};

export type BountyZoneView = {
  TargetID: string;
  Name: string;
  X: number;
  Y: number;
  Radius: number;
  Sec: number;
};

export type DownedView = {
  BleedSec: number;
  RevivePct: number;
  Reviver: string;
};

export type M4Frame = {
  Contacts?: ContactView[] | null;
  Pact?: PactView | null;
  TruceOffers?: TruceOfferView[] | null;
  BountyZones?: BountyZoneView[] | null;
  Downed?: DownedView | null;
};

export type M4RunReport = {
  StandingDelta?: number;
  BountyAmber?: number;
  CoopExtract?: boolean;
  CoopXPBonus?: number;
  ReparationDone?: boolean;
  AlloyBonus?: number;
};

export type StandingTierInfo = {
  id: "trusted" | "neutral" | "suspicious" | "renegade" | "marked";
  label: string;
  color: string;
  priceNote: string;
  liftNote: string;
  turretNote: string;
};

export type StandingContractLike = {
  TierTag?: string;
  StandingMin?: number;
  StandingMax?: number;
  StandingReward?: number;
  AlloyReward?: number;
};

const TIER_TRUSTED: StandingTierInfo = {
  id: "trusted",
  label: "Trusted",
  color: "#52e5ff",
  priceNote: "-15% supplies",
  liftNote: "-3s lifts",
  turretNote: "Outpost turrets defend you",
};

const TIER_NEUTRAL: StandingTierInfo = {
  id: "neutral",
  label: "Neutral",
  color: "#dce8f2",
  priceNote: "Standard supplies",
  liftNote: "Standard lifts",
  turretNote: "Outpost turrets hold fire",
};

const TIER_SUSPICIOUS: StandingTierInfo = {
  id: "suspicious",
  label: "Suspicious",
  color: "#ffb84d",
  priceNote: "+15% supplies",
  liftNote: "Standard lifts",
  turretNote: "Outpost turrets hold fire",
};

const TIER_RENEGADE: StandingTierInfo = {
  id: "renegade",
  label: "Renegade",
  color: "#ff7242",
  priceNote: "+35% supplies",
  liftNote: "Free-fire outlaw",
  turretNote: "Outpost turrets open fire",
};

const TIER_MARKED: StandingTierInfo = {
  id: "marked",
  label: "Marked Man",
  color: "#ff385c",
  priceNote: "+35% supplies",
  liftNote: "40-tile Bounty Zone active",
  turretNote: "Outpost turrets open fire",
};

const SCANNED_VISOR_COLORS: Record<string, string> = {
  trusted: "#7ef7b8",
  neutral: "#dce8f2",
  suspicious: "#ffb84d",
  renegade: "#ff7242",
  marked: "#ff385c",
};

export function clampStanding(score: number): number {
  if (!Number.isFinite(score)) {
    return 0;
  }
  return Math.max(-100, Math.min(100, Math.trunc(score)));
}

export function standingTierInfo(score: number): StandingTierInfo {
  const s = clampStanding(score);
  if (s >= 40) {
    return TIER_TRUSTED;
  }
  if (s >= -19) {
    return TIER_NEUTRAL;
  }
  if (s >= -49) {
    return TIER_SUSPICIOUS;
  }
  if (s >= -79) {
    return TIER_RENEGADE;
  }
  return TIER_MARKED;
}

// Mirrors Go standing.go:standingSupplyPrice integer rounding bit-for-bit.
export function standingSupplyPrice(base: number, score: number): number {
  if (base <= 0) {
    return base;
  }
  const s = clampStanding(score);
  if (s >= 40) {
    return Math.max(1, Math.floor((base * 85 + 50) / 100));
  }
  if (s <= -50) {
    return Math.max(1, Math.floor((base * 135 + 50) / 100));
  }
  if (s <= -20) {
    return Math.max(1, Math.floor((base * 115 + 50) / 100));
  }
  return base;
}

export function contactVisorColor(
  contact: ContactView | undefined,
  real: boolean,
  compact?: boolean,
): string {
  if (!real || compact) {
    return "#ff4078";
  }
  if (!contact) {
    return "#dce8f2";
  }
  if (contact.Pact || contact.Visor === "pact") {
    return "#52e5ff";
  }
  if (contact.Hostile || contact.Visor === "hostile") {
    return "#ff385c";
  }
  if (contact.Scanned) {
    return (
      SCANNED_VISOR_COLORS[contact.Visor] ??
      SCANNED_VISOR_COLORS[contact.Tier] ??
      "#dce8f2"
    );
  }
  return "#dce8f2";
}

export function contractStandingLock(
  c: StandingContractLike | undefined,
  standing: number,
  real: boolean,
  vault: boolean,
): string {
  if (!c || !real || vault) {
    return "";
  }
  const s = clampStanding(standing);
  if (c.TierTag === "vanguard" && s < (c.StandingMin ?? 40)) {
    return "Requires Trusted Standing (+40)";
  }
  if (c.TierTag === "reparation" && s > (c.StandingMax ?? -20)) {
    return "Available at Suspicious Standing (-20 or lower)";
  }
  if (c.TierTag === "outlaw" && s > (c.StandingMax ?? -50)) {
    return "Requires Renegade Standing (-50 or lower)";
  }
  return "";
}

export function formatBountyZone(z: BountyZoneView): string {
  return `BOUNTY ZONE · ${z.Name} (~${Math.round(z.Radius)}t · ${z.Sec}s)`;
}

export function clampBountyCircle(
  z: BountyZoneView,
  sizeX: number,
  sizeY: number,
  boxW: number,
  boxH: number,
): { cx: number; cy: number; rx: number; ry: number } {
  const safeW = Math.max(1, sizeX);
  const safeH = Math.max(1, sizeY);
  const rx = Math.min(boxW / 2, Math.max(4, (z.Radius / safeW) * boxW));
  const ry = Math.min(boxH / 2, Math.max(4, (z.Radius / safeH) * boxH));
  const rawX = (z.X / safeW) * boxW;
  const rawY = (z.Y / safeH) * boxH;
  return {
    cx: Math.max(rx, Math.min(boxW - rx, rawX)),
    cy: Math.max(ry, Math.min(boxH - ry, rawY)),
    rx,
    ry,
  };
}
