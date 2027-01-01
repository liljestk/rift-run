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
import type { Catalog, Entryway, M2Frame, M3Frame, SurgeView } from "./catalog";
import type { M4Frame, M4RunReport } from "./standing_calc";
export type { Entryway, SectorDef, SurgeView } from "./catalog";
import type { DepthLayer } from "./depth";
import type { Objectives } from "./objectives";
import { actors as drawActors } from "./actors";
import { createEffects, snowfall } from "./effects";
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
import {
  width,
  height,
  renderScale,
  terrainWidth,
  terrainHeight,
  scale,
  camWidth,
  camHeight,
} from "./art";
import type { Claim, Exposure, RegionState } from "./events";
export type Point = { X: number; Y: number };
export type Gate = Point & {
  Kind?: "lift" | "maintenance" | "recovery";
  Wait?: number;
  Sealed?: boolean;
  SealSec?: number;
  HP: number;
  MaxHP: number;
  ID: number;
  Angle: number;
};
export type RunReport = M4RunReport & {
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
  District &
  M2Frame &
  M3Frame &
  M4Frame & {
    Return?: { XP: number; Retreat?: boolean };
    SectorPop?: Record<string, string>;
    SectorID?: string;
    Entryways?: Entryway[];
    Surge?: SurgeView;
    DigHint?: string;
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
  const terrainOffsetX = (terrainWidth - camWidth) / 2;
  const terrainOffsetY = (camHeight - terrainHeight) / 2;
  actors.plane.position.x = offsetX;
  actors.plane.position.y = offsetY;
  return (f: Frame, showMap: boolean, eye: Point, now: number, aim: Point) => {
    syncVista(biomeAt(f));
    const status = f.Players[f.ID].Status;
    const live = status === "live";
    const visible = live || status === "spectating";
    const reduced = pace(now, visible);
    positionBackdrop(background, f, eye, visible);
    terrain.plane.visible = visible;
    actors.plane.visible = visible;
    const kick = live ? shake(f, now) : { x: 0, y: 0 };
    camera.position.set(kick.x, kick.y, 5);
    if (visible) {
      const stage = paintTerrain(f, eye);
      if (stage.uploaded) {
        terrain.map.needsUpdate = true;
      }
      terrain.plane.position.x =
        terrainOffsetX + (stage.stageX - eye.X) * scale;
      terrain.plane.position.y =
        terrainOffsetY + (eye.Y - stage.stageY) * scale;
      actors.ctx.setTransform(renderScale, 0, 0, renderScale, 0, 0);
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
  drawGates(c, f.Gates, eye, f.Real, f.Surge, now);
  encounters(c, f, now);
  runWorldDraw(c, f, eye, now);
  drawActors(c, f, now);
  gore.world(c, f, now);
  effects(c, f, now);
  projectiles(c, f);
  c.restore();
  gore.overlay(c, now);
}
