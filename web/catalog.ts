export type SectorDef = {
  ID: string;
  Name: string;
  Chapter: number;
  MinLevel: number;
  Tier: number;
  Biome: string;
  SecondaryBiome: string;
  Threat: string;
  Materials: string[];
  POIs: string[];
  MapX: number;
  MapY: number;
  HasMagma: boolean;
  HasGuardian: boolean;
  Detail: string;
};

export type Entryway = {
  Kind: string;
  SurfaceX: number;
  SurfaceY: number;
  BottomX: number;
  BottomY: number;
};

export type SurgeView = {
  Phase: number;
  Label?: string;
  OvertimeSec?: number;
  Sealing?: number[];
  Final?: number[];
};

type Item = {
  Kind: string;
  Blast: number;
  Damage: number;
  Clip: number;
  Reload: number;
  Grade: string;
  Price: number;
  Name: string;
  Detail: string;
  Color: string;
  Reach: number;
};

export type Catalog = {
  RouteXP?: {
    Clears: number;
    Full: number;
    Explore: number;
    Core: number;
    Recovery: number;
  };
  RealTier?: number;
  Repeats?: number;
  Formats: { Name: string; Seconds: number; RealSeconds?: number }[];
  Sectors?: SectorDef[];
  Contracts: {
    Name: string;
    Goal: string;
    Target: number;
    Bonus: number;
    Objective: string;
    Fallback?: string;
  }[];
  Tools: Item[];
  RealStarter?: number;
  Suits: { Name: string; Detail: string }[];
  Earned: number;
  Stash: number[];
  Completed: number;
};
