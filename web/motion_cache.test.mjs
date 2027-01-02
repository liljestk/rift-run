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

const { viewTilesW, viewTilesH } = await import("./constants.ts");
const { camTilesW, camTilesH, scale } = await import("./art.ts");
const { smoothEye, sample } = await import("./motion.ts");
const {
  CHUNK_TILES,
  CHUNK_PAD,
  CHUNK_SLICE,
  CHUNK_CACHE_CAP,
  chunkBounds,
  chunkCoordsForView,
  hashChunkMaterials,
  createChunkStore,
  needsRestage,
  sameTerrainScene,
} = await import("./terrain_cache.ts");
const { computeMuzzle, beamStyle, impactChips, createBeamFx } =
  await import("./beam_fx.ts");
const { decodeChunkRows } = await import("./terrain.ts");

function makeWorld(w, h) {
  const grid = Array.from({ length: h }, (_, y) =>
    Array.from({ length: w }, (__, x) =>
      y < 40 ? "." : y === 40 ? "s" : (x + y) % 19 === 0 ? "b" : "#",
    ),
  );
  return grid;
}

function sliceFrame(grid, ox, oy, overrides = {}) {
  const mats = [];
  const rows = [];
  for (let y = 0; y < viewTilesH; y++) {
    const line = grid[oy + y].slice(ox, ox + viewTilesW).join("");
    mats.push(line);
    rows.push(line.replace(/[asb]/g, "#"));
  }
  return {
    Seed: 99,
    Hz: 30,
    Ticks: 1000,
    Real: false,
    Compact: false,
    ID: "me",
    Origin: { X: ox, Y: oy },
    Size: { X: grid[0].length, Y: grid.length },
    Biomes: ["alpine", "canyon"],
    Materials: mats,
    Rows: rows,
    Sites: [],
    Ore: [],
    Chart: [],
    FallenSites: 0,
    Players: {
      me: {
        X: ox + viewTilesW / 2,
        Y: oy + viewTilesH / 2,
        Status: "live",
        Grounded: true,
        Facing: 1,
      },
    },
    Drones: [],
    Chunks: [],
    Gates: [{ ID: 1, X: 200, Y: 40, Angle: 0, HP: 600, MaxHP: 600 }],
    Exit: { ID: 1, X: 200, Y: 40, Angle: 0, HP: 600, MaxHP: 600 },
    Shots: [],
    ...overrides,
  };
}

test("overscan constants mirror 172x98 snapshot window", () => {
  assert.equal(viewTilesW, 172);
  assert.equal(viewTilesH, 98);
  assert.equal(CHUNK_TILES, 32);
  assert.equal(CHUNK_PAD, 2);
  assert.equal(CHUNK_SLICE, 36);
});

test("chunkBounds aligns to 32x32 world grid with 2-tile overlap padding", () => {
  const b0 = chunkBounds(0, 0);
  assert.deepEqual(b0, {
    cx: 0,
    cy: 0,
    x: 0,
    y: 0,
    padX: -2,
    padY: -2,
    size: 32,
    padSize: 36,
  });
  const b2 = chunkBounds(3, 5);
  assert.deepEqual(b2, {
    cx: 3,
    cy: 5,
    x: 96,
    y: 160,
    padX: 94,
    padY: 158,
    size: 32,
    padSize: 36,
  });
  const coords = chunkCoordsForView(32, 0, viewTilesW, viewTilesH);
  assert.ok(coords.some((c) => c.cx === 1 && c.cy === 0));
  assert.ok(coords.some((c) => c.cx === 6 && c.cy === 3));
  assert.ok(!coords.some((c) => c.cx === 0));
});

