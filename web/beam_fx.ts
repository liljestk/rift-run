// High-DPI muzzle-origin plasma/laser beam renderer with smooth persistence and decay.
import { scale } from "./art";
import { biomes, biomeAt } from "./biomes";
import { clamp } from "./constants";
import { light } from "./effects";
import { reducedFlashes } from "./settings";
import type { PilotPose } from "./pilot_rig";
import type { Frame, Point } from "./scene";

type Paint = CanvasRenderingContext2D;
type ToolLike = {
  Name: string;
  Kind?: string;
  Color: string;
  Blast?: number;
  Damage?: number;
};

export const MUZZLE_BARREL_PX = 6.2;

export type BeamStyle = {
  color: string;
  lifeMs: number;
  outer: number;
  mid: number;
  core: number;
  muzzleRadius: number;
  flashRadius: number;
  flashRing: number;
  particles: number;
};

type BeamTrace = {
  from: Point;
  to: Point;
  style: BeamStyle;
  born: number;
  tick: number;
};

export function computeMuzzle(
  p: Point,
  pose: Pick<PilotPose, "frontHand" | "aimAngle" | "facing">,
): Point {
  const facing = pose.facing < 0 ? -1 : 1;
  const lx =
    (pose.frontHand.x + Math.cos(pose.aimAngle) * MUZZLE_BARREL_PX) * facing;
  const ly = pose.frontHand.y + Math.sin(pose.aimAngle) * MUZZLE_BARREL_PX;
  return { X: p.X + lx / scale, Y: p.Y + ly / scale };
}

function beamColor(tool: ToolLike, isNova: boolean, isFlare: boolean) {
  if (tool.Color.toLowerCase() !== "#e2edf0") {
    return tool.Color;
  }
  return isNova ? "#ff9b3d" : isFlare ? "#ffbe55" : "#56e6ff";
}

function makeBeam(
  color: string,
  lifeMs: number,
  outer: number,
  mid: number,
  core: number,
  muzzleRadius: number,
  flashRadius: number,
  flashRing: number,
  particles: number,
): BeamStyle {
  return {
    color,
    lifeMs,
    outer,
    mid,
    core,
    muzzleRadius,
    flashRadius,
    flashRing,
    particles,
  };
}

export function beamStyle(tool?: ToolLike): BeamStyle {
  if (!tool || tool.Kind) {
    return makeBeam("#5ce8ff", 125, 4.2, 2.0, 0.95, 14, 28, 9, 16);
  }
  const isNova = tool.Name.includes("Nova") || (tool.Blast ?? 0) >= 5;
  const isLance = tool.Name.includes("Lance") || (tool.Damage ?? 0) >= 26;
  const isFlare = tool.Name.includes("Flare");
  const color = beamColor(tool, isNova, isFlare);
  if (isNova) {
    return makeBeam(color, 165, 6.4, 3.0, 1.35, 18, 62, 22, 26);
  }
  if (isLance) {
    return makeBeam(color, 160, 5.6, 2.6, 1.2, 17, 36, 13, 20);
  }
  return makeBeam(color, isFlare ? 120 : 130, 4.6, 2.1, 1.0, 16, 30, 10, 18);
}

function rgbTone(rgb: [number, number, number], delta: number) {
  const ch = (v: number) => Math.max(0, Math.min(255, Math.round(v + delta)));
  return `rgb(${ch(rgb[0])},${ch(rgb[1])},${ch(rgb[2])})`;
}

const sampleOffsets = [
  [0, 0],
  [1, 0],
  [-1, 0],
  [0, 1],
  [0, -1],
];

export function impactChips(f: Frame, beam: Point): [string, string, string] {
  const style = biomes[biomeAt(f, beam.X)];
  const col = Math.floor(beam.X) - f.Origin.X;
  const row = Math.floor(beam.Y) - f.Origin.Y;
  let mat = 35;
  for (const [dx, dy] of sampleOffsets) {
    const ch = f.Materials[row + dy]?.charCodeAt(col + dx) ?? 46;
    if (ch !== 46) {
      mat = ch;
      break;
    }
  }
  if (mat === 115) {
    return [style.ledgeTop, style.cap, style.ledgeMid];
  }
  if (mat === 97) {
    return [style.sandEdge, style.sand, style.ledgeShadow];
  }
  if (mat === 98) {
    return [style.brick, style.ledgeMid, style.outline];
  }
  return [
    rgbTone(style.rock, 34),
    rgbTone(style.rock, 0),
    rgbTone(style.rock, -16),
  ];
}

