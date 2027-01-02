import { test, expect } from "@playwright/test";

test("the advertised case and shots use the server posting", async ({
  page,
}, info) => {
  let offer,
    joined,
    marker,
    shot = false,
    tracked = false;
  page.on("websocket", (socket) => {
    socket.on("framereceived", ({ payload }) => {
      const msg = JSON.parse(String(payload));
      if (msg.Board) {
        offer = msg.Board.Current;
      }
      if (msg.Case) {
        marker = msg.Case;
      }
      if (msg.Shots?.some((s) => s.Element === 1)) {
        shot = true;
      }
      if (msg.Fluids?.some((s) => s.Kind === 1)) {
        tracked = true;
      }
    });
    socket.on("framesent", ({ payload }) => {
      const msg = JSON.parse(String(payload));
      if (msg.Join) {
        joined = msg.Posting;
      }
    });
  });
  await page.goto("/");
  const card = page.locator("#posting");
  await expect(card).toContainText("Hourly case");
  await expect(card).toContainText("Next");
  await page.screenshot({ path: info.outputPath("hourly.png") });
  await page.getByText("Real", { exact: true }).click();
  await expect(card).toContainText("Foothills");
  await expect(card).toContainText("Mines opens at Real Lv 11");
  await page.getByText("Fast", { exact: true }).click();
  await page.getByText("Vault Run", { exact: true }).click();
  await expect(card).toContainText("15s");
  await page.locator("#drop").click();
  await expect(page.locator("#case-tracker")).toContainText("Opens");
  expect(joined).toBe(offer.ID);
  expect(marker.Posting).toBe(offer.ID);
  expect(marker.Reward).toEqual(offer.Reward);
  await page.keyboard.press("z");
  const water = page.getByRole("button", { name: "Water bomb" });
  await expect(water).toHaveAttribute("aria-pressed", "true");
  await page.mouse.click(852, 265, { delay: 180 });
  await expect.poll(() => shot).toBe(true);
  await expect.poll(() => tracked).toBe(true);
  await page.screenshot({ path: info.outputPath("water.png") });
  await page.keyboard.press("z");
  await expect(water).toHaveAttribute("aria-pressed", "false");
});

test("water button fires without page errors or whiteout", async ({
  page,
}, info) => {
  const errors = [];
  let sawWaterShot = false;
  page.on("pageerror", (err) => errors.push(err.message));
  page.on("websocket", (socket) => {
    socket.on("framereceived", ({ payload }) => {
      const msg = JSON.parse(String(payload));
      if (msg.Shots?.some((s) => s.Element === 1)) {
        sawWaterShot = true;
      }
    });
  });
  await page.goto("/");
  await page.locator("#drop").click();
  const water = page.getByRole("button", { name: "Water bomb" });
  await water.click();
  await expect(water).toHaveAttribute("aria-pressed", "true");
  await page.mouse.click(852, 265, { delay: 180 });
  await expect.poll(() => sawWaterShot).toBe(true);
  await page.evaluate(
    () =>
      new Promise((resolve) => {
        let frames = 0;
        const step = () => {
          frames++;
          if (frames >= 12) {
            resolve();
          } else {
            requestAnimationFrame(step);
          }
        };
        requestAnimationFrame(step);
      }),
  );
  const viewStats = await page.evaluate(() => {
    const view = document.getElementById("view");
    const ctx = view.getContext("2d", { alpha: false });
    const data = ctx.getImageData(0, 0, view.width, view.height).data;
    let total = 0;
    let white = 0;
    for (let i = 0; i < data.length; i += 64) {
      total++;
      if (data[i] >= 250 && data[i + 1] >= 250 && data[i + 2] >= 250) {
        white++;
      }
    }
    return {
      composite: ctx.globalCompositeOperation,
      whiteShare: white / total,
    };
  });
  await page.screenshot({ path: info.outputPath("water-button.png") });
  expect(errors).toEqual([]);
  expect(viewStats.composite).toBe("source-over");
  expect(viewStats.whiteShare).toBeLessThan(0.75);
});

test("touch can arm each element and return to the gun", async ({
  browser,
}, info) => {
  const page = await browser.newPage({
    viewport: { width: 720, height: 360 },
    hasTouch: true,
    isMobile: true,
  });
  await page.goto("/");
  await page.locator("#drop").tap();
  const buttons = page.locator("#element-bar button");
  await expect(buttons).toHaveCount(4);
  for (const button of await buttons.all()) {
    await button.tap();
    await expect(button).toHaveAttribute("aria-pressed", "true");
    const rect = await button.boundingBox();
    expect(rect.width).toBeGreaterThanOrEqual(44);
    expect(rect.height).toBeGreaterThanOrEqual(44);
  }
  await page.screenshot({ path: info.outputPath("touch-gust.png") });
  await buttons.last().tap();
  await expect(page.locator('#element-bar [aria-pressed="true"]')).toHaveCount(
    0,
  );
  await page.close();
});

test("survey displays Real routes on touch without Fast controls", async ({
  browser,
}, info) => {
  const page = await browser.newPage({
    viewport: { width: 844, height: 390 },
    hasTouch: true,
    isMobile: true,
  });
  await page.goto("/");
  await page.getByText("Real", { exact: true }).tap();
  await page.locator("#drop").tap();
  await expect(page.locator("#element-bar")).toBeHidden();
  await page.getByRole("button", { name: "Map" }).tap();
  await expect(page.getByRole("button", { name: "Map" })).toHaveClass(/on/);
  await page.screenshot({ path: info.outputPath("shafts.png") });
  await page.close();
});

// Render an extracted laser receipt regardless of the current UTC rotation.
// competition_test.go separately verifies the real journal, payment and equip checks.
test("a case receipt opens the exact locked laser without offering a required build", async ({
  page,
}) => {
  await page.routeWebSocket("**/raid", (socket) => {
    const server = socket.connectToServer();
    server.onMessage((raw) => {
      const f = JSON.parse(String(raw));
      if (f.Type === "profile") {
        f.Profile.Stash[68] = 1;
        f.Profile.Career.RealXP = 120;
      }
      if (f.Type === "lobby") {
        f.Players[f.ID].Status = "banked";
        f.Death = {
          Outcome: "extracted",
          XP: 1,
          Kills: 0,
          Claim: {
            Reward: { Target: "w68", Kind: "weapon", Item: 68, Amount: 1 },
          },
        };
      }
      socket.send(JSON.stringify(f));
    });
  });
  await page.goto("/");
  await expect(page.locator("#debrief")).toContainText("Lv 21");
  await expect(page.locator("#debrief")).toContainText("3 Cores");
  await page.locator("#debrief button").click();
  await expect(page.getByLabel("Blueprint")).toHaveValue("w68");
  await expect(page.locator("#bench")).toContainText("Owned 1");
  await expect(
    page.getByRole("button", { name: "Research · 3 Cores" }),
  ).toBeDisabled();
  await expect(page.getByRole("button", { name: "Equip in Real" })).toHaveCount(
    0,
  );
});
