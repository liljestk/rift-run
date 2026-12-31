import { test, expect } from "@playwright/test";

// Mirror the real relay at spawn in incoming frames only. Go tests cover reach,
// terrain, progress and rewards. The client must send only normal Use inputs.
async function relayPreview(page) {
  const state = { pressed: false, released: false, done: false };
  let site;
  await page.routeWebSocket("**/raid", (socket) => {
    const server = socket.connectToServer();
    socket.onMessage((raw) => {
      const cmd = JSON.parse(String(raw));
      if (cmd.Type === "move") {
        if (cmd.Use) {
          state.pressed = true;
        } else if (state.pressed) {
          state.released = true;
        }
      }
      server.send(raw);
    });
    server.onMessage((raw) => {
      const f = JSON.parse(String(raw));
      if (f.Chart) {
        const relay = f.Chart.flatMap((d) => d.Sites).find(
          (s) => s.ID === "relay_station",
        );
        const me = f.Players[f.ID];
        const panel = { X: me.X + 2, Y: me.Y + 2.5 };
        site = { ...relay, ...panel, Panel: panel, Backup: undefined };
        f.Chart[0].Sites = [site];
      }
      if (site && (f.Type === "enter" || f.Type === "raid")) {
        if (state.done) {
          f.CompletedSites = site.Bit;
        } else {
          f.Action = {
            ...site.Panel,
            Label: site.Action,
            Ticks: state.pressed ? 15 : 0,
            Total: 30,
            Amber: 2,
          };
        }
      }
      socket.send(JSON.stringify(f));
    });
  });
  return state;
}

async function hold(page, touch) {
  if (!touch) {
    await page.keyboard.down("e");
    return () => page.keyboard.up("e");
  }
  const button = page.getByRole("button", { name: "Hold use" });
  await expect(button).toBeVisible();
  const box = await button.boundingBox();
  await page.mouse.move(box.x + box.width / 2, box.y + box.height / 2);
  await page.mouse.down();
  return () => page.mouse.up();
}

for (const touch of [false, true]) {
  test(
    "Landmark action on " + (touch ? "touch" : "desktop"),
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
      page.on("pageerror", (e) => errors.push(e.message));
      const state = await relayPreview(page);
      await page.addInitScript(() => {
        const paint = CanvasRenderingContext2D.prototype.fillText;
        CanvasRenderingContext2D.prototype.fillText = function (text, ...args) {
          if (this.canvas.id === "overlay" && text === "Completed this raid") {
            window.siteDone = true;
          }
          return paint.call(this, text, ...args);
        };
      });
      await page.goto("/");
      await page.getByRole("button", { name: "Drop in" }).click();
      await expect(page.locator("#route")).toContainText("Activate relay 0%");
      const release = await hold(page, touch);
      await expect(page.locator("#route")).toContainText("Activate relay 50%");
      await page.screenshot({ path: info.outputPath("action.png") });
      state.done = true;
      await expect(page.locator("#route")).not.toContainText("Activate relay");
      await release();
      await expect.poll(() => state.released).toBe(true);
      if (touch) {
        await expect(page.locator('[data-key="KeyE"]')).toBeHidden();
        await page.getByRole("button", { name: "Map" }).tap();
      } else {
        await page.keyboard.down("m");
      }
      await expect.poll(() => page.evaluate(() => window.siteDone)).toBe(true);
      expect(errors).toEqual([]);
      await page.close();
    },
  );
}
