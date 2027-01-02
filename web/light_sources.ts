// Extract point lights, directional cones and night-vision input from a Frame.
import type { DepthTone } from "./depth";
import type { ConeLight, LightInput, PointLight, RGB } from "./light_grid";
import type { Frame, Point } from "./scene";

const rgbCache = new Map<string, RGB>();
const C = {
  def: [1, 0.9, 0.75] as RGB,
  pilot: [0.6, 0.85, 0.96] as RGB,
  lamp: [0.92, 0.97, 1] as RGB,
  visor: [0.76, 0.92, 1] as RGB,
  core: [0.78, 0.42, 1] as RGB,
  flare: [1, 0.36, 0.47] as RGB,
  lava: [1, 0.36, 0.1] as RGB,
  fire: [1, 0.54, 0.15] as RGB,
  hostile: [1, 0.18, 0.32] as RGB,
  warm: [1, 0.58, 0.22] as RGB,
  cool: [0.48, 0.9, 1] as RGB,
  gate: [0.37, 1, 0.78] as RGB,
  shelter: [1, 0.82, 0.54] as RGB,
  base: [1, 0.62, 0.41] as RGB,
};
const COOL = new Set([
  "snow",
  "ice",
  "barrel_frost",
  "barrel_water",
  "barrel_gust",
]);
const ELEM: Record<number, RGB> = {
  1: [0.3, 0.68, 1],
  2: [0.62, 0.94, 1],
  3: [1, 0.42, 0.14],
  4: [0.55, 0.96, 0.85],
  5: [1, 0.34, 0.12],
};

export function hexRGB(hex: string): RGB {
  const cached = rgbCache.get(hex);
  if (cached) {
    return cached;
  }
  if (hex.startsWith("#") && hex.length >= 7) {
    const r = Number.parseInt(hex.slice(1, 3), 16) / 255;
    const g = Number.parseInt(hex.slice(3, 5), 16) / 255;
    const b = Number.parseInt(hex.slice(5, 7), 16) / 255;
    if (!Number.isNaN(r + g + b)) {
      const rgb: RGB = [r, g, b];
      if (rgbCache.size >= 48) {
        rgbCache.clear();
      }
      rgbCache.set(hex, rgb);
      return rgb;
    }
  }
  return C.def;
}

function pt(
  out: PointLight[],
  x: number,
  y: number,
  r: number,
  c: RGB,
  s: number,
  raycast = false,
) {
  out.push({ x, y, radius: r, color: c, strength: s, raycast });
}

function auraFor(base: number, self: boolean, real: boolean, lamp: boolean) {
  if (lamp) {
    return { radius: base * 1.35, strength: 0.88, color: C.lamp };
  }
  if (self && !real) {
    return { radius: base * 1.25, strength: 0.82, color: C.visor };
  }
  return {
    radius: self ? base : Math.max(4.5, base * 0.85),
    strength: self ? 0.78 : 0.68,
    color: C.pilot,
  };
}

function addCone(
  f: Frame,
  p: Point,
  lx: number,
  ly: number,
  eye: Point,
  aim: Point,
  cones: ConeLight[],
) {
  const lamp = Boolean(f.Pack?.Headlamp);
  if (!lamp && f.Real) {
    return;
  }
  const low = Boolean(f.Pack?.LowLightOptic);
  const angle = Math.atan2(eye.Y + aim.Y - p.Y, eye.X + aim.X - p.X);
  cones.push({
    x: lx,
    y: ly - 0.6,
    angle,
    halfAngle: lamp ? 0.44 : 0.34,
    range: lamp ? (low ? 33.6 : 28) : 15,
    color: lamp ? C.lamp : C.visor,
    strength: lamp ? 0.96 : 0.74,
  });
}

function addExtras(
  f: Frame,
  p: Frame["Players"][string],
  lx: number,
  ly: number,
  reduced: boolean,
  out: PointLight[],
) {
  if (p.Cores > 0) {
    pt(out, lx, ly, f.Depth!.Lighting.CoreLight + 2, C.core, 0.9);
  }
  if ((p.Burn ?? 0) > 0 || (p.Heat ?? 0) > 0) {
    pt(out, lx, ly, 9.5, C.fire, 0.9);
  }
  if (p.Beam) {
    const col = hexRGB(f.Tools[p.Gear]?.Color ?? "#38f4ff");
    const str = reduced ? 0.55 : 0.88;
    pt(out, lx, ly, 6.5, col, str);
    pt(out, p.Beam.X - f.Origin.X, p.Beam.Y - f.Origin.Y, 7.5, col, str);
  }
}

function addPilots(
  f: Frame,
  eye: Point,
  aim: Point,
  reduced: boolean,
  out: PointLight[],
  cones: ConeLight[],
) {
  const base = f.Depth!.Lighting.PilotLight;
  let nv: LightInput["nightVision"];
  for (const [id, p] of Object.entries(f.Players)) {
    if (p.Status !== "live") {
      continue;
    }
    const lx = p.X - f.Origin.X;
    const ly = p.Y - f.Origin.Y;
    const self = id === f.ID;
    const aura = auraFor(base, self, f.Real, self && Boolean(f.Pack?.Headlamp));
    const low = self && Boolean(f.Pack?.LowLightOptic);
    const rad = low ? aura.radius * 1.35 : aura.radius;
    pt(out, lx, ly, rad, aura.color, aura.strength, true);
    if (low) {
      nv = { x: lx, y: ly, radius: 26, floor: 0.16 };
    }
    if (self) {
      addCone(f, p, lx, ly, eye, aim, cones);
    }
    addExtras(f, p, lx, ly, reduced, out);
  }
  return nv;
}