test("scrolling reuses cached chunks with zero invalidations and avoids restaging inside overscan", () => {
  const world = makeWorld(420, 180);
  const store = createChunkStore(CHUNK_CACHE_CAP);
  const f0 = sliceFrame(world, 40, 20, { Ticks: 500 });
  const stage = { x: f0.Origin.X, y: f0.Origin.Y };
  const first = store.syncRegion(f0, stage.x, stage.y, true);
  assert.ok(
    first.dirty.length > 0,
    "initial load must rasterize visible chunks",
  );
  store.markClean(first.dirty);

  // Scroll 1 tile right while staying inside overscan buffer
  const f1 = sliceFrame(world, 41, 20, { Ticks: 499 });
  const eye1 = smoothEye(f1);
  assert.equal(
    needsRestage(stage.x, stage.y, eye1, f1),
    false,
    "1-tile scroll should stay inside staging margin without upload",
  );
  const second = store.syncRegion(f1, stage.x, stage.y, false);
  assert.equal(
    second.dirty.length,
    0,
    "unchanged chunks on 1-tile scroll must have 0 invalidations",
  );
});

test("blasting across a chunk boundary invalidates both adjacent chunks", () => {
  const world = makeWorld(260, 140);
  const store = createChunkStore(CHUNK_CACHE_CAP);
  const f0 = sliceFrame(world, 0, 0, { Ticks: 500 });
  const init = store.syncRegion(f0, 0, 0, true);
  store.markClean(init.dirty);

  const hashLeft0 = hashChunkMaterials(f0, 0, 1);
  const hashRight0 = hashChunkMaterials(f0, 1, 1);

  // Blast tile x = 31, y = 45 (inner right border of chunk 0, padded left border of chunk 1)
  world[45][31] = ".";
  const f1 = sliceFrame(world, 0, 0, { Ticks: 499 });
  assert.notEqual(hashChunkMaterials(f1, 0, 1), hashLeft0);
  assert.notEqual(hashChunkMaterials(f1, 1, 1), hashRight0);
  const dirty1 = store.syncRegion(f1, 0, 0, false).dirty;
  const keys1 = new Set(dirty1.map((c) => `${c.cx},${c.cy}`));
  assert.ok(keys1.has("0,1"), "left chunk (0,1) must invalidate on x=31 blast");
  assert.ok(
    keys1.has("1,1"),
    "right chunk (1,1) must invalidate on x=31 blast",
  );
  store.markClean(dirty1);

  // Blast tile x = 32, y = 45 (padded right border of chunk 0, inner left border of chunk 1)
  world[45][32] = ".";
  const f2 = sliceFrame(world, 0, 0, { Ticks: 498 });
  const dirty2 = store.syncRegion(f2, 0, 0, false).dirty;
  const keys2 = new Set(dirty2.map((c) => `${c.cx},${c.cy}`));
  assert.ok(keys2.has("0,1"), "left chunk (0,1) must invalidate on x=32 blast");
  assert.ok(
    keys2.has("1,1"),
    "right chunk (1,1) must invalidate on x=32 blast",
  );
});

test("chunk store enforces bounded LRU capacity of 56 chunks", () => {
  const world = makeWorld(900, 200);
  const store = createChunkStore(CHUNK_CACHE_CAP);
  for (let ox = 0; ox <= 700; ox += 64) {
    const f = sliceFrame(world, ox, 0, { Ticks: 500 - ox });
    const res = store.syncRegion(f, ox, 0, true);
    store.markClean(res.dirty);
  }
  assert.ok(
    store.size() <= CHUNK_CACHE_CAP,
    `expected LRU size <= ${CHUNK_CACHE_CAP}, got ${store.size()}`,
  );
});

test("smoothEye with 172x98 overscan does not clamp-snap during a 5-tile/tick Fast dash", () => {
  const world = makeWorld(640, 200);
  const fPrev = sliceFrame(world, 114, 51, {
    Ticks: 100,
    Players: {
      me: { X: 195, Y: 96, Status: "live", Grounded: false, Facing: 1 },
    },
  });
  const fCurr = sliceFrame(world, 114, 51, {
    Ticks: 99,
    Players: {
      me: { X: 200, Y: 100, Status: "live", Grounded: false, Facing: 1 },
    },
  });
  // Sample near start of tick where interpolated pilot is 5 tiles behind curr Origin center
  const early = sample(fPrev, fCurr, 2);
  const expectedX = early.frame.Players.me.X - camTilesW / 2;
  const expectedY = early.frame.Players.me.Y - camTilesH / 2;
  assert.ok(
    Math.abs(early.eye.X - expectedX) < 1e-6,
    `eye.X clamped during Fast dash: got ${early.eye.X}, expected ${expectedX}`,
  );
  assert.ok(
    Math.abs(early.eye.Y - expectedY) < 1e-6,
    `eye.Y clamped during Fast dash: got ${early.eye.Y}, expected ${expectedY}`,
  );
});

