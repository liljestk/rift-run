import test from "node:test";
import assert from "node:assert/strict";
import { registerHooks } from "node:module";

registerHooks({
  resolve(specifier, context, next) {
    if (
      specifier.startsWith(".") &&
      !specifier.endsWith(".ts") &&
      !specifier.endsWith(".js")
    ) {
      return next(specifier + ".ts", context);
    }
    return next(specifier, context);
  },
});

const { createLightGrid, depthDarkness, sampleLight, solveLightGrid } =
  await import("../web/light_grid.ts");
const { collectLightInput } = await import("../web/light_sources.ts");

function makeRows(w, h, fill = ".") {
  return Array.from({ length: h }, () => fill.repeat(w));
}

function setRect(rows, x0, y0, x1, y1, ch) {
  for (let y = y0; y <= y1; y++) {
    const row = rows[y];
    rows[y] = row.slice(0, x0) + ch.repeat(x1 - x0 + 1) + row.slice(x1 + 1);
  }
}

test("sealed underground cave is dark by default while surface stays bright", () => {
  const w = 40;
  const h = 36;
  const rows = makeRows(w, h, ".");
  // Solid ground from y=10..15 sealing a cave from y=16..30.
  setRect(rows, 0, 10, w - 1, 15, "#");
  setRect(rows, 0, 31, w - 1, h - 1, "#");

  const grid = createLightGrid(w, h);
  solveLightGrid(grid, {
    rows,
    originX: 0,
    originY: 200,
    sky: "1".repeat(w),
    cavernLine: 262,
    points: [],
    cones: [],
  });

  // Open sky above ground is fully lit.
  assert.equal(sampleLight(grid, 20, 205), 1);
  // Sealed cave interior is completely dark.
  assert.equal(sampleLight(grid, 20, 222), 0);
  assert.equal(sampleLight(grid, 8, 226), 0);
});

test("breaching a cave roof lets vertical daylight and angled sunbeams flood in", () => {
  const w = 48;
  const h = 40;
  const rows = makeRows(w, h, ".");
  setRect(rows, 0, 8, w - 1, 13, "#");
  setRect(rows, 0, 34, w - 1, h - 1, "#");
  // Dig a 5-tile hole in the roof at x=24..28.
  setRect(rows, 24, 8, 28, 13, ".");

  const grid = createLightGrid(w, h);
  solveLightGrid(grid, {
    rows,
    originX: 0,
    originY: 200,
    sky: "1".repeat(w),
    cavernLine: 262,
    points: [],
    cones: [],
  });

  // Directly under the breach receives full daylight all the way down.
  assert.ok(sampleLight(grid, 26, 225) > 0.9);
  // Angled sunbeam illuminates diagonally down-left of the opening.
  assert.ok(sampleLight(grid, 20, 228) > 0.5);
  // Far corners receive much less light than the shaft (still softly dimmed near surface).
  assert.ok(sampleLight(grid, 3, 228) < sampleLight(grid, 20, 228) * 0.65);

  // Deeper underground, the exact same breach falls off much darker into far corners.
  solveLightGrid(grid, {
    rows,
    originX: 0,
    originY: 320,
    sky: "1".repeat(w),
    cavernLine: 262,
    points: [],
    cones: [],
  });
  assert.ok(sampleLight(grid, 26, 345) > 0.9);
  assert.ok(sampleLight(grid, 3, 348) < 0.08);
});

test("offscreen Sky mask controls daylight down deep shafts", () => {
  const w = 48;
  const h = 24;
  const rows = makeRows(w, h, ".");
  setRect(rows, 0, 20, w - 1, h - 1, "#");

  const grid = createLightGrid(w, h);
  // Sealed above viewport: entire chamber is dark.
  solveLightGrid(grid, {
    rows,
    originX: 100,
    originY: 400,
    sky: "0".repeat(w),
    cavernLine: 262,
    points: [],
    cones: [],
  });
  assert.equal(sampleLight(grid, 124, 410), 0);

  // Open shaft at local columns 26..29 above viewport: daylight pours in.
  const shaftSky = "0".repeat(26) + "1111" + "0".repeat(w - 30);
  solveLightGrid(grid, {
    rows,
    originX: 100,
    originY: 400,
    sky: shaftSky,
    cavernLine: 262,
    points: [],
    cones: [],
  });
  assert.ok(sampleLight(grid, 127, 410) > 0.9);
  assert.ok(sampleLight(grid, 127, 419) > 0.9);
  // Far corner well outside daylight bounce stays dark.
  assert.ok(sampleLight(grid, 102, 415) < 0.05);
});

