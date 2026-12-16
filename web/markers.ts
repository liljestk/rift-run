// Native-DPI 2D overlay for crisp icon-first world markers, pointers and callsigns.
import { bossMarkers } from "./boss";
import { drawPilotsOverlay } from "./actors";
import { height, scale, width } from "./art";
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

function gateColor(g: Gate) {
  const ratio = g.MaxHP > 0 ? Math.max(0, Math.min(1, g.HP / g.MaxHP)) : 1;
  if (ratio > 0.65) {
    return "#67ffda";
  }
  if (ratio > 0.3) {
    return "#ffd166";
  }
  return "#ff6b6b";
}

function cacheInfo(cache: CacheItem, f: Frame) {
  const plate = f.ArmorShop[cache.Armor - 1];
  const tool = plate ?? f.Tools[cache.Gear];
  const kind: CacheKind = cache.Drop
    ? "pack"
    : cache.Armor > 0
      ? "armor"
      : tool
        ? "weapon"
        : "amber";
  const color = tool?.Color ?? "#ffd174";
  const rare = Boolean(
    tool?.Grade && !["Common", "Uncommon"].includes(tool.Grade),
  );
  const title = tool?.Name ?? "◆ " + cache.Amber;
  return { kind, color, rare, title };
}

function drawGatesOverlay(
  c: Paint,
  f: Frame,
  eye: Point,
  kick: Kick,
  sx: number,
  sy: number,
  live: boolean,
) {
  const me = f.Players[f.ID];
  const hasHaul =
    live &&
    !document.body.classList.contains("touch") &&
    (me.Cargo > 0 || Boolean(me.Bag?.length) || me.Armor.some(Boolean));
  for (const g of f.Gates) {
    if (Math.abs(g.X - eye.X - 80) >= 95 || Math.abs(g.Y - eye.Y - 45) >= 60) {
      continue;
    }
    const pt = project(g.X, g.Y, eye, kick, sx, sy, scale);
    const inRange = hasHaul && Math.hypot(g.X - me.X, g.Y - me.Y) <= 8;
    drawGateBeacon(c, pt.x, pt.y - 36 * sy, gateColor(g), inRange);
  }
}

function drawCachesOverlay(
  c: Paint,
  f: Frame,
  eye: Point,
  kick: Kick,
  sx: number,
  sy: number,
  live: boolean,
) {
  const me = f.Players[f.ID];
  for (const cache of f.Caches) {
    const row = f.Rows[Math.floor(cache.Y) - f.Origin.Y];
    if (row?.[Math.floor(cache.X) - f.Origin.X] === "#") {
      continue;
    }
    const dist = Math.hypot(cache.X - me.X, cache.Y - me.Y);
    if (dist > 14) {
      continue;
    }
    const pt = project(cache.X, cache.Y, eye, kick, sx, sy, scale);
    const info = cacheInfo(cache, f);
    if (live && dist <= 4.2 && !document.body.classList.contains("touch")) {
      drawKeyPrompt(c, pt.x, pt.y - 20 * sy, "F", info.title, info.color);
    } else {
      drawCachePip(c, pt.x, pt.y - 16 * sy, info.kind, info.color, info.rare);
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
  if (me.Cargo > 0 || me.Bag?.length) {
    drawEdgePointer(c, me, f.Exit, "#82ffd2", "exit", 0.78, 34, cssW, cssH);
  }
  if (f.CoreHint && me.Cores === 0) {
    const coreDist = Math.hypot(f.CoreHint.X - me.X, f.CoreHint.Y - me.Y);
    if (me.Mission === 2 || coreDist < 190) {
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
  eye: Point,
  kick: Kick,
  sx: number,
  sy: number,
  now: number,
) {
  for (const core of f.Cores) {
    const bobY = core.Y + (Math.sin(now * 0.004) * 2) / scale;
    const pt = project(core.X, bobY, eye, kick, sx, sy, scale);
    drawCoreMarker(ctx, pt.x, pt.y, now);
  }
  for (const [id, p] of Object.entries(f.Players)) {
    if (p.Status !== "live" || !p.Name) {
      continue;
    }
    const pt = project(p.X, p.Y, eye, kick, sx, sy, scale);
    drawCallsign(ctx, pt.x, pt.y - 24 * sy, p.Name, id === f.ID);
  }
}

type OverlayState = { lastW: number; lastH: number; cleared: boolean };

function syncOverlay(
  overlay: HTMLCanvasElement,
  ctx: Paint,
  state: OverlayState,
  visible: boolean,
) {
  if (!visible) {
    if (!state.cleared) {
      ctx.setTransform(1, 0, 0, 1, 0, 0);
      ctx.clearRect(0, 0, overlay.width, overlay.height);
      state.cleared = true;
    }
    return null;
  }
  const cssW = overlay.clientWidth;
  const cssH = overlay.clientHeight;
  if (cssW <= 0 || cssH <= 0) {
    return null;
  }
  const dpr = Math.min(window.devicePixelRatio || 1, 2.5);
  const pw = Math.round(cssW * dpr);
  const ph = Math.round(cssH * dpr);
  if (pw !== state.lastW || ph !== state.lastH) {
    overlay.width = pw;
    overlay.height = ph;
    state.lastW = pw;
    state.lastH = ph;
  }
  ctx.setTransform(dpr, 0, 0, dpr, 0, 0);
  ctx.clearRect(0, 0, cssW, cssH);
  state.cleared = false;
  return { cssW, cssH };
}

export function createMarkers(view: HTMLCanvasElement) {
  const overlay =
    view.parentElement?.querySelector<HTMLCanvasElement>("#overlay");
  const ctx = overlay?.getContext("2d");
  const state: OverlayState = { lastW: 0, lastH: 0, cleared: true };

  return (
    f: Frame,
    showMap: boolean,
    eye: Point,
    kick: Kick,
    now: number,
    visible: boolean,
    aim: Point,
  ) => {
    if (!overlay || !ctx) {
      return;
    }
    const size = syncOverlay(overlay, ctx, state, visible);
    if (!size) {
      return;
    }
    const sx = size.cssW / width;
    const sy = size.cssH / height;
    const live = f.Players[f.ID].Status === "live";
    drawPilotsOverlay(ctx, f, eye, kick, sx, sy, now, aim);
    drawGatesOverlay(ctx, f, eye, kick, sx, sy, live);
    drawCachesOverlay(ctx, f, eye, kick, sx, sy, live);
    drawActorsOverlay(ctx, f, eye, kick, sx, sy, now);
    if (!showMap && f.Boss) {
      const me = f.Players[f.ID];
      const focus = f.Players[me.WatchID ?? ""] ?? me;
      bossMarkers(ctx, f.Boss, eye, focus, size.cssW, size.cssH, now);
    }
    if (live && !showMap) {
      drawEdgePointers(ctx, f, now, size.cssW, size.cssH);
    }
  };
}