test("computeMuzzle offsets barrel tip ahead of frontHand for both facings", () => {
  const pilot = { X: 100, Y: 50 };
  const poseR = {
    facing: 1,
    aimAngle: 0,
    frontHand: { x: 5.4, y: -6.7 },
  };
  const muzzleR = computeMuzzle(pilot, poseR);
  assert.ok(
    muzzleR.X > pilot.X + 5.4 / scale,
    "right muzzle must be ahead of frontHand",
  );
  assert.ok(
    muzzleR.Y < pilot.Y,
    "muzzle must sit at chest/gun height above pelvis",
  );

  const poseL = {
    facing: -1,
    aimAngle: 0,
    frontHand: { x: 5.4, y: -6.7 },
  };
  const muzzleL = computeMuzzle(pilot, poseL);
  assert.ok(
    muzzleL.X < pilot.X - 5.4 / scale,
    "left muzzle must mirror ahead of frontHand",
  );
  assert.ok(
    Math.abs(muzzleL.X - pilot.X + (muzzleR.X - pilot.X)) < 1e-6,
    "left and right horizontal muzzle offsets must be symmetric",
  );

  const poseUp = {
    facing: 1,
    aimAngle: -Math.PI / 4,
    frontHand: { x: 4, y: -7 },
  };
  const muzzleUp = computeMuzzle(pilot, poseUp);
  assert.ok(muzzleUp.Y < pilot.Y + poseUp.frontHand.y / scale);
  assert.ok(muzzleUp.X > pilot.X + poseUp.frontHand.x / scale);
});

test("beamStyle scales pulse/lance lifetimes and compact flash radii", () => {
  const pulse = beamStyle({
    Name: "Pulse",
    Kind: "",
    Color: "#e2edf0",
    Blast: 0,
    Damage: 18,
  });
  const lance = beamStyle({
    Name: "Lance",
    Kind: "",
    Color: "#e2edf0",
    Blast: 0,
    Damage: 29,
  });
  const nova = beamStyle({
    Name: "Nova",
    Kind: "",
    Color: "#ffad42",
    Blast: 6,
    Damage: 24,
  });
  assert.ok(pulse.lifeMs >= 120 && pulse.lifeMs <= 140);
  assert.ok(lance.lifeMs >= 150 && lance.lifeMs <= 165);
  assert.ok(
    pulse.flashRadius <= 36,
    "Pulse flash must be compact (~32px), not 108px",
  );
  assert.ok(
    nova.flashRadius > pulse.flashRadius,
    "Nova blast flash should exceed basic Pulse",
  );
});

test("hashChunkMaterials invalidates on local Ore, Site, and FallenSites changes", () => {
  const world = makeWorld(260, 140);
  const f0 = sliceFrame(world, 0, 0, {
    Ore: [{ X: 40, Y: 45 }],
    Sites: [{ X: 45, Y: 50, Base: false }],
    Chart: [
      {
        Name: "D1",
        Sites: [
          {
            ID: "s1",
            Name: "Relay",
            Hint: "",
            Action: "",
            Bit: 1,
            X: 42,
            Y: 44,
            Panel: { X: 42, Y: 44 },
            Backup: { X: 42, Y: 50 },
          },
        ],
      },
    ],
    FallenSites: 0,
  });
  const baseHash = hashChunkMaterials(f0, 1, 1);
  assert.notEqual(
    hashChunkMaterials({ ...f0, Ore: [] }, 1, 1),
    baseHash,
    "mining ore must invalidate chunk",
  );
  assert.notEqual(
    hashChunkMaterials({ ...f0, FallenSites: 1 }, 1, 1),
    baseHash,
    "site collapse bit must invalidate chunk",
  );
  assert.doesNotThrow(() =>
    hashChunkMaterials(
      { ...f0, Chart: [{ Name: "Empty", Sites: null }] },
      1,
      1,
    ),
  );
});