function addWorld(
  f: Frame,
  tone: DepthTone,
  now: number,
  reduced: boolean,
  out: PointLight[],
) {
  const cfg = f.Depth!.Lighting;
  const col = hexRGB(tone.Torch);
  const amt = reduced ? cfg.FlickerAmount * 0.25 : cfg.FlickerAmount;
  const ox = f.Origin.X;
  const oy = f.Origin.Y;
  for (const t of f.Torches ?? []) {
    const fl =
      1 - amt * 0.5 + amt * 0.5 * Math.sin(now * cfg.FlickerSpeed + t.X);
    pt(out, t.X - ox, t.Y - oy, cfg.TorchLight * fl, col, 0.96);
  }
  for (const fl of f.Flares ?? []) {
    if (fl.Ticks <= 0) {
      continue;
    }
    const fade = Math.min(1, fl.Ticks / 60);
    const wv = reduced ? 1 : 0.94 + 0.06 * Math.sin(now * 0.025 + fl.ID);
    pt(out, fl.X - ox, fl.Y - oy, 18 * fade * wv, C.flare, 1.15 * fade);
  }
  for (const c of f.Cores ?? []) {
    pt(out, c.X - ox, c.Y - oy, cfg.CoreLight, C.core, 0.86);
  }
}

function addFluids(f: Frame, now: number, reduced: boolean, out: PointLight[]) {
  const ox = f.Origin.X;
  const oy = f.Origin.Y;
  for (const s of f.Fluids ?? []) {
    if (s.Kind !== 3 && s.Kind !== 5) {
      continue;
    }
    const fire = s.Kind === 3;
    const wv = reduced ? 1 : 0.93 + 0.07 * Math.sin(now * 0.012 + s.X);
    const r = (fire ? 9 : 10) * wv;
    const col = fire ? C.fire : C.lava;
    const str = fire ? 0.88 : 0.84;
    for (let dx = 0; dx < s.Width; dx += 3) {
      pt(out, s.X + dx + 0.5 - ox, s.Y - oy, r, col, str);
    }
  }
}

function shotCol(f: Frame, sh: NonNullable<Frame["Shots"]>[number]): RGB {
  if (sh.Element) {
    return ELEM[sh.Element] ?? C.def;
  }
  if (sh.Hostile) {
    return C.hostile;
  }
  return hexRGB(f.Tools[sh.Gear]?.Color ?? "#38f4ff");
}

function addCombat(f: Frame, reduced: boolean, out: PointLight[]) {
  const ox = f.Origin.X;
  const oy = f.Origin.Y;
  for (const sh of f.Shots ?? []) {
    const r = sh.Element || sh.Hostile ? 7 : 6.2;
    pt(out, sh.X - ox, sh.Y - oy, r, shotCol(f, sh), reduced ? 0.5 : 0.78);
  }
  for (const b of f.Blasts ?? []) {
    const fade = Math.max(0, 1 - b.Age / 10);
    if (fade <= 0) {
      continue;
    }
    const col = b.Material && COOL.has(b.Material) ? C.cool : C.warm;
    const str = fade * (reduced ? 0.6 : 1.25);
    pt(out, b.X - ox, b.Y - oy, b.Radius * 2.1 + 7, col, str);
  }
}

function addSites(f: Frame, w: number, h: number, out: PointLight[]) {
  const ox = f.Origin.X;
  const oy = f.Origin.Y;
  for (const site of f.Sites ?? []) {
    const ly = site.Y - (site.Base ? 17 : 9) - oy;
    if (ly < -2 || ly > h + 2) {
      continue;
    }
    const sp = site.Base ? 15 : 8;
    const col = site.Base ? C.base : C.shelter;
    for (const dx of site.Base ? [-sp, 0, sp] : [-sp, sp]) {
      const lx = site.X + dx - ox;
      if (lx >= -2 && lx <= w + 2) {
        pt(out, lx, ly, 11, col, 0.76);
      }
    }
  }
}

function addGates(f: Frame, w: number, h: number, out: PointLight[]) {
  const ox = f.Origin.X;
  const oy = f.Origin.Y;
  for (const g of f.Gates ?? []) {
    const lx = g.X - ox;
    const ly = g.Y - 2 - oy;
    if (!g.Sealed && lx >= -4 && lx <= w + 4 && ly >= -4 && ly <= h + 4) {
      pt(out, lx, ly, 9, C.gate, 0.68);
    }
  }
}

export function collectLightInput(
  f: Frame,
  tone: DepthTone,
  eye: Point,
  aim: Point,
  now: number,
  reduced: boolean,
): LightInput {
  const points: PointLight[] = [];
  const cones: ConeLight[] = [];
  const w = f.Rows[0]?.length ?? 0;
  const h = f.Rows.length;
  const nightVision = addPilots(f, eye, aim, reduced, points, cones);
  addWorld(f, tone, now, reduced, points);
  addFluids(f, now, reduced, points);
  addCombat(f, reduced, points);
  addSites(f, w, h, points);
  addGates(f, w, h, points);
  return {
    rows: f.Rows,
    originX: f.Origin.X,
    originY: f.Origin.Y,
    sky: f.Sky,
    cavernLine: f.Depth!.CavernLine,
    points,
    cones,
    nightVision,
  };
}
