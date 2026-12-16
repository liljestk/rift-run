// Shared render dimensions and seeded randomness in tile space.
export const scale = 6;
export const width = 960;
export const height = 540;
export function surface() {
  const canvas = document.createElement("canvas");
  canvas.width = width;
  canvas.height = height;
  const ctx = canvas.getContext("2d");
  if (!ctx) {
    throw Error("Canvas unavailable");
  }
  return ctx;
}

export function random(seed: number) {
  return () => {
    seed = (Math.imul(seed, 1664525) + 1013904223) >>> 0;
    return seed / 4294967296;
  };
}
