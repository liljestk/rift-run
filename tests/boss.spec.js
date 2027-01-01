import { test, expect } from "@playwright/test";

test("Warden beacon and enraged encounter in Frontier", async ({
  page,
}, info) => {
  const errors = [];
  page.on("pageerror", (e) => errors.push(e.message));
  await page.addInitScript(() => {
    const proto = CanvasRenderingContext2D.prototype;
    const paint = proto.fillText;
    proto.fillText = function (label, ...args) {
      if (this.canvas.id === "overlay") {
        if (label.endsWith(" tiles")) {
          window.beacon = label;
        }
        if (label.startsWith("THE WARDEN") || label.startsWith("LEVIATHAN")) {
          window.bossTitle = label;
        }
      }
      return paint.call(this, label, ...args);
    };
  });
  // Move only the incoming visual fixture after checking the real global beacon.
  let nearby = false;
  await page.routeWebSocket("**/raid", (socket) => {
    const server = socket.connectToServer();
    server.onMessage((data) => {
      const f = JSON.parse(String(data));
      if (nearby && f.Boss) {
        Object.assign(f.Boss, {
          X: f.Origin.X + 94,
          Y: f.Origin.Y + 28,
          HP: 400,
          Phase: 2,
          State: "vent",
          WeakKind: "reactor",
          WeakPoint: { X: f.Origin.X + 94, Y: f.Origin.Y + 28 },
        });
        f.Drones.push({
          ...f.Boss,
          Kind: f.Boss.Kind || "warden",
          ID: 99999,
          Scale: 2.6,
          Angle: 2,
          Lock: f.Players[f.ID],
        });
      }
      socket.send(JSON.stringify(f));
    });
  });
  await page.goto("/");
  await page.getByRole("button", { name: /Drop in/ }).click();
  await expect
    .poll(() => page.evaluate(() => window.beacon))
    .toMatch(/\d+ tiles/);
  nearby = true;
  await expect
    .poll(() => page.evaluate(() => window.bossTitle))
    .toContain("THE WARDEN  /  II   400 HP");
  await page.screenshot({ path: info.outputPath("warden.png") });
  expect(errors).toEqual([]);
});
