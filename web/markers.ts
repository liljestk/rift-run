import { runOverlayHud, runOverlayWorld } from "./rc_hooks";
import { casePing } from "./materials";
import { drawGamepadReticle, isGamepadMode, padGlyphs } from "./gamepad_hud";
import { cargo, cores, forGoal } from "./rank";
import { canExtract, exitLabel, hasCargo } from "./exits";
// Native-DPI 2D overlay for crisp icon-first world markers, pointers and callsigns.
import { bossMarkers } from "./boss";
import { drawPilotsOverlay } from "./actors";
import { scale } from "./art";
import { viewport, syncOverlay } from "./viewport";
import { surveyMap } from "./survey";
import { whiteout } from "./weather";
import { stationPrompt } from "./stations";
import { touchMap } from "./navigation";
import { missionMarkers, missionPointers } from "./objectives";
import { canSeePilotLabel, caveLights, type LightSample } from "./cave_lights";
import { cacheLoot } from "./chase";
import { gateHealth, gateNearView, gatePalette } from "./gates";
import {
  drawCachePip,
  drawCallsign,
  drawCoreMarker,
  drawEdgePointer,
  drawGateBeacon,
  drawKeyPrompt,
  project,
  type CacheKind,
  type Paint,
} from "./marker_icons";
import type { Frame, Gate, Point } from "./scene";

type Kick = { x: number; y: number };
type CacheItem = Frame["Caches"][number];

// Matches pickupRadius in inventory.go, in tiles.
const pickupRadius = 4;
// Show the core pointer within this many tiles unless a core contract is active.
const coreHintRange = 190;

function cacheInfo(cache: CacheItem, f: Frame) {
  const { tool, color, rare } = cacheLoot(cache, f);
  const kind: CacheKind = cache.Drop
    ? "pack"
    : cache.Armor > 0
      ? "armor"
      : tool
        ? "weapon"
        : "amber";
  const title =
    [
      tool ? tool.Grade + " " + tool.Name : "",
      cache.Cores ? cores(cache.Cores) : "",
      cargo(cache.Parts),
    ]
      .filter(Boolean)
      .join(" · ") || "◆ " + cache.Amber;
  const goal = forGoal(f, cache.Parts, cache.Cores);
  return {
    kind,
    color: goal ? "#7af7ff" : color,
    rare: goal || rare,
    title: goal ? "Goal · " + title : title,
  };
}

const showExitLabel = (g: Gate) =>
  Boolean(g.Kind || g.Wait || g.Sealed || (g.SealSec ?? 0) > 0);

const finalGateSet = (f: Frame) =>
  new Set(f.Surge?.Phase === 3 ? (f.Surge.Final ?? []) : []);

function drawGatesOverlay(c: Paint, f: Frame, v: Layer, live: boolean) {
  const offer =
    live && !document.body.classList.contains("touch") && canExtract(f);
  const finals = finalGateSet(f);
  for (const g of f.Gates) {
    if (!gateNearView(g, v.eye)) {
      continue;
    }
    const pt = project(g.X, g.Y, v.eye, v.kick, v.sx, v.sy, scale);
    const isFinal = finals.has(g.ID);
    const inRange = offer && !g.Sealed && f.Exit.ID === g.ID;
    if (showExitLabel(g)) {
      const ly = pt.y - (f.Real && !g.Kind ? 20 : 0) * v.sy;
      exitLabel(c, g, pt.x, ly, v.sy, f.Hz, inRange, isFinal);
    } else {
      const color = isFinal ? "#75ffdc" : gatePalette(gateHealth(g)).frame;
      const key = isGamepadMode() ? padGlyphs().use : "E";
      const y = pt.y - (f.Real ? 50 : 36) * v.sy;
      drawGateBeacon(c, pt.x, y, color, inRange, key);
    }
  }
}

function drawCachesOverlay(
  c: Paint,
  f: Frame,
  v: Layer,
  live: boolean,
  lightAt: LightSample,
) {
  const me = f.Players[f.ID];
  const scanned = (f.ScanUntil ?? 0) > 0;
  for (const cache of f.Caches) {
    const row = f.Rows[Math.floor(cache.Y) - f.Origin.Y];
    if (row?.[Math.floor(cache.X) - f.Origin.X] === "#") {
      continue;
    }
    const dist = Math.hypot(cache.X - me.X, cache.Y - me.Y);
    if (dist > 14 || (!scanned && lightAt(cache.X, cache.Y) < 0.08)) {
      continue;
    }
    const pt = project(cache.X, cache.Y, v.eye, v.kick, v.sx, v.sy, scale);
    const info = cacheInfo(cache, f);
    if (
      live &&
      dist <= pickupRadius &&
      !document.body.classList.contains("touch")
    ) {
      const key = isGamepadMode() ? padGlyphs().pick : "F";
      drawKeyPrompt(c, pt.x, pt.y - 20 * v.sy, key, info.title, info.color);
    } else {
      drawCachePip(c, pt.x, pt.y - 16 * v.sy, info.kind, info.color, info.rare);
    }
  }
}

