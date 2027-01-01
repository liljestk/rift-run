// Pure M3 calculation and lookup helpers. Keep zero runtime imports for Node tests.
import type {
  AnomalyView,
  CraftDef,
  SectorDef,
  StationLevelDef,
} from "./catalog";
import type { Career } from "./rank";
import type { Frame } from "./scene";

export const M3_MAT_ORDER =
  "scrap_steel,copper_wiring,cryo_cells,sandstone_silica,bio_spores,basalt_ore,abyssal_alloy,rift_shards".split(
    ",",
  );
export const M3_SCHEMATIC_ORDER =
  "schematic_pistol,schematic_rifle,schematic_energy,schematic_ordnance,schematic_cutter,encrypted_drive".split(
    ",",
  );
export const M3_RELIC_ORDER = (
  "relic_compass,relic_signal_log,relic_rail_manifest,relic_cryo_heart," +
  "relic_radar_core,relic_desert_gyro,relic_hydro_valve,relic_quarry_seal," +
  "relic_mycelial_sample,relic_echo_prism,relic_magma_prism,relic_thermal_core," +
  "relic_citadel_cipher,relic_rift_monolith"
).split(",");
export const M3_STATION_NAMES = [
  "Research Lab",
  "Armory",
  "Fabrication Bench",
  "Survey Command",
] as const;

const CALIBER_GROUPS: readonly [string[], number][] = [
  ["pistol,handgun".split(","), 0],
  ["shotgun,smg,rifle,burst,spike,skip,spiral,needle,arrow,disc".split(","), 1],
  ["beam,pulse,lance,flare,nova,prism,laser,orb".split(","), 2],
  [
    "grenade,rocket,egg,mortar,meteor,mine,arc,bubble,hail,borer,chicken,swarm".split(
      ",",
    ),
    3,
  ],
];

const HOOK_PROJECT = 25;
const ARMOR_PROJECT = 20;
const TOTAL_PROJECTS = 29;

export type CodexMilestoneStatus = {
  index: number;
  name: string;
  detail: string;
  rewardAmber: number;
  rewardXP: number;
  progress: number;
  target: number;
  unlocked: boolean;
  claimed: boolean;
};

export type CodexSummary = {
  sectorsVisited: number;
  sectorsTotal: number;
  relicsFound: number;
  relicsTotal: number;
  schematicsDecoded: number;
  chapterStage: number;
  chaptersTotal: number;
  milestones: CodexMilestoneStatus[];
};

const CODEX_DEFS: readonly [string, string, number, number, number][] = [
  ["Trailblazer", "Extract from 3 distinct Sectors", 20, 150, 3],
  ["Cartographer", "Extract from all 7 Sectors", 60, 500, 7],
  ["Curator", "Recover 3 distinct Sector Relics", 25, 200, 3],
  ["Archivist", "Recover 7 distinct Sector Relics", 55, 450, 7],
  ["Apex Collector", "Recover all 14 Sector Relics", 120, 1000, 14],
  ["Cryptographer", "Decode 3 Schematics at the Research Lab", 30, 250, 3],
  ["Deep Survey", "Complete Chapter 2 (12 chapter missions)", 50, 400, 12],
  ["Citadel Master", "Complete Chapter 4 (24 chapter missions)", 150, 1200, 24],
];

export function popcount32(mask: number): number {
  let n = mask >>> 0;
  let count = 0;
  while (n !== 0) {
    n &= n - 1;
    count++;
  }
  return count;
}

export function careerRankM3(f: Frame): number {
  const th = f.Workshop?.Thresholds;
  return th?.length && f.Career
    ? th.filter((xp) => xp <= f.Career.RealXP).length || 1
    : 1;
}

export const stationLevel = (career: Career | undefined, idx: number) =>
  Math.max(1, Math.min(5, career?.Stations?.[idx] ?? 1));
export const requiredResearchLab = (level: number) =>
  level >= 37 ? 4 : level >= 25 ? 3 : level >= 14 ? 2 : 1;
export const skillPointsForRank = (lv: number) =>
  Math.min(24, Math.max(0, Math.floor((lv - 1) / 2)));
export const skillRespecCost = (lv: number) => (lv <= 15 ? 0 : 15);

function schematicMatches(
  decodedMask: number,
  projectIdx: number,
  kind?: string,
): boolean {
  const mask = decodedMask >>> 0;
  if (mask === 0) {
    return false;
  }
  if ((mask & (1 << 5)) !== 0) {
    return true;
  }
  if (projectIdx >= HOOK_PROJECT) {
    return (mask & (1 << 4)) !== 0;
  }
  if (projectIdx >= ARMOR_PROJECT) {
    return false;
  }
  if (projectIdx < 4) {
    return (mask & (1 << 2)) !== 0;
  }
  const hit = CALIBER_GROUPS.find(
    ([k]) => kind !== undefined && k.includes(kind),
  );
  return hit ? (mask & (1 << hit[1])) !== 0 : false;
}

export function effectiveResearchCores(
  baseCores: number,
  decodedMask: number,
  projectIdx: number,
  kind?: string,
): number {
  if (projectIdx < 0 || projectIdx >= TOTAL_PROJECTS || baseCores <= 0) {
    return 0;
  }
  return schematicMatches(decodedMask, projectIdx, kind)
    ? Math.max(1, Math.ceil(baseCores / 2))
    : baseCores;
}

