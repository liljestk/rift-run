// E2E verification for Milestone 5: Deep Frontier Rift Ranks I-V,
// 3-Stage Operations, Living World Community Projects, and Fast/Vault/P2P isolation.
import { test, expect } from "@playwright/test";

function trackErrors(page) {
  const errors = [];
  page.on("pageerror", (err) => errors.push(`pageerror: ${err.message}`));
  page.on("console", (m) => {
    if (m.type() === "error") {
      errors.push(`console: ${m.text()}`);
    }
  });
  return errors;
}

async function patchFrames(page, fn, onClientSend) {
  await page.routeWebSocket("**/raid", (ws) => {
    const srv = ws.connectToServer();
    ws.onMessage((raw) => {
      if (onClientSend && typeof raw === "string") {
        onClientSend(raw);
      }
      srv.send(raw);
    });
    srv.onMessage((raw) => {
      if (typeof raw !== "string" || !raw.startsWith("{")) {
        ws.send(raw);
        return;
      }
      const msg = JSON.parse(raw);
      fn(msg);
      ws.send(JSON.stringify(msg));
    });
  });
}

function mockVeteranCommunity() {
  const now = Math.floor(Date.now() / 1000);
  return {
    Cycle: 99,
    DefID: "relay_grid",
    Name: "Frostline Relay Restoration",
    Detail: "Extract Rift Cores to restore the perimeter relay grid.",
    Event: "relay",
    StartUnix: now - 3600,
    EndUnix: now + 7200,
    ActivePilots: 4,
    Target: 48,
    Progress: 48,
    Status: "succeeded",
    MyContrib: 14,
    Reward: { Amber: 60, Alloy: 2, Shards: 2 },
    ConsequenceKind: "supply_fee",
    ConsequenceDetail:
      "Supply interference: +10% Base supply markup for 24h (zero gear loss).",
    Claimable: [
      {
        Cycle: 99,
        DefID: "relay_grid",
        Name: "Frostline Relay Restoration",
        Reward: { Amber: 60, Alloy: 2, Shards: 2 },
      },
    ],
  };
}

function mockLiveEndgame(msg) {
  msg.Deep = {
    Rank: 3,
    Code: "III",
    Name: "Rift III · Dual Anomalies",
    YieldPct: 50,
    RestrictExits: false,
    ApexBoss: false,
    Anomalies: [
      {
        ID: "seismic_overload",
        Name: "Seismic Overload",
        Detail: "",
        YieldPct: 40,
        EndsUnix: 0,
      },
      {
        ID: "deep_whiteout",
        Name: "Deep Whiteout",
        Detail: "",
        YieldPct: 40,
        EndsUnix: 0,
      },
    ],
  };
  msg.Op = {
    OpID: 3,
    ID: "op_blackout_spire",
    Name: "Operation Blackout Spire",
    SectorID: msg.SectorID || "outer_ridge",
    Stage: 1,
    StageGoal: "Disable citadel defense array",
    Done: false,
    Located: true,
    HoldPct: 45,
    Target: { X: 260, Y: 260 },
    TargetLabel: "DEFENSE CONSOLE [E]",
    SectorActive: true,
  };
}

test("Endgame panel hides in Fast/Vault and shows rookie locks + live Community Project in Real Frontier", async ({
  page,
}) => {
  const errors = trackErrors(page);
  await page.goto("/");
  await expect(page.locator("#drop")).toBeEnabled({ timeout: 15000 });
  await expect(page.locator("#endgame-panel")).toBeHidden();

  await page.getByText("Real", { exact: true }).click();
  await expect(page.locator("#endgame-panel")).toBeVisible();
  await expect(
    page.locator('#deep-frontier-card button[data-rift="1"]'),
  ).toBeDisabled();
  await expect(page.locator("#operations-card")).toContainText(
    "Operation Blackout Spire",
  );
  await expect(page.locator("#community-card")).toContainText(
    "LIVING WORLD · COMMUNITY PROJECT",
  );
  await expect(page.locator("#community-card")).toContainText("Frozen for");

  await page.getByText("Vault Run", { exact: true }).click();
  await expect(page.locator("#endgame-panel")).toBeHidden();
  expect(errors).toEqual([]);
});

