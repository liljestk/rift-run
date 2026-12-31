import { test, expect } from "@playwright/test";

function makeMultiCoreReceipt(f, me) {
  return [
    {
      V: 2,
      Type: "receipt",
      Seq: f.Seq + 100,
      Revision: f.Revision + 1,
      Receipt: {
        Real: true,
        Outcome: "extracted",
        Amber: 4,
        Bonus: 3,
        CoreBonus: 6,
        Cores: 2,
        Kills: 2,
        XP: 30,
        StartLevel: 1,
        ActiveTicks: 300,
        Grapple: false,
        Parts: {},
        Weapons: [],
        Armor: [0, 0, 0],
        Cause: "",
        KillerID: "",
        KillerGear: 0,
      },
    },
    {
      ...f,
      Type: "lobby",
      Real: true,
      Seq: f.Seq + 101,
      Revision: f.Revision + 1,
      Players: { [f.ID]: { ...me, Status: "banked" } },
    },
  ];
}

function patchFrame(f, state) {
  f.Condition = "normal";
  f.Biomes = Array(8).fill("canyon");
  const me = f.Players[f.ID];
  me.Hidden = state.hidden;
  if (f.Chart) {
    for (const area of f.Chart) {
      area.Sites = [
        {
          ID: "mining_camp",
          Name: "Mining camp",
          Action: "Recover supplies",
          Hint: "Recover supplies in the hut",
          X: me.X + 12,
          Y: me.Y,
          Bit: 1,
          Panel: { X: me.X + 12, Y: me.Y },
        },
      ];
    }
  }
  f.Gates = [
    ...(f.Gates ?? []),
    {
      ID: 910,
      Kind: "lift",
      Wait: 10 * f.Hz,
      HP: 1,
      MaxHP: 1,
      Angle: 0,
      X: me.X + 6,
      Y: me.Y,
    },
  ];
  return me;
}

async function stubTacticalFeed(page) {
  const state = { hidden: false, finish: false };
  await page.addInitScript(() => {
    window.overlayText = new Set();
    const fill = CanvasRenderingContext2D.prototype.fillText;
    CanvasRenderingContext2D.prototype.fillText = function (text, ...rest) {
      if (this.canvas.id === "overlay") {
        window.overlayText.add(String(text));
      }
      return fill.call(this, text, ...rest);
    };
  });
  await page.routeWebSocket("**/raid", (socket) => {
    const server = socket.connectToServer();
    server.onMessage((raw) => {
      const f = JSON.parse(String(raw));
      if (f.Type === "enter" || f.Type === "raid") {
        const me = patchFrame(f, state);
        if (state.finish) {
          state.finish = false;
          for (const msg of makeMultiCoreReceipt(f, me)) {
            socket.send(JSON.stringify(msg));
          }
          return;
        }
      }
      socket.send(JSON.stringify(f));
    });
  });
  return state;
}

test("tactical depth UI cues: loud lift, biome traits, resupply hint, shadow stealth and multi-core bounty", async ({
  page,
}) => {
  const state = await stubTacticalFeed(page);
  const errors = [];
  page.on("pageerror", (err) => errors.push(err.message));
  await page.goto("/");
  await page.getByRole("button", { name: "Drop in" }).click();

  await expect(page.locator("#route")).toContainText(
    "Lift arriving 10s · loud",
  );
  await expect
    .poll(() =>
      page.evaluate(() => window.overlayText.has("Arriving 10s · Loud")),
    )
    .toBe(true);

  await expect(page.locator("#condition")).toBeHidden();
  state.hidden = true;
  await expect(page.locator("#condition")).toHaveText("Shadow");

  await page.keyboard.down("m");
  await expect
    .poll(() =>
      page.evaluate(() =>
        Array.from(window.overlayText).some((t) =>
          t.includes("CANYON · CROSSWIND"),
        ),
      ),
    )
    .toBe(true);
  await expect
    .poll(() =>
      page.evaluate(() =>
        Array.from(window.overlayText).some((t) => t.startsWith("Resupply · ")),
      ),
    )
    .toBe(true);
  await page.keyboard.up("m");

  state.finish = true;
  const debrief = page.locator("#debrief");
  await expect(debrief).toBeVisible();
  await expect(debrief).toContainText("Multi-Core Bounty");
  await expect(debrief).toContainText("+6 ◆");
  await expect(debrief).toContainText("+13 (+3 contract)");
  expect(errors).toEqual([]);
});
