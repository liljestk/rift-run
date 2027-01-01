import {
  runWorldDraw,
  type BossHUD,
  type DynamicEventView,
  type GadgetDef,
  type NamedDef,
  type RemoteChargeView,
  type SignalPing,
  type SkillDef,
} from "./rc_hooks";
export type {
  BossHUD,
  DynamicEventView,
  GadgetDef,
  NamedDef,
  RemoteChargeView,
  SignalPing,
  SkillDef,
} from "./rc_hooks";
import { preview } from "./rope_preview";
// Orthographic Three.js layers. Static textures update only on world changes.
import { collapse, createShake, type Fractures } from "./collapse";
import type { Career, Parts, Workshop } from "./rank";
import type { Protection, Locker } from "./armor";
import { projectiles, type Pack, type Combat } from "./projectiles";
import type { District } from "./district";
import { encounters, type Challenge } from "./chase";
import type { Catalog } from "./briefing";
import type { DepthLayer } from "./depth";
import type { Objectives } from "./objectives";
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
import { materials } from "./materials";
import { drawStations } from "./stations";
import type { Weather } from "./weather";
import { compositor } from "./compositor";
import { width, height, scale, camWidth, camHeight } from "./art";
import type { Claim, Exposure, RegionState } from "./events";
export type Point = { X: number; Y: number };
export type Gate = Point & {
  Kind?: "lift" | "maintenance" | "recovery";
  Wait?: number;
  HP: number;
  MaxHP: number;
  ID: number;
  Angle: number;
};
export type RunReport = {
  Retreat?: boolean;
  Jammed?: boolean;
  DeepCache?: boolean;
  Broken?: { Item: number; Cause: string }[];
  Claim?: Claim;
  Breakdown?: {
    Field: number;
    Extraction: number;
    Contract: number;
    Campaign: number;
    Guardian: number;
  };
  Parts: Parts;
  PackedArmor?: number[];
  ActiveTicks: number;
  StartLevel: number;
  Grapple: boolean;
  Gadget?: number;
  GadgetCharges?: number;
  XP: number;
  Outcome: string;
  Cause: string;
  KillerID: string;
  KillerGear: number;
  Amber: number;
  Bonus: number;
  CoreBonus?: number;
  Cores: number;
  Weapons: number[] | null;
  Armor: number[];
  Kills: number;
};
type Pilot = Point &
  Exposure &
  Protection &
  Pack &
  Challenge & {
    Name: string;
    Mastery?: number;
    Tail?: Point;
    OnRope?: boolean;
    Throw?: Point;
    Anchor: Point | null;
    Length: number;
    Grounded: boolean;
    Fall: number;
    Facing: number;
    Bag: number[] | null;
    Grapple?: boolean;
    Gadget?: number;
    GadgetCharges?: number;
    Parts: Parts;
    PackedArmor?: number[];
    HP: number;
    Cargo: number;
    Hold: number;
    Status: string;
    Beam: Point | null;
    Report?: RunReport | null;
    WatchID?: string;
  };
export type Frame = RegionState &
  Catalog &
  DepthLayer &
  Objectives &
  Weather &
  Fractures &
  Locker &
  Combat &
  District & {
    Return?: { XP: number; Retreat?: boolean };
    Gore?: GoreEvent[] | null;
    Cores: Point[];
    CoreHint: Point | null;
    Carrier: Point | null;
    CoreValue: number;
    Workshop?: Workshop;
    Career: Career;
    WorkAck?: string;
    WorkError?: string;
    Caches: (Point & {
      Parts: Parts;
      Cores?: number;
      Gadget?: number;
      GadgetCharges?: number;
      Recorder?: boolean;
      Armor: number;
      Strength: number;
      Gear: number;
      Amber: number;
      Drop: boolean;
    })[];
    Skills?: SkillDef[];
    Gadgets?: GadgetDef[];
    Named?: NamedDef[];
    Signals?: SignalPing[] | null;
    Events?: DynamicEventView[] | null;
    Charges?: RemoteChargeView[] | null;
    ScanUntil?: number;
    XP: number;
    Real: boolean;
    Reach: number;
    Seed: number;
    Origin: Point;
    Size: Point;
    Gates: Gate[];
    Rows: string[];
    Players: Record<string, Pilot>;
    ID: string;
    Drones: Drone[];
    Boss: BossHUD | null;
    Ore: Point[];
    Exit: Gate;
    CanExtract?: boolean;
    Ticks: number;
    Hz: number;
    HoldTicks: number;
    Bank: number;
    Name: string;
    Runs: number;
    HighlightID?: string;
  };

function positionBackdrop(
  background: ReturnType<typeof compositor>["background"],
  f: Frame,
  eye: Point,
  visible: boolean,
) {
  background.plane.scale.setScalar(visible ? 1.13 : 1);
  background.plane.position.x = visible ? 55 - (110 * eye.X) / f.Size.X : 0;
  background.plane.position.y = visible ? -30 + (60 * eye.Y) / f.Size.Y : 0;
}

export function createView(canvas: HTMLCanvasElement) {
  const { camera, background, terrain, actors, render, pace } =
    compositor(canvas);
  const effects = createEffects();
  const gore = createGore();
  const debris = collapse();
  const shake = createShake();

  const paintMarkers = createMarkers(canvas);
  const paintTerrain = terrainPainter(terrain.ctx);
  const syncVista = createVistaSync(background.ctx, (redraw) => {
    background.map.needsUpdate = true;
    if (redraw) {
      render();
    }
  });
  const offsetX = (width - camWidth) / 2;
  const offsetY = (camHeight - height) / 2;
  actors.plane.position.x = offsetX;
  actors.plane.position.y = offsetY;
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
    const reduced = pace(now, visible);
    positionBackdrop(background, f, eye, visible);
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
      terrain.plane.position.x = offsetX + (f.Origin.X - eye.X) * scale;
      terrain.plane.position.y = offsetY + (eye.Y - f.Origin.Y) * scale;
      draw(actors.ctx, f, eye, now, effects, gore, debris);
      if (live) {
        navigation(actors.ctx, f, showMap, now);
        if (!showMap) {
          preview(actors.ctx, f, eye, aim);
        }
      }
      actors.map.needsUpdate = true;
    }
    render();
    paintMarkers(f, showMap, eye, kick, now, visible, aim, reduced);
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
  c.clearRect(0, 0, camWidth + 2, camHeight + 2);
  snowfall(c, f, eye, now);
  c.save();
  c.translate(-eye.X * scale, -eye.Y * scale);
  materials(c, f, now);
  drawStations(c, f, now);
  debris(c, f, now);
  drawGates(c, f.Gates, eye, f.Real);
  encounters(c, f, now);
  runWorldDraw(c, f, eye, now);
  drawActors(c, f, now);
  gore.world(c, f, now);
  effects(c, f, now);
  projectiles(c, f);
  for (const p of Object.values(f.Players)) {
    const tool = f.Tools[p.Gear];
    if (!p.Beam || p.Status !== "live" || !tool) {
      continue;
    }
    c.beginPath();
    c.moveTo(p.X * scale, p.Y * scale);
    c.lineTo(p.Beam.X * scale, p.Beam.Y * scale);
    c.strokeStyle = tool.Color + "ad";
    c.lineWidth = 5;
    c.stroke();
    c.strokeStyle = tool.Color;
    c.lineWidth = 1.5;
    c.stroke();
    light(c, p.X * scale, p.Y * scale, 47, "#ff8923", 0.72);
  }
  c.restore();
  gore.overlay(c, now);
}
