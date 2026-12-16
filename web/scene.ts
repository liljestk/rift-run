// Orthographic Three.js layers. Static textures update only on world changes.
import { collapse, createShake, type Fractures } from "./collapse";
import type { Protection, Locker } from "./armor";
import { projectiles, type Pack, type Combat } from "./projectiles";
import type { District } from "./district";
import { encounters, type Challenge } from "./chase";
import type { Catalog } from "./briefing";
import { actors as drawActors } from "./actors";
import { createEffects, light, snowfall } from "./effects";
import type { Drone } from "./enemies";
import { createGore, type GoreEvent } from "./gore";
import { terrainPainter } from "./terrain";
import { biomeAt } from "./biomes";
import { createVistaSync } from "./vista";
import { navigation } from "./navigation";
import { createMarkers } from "./markers";
import { drawGates } from "./gates";
import * as T from "three";
import { surface, width, height, scale } from "./art";
export type Point = { X: number; Y: number };
export type Gate = Point & {
  HP: number;
  MaxHP: number;
  ID: number;
  Angle: number;
};
export type RunReport = {
  Outcome: string;
  Cause: string;
  KillerID: string;
  KillerGear: number;
  Amber: number;
  Bonus: number;
  Cores: number;
  Weapons: number[] | null;
  Armor: number[];
  Kills: number;
};
type Pilot = Point &
  Protection &
  Pack &
  Challenge & {
    Name: string;
    Anchor: Point | null;
    Length: number;
    Grounded: boolean;
    Fall: number;
    Facing: number;
    Bag: number[] | null;
    HP: number;
    Cargo: number;
    Hold: number;
    Status: string;
    Beam: Point | null;
    Report?: RunReport | null;
    WatchID?: string;
  };
export type Frame = Catalog &
  Fractures &
  Locker &
  Combat &
  District & {
    Gore?: GoreEvent[] | null;
    Cores: Point[];
    CoreHint: Point | null;
    Carrier: Point | null;
    CoreValue: number;
    Caches: (Point & {
      Armor: number;
      Strength: number;
      Gear: number;
      Amber: number;
      Drop: boolean;
    })[];
    Reach: number;
    Seed: number;
    Origin: Point;
    Size: Point;
    Gates: Gate[];
    Rows: string[];
    Players: Record<string, Pilot>;
    ID: string;
    Drones: Drone[];
    Boss:
      | (Point & { HP: number; MaxHP: number; Phase: number; State: string })
      | null;
    Ore: Point[];
    Exit: Gate;
    Ticks: number;
    Hz: number;
    HoldTicks: number;
    Bank: number;
    Name: string;
    Runs: number;
    HighlightID?: string;
  };

function layer(scene: T.Scene, z: number) {
  const ctx = surface();
  const map = new T.CanvasTexture(ctx.canvas);
  map.colorSpace = T.SRGBColorSpace;
  map.magFilter = T.LinearFilter;
  map.minFilter = T.LinearFilter;
  map.generateMipmaps = false;
  const plane = new T.Mesh(
    new T.PlaneGeometry(width, height),
    new T.MeshBasicMaterial({ map, transparent: true }),
  );
  plane.position.z = z;
  scene.add(plane);
  return { ctx, map, plane };
}

// Drop only framebuffer resolution after sustained misses. Retain the same aiming coordinates.
function pacing(renderer: T.WebGLRenderer) {
  let started = 0;
  let count = 0;
  let reduced = false;
  return (now: number, live: boolean) => {
    if (!live || !started || now - started > 1800) {
      started = now;
      count = 0;
      if (reduced && !live) {
        renderer.setSize(width, height, false);
        reduced = false;
      }
      return;
    }
    count++;
    const span = now - started;
    if (span < 850) {
      return;
    }
    const rate = (count * 1000) / span;
    if (!reduced && rate < 54) {
      renderer.setSize(768, 432, false);
      reduced = true;
    }
    started = now;
    count = 0;
  };
}

function positionBackdrop(
  background: ReturnType<typeof layer>,
  f: Frame,
  visible: boolean,
) {
  background.plane.scale.setScalar(visible ? 1.13 : 1);
  background.plane.position.x = visible
    ? 55 - (110 * f.Origin.X) / f.Size.X
    : 0;
  background.plane.position.y = visible
    ? -30 + (60 * f.Origin.Y) / f.Size.Y
    : 0;
}

function makeCamera() {
  const hw = width / 2;
  const hh = height / 2;
  const camera = new T.OrthographicCamera(-hw, hw, hh, -hh, 0.1, 10);
  camera.position.z = 5;
  return camera;
}

