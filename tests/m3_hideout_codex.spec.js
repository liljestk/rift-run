// E2E verification for Milestone 3: Hideout Stations Hub, Mod Bench, 15-Node Skills, Codex, and Anomaly Map.
import { test, expect } from "@playwright/test";

const STATIONS = [
  ["research_lab", "Research Lab"],
  ["armory", "Armory"],
  ["fabrication_bench", "Fabrication Bench"],
  ["survey_command", "Survey Command"],
];

const RANK_40_XP = 36115;

function trackErrors(page) {
  const errors = [];
  page.on("pageerror", (err) => errors.push(`pageerror: ${err.message}`));
  page.on("console", (msg) => {
    if (msg.type() === "error") {
      errors.push(`console: ${msg.text()}`);
    }
  });
  return errors;
}

async function patchInitialProfile(page, fn) {
  await page.routeWebSocket("**/raid", (ws) => {
    const srv = ws.connectToServer();
    ws.onMessage((raw) => srv.send(raw));
    srv.onMessage((raw) => {
      const msg = JSON.parse(String(raw));
      if (msg.Type === "profile" && msg.Profile) {
        fn(msg.Profile);
      }
      ws.send(JSON.stringify(msg));
    });
  });
}

async function assertHideoutHub(page) {
  const hub = page.locator("#hideout-hub");
  await expect(hub).toBeVisible();
  const stations = hub.locator(".m3-station");
  await expect(stations).toHaveCount(4);
  for (const [id, name] of STATIONS) {
    const card = hub.locator(`.m3-station[data-station="${id}"]`);
    await expect(card).toContainText(name);
    await expect(card).toContainText("Lv 1 / 5");
  }
  await expect(hub).toContainText("Schematic Decoder");
  await expect(hub).toContainText("Fabrication Bench Crafts");
  await expect(hub).toContainText("Weapon Mod Bench");
  await expect(hub).toContainText("Elemental Armor Lining Bench");
  const craftCards = hub.locator(".m3-sub").nth(1).locator(".m3-card");
  expect(await craftCards.count()).toBeGreaterThanOrEqual(4);
  await expect(page.locator("#bench")).toBeAttached();
  await expect(page.locator("#supplies")).toBeAttached();
}

test("Hideout Stations Hub, Schematic Decoder, Crafts, and Mod/Lining Bench isolate to Real", async ({
  page,
}) => {
  const errors = trackErrors(page);
  await page.goto("/");
  await page.getByText("Real", { exact: true }).click();
  await page.locator('#tabs button[value="shop"]').click();
  await assertHideoutHub(page);

  await page.locator('#tabs button[value="raid"]').click();
  await page.getByText("Fast", { exact: true }).click();
  await page.locator('#tabs button[value="shop"]').click();
  await expect(page.locator("#hideout-hub")).toBeHidden();
  expect(errors).toEqual([]);
});

test("15-node skill tree (24 pts, Rank 15 free respec) and Codex Trophy Room", async ({
  page,
}) => {
  const errors = trackErrors(page);
  await page.goto("/");
  await page.getByText("Real", { exact: true }).click();
  await page.locator('#tabs button[value="skills"]').click();
  const skills = page.locator("#skills-panel");
  await expect(skills.locator(".skill-card")).toHaveCount(15);
  for (const branch of ["excavator", "ranger", "enforcer"]) {
    await expect(
      skills.locator(`.skill-branch[data-branch="${branch}"] .skill-card`),
    ).toHaveCount(5);
  }
  await expect(skills.locator(".skills-summary")).toContainText("24 points");
  await expect(skills.locator(".skills-summary")).toContainText("Rank 15");
  const reset = skills.locator("button.skills-reset");
  await expect(reset).toHaveText("Reset Skills (Free)");
  await expect(reset).toBeDisabled();

  await page.locator('#tabs button[value="journal"]').click();
  const codex = page.locator("#journal-panel #codex-room");
  await expect(codex).toBeVisible();
  await expect(codex).toContainText("24-MISSION STORY TRACKER");
  await expect(codex).toContainText("0 / 24");
  await expect(codex).toContainText("SECTOR DISCOVERY MATRIX");
  await expect(codex).toContainText("0 / 7");
  await expect(codex).toContainText("RELIC TROPHY GALLERY");
  await expect(codex.locator(".codex-relic")).toHaveCount(14);
  await expect(codex).toContainText("CODEX MILESTONES");
  await expect(codex.locator(".codex-milestone")).toHaveCount(8);
  expect(
    await page.locator("#journal-panel .journal-card").count(),
  ).toBeGreaterThan(0);
  expect(errors).toEqual([]);
});

test("Mission Map enforces Rank 40 / Survey Lv 4 lock, shows Anomaly badge, and Fast deploys cleanly", async ({
  page,
}) => {
  const errors = trackErrors(page);
  await page.goto("/");
  await page.getByText("Real", { exact: true }).click();
  const citadel = page.locator(
    '#sector-map .sector-node[data-sector="blackout_citadel"]',
  );
  await citadel.click();
  await expect(page.locator("#sector-map .sector-intel")).toContainText(
    "Requires Real Level 40",
  );
  const anomalies = page.locator(
    '#sector-map .sector-node[data-anomaly="true"]',
  );
  expect(await anomalies.count()).toBeGreaterThanOrEqual(1);
  await expect(anomalies.first().locator(".node-anomaly")).toContainText(
    "ANOMALY",
  );
  await expect(anomalies.first().locator(".node-anomaly")).toContainText(
    "+40%",
  );

  await patchInitialProfile(page, (p) => {
    p.Career.RealXP = RANK_40_XP;
    p.Career.Stations = [1, 1, 1, 1];
  });
  await page.reload();
  await page.getByText("Real", { exact: true }).click();
  await citadel.click();
  await expect(page.locator("#sector-map .sector-intel")).toContainText(
    "Requires Survey Command Lv 4",
  );

  await page.getByText("Fast", { exact: true }).click();
  await page.getByText("Frontier", { exact: true }).click();
  await page.locator("#drop").click();
  await expect(page.locator("body")).toHaveClass(/live/, { timeout: 15000 });
  expect(errors).toEqual([]);
});
