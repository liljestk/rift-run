// E2E verification for Milestone 4: Standing UI, live two-pilot Field Truce, Bounty Zone & Downed HUD.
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

async function patchFrames(page, fn) {
  await page.routeWebSocket("**/raid", (ws) => {
    const srv = ws.connectToServer();
    ws.onMessage((raw) => srv.send(raw));
    srv.onMessage((raw) => {
      if (typeof raw !== "string" || !raw.startsWith("{")) {
        ws.send(raw);
        return;
      }
      const msg = JSON.parse(raw);
      fn(msg);
      ws.send(JSON.stringify(msg));
    });
  });
}

function observePilotPos(page) {
  const pos = { x: null, y: null };
  page.on("websocket", (ws) => {
    ws.on("framereceived", ({ payload }) => {
      if (typeof payload !== "string" || !payload.startsWith("{")) {
        return;
      }
      const msg = JSON.parse(payload);
      const live = msg.Type === "enter" || msg.Type === "raid";
      const me = live ? msg.Players?.[msg.ID] : null;
      if (me && typeof me.X === "number" && typeof me.Y === "number") {
        pos.x = me.X;
        pos.y = me.Y;
      }
    });
  });
  return pos;
}

async function deploy(page, rules, mode, sector) {
  await page.goto("/");
  await page.getByText(rules, { exact: true }).click();
  await page.getByText(mode, { exact: true }).click();
  if (sector) {
    await page
      .locator(`#sector-map .sector-node[data-sector="${sector}"]`)
      .click();
  }
  await page.locator("#drop").click();
  await expect(page.locator("body")).toHaveClass(/live/, { timeout: 15000 });
}

async function expectTextAll(loc, parts) {
  for (const part of parts) {
    await expect(loc).toContainText(part);
  }
}

const STANDING_CONTRACTS = [
  "Vanguard Escort",
  "Vanguard Reparation",
  "Black Market Heist",
];

async function expectLocks(page, flags) {
  for (let i = 0; i < STANDING_CONTRACTS.length; i++) {
    const row = page.locator("#Mission label", {
      hasText: STANDING_CONTRACTS[i],
    });
    await expect(row).toHaveAttribute("data-locked", flags[i] ? "yes" : "");
    await expect(row.locator("input")).toHaveJSProperty("disabled", flags[i]);
  }
}

async function readFirstSupplyPrice(page) {
  await page.locator('#tabs button[value="shop"]').click();
  const details = page.locator("#supplies");
  if (!(await details.evaluate((el) => el.open))) {
    await details.locator(":scope > summary").click();
  }
  const btn = page.locator("#market button, #plates button").first();
  await expect(btn).toBeVisible();
  const match = (await btn.innerText()).match(/(\d+)\s*◆/);
  expect(match).not.toBeNull();
  return Number(match[1]);
}

async function holdDir(page, key, cur) {
  if (cur !== key) {
    if (cur) {
      await page.keyboard.up(cur);
    }
    if (key) {
      await page.keyboard.down(key);
    }
  }
  return key;
}

async function convergePilots(pageA, pageB, posA, posB) {
  let [dirA, dirB] = ["", ""];
  await Promise.all([
    pageA.keyboard.down("ShiftLeft"),
    pageB.keyboard.down("ShiftLeft"),
  ]);
  try {
    const deadline = Date.now() + 20000;
    while (Date.now() < deadline) {
      if (posA.x !== null && posB.x !== null) {
        if (Math.hypot(posA.x - posB.x, posA.y - posB.y) <= 18) {
          return;
        }
        const left = posA.x < posB.x;
        dirA = await holdDir(pageA, left ? "KeyD" : "KeyA", dirA);
        dirB = await holdDir(pageB, left ? "KeyA" : "KeyD", dirB);
      }
      await pageA.waitForTimeout(100);
    }
    throw new Error(`Pilots did not converge: A=${posA.x}, B=${posB.x}`);
  } finally {
    await Promise.all([
      holdDir(pageA, "", dirA),
      holdDir(pageB, "", dirB),
      pageA.keyboard.up("ShiftLeft"),
      pageB.keyboard.up("ShiftLeft"),
    ]);
  }
}

async function hasBountyOverlay(page) {
  return page.evaluate(() => {
    const textOk = (window.__surveyText ?? []).some((t) =>
      t.includes("BOUNTY ZONE · Raider"),
    );
    const c = document.getElementById("overlay");
    const ctx = c instanceof HTMLCanvasElement ? c.getContext("2d") : null;
    if (!ctx || !c.width || !textOk) {
      return false;
    }
    const d = ctx.getImageData(0, 0, c.width, c.height).data;
    for (let i = 0; i < d.length; i += 4) {
      if (d[i] > 200 && d[i + 1] < 100 && d[i + 2] > 50 && d[i + 3] > 50) {
        return true;
      }
    }
    return false;
  });
}