test("solid walls completely block torch light even across a 1-tile barrier", () => {
  const w = 32;
  const h = 20;
  const rows = makeRows(w, h, ".");
  // 1-tile-thick vertical wall dividing left room (x=0..14) and right room (x=16..31).
  setRect(rows, 15, 0, 15, h - 1, "#");

  const grid = createLightGrid(w, h);
  solveLightGrid(grid, {
    rows,
    originX: 0,
    originY: 350,
    sky: "0".repeat(w),
    cavernLine: 262,
    points: [
      { x: 11, y: 10, radius: 13, color: [1, 0.78, 0.45], strength: 0.95 },
    ],
    cones: [],
  });

  // Left room near torch is bright; facing wall surface is illuminated.
  assert.ok(sampleLight(grid, 11, 360) > 0.8);
  assert.ok(sampleLight(grid, 15, 360) > 0.4);
  // Sealed right room immediately behind the 1-tile wall receives ZERO light.
  assert.equal(sampleLight(grid, 16, 360), 0);
  assert.equal(sampleLight(grid, 18, 360), 0);
});

test("diagonal rock corners do not leak light across sealed diagonal walls", () => {
  const w = 16;
  const h = 16;
  const rows = makeRows(w, h, ".");
  for (let i = 0; i < 16; i++) {
    setRect(rows, i, i, i, i, "#");
  }

  const grid = createLightGrid(w, h);
  solveLightGrid(grid, {
    rows,
    originX: 0,
    originY: 350,
    sky: "0".repeat(w),
    cavernLine: 262,
    points: [{ x: 3, y: 10, radius: 14, color: [1, 0.9, 0.7], strength: 1 }],
    cones: [],
  });

  assert.ok(sampleLight(grid, 3, 360) > 0.8);
  // Other side of diagonal barrier stays dark.
  assert.equal(sampleLight(grid, 10, 353), 0);
});

test("headlamp cone illuminates along aim direction and casts shadows behind pillars", () => {
  const w = 40;
  const h = 24;
  const rows = makeRows(w, h, ".");
  // Solid pillar directly in front of the pilot at x=16..17, y=10..13.
  setRect(rows, 16, 10, 17, 13, "#");

  const grid = createLightGrid(w, h);
  solveLightGrid(grid, {
    rows,
    originX: 0,
    originY: 350,
    sky: "0".repeat(w),
    cavernLine: 262,
    points: [],
    cones: [
      {
        x: 8,
        y: 12,
        angle: 0,
        halfAngle: 0.42,
        range: 26,
        color: [0.9, 0.96, 1],
        strength: 0.95,
      },
    ],
  });

  // In front of pillar along aim ray is bright.
  assert.ok(sampleLight(grid, 13, 362) > 0.5);
  // Behind the pillar is shadowed compared to unblocked cone edge above/below.
  assert.ok(sampleLight(grid, 22, 362) < 0.25);
  assert.ok(sampleLight(grid, 22, 357) > sampleLight(grid, 22, 362));
  // Behind the pilot stays dark.
  assert.equal(sampleLight(grid, 3, 362), 0);
});

