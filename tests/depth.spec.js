import { test, expect } from "@playwright/test";

// Shift incoming frames below the catalog's CavernLine so the client draws cave
// walls, darkness and torches. caves_test.go covers generation on the server.
async function deep(page, cavernLine) {
  await page.addInitScript(() => {
    window.depth = { holes: 0, torches: 0, patterns: 0 };
    const drawImage = CanvasRenderingContext2D.prototype.drawImage;
    CanvasRenderingContext2D.prototype.drawImage = function (...args) {
      if (this.canvas.id === "overlay") {
        if (this.globalCompositeOperation === "destination-out") {
          window.depth.holes++;
        } else if (this.globalCompositeOperation === "lighter") {
          window.depth.torches++;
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
        .poll(() => page.evaluate(() => window.depth))
        .toMatchObject({
          holes: expect.any(Number),
          torches: expect.any(Number),
        });
      await expect
        .poll(() =>
          page.evaluate(
            () => window.depth.torches > 0 && window.depth.holes > 0,
          ),
        )
        .toBe(true);
      expect(await page.evaluate(() => window.depth.patterns)).toBeGreaterThan(
        1,
      );
      await page.screenshot({ path: info.outputPath("cave.png") });
      expect(errors).toEqual([]);
      await page.close();
    },
  );
}
