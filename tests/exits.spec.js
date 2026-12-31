import { test, expect } from "@playwright/test";

// Inject auxiliary exits into incoming frames only. exits_test.go covers
// placement, timing, discovery and recovery on the server.
async function exits(page) {
  const state = { recovery: false };
  await page.addInitScript(() => {
    window.labels = new Set();
    const fill = CanvasRenderingContext2D.prototype.fillText;
    CanvasRenderingContext2D.prototype.fillText = function (text, ...rest) {
      window.labels.add(String(text));
      return fill.call(this, text, ...rest);
    };
  });
  await page.routeWebSocket("**/raid", (socket) => {
    const server = socket.connectToServer();
    server.onMessage((raw) => {
      const f = JSON.parse(String(raw));
      if (f.Type === "enter" || f.Type === "raid") {
        const me = f.Players[f.ID];
        const base = { HP: 1, MaxHP: 1, Angle: 0 };
        const lift = { ...base, ID: 900, Kind: "lift", X: me.X + 6, Y: me.Y };
        lift.Wait = 10 * f.Hz;
        f.Gates = [...(f.Gates ?? []), lift];
        if (state.recovery) {
          const beacon = { ...base, ID: 901, Kind: "recovery", Wait: 0 };
          f.Gates.push({ ...beacon, X: me.X - 6, Y: me.Y });
        }
        f.Condition = "blizzard";
      }
      socket.send(JSON.stringify(f));
    });
  });
  return state;
}

function overlaps(a, b) {
  return (
    a.x < b.x + b.width &&
    b.x < a.x + a.width &&
    a.y < b.y + b.height &&
    b.y < a.y + a.height
  );
}

for (const touch of [false, true]) {
  test(
    "Auxiliary exits on " + (touch ? "touch" : "desktop"),
    async ({ browser }) => {
      const page = await browser.newPage(
        touch
          ? {
              viewport: { width: 844, height: 390 },
              hasTouch: true,
              isMobile: true,
            }
          : {},
      );
      const errors = [];
      page.on("pageerror", (err) => errors.push(err.message));
      const state = await exits(page);
      await page.goto("/");
      await page.getByRole("button", { name: "Drop in" }).click();
      await expect(page.locator("#route")).toContainText("Lift arriving 10s");
      await expect
        .poll(() => page.evaluate(() => window.labels.has("Emergency lift")))
        .toBe(true);
      const alert = page.locator("#recovery");
      await expect(alert).toBeHidden();
      state.recovery = true;
      await expect(alert).toHaveText("Routes cut · Recovery beacon open");
      await expect(alert).toBeVisible();
      const chip = await page.locator("#condition").boundingBox();
      const box = await alert.boundingBox();
      expect(overlaps(chip, box)).toBe(false);
      expect(box.x + box.width).toBeLessThanOrEqual(page.viewportSize().width);
      expect(errors).toEqual([]);
      await page.close();
    },
  );
}
