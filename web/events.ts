import { breathSeconds } from "./armor";
import type { Frame, Point } from "./scene";
import { rank, itemName, needed } from "./rank";

type Prize = { Kind: string; Target: string; Item: number; Amount: number };
type Posting = { ID: string; Start: number; End: number; Reward: Prize };
export type Claim = { ID: string; Posting: string; Reward: Prize };
export type Exposure = {
  Case?: boolean;
  AirUsed?: number;
  Burn?: number;
  Chill?: number;
  Heat?: number;
  Wet?: number;
  ElementWait?: number;
  Explored?: number;
  Hidden?: boolean;
};
export type RegionState = {
  Regions?: {
    Name: string;
    Level: number;
    Minutes: number;
    Terrain: string;
    Finds: string;
  }[];
  Elements?: { Tools: { ID: string; Name: string; Cooldown: number }[] };
  Tier: number;
  Layers?: {
    Left: number;
    Right: number;
    Floor: number;
    Hazard: number;
    Pool: number;
    Span: number;
  }[];
  Fluids?: {
    X: number;
    Y: number;
    Width: number;
    Kind: number;
    Life: number;
  }[];
  Sources?: (Point & { Kind: number; Wait: number })[];
  Board?: { Current: Posting; Next: Posting; Now: number };
  Case?: Point & {
    Posting: string;
    Reward: Prize;
    Opens: number;
    State: string;
    Carrier: string;
    Winner: string;
  };
};
function prizeName(f: Frame, v: Prize) {
  const plan = f.Workshop?.Recipes[v.Target];
  if (v.Kind === "practice") {
    return "the practice case";
  }
  if (!plan) {
    return v.Amount + " " + v.Kind;
  }
  return (
    itemName(f, plan) +
    (v.Kind === "weapon" ? " · " + f.Tools[v.Item].Kind : "")
  );
}
export function prizeDetail(f: Frame, v: Prize) {
  const lock = needed(f, v.Target);
  return prizeName(f, v) + (lock ? " · Real requires " + lock : "");
}
function part(parent: HTMLElement, tag: string, txt: string) {
  const el = document.createElement(tag);
  el.textContent = txt;
  parent.append(el);
  return el;
}
function local(t: number) {
  return new Date(t * 1000).toLocaleTimeString([], {
    hour: "2-digit",
    minute: "2-digit",
  });
}
function region(f: Frame, box: HTMLElement, vault: boolean) {
  const levels = f.Regions!;
  const minutes = Math.floor((f.Career?.ActiveTicks ?? 0) / f.Hz / 60);
  const index =
    levels.filter((t) => rank(f) >= t.Level && minutes >= t.Minutes).length - 1;
  const here = levels[index],
    next = levels[index + 1];
  part(box, "small", here.Name + " · " + minutes + " active min");
  part(
    box,
    "strong",
    vault ? "Shallow vault · Two edge bunkers" : here.Terrain,
  );
  part(box, "span", here.Finds);
  if (next) {
    part(
      box,
      "em",
      next.Name +
        " opens at Real Lv " +
        next.Level +
        " and " +
        next.Minutes +
        " active min",
    );
  }
}
function contest(f: Frame, box: HTMLElement, mode: number) {
  const { Current, Next } = f.Board!;
  const route = f.Formats[mode];
  const delay =
    mode === 1 ? 15 : Math.min(45, Math.floor((route.Seconds * 45) / 420));
  part(
    box,
    "small",
    "Hourly case · " + local(Current.Start) + " – " + local(Current.End),
  );
  part(box, "strong", prizeName(f, Current.Reward));
  const lock = needed(f, Current.Reward.Target);
  if (lock) {
    part(box, "span", "Use in Real after " + lock);
  }
  part(
    box,
    "span",
    route.Name +
      " · Opens " +
      delay +
      "s into the raid. Reach the guarded case and extract to keep it.",
  );
  part(
    box,
    "em",
    "Next · " + local(Next.Start) + " · " + prizeDetail(f, Next.Reward),
  );
}
export function missionNews(f: Frame, real: boolean, mode: number) {
  const box = document.getElementById("posting");
  if (!box) {
    return;
  }
  box.replaceChildren();
  box.hidden = real ? !f.Regions : !f.Board;
  if (box.hidden) {
    return;
  }
  if (real) {
    region(f, box, mode === 1);
  } else {
    contest(f, box, mode);
  }
}
export function mastery(xp: number) {
  const medals = Math.floor((1 + Math.floor(xp / 10)) / 5);
  return medals ? " ✦" + medals : "";
}
export function warning(f: Frame) {
  const me = f.Players[f.ID];
  if (me.Heat) {
    return "LAVA · JUMP CLEAR";
  }
  if (me.AirUsed) {
    const left = Math.max(0, Math.ceil(breathSeconds(me) - me.AirUsed / f.Hz));
    return "AIR " + left + "s · SWIM UP";
  }
  if (me.Burn) {
    return "BURNING · FIND WATER";
  }
  if (me.Chill) {
    return "CHILLED · SLOWED";
  }
  return "";
}
export function caseText(f: Frame) {
  const c = f.Case;
  if (!c) {
    return "";
  }
  if (c.State === "paid") {
    return c.Winner + " won " + prizeName(f, c.Reward);
  }
  if (c.State === "saving") {
    return "Securing prize…";
  }
  if (c.State === "expired") {
    return "Case expired";
  }
  if (f.Players[f.ID].Case) {
    return c.Posting === "local"
      ? "Carrying practice case · Extract"
      : "Carrying case · Extract to keep";
  }
  const p = f.Players[f.ID];
  const tiles = Math.round(Math.hypot(p.X - c.X, p.Y - c.Y));
  const dir = c.X > p.X ? "→" : "←";
  const status = c.Opens
    ? "Opens in " + Math.ceil(c.Opens / f.Hz) + "s"
    : c.Carrier
      ? "Intercept"
      : c.State === "dropped"
        ? "Dropped"
        : "Pick up";
  return status + " · Case " + dir + " " + tiles;
}
