import test from "node:test";
import assert from "node:assert/strict";
import { project } from "../web/marker_icons.ts";

test("project maps eye origin and viewport center accurately", () => {
  const eye = { X: 10, Y: 20 };
  const kick = { x: 0, y: 0 };
  const scaleX = 1920 / 960;
  const scaleY = 1080 / 540;
  assert.deepEqual(project(10, 20, eye, kick, scaleX, scaleY), { x: 0, y: 0 });
  assert.deepEqual(project(90, 65, eye, kick, scaleX, scaleY), {
    x: 960,
    y: 540,
  });
});

test("project applies Three.js camera shake direction accurately", () => {
  const eye = { X: 0, Y: 0 };
  const kick = { x: 5, y: 4 };
  const scaleX = 2;
  const scaleY = 2;
  assert.deepEqual(project(80, 45, eye, kick, scaleX, scaleY), {
    x: 950,
    y: 548,
  });
});
