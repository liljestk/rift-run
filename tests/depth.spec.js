import { test, expect } from "@playwright/test";

// Shift incoming frames below the catalog's CavernLine with sealed overhead sky
// so the client renders tile-blocked cave darkness, lightmap glows and torches.
async function deep(page, cavernLine, openShaft = false) {
  await page.addInitScript(() => {
    window.depth = { lightmap: 0, torches: 0, patterns: 0 };
    const drawImage = CanvasRenderingContext2D.prototype.drawImage;
    CanvasRenderingContext2D.prototype.drawImage = function (...args) {
      if (this.canvas.id === "overlay") {
        const src = args[0];
        if (this.globalCompositeOperation === "lighter") {
          window.depth.torches++;
        } else if (src && src.width >= 100 && src.height >= 60) {
          window.depth.lightmap++;
        }
      }
      return drawImage.apply(this, args);
    };
    const pattern = CanvasRenderingContext2D.prototype.createPattern;
    CanvasRenderingContext2D.prototype.createPattern = function (...args) {
      window.depth.patterns++;
      return pattern.apply(this, args);
    };
  });
  await page.routeWebSocket("**/raid", (socket) => {
    const server = socket.connectToServer();
    server.onMessage((raw) => {
      const f = JSON.parse(String(raw));
      if (f.Type === "enter" || f.Type === "raid") {
        const me = f.Players[f.ID];
        const shift = Math.max(0, cavernLine + 40 - me.Y);
        f.Origin.Y += shift;
        for (const p of Object.values(f.Players)) {
          p.Y += shift;
        }
        const cols = f.Rows?.[0]?.length ?? 172;
        if (openShaft) {
          const camX = Math.max(78, Math.min(f.Size.X - 78, me.X));
          const mid = Math.max(
            8,
            Math.min(cols - 8, Math.round(camX - f.Origin.X)),
          );
          f.Rows = f.Rows.map((row, idx) =>
            idx > f.Rows.length - 8 ? "#".repeat(cols) : ".".repeat(cols),
          );
          f.Sky = "0".repeat(mid - 3) + "111111" + "0".repeat(cols - mid - 3);
        } else {
          f.Sky = "0".repeat(cols);
        }
        f.Torches = [{ X: me.X + 6, Y: me.Y - 3 }];
        f.Drones = [];
      }
      socket.send(JSON.stringify(f));
    });
  });
}

for (const touch of [false, true]) {
  test(
    "Cave depth on " + (touch ? "touch" : "desktop"),
    async ({ browser }, info) => {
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
      const catalog = await (await page.request.get("/catalog")).json();
      expect(catalog.Depth?.CavernLine).toBeGreaterThan(0);
      await deep(page, catalog.Depth.CavernLine);
      await page.goto("/");
      await page.getByRole("button", { name: "Drop in" }).click();
      await expect
        .poll(() =>
          page.evaluate(
            () => window.depth.torches > 0 && window.depth.lightmap > 0,
          ),
        )
        .toBe(true);
      expect(await page.evaluate(() => window.depth.patterns)).toBeGreaterThan(
        1,
      );
      // Unlit top-left cave corner should carry strong darkness overlay alpha.
      const cornerAlpha = await page.evaluate(() => {
        const c = document.getElementById("overlay");
        const ctx = c.getContext("2d");
        return ctx.getImageData(12, 12, 1, 1).data[3];
      });
      expect(cornerAlpha).toBeGreaterThan(150);
      await page.screenshot({ path: info.outputPath("cave.png") });
      expect(errors).toEqual([]);
      await page.close();
    },
  );
}

test("Opened cave shaft lets daylight brighten only the exposed band", async ({
  page,
}, info) => {
  const errors = [];
  page.on("pageerror", (err) => errors.push(err.message));
  const catalog = await (await page.request.get("/catalog")).json();
  await deep(page, catalog.Depth.CavernLine, true);
  await page.goto("/");
  await page.getByRole("button", { name: "Drop in" }).click();
  await expect
    .poll(() => page.evaluate(() => window.depth.lightmap > 0))
    .toBe(true);
  const sample = await page.evaluate(() => {
    const c = document.getElementById("overlay");
    const ctx = c.getContext("2d");
    const lit = ctx.getImageData(Math.floor(c.width / 2), 24, 1, 1).data[3];
    const dark = ctx.getImageData(12, 24, 1, 1).data[3];
    return { lit, dark };
  });
  expect(sample.lit).toBeLessThan(40);
  expect(sample.dark).toBeGreaterThan(180);
  await page.screenshot({ path: info.outputPath("cave_shaft.png") });
  expect(errors).toEqual([]);
});