export function createView(canvas: HTMLCanvasElement) {
  const renderer = new T.WebGLRenderer({ canvas });
  renderer.setSize(width, height, false);
  const camera = makeCamera();
  const scene = new T.Scene();
  const background = layer(scene, 0);
  const terrain = layer(scene, 1);
  const actors = layer(scene, 2);
  const effects = createEffects();
  const gore = createGore();
  const debris = collapse();
  const shake = createShake();
  const pace = pacing(renderer);
  const paintMarkers = createMarkers(canvas);
  const paintTerrain = terrainPainter(terrain.ctx);
  const syncVista = createVistaSync(background.ctx, (redraw) => {
    background.map.needsUpdate = true;
    if (redraw) {
      renderer.render(scene, camera);
    }
  });
  let seed = -1;
  let prev: string[] = [];
  return (f: Frame, showMap: boolean, eye: Point, now: number, aim: Point) => {
    if (seed !== f.Seed || syncVista(biomeAt(f))) {
      prev = [];
      seed = f.Seed;
    }
    const status = f.Players[f.ID].Status;
    const live = status === "live";
    const visible = live || status === "spectating";
    pace(now, visible);
    positionBackdrop(background, f, visible);
    terrain.plane.visible = visible;
    actors.plane.visible = visible;
    if (visible && f.Materials.some((s, i) => s !== prev[i])) {
      paintTerrain(f);
      terrain.map.needsUpdate = true;
      prev = f.Materials;
    }
    const kick = live ? shake(f, now) : { x: 0, y: 0 };
    camera.position.set(kick.x, kick.y, 5);
    if (visible) {
      terrain.plane.position.x = Math.round((f.Origin.X - eye.X) * scale);
      terrain.plane.position.y = Math.round((eye.Y - f.Origin.Y) * scale);
      draw(actors.ctx, f, eye, now, effects, gore, debris);
      if (live) {
        navigation(actors.ctx, f, showMap, now);
        if (!showMap) {
          preview(actors.ctx, f, eye, aim);
        }
      }
    }
    actors.map.needsUpdate = true;
    renderer.render(scene, camera);
    paintMarkers(f, showMap, eye, kick, now, visible, aim);
  };
}

type Paint = CanvasRenderingContext2D;

function draw(
  c: Paint,
  f: Frame,
  eye: Point,
  now: number,
  effects: ReturnType<typeof createEffects>,
  gore: ReturnType<typeof createGore>,
  debris: ReturnType<typeof collapse>,
) {
  c.clearRect(0, 0, width, height);
  snowfall(c, f, now);
  c.save();
  c.translate(-Math.round(eye.X * scale), -Math.round(eye.Y * scale));
  debris(c, f, now);
  drawGates(c, f.Gates, eye);
  encounters(c, f, now);
  drawActors(c, f, now);
  gore.world(c, f, now);
  effects(c, f, now);
  projectiles(c, f);
  for (const p of Object.values(f.Players)) {
    if (!p.Beam || p.Status !== "live") {
      continue;
    }
    c.beginPath();
    c.moveTo(p.X * scale, p.Y * scale);
    c.lineTo(p.Beam.X * scale, p.Beam.Y * scale);
    c.strokeStyle = f.Tools[p.Gear].Color + "ad";
    c.lineWidth = 5;
    c.stroke();
    c.strokeStyle = f.Tools[p.Gear].Color;
    c.lineWidth = 1.5;
    c.stroke();
    light(c, p.X * scale, p.Y * scale, 47, "#ff8923", 0.72);
  }
  c.restore();
  gore.overlay(c, now);
}

// Preview the first visible surface. Only the server can attach a line.
function preview(c: Paint, f: Frame, eye: Point, aim: Point) {
  const me = f.Players[f.ID];
  if (me.Anchor) {
    return;
  }
  const angle = Math.atan2(eye.Y + aim.Y - me.Y, eye.X + aim.X - me.X);
  for (let t = 0.25; t <= f.Reach; t += 0.25) {
    const x = me.X + t * Math.cos(angle);
    const y = me.Y + t * Math.sin(angle);
    if (
      f.Rows[Math.floor(y) - f.Origin.Y]?.[Math.floor(x) - f.Origin.X] !== "#"
    ) {
      continue;
    }
    c.save();
    c.beginPath();
    c.arc((x - eye.X) * scale, (y - eye.Y) * scale, 4, 0, Math.PI * 2);
    c.strokeStyle = "#102029";
    c.lineWidth = 2.8;
    c.stroke();
    c.strokeStyle = "#85ffed";
    c.lineWidth = 1.3;
    c.stroke();
    c.restore();
    return;
  }
}
