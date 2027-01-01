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
