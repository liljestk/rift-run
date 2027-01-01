// Cached per-biome parallax backdrops. Loads painted vistas with instant procedural fallback.
import { width, height, random } from "./art";
import type { BiomeID } from "./biomes";

type Paint = CanvasRenderingContext2D;

const vistaUrls: Record<BiomeID, string> = {
  alpine: new URL("./frostline.png", import.meta.url).href,
  cavern: new URL("./vista_cavern.jpg", import.meta.url).href,
  canyon: new URL("./vista_canyon.jpg", import.meta.url).href,
  volcanic: new URL("./vista_volcanic.jpg", import.meta.url).href,
  ruins: new URL("./vista_ruins.jpg", import.meta.url).href,
};

const allBiomes: BiomeID[] = [
  "alpine",
  "cavern",
  "canyon",
  "volcanic",
  "ruins",
];

function sky(c: Paint, stops: [number, string][]) {
  const g = c.createLinearGradient(0, 0, 0, height);
  for (const [at, color] of stops) {
    g.addColorStop(at, color);
  }
  c.fillStyle = g;
  c.fillRect(0, 0, width, height);
}

function ridge(
  c: Paint,
  seed: number,
  baseY: number,
  amp: number,
  step: number,
  color: string,
) {
  const roll = random(seed);
  c.fillStyle = color;
  c.beginPath();
  c.moveTo(0, height);
  for (let x = 0; x <= width + step; x += step) {
    const y = baseY - roll() * amp;
    c.lineTo(x, y);
  }
  c.lineTo(width, height);
  c.closePath();
  c.fill();
}

function paintAlpine(c: Paint) {
  sky(c, [
    [0, "#3a4959"],
    [0.42, "#6c8092"],
    [0.72, "#9bb0bf"],
    [1, "#2a3c4a"],
  ]);
  const sun = c.createRadialGradient(840, 95, 14, 840, 95, 220);
  sun.addColorStop(0, "#ffe4b5a0");
  sun.addColorStop(0.45, "#d8b48e44");
  sun.addColorStop(1, "#d8b48e00");
  c.fillStyle = sun;
  c.fillRect(600, 0, 360, 320);
  ridge(c, 101, 290, 95, 36, "#6a8194");
  ridge(c, 102, 375, 80, 28, "#455a6b");
  ridge(c, 103, 455, 58, 22, "#243542");
}

function paintCavern(c: Paint) {
  sky(c, [
    [0, "#051015"],
    [0.5, "#0b2228"],
    [1, "#07151a"],
  ]);
  const roll = random(911);
  for (let i = 0; i < 6; i++) {
    const gx = 90 + i * 165;
    const glow = c.createRadialGradient(gx, 260, 12, gx, 260, 175);
    glow.addColorStop(0, "#3be0b826");
    glow.addColorStop(1, "#3be0b800");
    c.fillStyle = glow;
    c.fillRect(gx - 180, 80, 360, 360);
  }
  ridge(c, 401, 405, 85, 42, "#0c1f24");
  ridge(c, 402, 460, 62, 28, "#081418");
  c.fillStyle = "#061116";
  c.beginPath();
  c.moveTo(0, 0);
  for (let x = 0; x <= width; x += 26) {
    c.lineTo(x, 42 + roll() * 78);
  }
  c.lineTo(width, 0);
  c.closePath();
  c.fill();
}

function paintCanyon(c: Paint) {
  sky(c, [
    [0, "#2b1d2e"],
    [0.36, "#914539"],
    [0.68, "#df884c"],
    [1, "#4a251c"],
  ]);
  const sun = c.createRadialGradient(710, 175, 10, 710, 175, 155);
  sun.addColorStop(0, "#fff0c2cc");
  sun.addColorStop(0.32, "#ffb36466");
  sun.addColorStop(1, "#ff8b3d00");
  c.fillStyle = sun;
  c.fillRect(550, 20, 320, 310);
  mesaBand(c, 211, 315, 72, "#75392c");
  mesaBand(c, 212, 390, 64, "#52251d");
  ridge(c, 213, 470, 34, 24, "#361813");
}

function mesaBand(
  c: Paint,
  seed: number,
  baseY: number,
  amp: number,
  color: string,
) {
  const roll = random(seed);
  c.fillStyle = color;
  c.beginPath();
  c.moveTo(0, height);
  let x = 0;
  while (x <= width) {
    const w = 48 + roll() * 88;
    const h = roll() > 0.35 ? amp * (0.45 + roll() * 0.55) : 8;
    c.lineTo(x, baseY - h);
    c.lineTo(x + w, baseY - h);
    x += w + 14;
  }
  c.lineTo(width, height);
  c.closePath();
  c.fill();
}

