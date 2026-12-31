import { test, expect } from "@playwright/test";

for (const touch of [false, true]) {
  test(
    "Frostline survey on " + (touch ? "touch" : "desktop"),
    async ({ browser }, info) => {
      const page = await browser.newPage(
        touch
          ? {
              hasTouch: true,
              isMobile: true,
              viewport: { width: 844, height: 390 },
            }
          : {},
      );
      const errors = [];
      page.on("pageerror", (error) => errors.push(error.message));
      let district;
      let frames = 0;
      let repeated = false;
      page.on("websocket", (socket) =>
        socket.on("framereceived", ({ payload }) => {
          const msg = JSON.parse(String(payload));
          if (msg.Type === "enter") {
            district = msg.Chart?.[0];
          }
          if (msg.Type === "raid") {
            frames++;
            repeated ||= Boolean(
              msg.Chart || msg.Profile || msg.Contracts || msg.ArmorShop,
            );
          }
        }),
      );
      await observeMap(page);
      await page.goto("/");
      await page.getByRole("button", { name: "Drop in" }).click();
      await expect.poll(() => frames).toBeGreaterThan(3);
      expect(district?.Sites.length).toBeGreaterThan(0);
      if (touch) {
        await page.getByRole("button", { name: "Map" }).tap();
      } else {
        await page.keyboard.down("m");
      }
      const labels = [
        "NEAREST GATE",
        ...district.Sites.map((site) => "◆  " + site.Name),
      ];
      await expect
        .poll(() => page.evaluate(() => window.mapText))
        .toEqual(labels);
      await page.screenshot({ path: info.outputPath("survey.png") });
      expect(repeated).toBe(false);
      expect(errors).toEqual([]);
      await page.close();
    },
  );
}

async function observeMap(page) {
  await page.addInitScript(() => {
    window.mapText = [];
    const paint = CanvasRenderingContext2D.prototype.fillText;
    CanvasRenderingContext2D.prototype.fillText = function (text, ...args) {
      if (
        this.canvas.id === "overlay" &&
        (text === "NEAREST GATE" || text.startsWith("◆  ")) &&
        !window.mapText.includes(text)
      ) {
        window.mapText.push(text);
      }
      return paint.call(this, text, ...args);
    };
  });
}