test("Veteran Rift Rank selection, Operation stage, Community Claim, and supply fee work cleanly", async ({
  page,
}) => {
  const errors = trackErrors(page);
  const sent = [];
  await patchFrames(
    page,
    (msg) => {
      if (msg.Type === "profile" && msg.Profile?.Career) {
        Object.assign(msg.Profile.Career, {
          RealXP: 60005,
          RiftRank: 3,
          Stations: [4, 4, 4, 4],
          OpID: 3,
          OpStage: 1,
          OpClears: 2,
        });
      }
      if (msg.Type === "lobby") {
        msg.Community = mockVeteranCommunity();
      }
    },
    (raw) => sent.push(raw),
  );

  await page.goto("/");
  await expect(page.locator("#drop")).toBeEnabled({ timeout: 15000 });
  await page.getByText("Real", { exact: true }).click();

  await expect(
    page.locator('#deep-frontier-card button[data-rift="3"]'),
  ).toBeEnabled();
  await expect(
    page.locator('#deep-frontier-card button[data-rift="4"]'),
  ).toBeDisabled();
  await page.locator('#deep-frontier-card button[data-rift="3"]').click();
  await expect(page.locator("#deep-frontier-card")).toContainText(
    "8M · RIFT III",
  );
  await expect(page.locator("#operations-card")).toContainText("CLEARS: 2");
  await expect(
    page.locator('#operations-card .eg-op[data-op="op_blackout_spire"]'),
  ).toContainText("Stage 2/3");
  await expect(page.locator("#community-card .eg-consequence")).toContainText(
    "+10% Base supply markup",
  );
  await page.locator('#community-card button[data-claim-cycle="99"]').click();
  expect(
    sent.some(
      (s) =>
        s.includes('"Work":"claim_project"') && s.includes('"Target":"99"'),
    ),
  ).toBe(true);
  expect(errors).toEqual([]);
});

test("Live Deep Frontier and Operation HUD render in-raid without errors", async ({
  page,
}) => {
  const errors = trackErrors(page);
  await patchFrames(page, (msg) => {
    if (msg.Type === "enter" || msg.Type === "raid") {
      mockLiveEndgame(msg);
    }
  });
  await page.goto("/");
  await expect(page.locator("#drop")).toBeEnabled({ timeout: 15000 });
  await page.getByText("Real", { exact: true }).click();
  await page.locator("#drop").click();
  await expect(page.locator("body")).toHaveClass(/live/, { timeout: 15000 });
  await expect(page.locator("#endgame-hud-layer .eg-hud-deep")).toContainText(
    "RIFT III · +50% YIELD",
  );
  await expect(page.locator("#endgame-hud-layer .eg-hud-deep")).toContainText(
    "Seismic Overload + Deep Whiteout",
  );
  await expect(page.locator("#endgame-hud-layer .eg-hud-op")).toContainText(
    "STAGE 2/3",
  );
  expect(errors).toEqual([]);
});

test("Offline P2P unlocks sandbox Rift Ranks and hides server-only Community Project", async ({
  page,
}) => {
  const errors = trackErrors(page);
  await page.goto("/");
  await expect(page.locator("#drop")).toBeEnabled({ timeout: 15000 });
  await page.locator("#p2p-open").click();
  await page.locator("#p2p-start-host").click();
  await expect(page.locator("body")).toHaveClass(/p2p/, { timeout: 15000 });
  await page.locator("#p2p-host-done").click();
  await page.getByText("Real", { exact: true }).click();
  await expect(
    page.locator('#deep-frontier-card button[data-rift="5"]'),
  ).toBeEnabled();
  await expect(page.locator("#community-card")).toHaveCount(0);
  expect(errors).toEqual([]);
});
