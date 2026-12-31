import { test, expect } from "@playwright/test";

// Presentation only. missions_test.go, events_test.go and campaign_test.go
// cover credit, sharing, fallbacks and commits on the server.
function inject(page, edit) {
  return page.routeWebSocket("**/raid", (socket) => {
    const server = socket.connectToServer();
    server.onMessage((raw) => {
      const f = JSON.parse(String(raw));
      if (f.Type === "enter" || f.Type === "raid") {
        edit(f, f.Players[f.ID]);
      }
      socket.send(JSON.stringify(f));
    });
  });
}

test("site contract shows its backup objective", async ({ page }) => {
  const errors = [];
  page.on("pageerror", (err) => errors.push(err.message));
  await inject(page, (f, me) => {
    // A lost relay switches to the actual Salvage contract.
    me.Mission = 0;
    me.Standby = true;
    me.Bonus = 0;
  });
  await page.goto("/");
  const board = page.locator("#Mission");
  for (const name of ["Dead Frequency", "Buried Treasure", "High Voltage"]) {
    await expect(board).toContainText(name);
  }
  await expect(page.locator("#campaign")).toContainText("1/5 First Light");
  await page.getByRole("button", { name: "Drop in" }).click();
  await expect(page.locator("#tracker")).toContainText(
    "Backup: Recover a field weapon 0/1",
  );
  expect(errors).toEqual([]);
});

test("campaign, elite and power cell cues", async ({ page }) => {
  const errors = [];
  page.on("pageerror", (err) => errors.push(err.message));
  await page.addInitScript(() => {
    window.labels = new Set();
    const fill = CanvasRenderingContext2D.prototype.fillText;
    CanvasRenderingContext2D.prototype.fillText = function (text, ...rest) {
      window.labels.add(String(text));
      return fill.call(this, text, ...rest);
    };
  });
  await inject(page, (f, me) => {
    me.Mission = 7;
    me.Stage = 1;
    me.StageDone = true;
    me.Bonus = 0;
    f.Power = {
      Cell: { X: me.X + 4, Y: me.Y },
      Receiver: { X: me.X + 300, Y: me.Y },
    };
    const elite = { ID: 999, X: me.X - 5, Y: me.Y, Kind: "walker" };
    f.Drones = [...(f.Drones ?? []), { ...elite, HP: 9, MaxHP: 9 }];
    f.Drones.at(-1).Elite = "Frostjaw";
  });
  await page.goto("/");
  await page.getByRole("button", { name: "Drop in" }).click();
  await expect(page.locator("#tracker")).toContainText(
    "Dead Air ✓ Extract to commit",
  );
  for (const text of ["⚡ Power cell", "☠ Frostjaw"]) {
    await expect
      .poll(() => page.evaluate((t) => window.labels.has(t), text))
      .toBe(true);
  }
  expect(errors).toEqual([]);
});
