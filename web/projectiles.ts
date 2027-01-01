// Render short-lived projectile silhouettes and expanding shock fronts in world coordinates.
import { bolt } from "./materials";
import { scale } from "./art";
import { fireSprite } from "./destruction";
import { light } from "./effects";
import type { Frame, Point } from "./scene";
type Paint = CanvasRenderingContext2D;
type Shot = Point & {
  Element?: number;
  Gear: number;
  VX: number;
  VY: number;
  ID: number;
  Mini: boolean;
  Hostile?: boolean;
  Style?: string;
  Age: number;
};
type Blast = Point & {
  Radius: number;
  Age: number;
  ID: number;
  Material?: string;
};
export type Combat = { Shots: Shot[] | null; Blasts: Blast[] | null };
export type Pack = {
  Ammo: { Loaded: number; Reserve: number; Wait: number }[] | null;
  Backup: number;
  Slot: number;
  Fired: number;
  Finds: number;
};

function oval(
  c: Paint,
  x: number,
  y: number,
  w: number,
  h: number,
  color: string,
) {
  c.fillStyle = color;
  c.beginPath();
  c.ellipse(x, y, w, h, 0, 0, Math.PI * 2);
  c.fill();
}

function chick(c: Paint, age: number) {
  oval(c, 0, 0, 9, 6, "#392929");
  oval(c, 0, 0, 8, 5, "#ffedcd");
  oval(c, 5, -4, 4, 4, "#fff9e0");
  oval(c, 5, -8, 3, 2, "#f03625");
  oval(c, 10, -4, 3, 1.3, "#ff912a");
  oval(c, 6, -5, 1, 1, "#210f0e");
  c.rotate(0.85 * Math.sin(age * 1.6));
  oval(c, -4, -1, 6, 3, "#c27d4b");
}

function laserLength(s: Shot) {
  if (s.Age <= 1) {
    return Math.min(36, Math.hypot(s.VX, s.VY) * scale * Math.max(0.5, s.Age));
  }
  return 36;
}

function shape(c: Paint, kind: string, s: Shot, color: string) {
  switch (kind) {
    case "chicken":
      chick(c, s.Age);
      break;
    case "egg":
      if (s.Mini) {
        chick(c, s.Age);
      } else {
        oval(c, 0, 0, 7, 5, "#fff2d6");
      }
      break;
    case "rocket":
    case "meteor":
      oval(c, -12, 0, 12, 3, "#ff6523");
      oval(c, -10, 0, 8, 1.5, "#ffde81");
      oval(c, 0, 0, 9, 4, "#2b363f");
      oval(c, 5, -1, 4, 3, "#ff5830");
      break;
    case "arrow":
      c.fillStyle = "#151f29";
      c.fillRect(-12, -1, 22, 2);
      c.fillStyle = color;
      c.fillRect(-11, -2, 5, 4);
      oval(c, 8, 0, 4, 2, "#fff");
      break;
    case "laser": {
      const len = laserLength(s);
      c.fillStyle = "#83ffff";
      c.fillRect(-len, -1, len + 2, 2);
      break;
    }
    case "pistol":
      c.fillStyle = "#fff7b2";
      c.fillRect(-9, -1, 11, 2);
      break;
    case "grenade":
    case "borer":
      oval(c, 0, 0, 6, 6, "#11222a");
      oval(c, 1, -1, 4, 4, "#576064");
      oval(c, 0, -4, 2, 2, "#ff401e");
      break;
    default: {
      const radius = kind === "disc" ? 10 : 5;
      oval(c, 0, 0, radius, 30 / radius, color);
      oval(c, 0, 0, 3, 3, "white");
    }
  }
}