export const matDisplayName = (f: Frame, idx: number) =>
  f.Loot?.Entries.find((e) => e.ID === (M3_MAT_ORDER[idx] ?? ""))?.Name ??
  (M3_MAT_ORDER[idx] || `mat_${idx}`);

export function missingMatReason(f: Frame, costs?: number[]): string {
  const bank = f.Career?.MatBank ?? [];
  const i = M3_MAT_ORDER.findIndex(
    (_, idx) => (costs?.[idx] ?? 0) > (bank[idx] ?? 0),
  );
  return i >= 0 ? `Need ${costs?.[i]} ${matDisplayName(f, i)}` : "";
}

function costCheckReason(
  f: Frame,
  amber: number,
  cores: number,
  mats?: number[],
): string {
  if (f.Bank < amber) {
    return `Need ${amber} Amber`;
  }
  if ((f.Career?.Cores ?? 0) < cores) {
    return `Need ${cores} ${cores === 1 ? "Core" : "Cores"}`;
  }
  return missingMatReason(f, mats);
}

function upgradePrereqReason(f: Frame, next: StationLevelDef): string {
  if (careerRankM3(f) < next.MinRank) {
    return `Requires Real Lv ${next.MinRank}`;
  }
  if (popcount32(f.Career?.DecodedMask ?? 0) < next.SchematicsReq) {
    const noun =
      next.SchematicsReq === 1 ? "decoded schematic" : "decoded schematics";
    return `Requires ${next.SchematicsReq} ${noun}`;
  }
  return costCheckReason(f, next.Amber, next.Cores, next.MatCost);
}

export function canUpgradeStation(
  f: Frame,
  idx: number,
): { ok: boolean; reason: string; next?: StationLevelDef } {
  const st = f.Hideout?.Stations?.[idx];
  if (!st || idx < 0 || idx >= M3_STATION_NAMES.length) {
    return { ok: false, reason: "Unavailable" };
  }
  const cur = stationLevel(f.Career, idx);
  const next = cur >= 5 ? undefined : st.Levels[cur];
  if (!next) {
    return { ok: false, reason: "Max Level (5/5)" };
  }
  const reason = upgradePrereqReason(f, next);
  return { ok: !reason, reason, next };
}

function ownedRigTier(c: Career | undefined, kind: string): number {
  const map: Record<string, number | undefined> = {
    pack: c?.PackTier,
    cutter: c?.CutterTier,
    secure: c?.SecureTier,
  };
  return kind in map ? Math.max(1, map[kind] ?? 1) : 0;
}

export function canCraftM3(
  f: Frame,
  craft: CraftDef,
): { ok: boolean; reason: string } {
  const tier = ownedRigTier(f.Career, craft.Kind);
  if (tier > 0 && craft.Tier <= tier) {
    return { ok: false, reason: "Owned" };
  }
  if (stationLevel(f.Career, craft.Station) < craft.StationLv) {
    return {
      ok: false,
      reason: `Requires ${M3_STATION_NAMES[craft.Station] ?? "Station"} Lv ${craft.StationLv}`,
    };
  }
  if (careerRankM3(f) < craft.MinRank) {
    return { ok: false, reason: `Requires Real Lv ${craft.MinRank}` };
  }
  const reason = costCheckReason(f, craft.Amber, craft.Cores, craft.Mats);
  return { ok: !reason, reason };
}

export function sectorLockReasonM3(f: Frame, sec: SectorDef, p2p: boolean) {
  if (p2p) {
    return "";
  }
  if (careerRankM3(f) < sec.MinLevel) {
    return "Requires Real Level " + sec.MinLevel;
  }
  const needSurvey = sec.MinSurveyLv ?? 1;
  return stationLevel(f.Career, 3) < needSurvey
    ? "Requires Survey Command Lv " + needSurvey
    : "";
}

export const anomalyForSector = (
  f: Frame,
  sectorID: string,
): AnomalyView | undefined => (sectorID ? f.Anomalies?.[sectorID] : undefined);

export function codexSummary(f: Frame): CodexSummary {
  const c = f.Career;
  const s = popcount32(c?.SectorsVisited ?? 0);
  const r = popcount32(c?.RelicMask ?? 0);
  const d = popcount32(c?.DecodedMask ?? 0);
  const ch = Math.max(0, c?.ChapterStage ?? 0);
  const claims = (c?.CodexClaims ?? 0) >>> 0;
  const counts = [s, s, r, r, r, d, ch, ch];
  const milestones = CODEX_DEFS.map(
    ([name, detail, rewardAmber, rewardXP, target], index) => ({
      index,
      name,
      detail,
      rewardAmber,
      rewardXP,
      target,
      progress: Math.min(target, counts[index]),
      unlocked: counts[index] >= target,
      claimed: (claims & (1 << index)) !== 0,
    }),
  );
  return {
    sectorsVisited: s,
    sectorsTotal: f.Sectors?.length || 7,
    relicsFound: r,
    relicsTotal: M3_RELIC_ORDER.length,
    schematicsDecoded: d,
    chapterStage: ch,
    chaptersTotal: f.Chapters?.length || 24,
    milestones,
  };
}
