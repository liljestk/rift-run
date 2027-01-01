// E2E verification for Milestone 1: Mission Map, 4480x1200 Sectors, Survey Map, P2P unlocks, and Fast/Vault regressions.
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
  const state = { enter: null, latest: null };
  await page.routeWebSocket("**/raid", (ws) => {
    const srv = ws.connectToServer();
    ws.onMessage((raw) => srv.send(raw));
    srv.onMessage((raw) => {
      const msg = JSON.parse(String(raw));
      if (msg.Type === "enter") {
        state.enter = msg;
      }
      if (msg.Type === "enter" || msg.Type === "raid") {
        state.latest = msg;
      }
      ws.send(raw);
    });
  });
  return state;
}

function installSurveyTextSpy() {
  window.__surveyText = [];
  const paint = CanvasRenderingContext2D.prototype.fillText;
  CanvasRenderingContext2D.prototype.fillText = function (text, ...args) {
    if (this.canvas.id === "overlay" && typeof text === "string") {
      if (!window.__surveyText.includes(text)) {
        window.__surveyText.push(text);
      }
    }
    return paint.call(this, text, ...args);
  };
}

function installWorkerSpy() {
  window.__p2pFrames = [];
  const NativeWorker = window.Worker;
  window.Worker = class extends NativeWorker {
    constructor(...args) {
      super(...args);
      this.addEventListener("message", (event) => {
        const list = event.data?.frames?.host;
        if (!Array.isArray(list)) {
          return;
        }
        for (const item of list) {
          if (item.type === "enter" || item.type === "raid") {
            const parsed = JSON.parse(item.raw);
            window.__p2pFrames.push(parsed);
            if (window.__p2pFrames.length > 8) {
              window.__p2pFrames.shift();
            }
          }
        }
      });
    }
  };
}

test("Mission Map shows 7 Sectors, enforces Rank locks, and deploys into 4480x1200 Outer Ridge", async ({
  page,
}) => {
  const errors = trackErrors(page);
  await page.addInitScript(installSurveyTextSpy);
  const state = await observeRaid(page);
  await page.goto("/");
  await page.getByText("Real", { exact: true }).click();
  const nodes = page.locator("#sector-map .sector-node");
  await expect(nodes).toHaveCount(7);
  await page
    .locator('#sector-map .sector-node[data-sector="blackout_citadel"]')
    .click();
  await expect(page.locator("#sector-map .sector-intel")).toContainText(
    "Requires Real Level 40",
  );
  await expect(page.locator("#sector-map .intel-foot")).toContainText(
    "Outer Ridge",
  );
  await page.locator("#drop").click();
  await expect(page.locator("body")).toHaveClass(/live/, { timeout: 15000 });
  await expect.poll(() => state.latest?.Size).toEqual({ X: 4480, Y: 1200 });
  expect(state.enter?.SectorID).toBe("outer_ridge");
  expect(state.enter?.Entryways?.length ?? 0).toBeGreaterThanOrEqual(3);
  await expect(page.locator("#sector")).toContainText("OUTER RIDGE");
  await page.evaluate(() => {
    window.__surveyText = [];
  });
  await page.keyboard.down("m");
  await expect
    .poll(() =>
      page.evaluate(() =>
        window.__surveyText.some((t) => t.startsWith("OUTER RIDGE /")),
      ),
    )
    .toBe(true);
  await page.keyboard.up("m");
  expect(errors).toEqual([]);
});

test("Offline P2P Real unlocks all 7 Sectors on the Mission Map", async ({
  page,
}) => {
  const errors = trackErrors(page);
  await page.addInitScript(installWorkerSpy);
  await page.goto("/");
  await page.click("#p2p-open");
  await page.fill("#p2p-callsign", "ScoutOne");
  await page.click("#p2p-start-host");
  await expect(page.locator("#p2p-count")).toHaveText("1 / 10 PLAYERS", {
    timeout: 20000,
  });
  await page.click("#p2p-host-done");
  await page.getByText("Real", { exact: true }).click();
  const nodes = page.locator("#sector-map .sector-node");
  await expect(nodes).toHaveCount(7);
  await expect(
    page.locator('#sector-map .sector-node[data-locked="true"]'),
  ).toHaveCount(0);
  await page
    .locator('#sector-map .sector-node[data-sector="cinder_caldera"]')
    .click();
  await expect(page.locator("#sector-map .sector-intel")).toContainText(
    "Cinder Caldera",
  );
  await page.locator("#drop").click();
  await expect(page.locator("body")).toHaveClass(/live/, { timeout: 20000 });
  await expect
    .poll(() =>
      page.evaluate(() => {
        const last = window.__p2pFrames.at(-1);
        return last ? { SectorID: last.SectorID, Size: last.Size } : null;
      }),
    )
    .toEqual({ SectorID: "cinder_caldera", Size: { X: 4480, Y: 1200 } });
  await expect(page.locator("#sector")).toContainText("CINDER CALDERA");
  expect(errors).toEqual([]);
});

test("Fast Frontier 3840x900 and Vault Run keep Mission Map hidden and Surge disabled", async ({
  page,
}) => {
  const errors = trackErrors(page);
  const state = await observeRaid(page);
  await page.goto("/");
  await expect(page.locator("#sector-map")).toBeHidden();
  await page.getByText("Vault Run", { exact: true }).click();
  await expect(page.locator("#sector-map")).toBeHidden();
  await page.getByText("Real", { exact: true }).click();
  await expect(page.locator("#sector-map")).toBeHidden();
  await page.getByText("Fast", { exact: true }).click();
  await page.getByText("Frontier", { exact: true }).click();
  await expect(page.locator("#sector-map")).toBeHidden();
  await page.locator("#drop").click();
  await expect(page.locator("body")).toHaveClass(/live/, { timeout: 15000 });
  await expect.poll(() => state.latest?.Size).toEqual({ X: 3840, Y: 900 });
  await expect(page.locator("#clock")).toContainText(/(11:|12:00)/);
  expect(state.latest?.Surge).toBeUndefined();
  expect(errors).toEqual([]);
});