test("needsRestage triggers past margin and avoids thrashing at world edges", () => {
  const world = makeWorld(420, 180);
  const fEdge = sliceFrame(world, 0, 0);
  assert.equal(
    needsRestage(0, 0, { X: 0, Y: 0 }, fEdge),
    false,
    "world origin edge should not thrash restage",
  );
  const fMoved = sliceFrame(world, 50, 20);
  assert.equal(
    needsRestage(40, 20, { X: 55, Y: 25 }, fMoved),
    true,
    "camera leaving right staging margin should trigger restage",
  );
  const fRight = sliceFrame(world, 420 - viewTilesW, 0);
  assert.equal(
    needsRestage(420 - viewTilesW, 0, { X: 420 - camTilesW, Y: 0 }, fRight),
    false,
    "right world boundary should not thrash restage",
  );
});

test("decodeChunkRows preserves material chars and maps s/a/b/v to solid rows", () => {
  const bytes = new Uint8Array(CHUNK_SLICE * CHUNK_SLICE);
  bytes[0] = 115; // 's'
  bytes[1] = 97; // 'a'
  bytes[2] = 98; // 'b'
  bytes[3] = 118; // 'v' vault alloy
  bytes[4] = 46; // '.'
  // Remaining bytes in row 0 are 0 (unseen) -> should clamp to last seen ('.')
  const { mats, rows } = decodeChunkRows(bytes);
  assert.equal(mats[0].slice(0, 6), "sabv..");
  assert.equal(rows[0].slice(0, 6), "####..");
});

test("impactChips samples adjacent material when struck tile just turned to air", () => {
  const world = makeWorld(240, 140);
  world[40][60] = ".";
  world[40][61] = "s";
  const f = sliceFrame(world, 0, 0);
  const snowChips = impactChips(f, { X: 60.4, Y: 40.4 });
  world[40][61] = "a";
  const sandChips = impactChips(sliceFrame(world, 0, 0), { X: 60.4, Y: 40.4 });
  assert.notDeepEqual(snowChips, sandChips);
});

test("createBeamFx persists shot smoothly across ticks and expires after lifetime", () => {
  const fx = createBeamFx();
  const pose = { facing: 1, aimAngle: 0, frontHand: { x: 5.4, y: -6.7 } };
  const world = makeWorld(240, 140);
  const tools = [
    {
      Name: "Pulse",
      Kind: "",
      Color: "#e2edf0",
      Blast: 0,
      Damage: 18,
      Reach: 34,
    },
  ];
  const f1 = sliceFrame(world, 0, 0, {
    Ticks: 500,
    Tools: tools,
    Players: {
      me: { X: 80, Y: 40, Status: "live", Gear: 0, Beam: { X: 95, Y: 40 } },
    },
  });
  fx.prune(f1, 1000);
  fx.syncPilot(f1, "me", f1.Players.me, pose, 1000);

  // Next tick Beam is null, but trace should still be active at t = 1080 (< 130ms)
  const f2 = sliceFrame(world, 0, 0, {
    Ticks: 499,
    Tools: tools,
    Players: {
      me: { X: 80.5, Y: 40, Status: "live", Gear: 0, Beam: null },
    },
  });
  fx.prune(f2, 1080);
  fx.syncPilot(f2, "me", f2.Players.me, pose, 1080);

  // Verify trace expires after lifeMs (> 130ms)
  fx.prune(f2, 1200);
  let strokes = 0;
  const mockCtx = {
    save() {},
    restore() {},
    beginPath() {},
    moveTo() {},
    lineTo() {},
    stroke() {
      strokes++;
    },
    arc() {},
    fill() {},
    translate() {},
    rotate() {},
    drawImage() {},
  };
  fx.draw(mockCtx, 1200);
  assert.equal(strokes, 0, "expired beam should not draw after lifetime");
});

