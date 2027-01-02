// E2E verification for Living NPCs, Faction Forts (banners, BreachPts, alarms, contested state),
// Predator-cloak wraith shimmer + thermal reveal, and colossal 12-segment Dune wyrm rendering.
import { test, expect } from "@playwright/test";

function trackErrors(page) {
  const errors = [];
  page.on("pageerror", (err) => errors.push(`pageerror: ${err.message}`));
  page.on("console", (m) => {
    if (m.type() === "error") {
      errors.push(`console: ${m.text()}`);
    }
  });
  return errors;
}

function mockFortSite(cx, cy) {
  return {
    ID: 99,
    X: cx + 22,
    Y: cy + 4,
    Base: true,
    Span: 22,
    Height: 24,
    Tier: 3,
    Style: 2,
    Faction: 1,
    Alarm: 120,
    Contested: true,
    AlarmPos: { X: cx + 4, Y: cy - 22 },
    BreachPts: [
      { X: cx, Y: cy - 10 },
      { X: cx + 22, Y: cy - 20 },
    ],
  };
}

function mockDrone(id, x, y, kind, hp, extra = {}) {
  return {
    ID: id,
    X: x,
    Y: y,
    Kind: kind,
    HP: hp,
    MaxHP: hp,
    Lock: null,
    ...extra,
  };
}

function mockLivingDrones(cx, cy) {
  const segs = Array.from({ length: 12 }, (_, i) => ({
    X: cx - 18 - i * 2.4,
    Y: cy + 12 + Math.sin(i * 0.5) * 1.5,
  }));
  return [
    mockDrone(901, cx + 10, cy - 2, "walker", 42, {
      Scale: 1.15,
      State: "alert",
      Faction: 1,
      Variant: 7,
      Alert: 2,
      Facing: -1,
    }),
    mockDrone(902, cx + 14, cy - 2, "skitter", 16, {
      Scale: 0.7,
      State: "alert",
      Faction: 4,
      Variant: 3,
      Facing: -1,
    }),
    mockDrone(903, cx - 10, cy - 2, "wraith", 58, {
      Scale: 1.05,
      State: "patrol",
      Faction: 4,
      Cloak: 90,
      Facing: 1,
    }),
    mockDrone(904, segs[0].X, segs[0].Y, "wyrm", 420, {
      Scale: 2.3,
      State: "breach",
      Angle: 0.15,
      Faction: 4,
      Segments: segs,
    }),
  ];
}

function injectLivingWorld(msg, mode) {
  if (msg.Type !== "raid" || !msg.Players || !msg.ID) {
    return;
  }
  const me = msg.Players[msg.ID];
  if (!me) {
    return;
  }
  msg.Sites = [...(msg.Sites || []), mockFortSite(me.X, me.Y)];
  msg.Drones = [...(msg.Drones || []), ...mockLivingDrones(me.X, me.Y)];
  if (mode === "scan") {
    msg.ScanUntil = 120;
  } else if (mode === "thermal") {
    msg.ScanUntil = 0;
    msg.Pack = { ...(msg.Pack || {}), WeaponMods: ["thermal_optic"] };
  }
}

test("living world forts, cloaked wraith, and 12-segment wyrm render cleanly", async ({
  page,
}) => {
  const errors = trackErrors(page);
  let mode = "cloak";
  await page.routeWebSocket("**/raid", (ws) => {
    const srv = ws.connectToServer();
    ws.onMessage((raw) => srv.send(raw));
    srv.onMessage((raw) => {
      if (typeof raw !== "string" || !raw.startsWith("{")) {
        ws.send(raw);
        return;
      }
      const msg = JSON.parse(raw);
      injectLivingWorld(msg, mode);
      ws.send(JSON.stringify(msg));
    });
  });

  await page.goto("/");
  await expect(page.locator("#drop")).toBeEnabled({ timeout: 15000 });
  await page.locator("#drop").click();
  await expect(page.locator("body")).toHaveClass(/live/, { timeout: 15000 });
  await page.waitForTimeout(300);

  mode = "thermal";
  await page.waitForTimeout(200);
  mode = "scan";
  await page.waitForTimeout(200);
  await page.keyboard.down("m");
  await page.waitForTimeout(250);
  await page.keyboard.up("m");

  expect(errors).toEqual([]);
});
