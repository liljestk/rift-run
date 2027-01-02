// E2E verification for Frontier world expansion, exploration clocks, smooth rendering, and Real rules.
import { test, expect } from "@playwright/test";

function trackErrors(page) {
  const errors = [];
  page.on("pageerror", (err) => errors.push(`pageerror: ${err.message}`));
  page.on("console", (msg) => {
    if (msg.type() === "error") {
      errors.push(`console: ${msg.text()}`);
    }
  });
  return errors;
}

async function observeRaid(page) {
  const state = { enter: null, latest: null, frames: 0, fired: false };
  await page.routeWebSocket("**/raid", (ws) => {
    const srv = ws.connectToServer();
    ws.onMessage((raw) => {
      if (typeof raw === "string" && raw.startsWith("{")) {
        const cmd = JSON.parse(raw);
        if (cmd.Type === "move" && cmd.Fire) {
          state.fired = true;
        }
      }
      srv.send(raw);
    });
    srv.onMessage((raw) => {
      const msg = JSON.parse(String(raw));
      if (msg.Type === "enter") {
        state.enter = msg;
      }
      if (msg.Type === "enter" || msg.Type === "raid") {
        state.latest = msg;
        state.frames++;
      }
      ws.send(raw);
    });
  });
  return state;
}

function installGlCounter() {
  const c2d = CanvasRenderingContext2D.prototype;
  const draw = c2d.drawImage;
  window.__glFrames = [];
  let now = 0;
  const tick = (t) => {
    now = t;
    requestAnimationFrame(tick);
  };
  requestAnimationFrame(tick);
  c2d.drawImage = function (...args) {
    if (this.canvas?.id === "view" && now !== window.__glFrames.at(-1)) {
      window.__glFrames.push(now);
    }
    return draw.apply(this, args);
  };
}

test("Expanded Frontier world (3840x900) and Fast 12m / Real 25m clocks", async ({
  browser,
}) => {
  const fastCtx = await browser.newContext();
  const fastPage = await fastCtx.newPage();
  const errors = trackErrors(fastPage);
  const fastState = await observeRaid(fastPage);
  await fastPage.goto("/");
  await expect(fastPage.locator("#Mode")).toContainText("12m");
  await fastPage.locator("#drop").click();
  await expect(fastPage.locator("body")).toHaveClass(/live/, {
    timeout: 10000,
  });
  await expect.poll(() => fastState.latest?.Size).toEqual({ X: 3840, Y: 900 });
  const fastSec = fastState.latest.Ticks / fastState.latest.Hz;
  expect(fastState.latest.Real).toBe(false);
  expect(fastSec).toBeGreaterThan(680);
  expect(fastSec).toBeLessThanOrEqual(720);
  await expect(fastPage.locator("#clock")).toContainText(/(11:|12:00)/);
  await fastCtx.close();

  const realCtx = await browser.newContext();
  const realPage = await realCtx.newPage();
  const realErrors = trackErrors(realPage);
  const realState = await observeRaid(realPage);
  await realPage.goto("/");
  await realPage.getByText("Real", { exact: true }).click();
  await expect(realPage.locator("#Mode")).toContainText("25m");
  await expect(realPage.locator("#route-brief")).toContainText("25m");
  await realPage.locator("#drop").click();
  await expect(realPage.locator("body")).toHaveClass(/live/, {
    timeout: 10000,
  });
  await expect.poll(() => realState.latest?.Size).toEqual({ X: 4480, Y: 1200 });
  const realSec = realState.latest.Ticks / realState.latest.Hz;
  expect(realState.latest.Real).toBe(true);
  expect(realSec).toBeGreaterThan(1460);
  expect(realSec).toBeLessThanOrEqual(1500);
  await expect(realPage.locator("#clock")).toContainText(/(24:|25:00)/);
  await realCtx.close();
  expect([...errors, ...realErrors]).toEqual([]);
});

test("Fast Frontier high-speed movement, Pulse laser fire and smooth rendering", async ({
  page,
}) => {
  const errors = trackErrors(page);
  await page.addInitScript(installGlCounter);
  const state = await observeRaid(page);
  await page.goto("/");
  await page.locator("#drop").click();
  await expect(page.locator("body")).toHaveClass(/live/, { timeout: 10000 });
  await expect(page.locator("#tracker")).toContainText("Pulse");
  await page.mouse.move(860, 420);
  await page.mouse.down();
  await page.keyboard.down("d");
  await page.keyboard.down("Shift");
  await page.waitForTimeout(500);
  await page.evaluate(() => {
    window.__glFrames.length = 0;
  });
  await page.keyboard.press("Space");
  await page.waitForTimeout(2500);
  await page.keyboard.up("Shift");
  await page.keyboard.up("d");
  await page.mouse.up();
  const count = await page.evaluate(() => window.__glFrames.length);
  expect(count).toBeGreaterThan(30);
  expect(state.fired).toBe(true);
  expect(state.frames).toBeGreaterThan(20);
  expect(errors).toEqual([]);
});

test("Real Frontier lobby, starting Handgun, Workshop lock and clean HUD", async ({
  browser,
}) => {
  const ctx = await browser.newContext();
  const page = await ctx.newPage();
  const errors = trackErrors(page);
  const state = await observeRaid(page);
  await page.goto("/");
  await page.getByText("Real", { exact: true }).click();
  await expect(page.locator("#outfit")).toContainText("Handgun");
  await expect(page.locator("#stakes")).toHaveText("FREE STARTER KIT");
  await expect(page.locator("#profile")).toContainText("REAL LV 1");
  await page.getByRole("button", { name: "Loadout" }).click();
  await expect(page.locator("#Gear input:enabled")).toHaveCount(1);
  await page.getByRole("button", { name: "Workshop", exact: true }).click();
  await expect(
    page.locator("#bench").getByRole("button", { name: /^Research/ }),
  ).toBeDisabled();
  await expect(
    page.locator("#bench").getByRole("button", { name: /^Build/ }),
  ).toBeDisabled();
  await page.getByRole("button", { name: "Deploy", exact: true }).click();
  await page.locator("#drop").click();
  await expect(page.locator("body")).toHaveClass(/live/, { timeout: 10000 });
  await expect(page.locator("#tracker")).toContainText("Handgun");
  await expect(page.locator("#pack")).toContainText("Handgun");
  await expect(page.locator("#hp")).toContainText("HP");
  await page.mouse.move(780, 390);
  await page.mouse.down();
  await page.keyboard.down("Shift");
  await page.keyboard.down("d");
  await page.waitForTimeout(900);
  await page.keyboard.up("d");
  await page.keyboard.up("Shift");
  await page.mouse.up();
  await page.keyboard.down("m");
  await page.waitForTimeout(250);
  await page.keyboard.up("m");
  expect(state.fired).toBe(true);
  expect(state.latest?.Real).toBe(true);
  await expect(page.locator("#route")).toContainText("◆");
  await ctx.close();
  expect(errors).toEqual([]);
});