test("sameTerrainScene detects identical 30Hz snapshot contents across fresh JSON frames", () => {
  const world = makeWorld(260, 140);
  const f1 = sliceFrame(world, 10, 10, {
    Ticks: 500,
    Ore: [{ X: 50, Y: 40 }],
    Sites: [{ X: 60, Y: 40, Base: false }],
  });
  const f2 = sliceFrame(world, 10, 10, {
    Ticks: 499,
    Ore: [{ X: 50, Y: 40 }],
    Sites: [{ X: 60, Y: 40, Base: false }],
  });
  assert.equal(
    sameTerrainScene(f1, f2),
    true,
    "fresh JSON frame with identical rows/ore/sites must skip 31k-tile chunk scan",
  );
  const f3 = sliceFrame(world, 10, 10, {
    Ticks: 498,
    Ore: [],
    Sites: [{ X: 60, Y: 40, Base: false }],
  });
  assert.equal(sameTerrainScene(f1, f3), false);
  const f4 = sliceFrame(world, 11, 10, { Ticks: 497 });
  assert.equal(sameTerrainScene(f1, f4), false);
});

const validCssColor =
  /^#([0-9a-f]{3}|[0-9a-f]{4}|[0-9a-f]{6}|[0-9a-f]{8})$|^rgba?\(/i;

function withFakeCanvas(fn) {
  const prevDoc = globalThis.document;
  const makeCtx = () => {
    const stack = [];
    const ctx = {
      canvas: { width: 100, height: 100, dataset: {} },
      globalCompositeOperation: "source-over",
      globalAlpha: 1,
      fillStyle: "#000000",
      save() {
        stack.push({
          op: this.globalCompositeOperation,
          alpha: this.globalAlpha,
        });
      },
      restore() {
        const top = stack.pop();
        if (top) {
          this.globalCompositeOperation = top.op;
          this.globalAlpha = top.alpha;
        }
      },
      setTransform() {},
      translate() {},
      drawImage() {},
      fillRect() {},
      beginPath() {},
      moveTo() {},
      lineTo() {},
      ellipse() {},
      fill() {},
      createRadialGradient() {
        return {
          addColorStop(_at, color) {
            if (!validCssColor.test(color)) {
              throw new SyntaxError(
                `Failed to execute 'addColorStop': invalid color '${color}'`,
              );
            }
          },
        };
      },
    };
    return ctx;
  };
  globalThis.document = {
    createElement() {
      const ctx = makeCtx();
      return {
        width: 0,
        height: 0,
        dataset: {},
        getContext() {
          return ctx;
        },
      };
    },
  };
  try {
    return fn(makeCtx);
  } finally {
    globalThis.document = prevDoc;
  }
}

test("element bolts with alpha hex colors draw light glow without throwing or leaking composite mode", async () => {
  const { bolt } = await import("./materials.ts");
  withFakeCanvas((makeCtx) => {
    for (const kind of [1, 2, 3, 4, 5, 6, 7]) {
      const ctx = makeCtx();
      assert.doesNotThrow(
        () => bolt(ctx, kind),
        `element bolt ${kind} must not throw in addColorStop`,
      );
      assert.equal(ctx.globalCompositeOperation, "source-over");
      assert.equal(ctx.globalAlpha, 1);
    }
  });
});

test("compositor resets source-over and alpha before blitting even after an inner draw error", async () => {
  const { compositor } = await import("./compositor.ts");
  withFakeCanvas((makeCtx) => {
    const viewCtx = makeCtx();
    const opsDuringBlit = [];
    viewCtx.drawImage = function () {
      opsDuringBlit.push({
        op: this.globalCompositeOperation,
        alpha: this.globalAlpha,
      });
    };
    const canvas = {
      width: 0,
      height: 0,
      dataset: {},
      getContext() {
        return viewCtx;
      },
    };
    const comp = compositor(canvas);
    assert.throws(() => {
      comp.render((c) => {
        c.save();
        c.globalCompositeOperation = "lighter";
        c.globalAlpha = 0.5;
        throw new Error("simulated draw error");
      });
    }, /simulated draw error/);
    opsDuringBlit.length = 0;
    comp.render();
    assert.ok(opsDuringBlit.length >= 2);
    for (const entry of opsDuringBlit) {
      assert.equal(entry.op, "source-over");
      assert.equal(entry.alpha, 1);
    }
  });
});
