// Campaign text, elite nameplates and the High Voltage cell route. The server
// owns credit and stage commits; these helpers only describe received state.
import { scale } from "./art";
import { drawEdgePointer, project } from "./marker_icons";
import type { Frame, Point } from "./scene";
import "./campaign.css";

type Paint = CanvasRenderingContext2D;
type Kick = { x: number; y: number };

export type CampaignStage = {
  ID: string;
  Objective: string;
  Name: string;
  Goal: string;
  Unlock: string;
};

export type Objectives = {
  Campaign?: CampaignStage[];
  CampaignStage?: number;
  Power?: { Cell: Point; Receiver: Point } | null;
};

const cellColor = "#ffe066";
const eliteColor = "#ff8f69";

function offline() {
  return document.body.classList.contains("p2p");
}

// Lobby line for the committed stage. Offline P2P keeps no campaign progress.
export function campaignBrief(f: Frame, vault: boolean, real: boolean) {
  const stages = f.Campaign ?? [];
  const at = f.CampaignStage ?? 0;
  if (!stages.length || offline()) {
    return "";
  }
  if (at >= stages.length) {
    return "Frostline complete";
  }
  const s = stages[at];
  const title = at + 1 + "/" + stages.length + " " + s.Name;
  if (s.Objective === "guardian") {
    if (real && (f.RealTier ?? 1) < 3) {
      return title + " · Requires Fast or Real Depths";
    }
  } else if (vault && s.Objective !== "finds") {
    return title + " · Requires Frontier";
  }
  const next = stages[at + 1];
  return title + " · " + s.Goal + (next ? " · Next up, " + next.Name : "");
}

// Live HUD text for the stage carried into this raid.
export function campaignStatus(f: Frame) {
  const me = f.Players[f.ID];
  const stages = f.Campaign ?? [];
  const stage = me.Stage ?? 0;
  if (stage >= stages.length || offline()) {
    return "";
  }
  const name = stages[stage].Name;
  if (me.StageDone) {
    return name + " ✓ Extract to commit";
  }
  if (me.StageBlocked) {
    return name + " · Unavailable this raid";
  }
  return name + " · " + stages[stage].Goal;
}

function label(c: Paint, x: number, y: number, text: string, color: string) {
  c.save();
  c.font = '700 11px "IBM Plex Mono", monospace';
  c.textAlign = "center";
  c.textBaseline = "bottom";
  c.lineJoin = "round";
  c.lineWidth = 3.2;
  c.strokeStyle = "rgba(8, 16, 24, 0.9)";
  c.strokeText(text, Math.round(x), Math.round(y));
  c.fillStyle = color;
  c.fillText(text, Math.round(x), Math.round(y));
  c.restore();
}

export function missionMarkers(
  c: Paint,
  f: Frame,
  eye: Point,
  kick: Kick,
  sx: number,
  sy: number,
) {
  for (const d of f.Drones) {
    if (d.Elite) {
      const pt = project(d.X, d.Y, eye, kick, sx, sy, scale);
      label(c, pt.x, pt.y - 26 * sy, "☠ " + d.Elite, eliteColor);
    }
  }
  const power = f.Power;
  if (!power) {
    return;
  }
  const me = f.Players[f.ID];
  const spot = me.Cell ? power.Receiver : power.Cell;
  const pt = project(spot.X, spot.Y, eye, kick, sx, sy, scale);
  label(
    c,
    pt.x,
    pt.y - 18 * sy,
    me.Cell ? "⚡ Receiver" : "⚡ Power cell",
    cellColor,
  );
}

export function missionPointers(c: Paint, f: Frame, w: number, h: number) {
  const power = f.Power;
  if (!power) {
    return;
  }
  const me = f.Players[f.ID];
  const target = me.Cell ? power.Receiver : power.Cell;
  drawEdgePointer(c, me, target, cellColor, "target", 0.85, 30, w, h);
}