test("raycast pilot personal light stays tight and blocked by walls", () => {
  const w = 30;
  const h = 20;
  const rows = makeRows(w, h, ".");
  setRect(rows, 14, 0, 14, h - 1, "#");

  const grid = createLightGrid(w, h);
  solveLightGrid(grid, {
    rows,
    originX: 0,
    originY: 350,
    sky: "0".repeat(w),
    cavernLine: 262,
    points: [
      {
        x: 11,
        y: 10,
        radius: 6,
        color: [0.6, 0.85, 1],
        strength: 0.78,
        raycast: true,
      },
    ],
    cones: [],
  });

  assert.ok(sampleLight(grid, 11, 360) >= 0.7);
  // Beyond 6-tile radius is dark.
  assert.equal(sampleLight(grid, 3, 360), 0);
  // Across 1-tile wall is dark.
  assert.equal(sampleLight(grid, 15, 360), 0);
});

test("collectLightInput extracts headlamp cone, flares, lava, shots, blasts and gates", () => {
  const rows = makeRows(40, 30, ".");
  const frame = {
    ID: "me",
    Real: true,
    Origin: { X: 100, Y: 320 },
    Rows: rows,
    Sky: "0".repeat(40),
    Depth: {
      CavernLine: 262,
      Lighting: {
        PilotLight: 6,
        TorchLight: 13,
        CoreLight: 9,
        FlickerSpeed: 0.013,
        FlickerAmount: 0.15,
      },
    },
    Players: {
      me: {
        X: 112,
        Y: 335,
        Status: "live",
        Gear: 0,
        Cores: 0,
        Burn: 0,
        Heat: 0,
      },
    },
    Pack: { Headlamp: true, LowLightOptic: true },
    Torches: [{ X: 120, Y: 335 }],
    Flares: [{ ID: 1, X: 125, Y: 335, Ticks: 180 }],
    Fluids: [
      { X: 110, Y: 345, Width: 6, Kind: 5, Life: 0 },
      { X: 118, Y: 345, Width: 3, Kind: 1, Life: 0 },
    ],
    Cores: [{ X: 130, Y: 335 }],
    Shots: [
      { ID: 1, X: 116, Y: 333, VX: 2, VY: 0, Gear: 0, Mini: false, Age: 2 },
    ],
    Blasts: [{ ID: 2, X: 128, Y: 332, Radius: 5, Age: 1 }],
    Sites: [{ X: 115, Y: 340, Base: false }],
    Gates: [
      { ID: 1, X: 134, Y: 338, Sealed: false },
      { ID: 2, X: 105, Y: 338, Sealed: true },
    ],
    Tools: [{ Color: "#38f4ff" }],
  };
  const tone = {
    Soil: "#6b5a4a",
    Mineral: "#a8ecff",
    Torch: "#ffd27a",
    Dark: "#05080f",
  };
  const input = collectLightInput(
    frame,
    tone,
    { X: 100, Y: 320 },
    { X: 25, Y: 15 },
    1000,
    false,
  );

  // Headlamp produces an aimed flashlight cone; LowLightOptic adds nightVision.
  assert.equal(input.cones.length, 1);
  assert.ok(input.cones[0].range >= 28);
  assert.ok(input.nightVision && input.nightVision.floor > 0);
  // Water (kind 1) and sealed gates emit no lights; lava, flare, torch, core, shot, blast, gate and lamps do.
  assert.ok(input.points.some((p) => p.raycast && Math.abs(p.x - 12) < 0.1));
  assert.ok(
    input.points.some((p) => Math.abs(p.x - 25) < 0.1 && p.radius >= 17),
  );
  assert.ok(
    input.points.some((p) => Math.abs(p.y - 25) < 0.1 && p.color[0] > 0.9),
  );
  assert.ok(
    !input.points.some(
      (p) => Math.abs(p.x - 5) < 0.1 && Math.abs(p.y - 16) < 0.1,
    ),
  );
});

