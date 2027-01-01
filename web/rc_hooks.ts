// Client-side registry decoupling Wave 1 feature modules from shared UI and render files.
import type { Drone } from "./enemies";
import type { EnemyPose } from "./enemy_rig";
import type { Paint } from "./marker_icons";
import type { Frame, Point } from "./scene";
import type { GameTransport } from "./transport";

export type SkillDef = {
  Index: number;
  Tree: string;
  ID: string;
  Name: string;
  Detail: string;
  MaxRank: number;
  PerRank: string;
};
export type GadgetDef = {
  ID: number;
  Key: string;
  Name: string;
  Detail: string;
  Charges: number;
};
export type NamedDef = {
  ID: number;
  Name: string;
  Source: string;
  Detail: string;
};
export type SignalPing = Point & {
  ID: string;
  Name: string;
  Kind: number;
  Ticks: number;
};
export type DynamicEventView = Point & {
  ID: string;
  Kind: string;
  Title: string;
  Radius: number;
  State: string;
  Timer: number;
};
export type RemoteChargeView = Point & {
  ID: number;
  Owner: string;
  Angle: number;
  Armed: boolean;
};
export type BossHUD = Point & {
  Kind?: string;
  Name?: string;
  WeakPoint?: Point | null;
  WeakKind?: string;
  HP: number;
  MaxHP: number;
  Phase: number;
  State: string;
};

export type RCLayer = {
  eye: Point;
  kick: { x: number; y: number };
  sx: number;
  sy: number;
  x: number;
  y: number;
  w: number;
  h: number;
};

type LobbyHook = (f: Frame, transport: GameTransport | undefined) => void;
type WorldDrawHook = (c: Paint, f: Frame, eye: Point, now: number) => void;
type OverlayWorldHook = (
  c: Paint,
  f: Frame,
  layer: RCLayer,
  now: number,
) => void;
type OverlayHudHook = (
  c: Paint,
  f: Frame,
  w: number,
  h: number,
  touch: boolean,
  now: number,
) => void;
type EnemyDrawHook = (
  c: Paint,
  bot: Drone,
  pose: EnemyPose,
  now: number,
) => void;
type EnemyOverlayHook = (
  c: Paint,
  bot: Drone,
  all: readonly Drone[],
  now: number,
) => void;

const lobbyHooks: LobbyHook[] = [];
const worldDrawHooks: WorldDrawHook[] = [];
const overlayWorldHooks: OverlayWorldHook[] = [];
const overlayHudHooks: OverlayHudHook[] = [];
const enemyRenderers = new Map<string, EnemyDrawHook>();
const enemyOverlays: EnemyOverlayHook[] = [];
const settingsInits: (() => void)[] = [];
let gadgetPicker: (real: boolean) => number = () => 0;

export function registerLobbyTab(fn: LobbyHook) {
  lobbyHooks.push(fn);
}

export function registerWorldDraw(fn: WorldDrawHook) {
  worldDrawHooks.push(fn);
}

export function registerOverlayWorld(fn: OverlayWorldHook) {
  overlayWorldHooks.push(fn);
}

export function registerOverlayHud(fn: OverlayHudHook) {
  overlayHudHooks.push(fn);
}

export function registerEnemyDraw(kind: string, fn: EnemyDrawHook) {
  enemyRenderers.set(kind, fn);
}

export function registerEnemyOverlay(fn: EnemyOverlayHook) {
  enemyOverlays.push(fn);
}

export function registerGadgetPicker(fn: (real: boolean) => number) {
  gadgetPicker = fn;
}

export function registerSettingsInit(fn: () => void) {
  settingsInits.push(fn);
}

export function runLobbyTabs(f: Frame, transport: GameTransport | undefined) {
  for (const fn of lobbyHooks) {
    fn(f, transport);
  }
}

export function runWorldDraw(c: Paint, f: Frame, eye: Point, now: number) {
  for (const fn of worldDrawHooks) {
    fn(c, f, eye, now);
  }
}

export function runOverlayWorld(
  c: Paint,
  f: Frame,
  layer: RCLayer,
  now: number,
) {
  for (const fn of overlayWorldHooks) {
    fn(c, f, layer, now);
  }
}

export function runOverlayHud(
  c: Paint,
  f: Frame,
  w: number,
  h: number,
  touch: boolean,
  now: number,
) {
  for (const fn of overlayHudHooks) {
    fn(c, f, w, h, touch, now);
  }
}

export function runEnemyDraw(
  c: Paint,
  bot: Drone,
  pose: EnemyPose,
  now: number,
): boolean {
  const fn = enemyRenderers.get(bot.Kind);
  if (!fn) {
    return false;
  }
  fn(c, bot, pose, now);
  return true;
}

export function runEnemyOverlays(
  c: Paint,
  bot: Drone,
  all: readonly Drone[],
  now: number,
) {
  for (const fn of enemyOverlays) {
    fn(c, bot, all, now);
  }
}

export function gadgetJoinField(real: boolean): { Gadget?: number } {
  const g = gadgetPicker(real);
  return g ? { Gadget: g } : {};
}

export function selectedGadget(real: boolean): number {
  return gadgetPicker(real);
}

export function initRCSettings() {
  for (const fn of settingsInits) {
    fn();
  }
}