function drawEdgePointers(
  c: Paint,
  f: Frame,
  now: number,
  cssW: number,
  cssH: number,
) {
  const me = f.Players[f.ID];
  if (hasCargo(f) && f.Exit.ID) {
    drawEdgePointer(c, me, f.Exit, "#82ffd2", "exit", 0.78, 34, cssW, cssH);
  }
  if (f.CoreHint && me.Cores === 0) {
    const coreDist = Math.hypot(f.CoreHint.X - me.X, f.CoreHint.Y - me.Y);
    const hunting = f.Contracts[me.Mission]?.Objective === "cores";
    if (hunting || coreDist < coreHintRange) {
      const pulse = 0.5 + 0.22 * Math.sin(now * 0.005);
      drawEdgePointer(
        c,
        me,
        f.CoreHint,
        "#dfa0ff",
        "core",
        pulse,
        28,
        cssW,
        cssH,
      );
    }
  }
  if (f.Carrier) {
    const pulse = 0.68 + 0.28 * Math.sin(now * 0.01);
    drawEdgePointer(
      c,
      me,
      f.Carrier,
      "#ff5cb8",
      "target",
      pulse,
      18,
      cssW,
      cssH,
    );
  }
}

function drawActorsOverlay(
  ctx: Paint,
  f: Frame,
  v: Layer,
  now: number,
  lightAt: LightSample,
) {
  for (const core of f.Cores) {
    const bobY = core.Y + (Math.sin(now * 0.004) * 2) / scale;
    const pt = project(core.X, bobY, v.eye, v.kick, v.sx, v.sy, scale);
    drawCoreMarker(ctx, pt.x, pt.y, now);
  }
  for (const [id, p] of Object.entries(f.Players)) {
    if (
      p.Status !== "live" ||
      !p.Name ||
      !canSeePilotLabel(f, id, p, lightAt) ||
      (id === f.ID && document.body.classList.contains("touch"))
    ) {
      continue;
    }
    const pt = project(p.X, p.Y, v.eye, v.kick, v.sx, v.sy, scale);
    drawCallsign(
      ctx,
      pt.x,
      pt.y - 24 * v.sy,
      p.Mastery ? p.Name + " ✦" + p.Mastery : p.Name,
      id === f.ID,
    );
  }
  missionMarkers(ctx, f, v.eye, v.kick, v.sx, v.sy);
}

type Layer = Parameters<typeof caveLights>[2];

// Actors draw first so cave darkness conceals unlit hostiles while HUD stays readable.
function drawWorldLayers(
  ctx: Paint,
  f: Frame,
  v: Layer,
  now: number,
  aim: Point,
  focus: Point,
  live: boolean,
) {
  drawPilotsOverlay(ctx, f, v.eye, v.kick, v.sx, v.sy, now, aim);
  const lightAt = caveLights(ctx, f, v, now, aim);
  whiteout(ctx, f, focus, v.eye, v.sx, v.sy);
  drawGatesOverlay(ctx, f, v, live);
  drawCachesOverlay(ctx, f, v, live, lightAt);
  drawActorsOverlay(ctx, f, v, now, lightAt);
  runOverlayWorld(ctx, f, v, now);
  if (live && isGamepadMode()) {
    drawGamepadReticle(ctx, f, v.eye, v.kick, v.sx, v.sy, aim);
  }
}

export function createMarkers(view: HTMLCanvasElement) {
  const overlay =
    view.parentElement?.querySelector<HTMLCanvasElement>("#overlay");
  const ctx = overlay?.getContext("2d");
  const state = { lastW: 0, lastH: 0, cleared: true };

  return (
    f: Frame,
    showMap: boolean,
    eye: Point,
    kick: Kick,
    now: number,
    visible: boolean,
    aim: Point,
    reduced: boolean,
  ) => {
    if (!overlay || !ctx) {
      return;
    }
    const size = syncOverlay(overlay, ctx, state, visible, reduced);
    if (!size) {
      return;
    }
    const { cssW: w, cssH: h } = size;
    const { x, y, sx, sy, touch, focus } = viewport(view, f, eye, w, h);
    ctx.save();
    ctx.translate(x, y);
    const live = f.Players[f.ID].Status === "live";
    const layer = { eye, kick, sx, sy, x, y, w, h };
    drawWorldLayers(ctx, f, layer, now, aim, focus, live);
    ctx.restore();
    if (showMap && live) {
      if (f.Chart) {
        surveyMap(ctx, f, w, h, touch, now);
      } else if (touch) {
        touchMap(ctx, f, now, w, h);
      }
    }
    if (!showMap && f.Boss) {
      const center = {
        X: eye.X + (w / 2 - x) / (sx * scale),
        Y: eye.Y + (h / 2 - y) / (sy * scale),
      };
      bossMarkers(ctx, f.Boss, center, focus, w, h, now, sx * scale);
    }
    if (live && !showMap) {
      if (f.Action) {
        stationPrompt(ctx, f.Action, w, h, touch);
      }
      casePing(ctx, f, layer);
      runOverlayHud(ctx, f, w, h, touch, now);
      const inset = touch && h < 390 ? 105 : 0;
      ctx.save();
      ctx.translate(inset, 0);
      drawEdgePointers(ctx, f, now, w - 2 * inset, h);
      missionPointers(ctx, f, w - 2 * inset, h);
      ctx.restore();
    }
  };
}
