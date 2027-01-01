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
  renderScale,
  width,
  height,
  terrainWidth,
  terrainHeight,
  camWidth,
  camHeight,
} from "./art";

function layer(
  scene: Scene,
  z: number,
  w = width,
  h = height,
  dpr = renderScale,
) {
  const ctx = surface(w * dpr, h * dpr);
  const map = new CanvasTexture(ctx.canvas);
  map.colorSpace = SRGBColorSpace;
  map.magFilter = LinearFilter;
  map.minFilter = LinearFilter;
  map.generateMipmaps = false;
  const plane = new Mesh(
    new PlaneGeometry(w, h),
    new MeshBasicMaterial({
      map,
      transparent: z > 0,
      depthTest: false,
      depthWrite: false,
    }),
  );
  plane.position.z = z;
  plane.renderOrder = z;
  scene.add(plane);
  return { ctx, map, plane, w, h, dpr };
}

// Drop only framebuffer resolution after sustained misses. Retain the same aiming coordinates.
function pacing(renderer: WebGLRenderer) {
  const fullW = width * renderScale;
  const fullH = height * renderScale;
  let started = 0;
  let count = 0;
  let reduced = false;
  return {
    step(now: number, live: boolean) {
      if (!live || !started || now - started > 1800) {
        started = now;
        count = 0;
        if (reduced && !live) {
          renderer.setSize(fullW, fullH, false);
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
      if (!reduced && rate < 50) {
        renderer.setSize(1280, 720, false);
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
  const fw = width * renderScale;
  const fh = height * renderScale;
  canvas.width = fw;
  canvas.height = fh;
  const ctx = canvas.getContext("2d");
  if (!ctx) {
    throw Error("Canvas unavailable");
  }
  canvas.dataset.renderer = "2d";
  const sx = fw / camWidth;
  const sy = fh / camHeight;
  return () => {
    ctx.setTransform(1, 0, 0, 1, 0, 0);
    ctx.clearRect(0, 0, fw, fh);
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
  const context = canvas.getContext("webgl2", {
    alpha: false,
    antialias: false,
    depth: false,
    stencil: false,
    powerPreference: "high-performance",
  });
  if (!context) {
    const render = flatRenderer(canvas, [background, terrain, actors], camera);
    return { ...layers, render, pace: () => false };
  }
  const renderer = new WebGLRenderer({
    canvas,
    context,
    alpha: false,
    antialias: false,
    depth: false,
    stencil: false,
  });
  renderer.setSize(width * renderScale, height * renderScale, false);
  const pacer = pacing(renderer);
  return {
    ...layers,
    render: () => renderer.render(scene, camera),
    pace: pacer.step,
  };
}