function drawMuzzleFlare(
  c: Paint,
  x0: number,
  y0: number,
  angle: number,
  style: BeamStyle,
  alpha: number,
  taper: number,
) {
  const r = style.muzzleRadius * (0.65 + 0.35 * taper);
  light(c, x0, y0, r, style.color, alpha * 0.72);
  c.save();
  c.translate(x0, y0);
  c.rotate(angle);
  c.globalCompositeOperation = "lighter";
  c.globalAlpha = alpha * (reducedFlashes() ? 0.35 : 0.85);
  c.strokeStyle = style.color;
  c.lineWidth = 1.4 * taper;
  const streak = 5.5 * taper;
  c.beginPath();
  c.moveTo(0, -streak);
  c.lineTo(0, streak);
  c.stroke();
  c.globalCompositeOperation = "source-over";
  c.fillStyle = "#ffffff";
  c.beginPath();
  c.arc(0, 0, 2.3 * taper, 0, Math.PI * 2);
  c.fill();
  c.restore();
}

function drawTrace(c: Paint, trace: BeamTrace, now: number) {
  const u = clamp(1 - (now - trace.born) / trace.style.lifeMs, 0, 1);
  if (u <= 0) {
    return;
  }
  const x0 = trace.from.X * scale;
  const y0 = trace.from.Y * scale;
  const x1 = trace.to.X * scale;
  const y1 = trace.to.Y * scale;
  const dx = x1 - x0;
  const dy = y1 - y0;
  if (Math.hypot(dx, dy) < 0.5) {
    return;
  }
  const alpha = Math.pow(u, 1.3);
  const taper = 0.35 + 0.65 * u;
  const flashMul = reducedFlashes() ? 0.45 : 1;
  c.save();
  c.lineCap = "round";
  c.globalCompositeOperation = "lighter";
  c.globalAlpha = alpha * 0.42 * flashMul;
  c.strokeStyle = trace.style.color;
  c.lineWidth = trace.style.outer * taper;
  c.beginPath();
  c.moveTo(x0, y0);
  c.lineTo(x1, y1);
  c.stroke();
  c.globalAlpha = alpha * 0.86;
  c.lineWidth = trace.style.mid * taper;
  c.beginPath();
  c.moveTo(x0, y0);
  c.lineTo(x1, y1);
  c.stroke();
  c.globalCompositeOperation = "source-over";
  c.globalAlpha = Math.min(1, alpha * 1.1);
  c.strokeStyle = "#ffffff";
  c.lineWidth = trace.style.core * taper;
  c.beginPath();
  c.moveTo(x0, y0);
  c.lineTo(x1, y1);
  c.stroke();
  c.restore();
  drawMuzzleFlare(c, x0, y0, Math.atan2(dy, dx), trace.style, alpha, taper);
  light(c, x1, y1, 9 * taper, trace.style.color, alpha * 0.55);
}

export function createBeamFx() {
  const traces = new Map<string, BeamTrace>();
  let lastSeed = -1;
  return {
    prune(f: Frame, now: number) {
      if (f.Seed !== lastSeed) {
        traces.clear();
        lastSeed = f.Seed;
        return;
      }
      for (const [id, tr] of traces) {
        if (now - tr.born >= tr.style.lifeMs || now < tr.born) {
          traces.delete(id);
        }
      }
    },
    syncPilot(
      f: Frame,
      id: string,
      p: Frame["Players"][string],
      pose: PilotPose,
      now: number,
    ) {
      const muzzle = computeMuzzle(p, pose);
      const existing = traces.get(id);
      if (p.Beam && (!existing || existing.tick !== f.Ticks)) {
        traces.set(id, {
          from: muzzle,
          to: { X: p.Beam.X, Y: p.Beam.Y },
          style: beamStyle(f.Tools[p.Gear]),
          born: now,
          tick: f.Ticks,
        });
        return;
      }
      if (
        existing &&
        Math.hypot(muzzle.X - existing.from.X, muzzle.Y - existing.from.Y) < 6
      ) {
        existing.from = muzzle;
      }
    },
    draw(c: Paint, now: number) {
      for (const tr of traces.values()) {
        drawTrace(c, tr, now);
      }
    },
  };
}
