import { test, expect } from "@playwright/test";

test("Fast keeps Dead Air through the next drop and reconnect", async ({
  page,
}) => {
  await page.goto("/");
  await page.locator("#drop").click();
  await expect(page.locator("#tracker")).toContainText("First Light");
  const keys = ["f", "e", "Shift", "d"];
  for (const key of keys) {
    await page.keyboard.down(key);
  }
  await expect(page.locator("h1")).toHaveText("Extracted", { timeout: 14000 });
  for (const key of keys) {
    await page.keyboard.up(key);
  }
  await expect(page.locator("#campaign")).toContainText("2/5 Dead Air");
  await page.locator("#drop").click();
  await expect(page.locator("#tracker")).toContainText("Dead Air");
  await page.reload();
  await page.getByText("Real", { exact: true }).click();
  await page.getByText("Vault Run", { exact: true }).click();
  await expect(page.locator("#campaign")).toContainText(
    "Dead Air · Requires Frontier",
  );
  await page.locator("#drop").click();
  await expect(page.locator("#tracker")).toContainText(
    "Dead Air · Unavailable",
  );
});

test("Vault previews the actual job and payout on touch", async ({
  browser,
}, info) => {
  const page = await browser.newPage({
    viewport: { width: 844, height: 390 },
    hasTouch: true,
    isMobile: true,
  });
  await page.goto("/");
  await page.getByText("Real", { exact: true }).tap();
  await page.getByText("High Voltage", { exact: true }).tap();
  await page.getByText("Vault Run", { exact: true }).tap();
  await expect(page.locator("#Mission label:visible")).toHaveCount(3);
  const checked = page.locator("#Mission label:has(:checked)");
  await expect(checked).toContainText("Salvage");
  await expect(page.locator("#route-brief b")).toHaveText("+3 ◆");
  await expect(page.locator("#route-brief")).toContainText("+60 XP");
  await page.locator("#Mission").scrollIntoViewIfNeeded();
  await page.screenshot({ path: info.outputPath("vault-choices.png") });
  await page.locator("#Mode label").first().tap();
  await expect(checked).toContainText("High Voltage");
  await page.locator("#Mission").getByText("Demolition", { exact: true }).tap();
  await page.getByText("Vault Run", { exact: true }).tap();
  await expect(checked).toContainText("Blackout");
  await page.locator("#drop").tap();
  await expect(page.locator("#tracker")).toContainText("0/3");
  await page.close();
});

test("Real forecasts the banked XP and shows repeat options", async ({
  page,
}, info) => {
  test.setTimeout(45000);
  await page.goto("/");
  await page.getByText("Real", { exact: true }).click();
  for (const xp of [160, 60]) {
    await page.locator("#drop").click();
    await expect(page.locator("#tracker")).toContainText("Handgun");
    const keys = ["f", "e", "Shift", "d"];
    for (const key of keys) {
      await page.keyboard.down(key);
    }
    await expect(page.locator("#tracker")).toContainText(
      "+" + xp + " XP on exit",
      { timeout: 9500 },
    );
    await expect(page.locator("#debrief")).toContainText("+" + xp + " ·", {
      timeout: 14000,
    });
    for (const key of keys) {
      await page.keyboard.up(key);
    }
    await expect(page.locator("h1")).toHaveText("banked");
  }
  const brief = page.locator("#route-brief");
  await expect(brief).toContainText("Core +8");
  await expect(brief).toContainText("Jam a hunter +60");
  await brief.scrollIntoViewIfNeeded();
  await page.screenshot({ path: info.outputPath("repeat.png") });
});

test("touch explains blocked stages, pursuit and broken armor", async ({
  browser,
}, info) => {
  const page = await browser.newPage({
    viewport: { width: 844, height: 390 },
    hasTouch: true,
    isMobile: true,
  });
  let state = "tracked";
  await page.routeWebSocket("**/raid", (socket) => {
    const server = socket.connectToServer();
    server.onMessage((raw) => {
      const frame = JSON.parse(String(raw));
      const me = frame.Players?.[frame.ID];
      if (frame.Type === "profile") {
        frame.Profile.CampaignStage = 4;
      }
      if (me?.Status === "live") {
        me.Stage = 4;
        me.StageBlocked = true;
        me.Cores = 1;
        me.Jammed = state === "jammed";
        if (state === "receipt") {
          frame.Type = "lobby";
          me.Status = "banked";
          me.Report = {
            Outcome: "extracted",
            Amber: 2,
            Bonus: 0,
            Armor: [],
            Cores: 1,
            Weapons: [],
            Kills: 0,
            Jammed: true,
            Broken: [{ Item: 6, Cause: "hunter" }],
          };
        }
      }
      socket.send(JSON.stringify(frame));
    });
  });
  await page.goto("/");
  await page.getByText("Real", { exact: true }).tap();
  await expect(page.locator("#campaign")).toContainText(
    "Requires Fast or Real Depths",
  );
  await page.locator("#drop").tap();
  await expect(page.locator("#tracker")).toContainText("Stage unavailable");
  await expect(page.locator("#warning")).toContainText("JAM AT CONSOLE");
  await page.screenshot({ path: info.outputPath("tracked.png") });
  state = "jammed";
  await expect(page.locator("#warning")).toContainText("NEXT CORE");
  state = "receipt";
  await expect(page.locator("#debrief")).toContainText("Common Vest · hunter");
  await expect(page.locator("#debrief")).toContainText("Jammed at a landmark");
  await page.close();
});
