// The same painted layers feed WebGL and the Canvas 2D fallback.
import {
  CanvasTexture,
  LinearFilter,
  Mesh,
  MeshBasicMaterial,
  OrthographicCamera,
  PlaneGeometry,
  SRGBColorSpace,
  Scene,
  WebGLRenderer,
} from "three";
import {
  surface,
  width,
  height,
  terrainWidth,
  terrainHeight,
  camWidth,
  camHeight,
} from "./art";

function layer(scene: Scene, z: number, w = width, h = height) {
  const ctx = surface(w, h);
  const map = new CanvasTexture(ctx.canvas);
  map.colorSpace = SRGBColorSpace;
  map.magFilter = LinearFilter;
  map.minFilter = LinearFilter;
  map.generateMipmaps = false;
  const plane = new Mesh(
    new PlaneGeometry(w, h),
    new MeshBasicMaterial({ map, transparent: true }),
  );
  plane.position.z = z;
  scene.add(plane);
  return { ctx, map, plane, w, h };
}

// Drop only framebuffer resolution after sustained misses. Retain the same aiming coordinates.
function pacing(renderer: WebGLRenderer) {
  let started = 0;
  let count = 0;
  let reduced = false;
  return {
    step(now: number, live: boolean) {
      if (!live || !started || now - started > 1800) {
        started = now;
        count = 0;
        if (reduced && !live) {
          renderer.setSize(width, height, false);
          reduced = false;
        }
        return reduced;
      }
      count++;
      const span = now - started;
      if (span < 850) {
        return reduced;
      }
      const rate = (count * 1000) / span;
      if (!reduced && rate < 54) {
        renderer.setSize(768, 432, false);
        reduced = true;
      }
      started = now;
      count = 0;
      return reduced;
    },
    isReduced: () => reduced,
  };
}

function makeCamera() {
  const hw = camWidth / 2;
  const hh = camHeight / 2;
  const camera = new OrthographicCamera(-hw, hw, hh, -hh, 0.1, 10);
  camera.position.z = 5;
  return camera;
}

type Layer = ReturnType<typeof layer>;

function flatRenderer(
  canvas: HTMLCanvasElement,
  layers: Layer[],
  camera: OrthographicCamera,
) {
  canvas.width = width;
  canvas.height = height;
  const ctx = canvas.getContext("2d");
  if (!ctx) {
    throw Error("Canvas unavailable");
  }
  canvas.dataset.renderer = "2d";
  const sx = width / camWidth;
  const sy = height / camHeight;
  return () => {
    ctx.setTransform(1, 0, 0, 1, 0, 0);
    ctx.clearRect(0, 0, width, height);
    ctx.setTransform(sx, 0, 0, sy, 0, 0);
    for (const { plane, ctx: source, w: lw, h: lh } of layers) {
      if (!plane.visible) {
        continue;
      }
      const w = lw * plane.scale.x;
      const h = lh * plane.scale.y;
      const x = (camWidth - w) / 2 + plane.position.x - camera.position.x;
      const y = (camHeight - h) / 2 - plane.position.y + camera.position.y;
      ctx.drawImage(source.canvas, x, y, w, h);
    }
  };
}

export function compositor(canvas: HTMLCanvasElement) {
  const camera = makeCamera();
  const scene = new Scene();
  const background = layer(scene, 0);
  const terrain = layer(scene, 1, terrainWidth, terrainHeight);
  const actors = layer(scene, 2);
  const layers = { background, terrain, actors, camera };
  const context = canvas.getContext("webgl2", { alpha: true });
  if (!context) {
    const render = flatRenderer(canvas, [background, terrain, actors], camera);
    return { ...layers, render, pace: () => false };
  }
  const renderer = new WebGLRenderer({ canvas, context });
  renderer.setSize(width, height, false);
  const pacer = pacing(renderer);
  return {
    ...layers,
    render: () => renderer.render(scene, camera),
    pace: pacer.step,
  };
}
