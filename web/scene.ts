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
// Direct GPU Canvas2D compositor. Background and terrain layers update only on changes.
import { collapse, createShake, type Fractures } from "./collapse";
import type { Career, Parts, Workshop } from "./rank";
import type { Protection, Locker } from "./armor";
import { projectiles, type Pack, type Combat } from "./projectiles";
import type { District } from "./district";
import { encounters, type Challenge } from "./chase";
import type { Catalog, Entryway, M2Frame, M3Frame, SurgeView } from "./catalog";
import type { M4Frame, M4RunReport } from "./standing_calc";
import type { M5Frame, M5RunReport } from "./endgame_types";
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
import { terrainWidth, terrainHeight, scale, camWidth, camHeight } from "./art";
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
export type RunReport = M4RunReport &
  M5RunReport & {
    Retreat?: boolean;
    Jammed?: boolean;
    HunterKill?: boolean;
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
  M4Frame &
  M5Frame & {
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
  background.scale = visible ? 1.13 : 1;
  background.position.x = visible ? 55 - (110 * eye.X) / f.Size.X : 0;
  background.position.y = visible ? -30 + (60 * eye.Y) / f.Size.Y : 0;
}

export function createView(canvas: HTMLCanvasElement) {
  const { camera, background, terrain, render, pace } = compositor(canvas);
  const effects = createEffects();
  const gore = createGore();
  const debris = collapse();
  const shake = createShake();

  const paintMarkers = createMarkers(canvas);
  const paintTerrain = terrainPainter(terrain.ctx);
  const syncVista = createVistaSync(background.ctx, (redraw) => {
    if (redraw) {
      render();
    }
  });
  const terrainOffsetX = (terrainWidth - camWidth) / 2;
  const terrainOffsetY = (camHeight - terrainHeight) / 2;
  return (f: Frame, showMap: boolean, eye: Point, now: number, aim: Point) => {
    syncVista(biomeAt(f));
    const status = f.Players[f.ID].Status;
    const live = status === "live";
    const visible = live || status === "spectating";
    const reduced = pace(now, visible);
    positionBackdrop(background, f, eye, visible);
    terrain.visible = visible;
    const kick = live ? shake(f, now) : { x: 0, y: 0 };
    camera.x = kick.x;
    camera.y = kick.y;
    if (visible) {
      const stage = paintTerrain(f, eye);
      terrain.position.x = terrainOffsetX + (stage.stageX - eye.X) * scale;
      terrain.position.y = terrainOffsetY + (eye.Y - stage.stageY) * scale;
      render((c) => {
        draw(c, f, eye, now, effects, gore, debris);
        if (live) {
          navigation(c, f, showMap, now);
          if (!showMap) {
            preview(c, f, eye, aim);
          }
        }
      });
    } else {
      render();
    }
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
