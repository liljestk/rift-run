// Pure Milestone 5 (Endgame & Living World) types and calculation helpers.
// Zero DOM, CSS, or Canvas imports so Node unit tests import this directly.
import type { AnomalyView } from "./catalog";

export type RiftRankDef = {
  Rank: number;
  ID: string;
  Code: string;
  Name: string;
  Detail: string;
  YieldPct: number;
  ExtraElites: number;
  BossHPMult: number;
  BossCoolScale: number;
  BossLeashBonus: number;
  Anomalies: number;
  RestrictExits: boolean;
  WaveScale: number;
  ApexBoss: boolean;
  BonusRelics: number;
};

export type OpStageReward = {
  Amber: number;
  XP: number;
  Alloy?: number;
  Cores?: number;
  Shards?: number;
};

export type OperationDef = {
  ID: string;
  Name: string;
  SectorID: string;
  MinRank: number;
  MinSurveyLv: number;
  Detail: string;
  Stages: string[];
  StageRewards: OpStageReward[];
};

export type ProjectReward = {
  Amber: number;
  Alloy?: number;
  Cores?: number;
  Shards?: number;
  Cryo?: number;
  Basalt?: number;
};

export type ProjectDef = {
  ID: string;
  Name: string;
  Detail: string;
  Event: string;
  BasePerPilot: number;
  Reward: ProjectReward;
  ConsequenceKind: string;
  ConsequenceDetail: string;
  ConsequenceSec: number;
};

export type EndgameCatalog = {
  Version: number;
  RiftRanks: RiftRankDef[];
  Operations: OperationDef[];
  Projects: ProjectDef[];
};

export type DeepView = {
  Rank: number;
  Code: string;
  Name: string;
  YieldPct: number;
  RestrictExits: boolean;
  ApexBoss: boolean;
  Anomalies?: AnomalyView[];
};

export type OperationView = {
  OpID: number;
  ID: string;
  Name: string;
  SectorID: string;
  Stage: number;
  StageGoal: string;
  Done: boolean;
  Located: boolean;
  HoldPct?: number;
  Target?: { X: number; Y: number } | null;
  TargetLabel?: string;
  SectorActive: boolean;
};

export type CommunityClaimable = {
  Cycle: number;
  DefID: string;
  Name: string;
  Reward: ProjectReward;
};

export type CommunityView = {
  Cycle: number;
  DefID: string;
  Name: string;
  Detail: string;
  Event: string;
  StartUnix: number;
  EndUnix: number;
  ActivePilots: number;
  Target: number;
  Progress: number;
  Status: string;
  MyContrib: number;
  Reward: ProjectReward;
  ConsequenceKind?: string;
  ConsequenceDetail?: string;
  ConsequenceUntil?: number;
  Claimable?: CommunityClaimable[];
};

export type M5Frame = {
  Endgame?: EndgameCatalog;
  Community?: CommunityView | null;
  Deep?: DeepView | null;
  Op?: OperationView | null;
};

export type M5RunReport = {
  RiftRank?: number;
  RiftUnlocked?: number;
  OpID?: number;
  OpStage?: number;
  OpDone?: boolean;
  OpCompleted?: boolean;
  OpRewardAmber?: number;
  OpRewardXP?: number;
  ProjectContrib?: number;
  ProjectCycle?: number;
};

type CareerLike = {
  RealXP?: number;
  RiftRank?: number;
  ChapterStage?: number;
  Journal?: { BossKills?: number };
};

export function computeEffectiveRiftRank(
  career: CareerLike | undefined,
  level: number,
): number {
  if (!career) {
    return 0;
  }
  const saved = Math.min(5, Math.max(0, Math.trunc(career.RiftRank ?? 0)));
  if (saved > 0) {
    return saved;
  }
  if (
    level >= 40 ||
    (career.ChapterStage ?? 0) >= 24 ||
    (career.Journal?.BossKills ?? 0) >= 1
  ) {
    return 1;
  }
  return 0;
}

export function riftRankLockReason(
  unlocked: number,
  targetRank: number,
  isP2P: boolean,
): string {
  if (targetRank <= 0 || isP2P) {
    return "";
  }
  if (unlocked <= 0) {
    return "Reach Rank 40, finish Chapter 4, or slay a Guardian to unlock Deep Frontier";
  }
  if (targetRank > unlocked) {
    return `Defeat The Warden and extract Core/Relic at Rift Rank ${targetRank - 1} first`;
  }
  return "";
}

export function operationLockReason(
  op: OperationDef,
  level: number,
  surveyLv: number,
  isP2P: boolean,
): string {
  if (isP2P) {
    return "";
  }
  if (level < op.MinRank) {
    return `Requires Rank ${op.MinRank}`;
  }
  if (surveyLv < op.MinSurveyLv) {
    return `Requires Survey Command Lv ${op.MinSurveyLv}`;
  }
  return "";
}

export function projectProgressPct(progress: number, target: number): number {
  if (target <= 0 || progress <= 0) {
    return 0;
  }
  return Math.min(100, Math.floor((progress * 100) / target));
}

export function formatProjectCountdown(
  endUnix: number,
  nowSec = Math.floor(Date.now() / 1000),
): string {
  const sec = Math.max(0, Math.floor(endUnix - nowSec));
  if (sec >= 3600) {
    const h = Math.floor(sec / 3600);
    const m = Math.floor((sec % 3600) / 60);
    return `${h}h ${String(m).padStart(2, "0")}m`;
  }
  const m = Math.floor(sec / 60);
  return `${m}m ${String(sec % 60).padStart(2, "0")}s`;
}

export function formatCommunityReward(r: ProjectReward): string {
  const parts: string[] = [];
  if (r.Amber > 0) {
    parts.push(`+${r.Amber} ◆`);
  }
  if (r.Cores && r.Cores > 0) {
    parts.push(`+${r.Cores} Cores`);
  }
  if (r.Alloy && r.Alloy > 0) {
    parts.push(`+${r.Alloy} Alloy`);
  }
  if (r.Cryo && r.Cryo > 0) {
    parts.push(`+${r.Cryo} Cryo`);
  }
  if (r.Basalt && r.Basalt > 0) {
    parts.push(`+${r.Basalt} Basalt`);
  }
  if (r.Shards && r.Shards > 0) {
    parts.push(`+${r.Shards} Shards`);
  }
  return parts.join(" · ");
}

export function applySupplyFee(
  basePrice: number,
  consequenceKind: string | undefined,
): number {
  if (basePrice <= 0 || consequenceKind !== "supply_fee") {
    return basePrice;
  }
  return Math.max(1, Math.floor((basePrice * 110 + 50) / 100));
}