function paintVolcanic(c: Paint) {
  sky(c, [
    [0, "#120a10"],
    [0.45, "#321417"],
    [0.78, "#6e2217"],
    [1, "#1e0c0d"],
  ]);
  const glow = c.createLinearGradient(0, 340, 0, height);
  glow.addColorStop(0, "#ff551a00");
  glow.addColorStop(0.65, "#ff551a44");
  glow.addColorStop(1, "#ff913866");
  c.fillStyle = glow;
  c.fillRect(0, 340, width, 200);
  ridge(c, 601, 330, 125, 34, "#291215");
  ridge(c, 602, 415, 95, 22, "#190b0d");
  c.fillStyle = "#ff6a24aa";
  for (let i = 0; i < 7; i++) {
    c.fillRect(75 + i * 132, 452 + (i % 3) * 14, 38 + (i % 2) * 26, 3);
  }
}

function paintRuins(c: Paint) {
  sky(c, [
    [0, "#151e29"],
    [0.52, "#293846"],
    [0.85, "#42525c"],
    [1, "#1d262d"],
  ]);
  ridge(c, 801, 385, 45, 44, "#24313b");
  const roll = random(809);
  for (let x = 28; x < width; x += 68) {
    const h = 75 + roll() * 145;
    const w = 18 + roll() * 24;
    c.fillStyle = "#1b262f";
    c.fillRect(x, 420 - h, w, h + 120);
    if (roll() > 0.45) {
      c.fillStyle = "#ffaa4a88";
      c.fillRect(x + 4, 424 - h, 4, 4);
    }
  }
  c.fillStyle = "#161f26";
  c.fillRect(0, 448, width, 92);
}

const fallbackPainters: Record<BiomeID, (c: Paint) => void> = {
  alpine: paintAlpine,
  cavern: paintCavern,
  canyon: paintCanyon,
  volcanic: paintVolcanic,
  ruins: paintRuins,
};

export function createVista(onReady: (biome: BiomeID) => void) {
  const fallbacks = new Map<BiomeID, HTMLCanvasElement>();
  const images = new Map<BiomeID, HTMLImageElement>();
  const loaded = new Set<BiomeID>();
  const failed = new Set<BiomeID>();
  for (const biome of allBiomes) {
    const img = new Image();
    img.decoding = "async";
    img.onload = () => {
      loaded.add(biome);
      onReady(biome);
    };
    img.onerror = () => {
      failed.add(biome);
      console.warn(
        `Vista image failed for ${biome}; using procedural fallback`,
      );
    };
    img.src = vistaUrls[biome];
    images.set(biome, img);
  }
  function makeFallback(biome: BiomeID) {
    const canvas = document.createElement("canvas");
    canvas.width = width;
    canvas.height = height;
    const ctx = canvas.getContext("2d");
    if (!ctx) {
      throw Error("Missing vista context");
    }
    fallbackPainters[biome](ctx);
    fallbacks.set(biome, canvas);
    return canvas;
  }
  return (ctx: Paint, biome: BiomeID) => {
    const dw = ctx.canvas.width;
    const dh = ctx.canvas.height;
    ctx.imageSmoothingEnabled = true;
    ctx.imageSmoothingQuality = "high";
    const img = images.get(biome);
    if (
      img &&
      !failed.has(biome) &&
      (loaded.has(biome) || (img.complete && img.naturalWidth > 0))
    ) {
      ctx.drawImage(img, 0, 0, dw, dh);
      return true;
    }
    const canvas = fallbacks.get(biome) ?? makeFallback(biome);
    ctx.drawImage(canvas, 0, 0, dw, dh);
    return true;
  };
}

export function createVistaSync(
  ctx: Paint,
  onPaint: (redraw: boolean) => void,
) {
  let active: BiomeID | "" = "";
  const draw = createVista((biome) => {
    if (active === biome || (active === "" && biome === "alpine")) {
      draw(ctx, biome);
      active = biome;
      onPaint(true);
    }
  });
  return (biome: BiomeID) => {
    if (biome === active) {
      return false;
    }
    draw(ctx, biome);
    active = biome;
    onPaint(false);
    return true;
  };
}
