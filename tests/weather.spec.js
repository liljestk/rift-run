import { test, expect } from "@playwright/test";

// Override presentation inputs only. The Go tests exercise actual schedules.
async function weather(page) {
  const state = { condition: "blizzard", ticks: 0, blast: 0 };
  await page.addInitScript(() => {
    window.peaks = [];
    const ramp = AudioParam.prototype.exponentialRampToValueAtTime;
    AudioParam.prototype.exponentialRampToValueAtTime = function (value, when) {
      if (value > 0.001 && value < 1) {
        window.peaks.push(value);
      }
      return ramp.call(this, value, when);
    };
    const make = CanvasRenderingContext2D.prototype.createRadialGradient;
    CanvasRenderingContext2D.prototype.createRadialGradient = function (
      ...args
    ) {
      if (this.canvas.id === "overlay" && args[5] === 436) {
        window.fog = true;
      }
      return make.apply(this, args);
    };
  });
  await page.routeWebSocket("**/raid", (socket) => {
    const server = socket.connectToServer();
    server.onMessage((raw) => {
      const f = JSON.parse(String(raw));
      if (f.Type === "enter" || f.Type === "raid") {
        f.Condition = state.condition;
        f.Tremor = state.ticks;
        const me = f.Players[f.ID];
        me.Cores = 1;
        me.Cargo = 5;
        if (state.blast && f.Type === "raid") {
          f.Blasts = [
            {
              X: me.X + state.blast,
              Y: me.Y,
              Radius: 7,
              Age: 0,
              ID: state.blast,
            },
          ];
          state.blast = 0;
        }
      }
      socket.send(JSON.stringify(f));
    });
  });
  return state;
}

for (const touch of [false, true]) {
  test(
    "Frontier weather on " + (touch ? "touch" : "desktop"),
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
      const state = await weather(page);
      await page.goto("/");
      await page.getByRole("button", { name: "Drop in" }).click();
      const status = page.locator("#condition");
      await expect(status).toHaveText("Blizzard");
      await expect.poll(() => page.evaluate(() => window.fog)).toBe(true);
      await expect(page.locator("#warning")).toHaveText("CORE TRACKED");
      await page.screenshot({ path: info.outputPath("storm.png") });
      state.blast = 74;
      await expect
        .poll(() =>
          page.evaluate(() =>
            window.peaks.some((p) => Math.abs(p - 0.048) < 0.001),
          ),
        )
        .toBe(true);
      state.blast = 7;
      await expect
        .poll(() =>
          page.evaluate(() =>
            window.peaks.some((p) => Math.abs(p - 0.24) < 0.001),
          ),
        )
        .toBe(true);
      state.condition = "seismic";
      state.ticks = 149;
      await expect(status).toHaveText("Tremor in 5s");
      await expect(status).toHaveClass(/urgent/);
      await expect(page.locator("#warning")).toHaveText("CORE TRACKED");
      state.ticks = -18;
      await expect(status).toHaveText("Tremor");
      state.ticks = 0;
      await expect(status).toHaveText("Seismic activity");
      state.condition = "normal";
      await expect(status).toBeHidden();
      expect(errors).toEqual([]);
      await page.close();
    },
  );
}
