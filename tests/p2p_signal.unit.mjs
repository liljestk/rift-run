import test from "node:test";
import assert from "node:assert/strict";
import {
  encodeSignal,
  decodeSignal,
  compressText,
  decompressText,
} from "../web/p2p_signal.ts";
import {
  loadStats,
  saveCallsign,
  recordRun,
  resetStats,
} from "../web/p2p_stats.ts";

function memoryStorage() {
  const map = new Map();
  return {
    getItem: (k) => (map.has(k) ? map.get(k) : null),
    setItem: (k, v) => map.set(k, String(v)),
    removeItem: (k) => map.delete(k),
    clear: () => map.clear(),
    key: (i) => Array.from(map.keys())[i] ?? null,
    get length() {
      return map.size;
    },
  };
}

test("encodeSignal and decodeSignal round-trip offer and answer", async () => {
  const sampleSdp = [
    "v=0",
    "o=- 12345 2 IN IP4 127.0.0.1",
    "s=-",
    "t=0 0",
    "a=group:BUNDLE 0",
    "m=application 9 UDP/DTLS/SCTP webrtc-datachannel",
    "c=IN IP4 192.168.1.42",
    "a=ice-ufrag:abcd",
    "a=ice-pwd:supersecretpassword1234",
    "a=fingerprint:sha-256 AA:BB:CC:DD",
    "a=setup:actpass",
    "a=mid:0",
    "a=sctp-port:5000",
    "a=candidate:1 1 udp 2122260223 192.168.1.42 54321 typ host",
    "",
  ].join("\r\n");

  const code = await encodeSignal({ v: 1, t: "o", s: sampleSdp, n: "Alpha" });
  assert.ok(code.startsWith("RIFT1:"), "code must start with RIFT1:");
  const decoded = await decodeSignal(code, "o");
  assert.equal(decoded.v, 1);
  assert.equal(decoded.t, "o");
  assert.equal(decoded.n, "Alpha");
  assert.ok(decoded.s.includes("a=ice-ufrag:abcd"));
  assert.ok(decoded.s.includes("192.168.1.42"));
});

test("decodeSignal rejects malformed, truncated, and wrong-type codes", async () => {
  await assert.rejects(() => decodeSignal(""), /invalid/i);
  await assert.rejects(() => decodeSignal("BAD:abc"), /invalid/i);
  await assert.rejects(
    () => decodeSignal("RIFT1:!!!notbase64!!!"),
    /corrupt|invalid/i,
  );
  const offer = await encodeSignal({ v: 1, t: "o", s: "v=0\r\n" });
  await assert.rejects(() => decodeSignal(offer, "a"), /answer|offer/i);
});

test("compressText and decompressText round-trip snapshot JSON", async () => {
  const raw = JSON.stringify({
    ID: "1",
    Online: 4,
    Rows: Array.from({ length: 20 }, () => "####....####...."),
  });
  const packed = await compressText(raw);
  assert.ok(packed.byteLength < raw.length);
  const restored = await decompressText(packed);
  assert.equal(restored, raw);
});

test("local P2P stats persist, update, reset and recover from corrupt JSON", () => {
  const store = memoryStorage();
  const initial = loadStats(store);
  assert.deepEqual(initial, {
    runs: 0,
    extractions: 0,
    kills: 0,
    bestAmber: 0,
    callsign: "",
  });
  saveCallsign("  Frost  ", store);
  let stats = recordRun(true, 12, 3, store);
  assert.equal(stats.runs, 1);
  assert.equal(stats.extractions, 1);
  assert.equal(stats.kills, 3);
  assert.equal(stats.bestAmber, 12);
  assert.equal(stats.callsign, "Frost");

  stats = recordRun(false, 4, 2, store);
  assert.equal(stats.runs, 2);
  assert.equal(stats.extractions, 1);
  assert.equal(stats.kills, 5);
  assert.equal(stats.bestAmber, 12);

  store.setItem("rift_p2p_stats_v1", "{broken");
  assert.equal(loadStats(store).runs, 0);

  resetStats(store);
  assert.equal(loadStats(store).runs, 0);
});

test("decompressText rejects corrupt input without unhandled rejections", async () => {
  const unhandled = [];
  const onUnhandled = (reason) => unhandled.push(reason);
  process.on("unhandledRejection", onUnhandled);
  try {
    await assert.rejects(() =>
      decompressText(new Uint8Array([0xff, 0xff, 0xff, 0xff, 0x00, 0x13])),
    );
    await new Promise((resolve) => setTimeout(resolve, 20));
    assert.deepEqual(unhandled, []);
  } finally {
    process.off("unhandledRejection", onUnhandled);
  }
});