function shot(c: Paint, f: Frame, s: Shot) {
  c.save();
  c.translate(s.X * scale, s.Y * scale);
  c.rotate(Math.atan2(s.VY, s.VX));
  if (s.Element) {
    bolt(c, s.Element);
    c.restore();
    return;
  }
  if (s.Hostile) {
    const tail =
      Math.hypot(s.VX, s.VY) * scale * (s.Style === "sniper" ? 2.6 : 1.4);
    if (s.Style === "mortar" || s.Style === "siege") {
      light(c, 0, 0, 24, "#ff5c1a", 0.85);
      oval(c, -6, 0, 7, 2.6, "#ff7826aa");
      oval(c, 0, 0, 6.2, 4.4, "#242c33");
      oval(c, 1.5, 0, 3.2, 2.4, "#ffaa3b");
    } else if (s.Style === "sniper" || s.Style === "beam") {
      light(c, 0, 0, 20, "#ff1c4c", 0.85);
      c.fillStyle = "#ff2655cc";
      c.fillRect(-tail, -1.3, tail + 5, 2.6);
      c.fillStyle = "#ffeef3";
      c.fillRect(-tail * 0.5, -0.6, tail * 0.5 + 4, 1.2);
    } else {
      light(c, 0, 0, 18, "#ff264a", 0.72);
      c.fillStyle = "#ff264aaa";
      c.fillRect(-tail, -1.2, tail, 2.4);
      oval(c, 0, 0, 5.2, 2.2, "#ff3b5c");
      oval(c, 1, 0, 2.4, 1.1, "#ffe6ec");
    }
    c.restore();
    return;
  }
  const t = f.Tools[s.Gear];
  if (!t) {
    c.restore();
    return;
  }
  if (s.Mini) {
    c.scale(0.65, 0.65);
  }
  light(c, 0, 0, 19, t.Color, 0.58);
  c.fillStyle = t.Color + "87";
  const rawTrail = Math.hypot(s.VX, s.VY) * scale;
  const trail =
    t.Kind === "laser" && s.Age <= 1
      ? Math.min(rawTrail, laserLength(s))
      : rawTrail;
  c.fillRect(-trail, -0.8, trail, 1.6);
  shape(c, t.Kind, s, t.Color);
  c.restore();
}

const coolFlashes: Record<
  string,
  { ring: string; glow: string; power: number }
> = {
  snow: { ring: "#e8f7ff", glow: "#b8e6ff", power: 0.34 },
  ice: { ring: "#b8f6ff", glow: "#7be6ff", power: 0.42 },
  barrel_frost: { ring: "#aef4ff", glow: "#70e2ff", power: 0.48 },
  barrel_water: { ring: "#86dcff", glow: "#4ab4ff", power: 0.46 },
  barrel_gust: { ring: "#c8fff0", glow: "#86ffe0", power: 0.52 },
  sand: { ring: "#e8c48e", glow: "#cfa268", power: 0.32 },
  wood: { ring: "#cfa16d", glow: "#a87748", power: 0.24 },
};

function blast(c: Paint, b: Blast) {
  const t = Math.min(1, b.Age / 10);
  const r = b.Radius * scale;
  const fade = 1 - t;
  const cool = b.Material ? coolFlashes[b.Material] : undefined;
  c.save();
  c.translate(b.X * scale, b.Y * scale);
  if (cool) {
    light(c, 0, 0, r * 1.45 + 10, cool.glow, fade * cool.power);
    c.strokeStyle = cool.ring;
    c.globalAlpha = fade * 0.72;
    c.lineWidth = b.Material === "barrel_gust" ? 2.4 * fade + 0.8 : 1.6;
    c.beginPath();
    c.arc(0, 0, (r + 7) * Math.sqrt(t + 0.08), 0, Math.PI * 2);
    c.stroke();
    if (b.Material === "barrel_gust" && t < 0.75) {
      c.globalAlpha = (0.75 - t) * 0.55;
      c.lineWidth = 1.2;
      c.beginPath();
      c.arc(0, 0, (r * 1.6 + 10) * t, 0, Math.PI * 2);
      c.stroke();
    }
    c.restore();
    return;
  }
  light(c, 0, 0, r * 2.3 + 14, "#ff5816", fade * 0.92);
  light(c, 0, 0, r * 1.15 + 8, "#fff1ac", fade * fade);
  const core = (r * 0.9 + 10) * (0.45 + 0.75 * Math.sqrt(t));
  c.globalCompositeOperation = "lighter";
  c.globalAlpha = fade * fade;
  c.drawImage(fireSprite(), -core, -core, core * 2, core * 2);
  c.globalCompositeOperation = "source-over";
  c.strokeStyle = "#ffe5a4";
  c.globalAlpha = fade * 0.85;
  c.lineWidth = r >= 24 ? 2.8 * fade + 0.6 : 1.8;
  c.beginPath();
  c.arc(0, 0, (r + 8) * Math.sqrt(t + 0.08), 0, Math.PI * 2);
  c.stroke();
  if (r >= 24 && t < 0.7) {
    c.strokeStyle = "#ffffffaa";
    c.globalAlpha = (0.7 - t) * 0.65;
    c.lineWidth = 1.4;
    c.beginPath();
    c.arc(0, 0, (r * 1.45 + 10) * t, 0, Math.PI * 2);
    c.stroke();
  }
  c.restore();
}

export function projectiles(c: Paint, f: Frame) {
  for (const s of f.Shots ?? []) {
    shot(c, f, s);
  }
  for (const b of f.Blasts ?? []) {
    blast(c, b);
  }
}
