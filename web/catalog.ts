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

export type LootItemDef = {
  ID: string;
  Name: string;
  Category: string;
  Caliber?: string;
  Detail: string;
  Color: string;
  StackMax: number;
  StashStack: number;
  Value: number;
  Power?: number;
  SecureAllowed?: boolean;
  Apex?: boolean;
  Sectors?: string[];
};

export type LootCatalog = { Version: number; Entries: LootItemDef[] };

export type PackItem = {
  DefID: string;
  Category: string;
  ToolID: number;
  ArmorID: number;
  Qty: number;
  Strength: number;
  Mods: string[];
  Lining: string;
  Loaded?: number;
  Reserve?: number;
  HasAmmo?: boolean;
};

export type ModdedCopy = {
  UID: string;
  Kind: string;
  ItemID: number;
  Mods: string[];
  Lining: string;
};

export type PackView = {
  Capacity: number;
  Items: PackItem[];
  SecureCap: number;
  Secure: PackItem[];
  Belt: PackItem[];
  Headlamp: boolean;
  CutterTier: number;
  StowTicks: number;
  MedTicks: number;
};

export type ContainerView = {
  ID: number;
  Kind: string;
  X: number;
  Y: number;
  Locked: boolean;
  KeyID: string;
  Items: PackItem[];
  Corpse: boolean;
};

export type FlareView = { ID: number; X: number; Y: number; Ticks: number };

export type SmokeView = {
  ID: number;
  X: number;
  Y: number;
  Radius: number;
  Ticks: number;
};

export type M2Frame = {
  Loot?: LootCatalog;
  Pack?: PackView;
  Containers?: ContainerView[];
  Flares?: FlareView[];
  Smokes?: SmokeView[];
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