test("collectLightInput gives unequipped Real pilot tight glow with no cone", () => {
  const frame = {
    ID: "me",
    Real: true,
    Origin: { X: 0, Y: 320 },
    Rows: makeRows(30, 20, "."),
    Sky: "0".repeat(30),
    Depth: {
      CavernLine: 262,
      Lighting: {
        PilotLight: 6,
        TorchLight: 13,
        CoreLight: 9,
        FlickerSpeed: 0.013,
        FlickerAmount: 0.15,
      },
    },
    Players: {
      me: {
        X: 10,
        Y: 330,
        Status: "live",
        Gear: 0,
        Cores: 0,
        Burn: 0,
        Heat: 0,
      },
    },
    Pack: { Headlamp: false, LowLightOptic: false },
    Cores: [],
    Gates: [],
    Tools: [{ Color: "#38f4ff" }],
  };
  const tone = {
    Soil: "#6b5a4a",
    Mineral: "#a8ecff",
    Torch: "#ffd27a",
    Dark: "#05080f",
  };
  const input = collectLightInput(
    frame,
    tone,
    { X: 0, Y: 320 },
    { X: 20, Y: 10 },
    500,
    false,
  );

  assert.equal(input.cones.length, 0);
  assert.equal(input.nightVision, undefined);
  assert.equal(input.points.length, 1);
  assert.equal(input.points[0].raycast, true);
  assert.equal(input.points[0].radius, 6);
});

test("outdoor bridge overhang stays softly lit by reflected sky light", () => {
  const w = 64;
  const h = 36;
  const rows = makeRows(w, h, ".");
  // Solid ground at y=30..35 and a wide 40-tile overhead bridge deck at y=6..9, x=12..51.
  setRect(rows, 0, 30, w - 1, h - 1, "#");
  setRect(rows, 12, 6, 51, 9, "#");

  const grid = createLightGrid(w, h);
  solveLightGrid(grid, {
    rows,
    originX: 0,
    originY: 180,
    sky: "1".repeat(w),
    cavernLine: 262,
    points: [],
    cones: [],
  });

  // Directly under the middle of a wide outdoor bridge is shaded (< 1) yet clearly lit (>= 0.45).
  const underBridge = sampleLight(grid, 32, 200);
  assert.ok(
    underBridge >= 0.45,
    `expected soft sky reflection under bridge, got ${underBridge}`,
  );
  assert.ok(
    underBridge < 0.96,
    `expected subtle shade under bridge, got ${underBridge}`,
  );
});

test("depthDarkness is lighter near surface and reaches maxDarkness deep underground", () => {
  const cavernLine = 262;
  const maxDark = 0.95;
  const surfaceShade = depthDarkness(200, cavernLine, maxDark);
  const upperCave = depthDarkness(270, cavernLine, maxDark);
  const deepCave = depthDarkness(420, cavernLine, maxDark);

  assert.ok(
    surfaceShade < 0.72,
    `surface shade should be lighter, got ${surfaceShade}`,
  );
  assert.ok(
    upperCave > surfaceShade + 0.1,
    `upper cave should darken: ${upperCave}`,
  );
  assert.ok(
    deepCave >= 0.94,
    `deep underground should reach maxDarkness: ${deepCave}`,
  );
});

test("headlamp beam reflects soft indirect light into adjacent cavern air without leaking through walls", () => {
  const w = 40;
  const h = 24;
  const rows = makeRows(w, h, ".");
  // Sealed room behind a 1-tile wall at y=16.
  setRect(rows, 0, 16, w - 1, 16, "#");
  // End wall at x=22 so the headlamp strikes stone and reflects into nearby air.
  setRect(rows, 22, 0, 22, 15, "#");

  const grid = createLightGrid(w, h);
  solveLightGrid(grid, {
    rows,
    originX: 0,
    originY: 360,
    sky: "0".repeat(w),
    cavernLine: 262,
    points: [],
    cones: [
      {
        x: 6,
        y: 10,
        angle: 0,
        halfAngle: 0.2,
        range: 24,
        color: [0.92, 0.97, 1],
        strength: 0.96,
      },
    ],
  });

  // Air 3 tiles above the struck rock face receives soft reflected bounce light.
  const bounced = sampleLight(grid, 20, 365);
  assert.ok(
    bounced > 0.08,
    `expected reflected bounce off lit cave wall, got ${bounced}`,
  );
  // Sealed air behind the 1-tile wall at y=16 still gets ZERO light.
  assert.equal(sampleLight(grid, 18, 377), 0);
  // Sealed air behind the end wall at x=22 gets ZERO light.
  assert.equal(sampleLight(grid, 24, 370), 0);
});
