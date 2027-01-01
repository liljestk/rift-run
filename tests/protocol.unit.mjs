import test from "node:test";
import assert from "node:assert/strict";
import { createFeed, command, checkedCatalog, inbox } from "../web/protocol.ts";

test("unordered raid traffic cannot overtake state or resurrect a finished run", () => {
  const catalog = checkedCatalog(
    JSON.stringify({ V: 2, Type: "catalog", Tools: [{}] }),
  );
  const read = createFeed(catalog, assert.fail);
  function deliver(Type, Seq, Revision, data = {}) {
    return read(JSON.stringify({ Type, Seq, Revision, V: 2, ...data }));
  }
  const pilot = (Status) => ({ ID: "a", Players: { a: { Status } } });
  deliver("profile", 1, 1, { Profile: { Stash: [1], Bank: 7 } });
  assert.equal(deliver("raid", 5, 2, pilot("live")), undefined);
  assert.equal(deliver("lobby", 2, 1, pilot("ready")).Bank, 7);
  deliver("enter", 3, 2, pilot("live"));
  assert.deepEqual(deliver("raid", 5, 2, pilot("live")).Stash, [1]);
  assert.equal(deliver("raid", 4, 2, pilot("live")), undefined);
  deliver("receipt", 6, 3, { Receipt: { XP: 8 } });
  const result = deliver("lobby", 7, 3, pilot("banked"));
  assert.equal(result.Players.a.Report.XP, 8);
  assert.equal(deliver("raid", 8, 2, pilot("live")), undefined);
  assert.equal(
    deliver("enter", 9, 4, pilot("live")).Players.a.Report,
    undefined,
  );
});

test("incompatible catalogs fail and early control messages survive pairing", () => {
  assert.throws(() => checkedCatalog('{"V":1,"Type":"catalog","Tools":[{}]}'));
  assert.deepEqual(JSON.parse(command("watch", { Leave: true })), {
    V: 2,
    Type: "watch",
    Leave: true,
  });
  const feed = inbox();
  const seen = [];
  feed.push("profile");
  feed.push("lobby");
  feed.attach((msg) => seen.push(msg));
  feed.push("enter");
  assert.deepEqual(seen, ["profile", "lobby", "enter"]);
});

test("malformed packets and frames without the local pilot do not advance state", () => {
  const catalog = checkedCatalog(
    JSON.stringify({ V: 2, Type: "catalog", Tools: [{}] }),
  );
  const read = createFeed(catalog, assert.fail);
  const pilot = { ID: "a", Players: { a: { Status: "ready" } } };
  const deliver = (Type, Seq, data = pilot) =>
    read(JSON.stringify({ Type, Seq, Revision: 1, V: 2, ...data }));
  assert.equal(read("{not json"), undefined);
  assert.equal(read("null"), undefined);
  deliver("profile", 1, { Profile: { Bank: 3 } });
  assert.equal(deliver("lobby", 2, { ID: "a", Players: {} }), undefined);
  assert.equal(deliver("mystery", 3, {}), undefined);
  // Seq 2 and 3 were rejected, so a valid lobby with Seq 2 is still accepted.
  assert.equal(deliver("lobby", 2).Bank, 3);
});

test("inbox overflow drops the oldest raid frame instead of throwing", () => {
  const feed = inbox();
  const raid = (n) => JSON.stringify({ V: 2, Type: "raid", Seq: n });
  feed.push("profile");
  for (let i = 1; i <= 7; i++) {
    feed.push(raid(i));
  }
  feed.push("lobby");
  feed.push("enter");
  const seen = [];
  feed.attach((msg) => seen.push(msg));
  assert.equal(seen.length, 8);
  assert.equal(seen[0], "profile");
  assert.ok(!seen.includes(raid(1)) && !seen.includes(raid(2)));
  assert.deepEqual(seen.slice(-2), ["lobby", "enter"]);
});

test("sector catalog, lobby activity, and raid surge fields survive decoding", () => {
  const catalog = checkedCatalog(
    JSON.stringify({
      V: 2,
      Type: "catalog",
      Tools: [{}],
      Sectors: [{ ID: "outer_ridge", Name: "Outer Ridge" }],
    }),
  );
  const read = createFeed(catalog, assert.fail);
  const deliver = (Type, Seq, Revision, data = {}) =>
    read(JSON.stringify({ Type, Seq, Revision, V: 2, ...data }));
  const pilot = (Status) => ({ ID: "a", Players: { a: { Status } } });
  deliver("profile", 1, 1, { Profile: { Bank: 0 } });
  const lobby = deliver("lobby", 2, 1, {
    ...pilot("ready"),
    SectorPop: { outer_ridge: "Active" },
  });
  assert.equal(lobby.Sectors[0].ID, "outer_ridge");
  assert.equal(lobby.SectorPop.outer_ridge, "Active");
  const lobbyKeep = deliver("lobby", 3, 2, pilot("ready"));
  assert.equal(lobbyKeep.SectorPop.outer_ridge, "Active");
  const enter = deliver("enter", 4, 3, {
    ...pilot("live"),
    SectorID: "outer_ridge",
    Entryways: [
      { Kind: "slope", SurfaceX: 10, SurfaceY: 20, BottomX: 18, BottomY: 60 },
    ],
    Surge: { Phase: 1, Label: "Surging" },
    DigHint: "Hard Rock",
  });
  assert.equal(enter.SectorID, "outer_ridge");
  assert.equal(enter.Entryways[0].Kind, "slope");
  assert.equal(enter.Surge.Phase, 1);
  assert.equal(enter.DigHint, "Hard Rock");
  const raid = deliver("raid", 5, 3, {
    ...pilot("live"),
    SectorID: "outer_ridge",
    Surge: { Phase: 3, OvertimeSec: 45 },
    DigHint: "Alloy Seal",
  });
  assert.equal(raid.SectorID, "outer_ridge");
  assert.equal(raid.Surge.OvertimeSec, 45);
  assert.equal(raid.DigHint, "Alloy Seal");
});