test("Standing badge, locks & Trusted -15% prices", async ({ page }) => {
  const errors = trackErrors(page);
  await page.goto("/");
  await page.getByText("Real", { exact: true }).click();
  const badge = page.locator("#standing-lobby-badge");
  await expect(badge).toBeVisible();
  await expectTextAll(badge, ["Neutral", "0", "Standard supplies"]);
  await expectLocks(page, [true, true, true]);
  const neutralPrice = await readFirstSupplyPrice(page);
  const expected = Math.max(1, Math.floor((neutralPrice * 85 + 50) / 100));
  await patchFrames(page, (msg) => {
    if (msg.Type === "profile" && msg.Profile?.Career) {
      msg.Profile.Career.Standing = 55;
    }
  });
  await page.reload();
  await page.getByText("Real", { exact: true }).click();
  await expectTextAll(badge, ["Trusted", "+55", "-15% supplies", "-3s lifts"]);
  await expectLocks(page, [false, true, true]);
  const trustedPrice = await readFirstSupplyPrice(page);
  expect(trustedPrice).toBe(expected);
  expect(trustedPrice).toBeLessThan(neutralPrice);
  await page.locator('#tabs button[value="raid"]').click();
  await page.getByText("Fast", { exact: true }).click();
  await expect(badge).toBeHidden();
  expect(errors).toEqual([]);
});

test("Outer Ridge live Field Truce handshake", async ({ browser }) => {
  test.setTimeout(45000);
  const [ctxA, ctxB] = [await browser.newContext(), await browser.newContext()];
  try {
    const [pageA, pageB] = [await ctxA.newPage(), await ctxB.newPage()];
    const [errorsA, errorsB] = [trackErrors(pageA), trackErrors(pageB)];
    const [posA, posB] = [observePilotPos(pageA), observePilotPos(pageB)];
    await deploy(pageA, "Real", "Frontier", "outer_ridge");
    await deploy(pageB, "Real", "Frontier", "outer_ridge");
    for (const p of [pageA, pageB]) {
      await expect(p.locator("#clock")).toContainText("2 ONLINE");
      await expect(p.locator("#standing-hud-layer .pact-strip")).toBeHidden();
    }
    await convergePilots(pageA, pageB, posA, posB);
    const toast = pageB.locator("#standing-hud-layer .truce-toast");
    await pageA.keyboard.press("KeyT");
    await expect(toast).toBeVisible({ timeout: 5000 });
    await expect(toast).toContainText("offered Field Truce");
    await expect(toast.locator("button")).toContainText("[T] Accept");
    await toast.locator("button").click();
    for (const p of [pageA, pageB]) {
      const strip = p.locator("#standing-hud-layer .pact-strip");
      await expect(strip).toBeVisible({ timeout: 5000 });
      await expectTextAll(strip, ["FIELD PACT", "2/3"]);
    }
    expect(errorsA).toEqual([]);
    expect(errorsB).toEqual([]);
  } finally {
    await Promise.all([ctxA.close(), ctxB.close()]);
  }
});

test("Bounty Map, Downed HUD & Vault", async ({ page, browser }) => {
  const errors = trackErrors(page);
  await page.addInitScript(() => {
    window.__surveyText = [];
    const paint = CanvasRenderingContext2D.prototype.fillText;
    CanvasRenderingContext2D.prototype.fillText = function (text, ...args) {
      if (this.canvas.id === "overlay" && typeof text === "string") {
        window.__surveyText.push(text);
      }
      return paint.call(this, text, ...args);
    };
  });
  await patchFrames(page, (msg) => {
    if (msg.Type === "raid" && msg.Real && !msg.Compact) {
      msg.BountyZones = [
        { TargetID: "99", Name: "Raider", X: 820, Y: 260, Radius: 40, Sec: 38 },
      ];
      msg.Downed = { BleedSec: 17, RevivePct: 45, Reviver: "Ally" };
    }
  });
  await deploy(page, "Real", "Frontier");
  const banner = page.locator("#standing-hud-layer .downed-banner");
  await expect(banner).toBeVisible();
  await expectTextAll(banner, ["DOWNED", "17s", "Ally", "45%"]);
  await page.keyboard.down("KeyM");
  await page.waitForTimeout(250);
  await expect.poll(() => hasBountyOverlay(page)).toBe(true);
  await page.keyboard.up("KeyM");
  expect(errors).toEqual([]);
  const vaultCtx = await browser.newContext();
  try {
    const vaultPage = await vaultCtx.newPage();
    const vaultErrors = trackErrors(vaultPage);
    await deploy(vaultPage, "Fast", "Vault Run");
    await expect(vaultPage.locator("#standing-hud-layer")).toBeHidden();
    expect(vaultErrors).toEqual([]);
  } finally {
    await vaultCtx.close();
  }
});
