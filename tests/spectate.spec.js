// Verify death screen, human kill-cam replay, spectating controls and casualty debrief.
import { test, expect } from "@playwright/test";

function makeKilledFrame(frame) {
  frame.Real = true;
  const me = frame.Players[frame.ID];
  me.Status = "spectating";
  me.WatchID = "99";
  me.Report = {
    Outcome: "lost",
    Cause: "pilot",
    KillerID: "99",
    KillerGear: 1,
    Amber: 12,
    Bonus: 0,
    Cores: 1,
    Weapons: [4],
    Armor: [1, 0, 0],
    Kills: 2,
  };
  frame.Players["99"] = {
    ...me,
    Status: "live",
    HP: 80,
    Name: "Rival",
    Report: null,
  };
  frame.Online = 2;
  return frame;
}

test("human kill triggers kill-cam replay, live spectating and loss debrief on exit", async ({
  page,
}) => {
  let injectDeath = false;
  let left = false;
  let lastFrame = null;
  await page.routeWebSocket(/\/raid$/, (ws) => {
    const server = ws.connectToServer();
    ws.onMessage((msg) => {
      if (JSON.parse(String(msg)).Leave) {
        left = true;
        if (lastFrame) {
          const done = structuredClone(lastFrame);
          done.Seq++;
          done.Type = "lobby";
          done.Players[done.ID].Status = "lost";
          done.Players[done.ID].WatchID = "";
          ws.send(JSON.stringify(done));
        }
        return;
      }
      server.send(msg);
    });
    server.onMessage((msg) => {
      const frame = JSON.parse(String(msg));
      if (
        injectDeath &&
        !left &&
        frame.Players?.[frame.ID]?.Status === "live"
      ) {
        lastFrame = makeKilledFrame(frame);
      }
      if (!left) {
        ws.send(JSON.stringify(frame));
      }
    });
  });
  await page.goto("/");
  await page.getByRole("button", { name: /Drop in/ }).click();
  await expect(page.locator("aside")).toContainText("HP");
  await page.waitForTimeout(350);
  injectDeath = true;
  await expect(page.locator("#death-banner")).toBeVisible();
  await expect(page.locator("#death-tag")).toHaveText("KILL CAM REPLAY");
  await expect(page.locator("#death-detail")).toContainText(
    "Killed by Pilot #99 (Lance)",
  );
  await page.locator("#skip-killcam").click();
  await expect(page.locator("#death-tag")).toHaveText("ELIMINATED");
  await expect(page.locator("#watch-label")).toContainText("Watching Rival");
  await page.locator("#watch-exit").click();
  await expect(page.locator("h1")).toHaveText("lost");
  await expect(page.locator("#debrief")).toContainText("Death Status · Lost");
  await expect(page.locator("#debrief")).toContainText("-12");
  await expect(page.locator("#debrief")).toContainText("Common Helmet");
});
