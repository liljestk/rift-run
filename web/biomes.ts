// Biome palettes, rock texture parameters and district lookup for the client.
import type { Frame } from "./scene";

export type BiomeID = "alpine" | "cavern" | "canyon" | "volcanic" | "ruins";

export type BiomeStyle = {
  id: BiomeID;
  label: string;
  rock: [number, number, number];
  strata: number;
  outline: string;
  rim: string;
  cap: string;
  capEdge: string;
  sand: string;
  sandEdge: string;
  brick: string;
  ledgeShadow: string;
  ledgeMid: string;
  ledgeLit: string;
  ledgeTop: string;
  icicle: string;
};

const districtWidth = 640;

export const biomes: Record<BiomeID, BiomeStyle> = {
  alpine: {
    id: "alpine",
    label: "ALPINE",
    rock: [41, 48, 51],
    strata: 0.39,
    outline: "#070e1b70",
    rim: "#e8c79466",
    cap: "#c5d6e5ec",
    capEdge: "#ffffff70",
    sand: "#d6a168ce",
    sandEdge: "#f6ce8e7a",
    brick: "#50616bf0",
    ledgeShadow: "#61788aba",
    ledgeMid: "#a0b5c3",
    ledgeLit: "#dce4ec",
    ledgeTop: "#fff7e6",
    icicle: "#c6dce5bb",
  },
  cavern: {
    id: "cavern",
    label: "CAVERN",
    rock: [27, 42, 46],
    strata: 0.24,
    outline: "#040d1190",
    rim: "#4cd7b655",
    cap: "#3b8f7aec",
    capEdge: "#8cf5d870",
    sand: "#5e7a72ce",
    sandEdge: "#98c2b270",
    brick: "#3b4c54f0",
    ledgeShadow: "#1b3a3aba",
    ledgeMid: "#2c6b60",
    ledgeLit: "#4ba68c",
    ledgeTop: "#8ef2d2",
    icicle: "#5ed6c4aa",
  },
  canyon: {
    id: "canyon",
    label: "CANYON",
    rock: [92, 52, 38],
    strata: 0.62,
    outline: "#220c0678",
    rim: "#ffbe7a6e",
    cap: "#c2864fec",
    capEdge: "#f7cfa070",
    sand: "#df9b58d8",
    sandEdge: "#ffd39282",
    brick: "#78584af0",
    ledgeShadow: "#5c301eba",
    ledgeMid: "#b06e3f",
    ledgeLit: "#d9975b",
    ledgeTop: "#ffdfa8",
    icicle: "",
  },
  volcanic: {
    id: "volcanic",
    label: "VOLCANIC",
    rock: [32, 28, 33],
    strata: 0.31,
    outline: "#0b050794",
    rim: "#ff723866",
    cap: "#696166ec",
    capEdge: "#ffb08a5c",
    sand: "#8a4d34d2",
    sandEdge: "#ff8c4a75",
    brick: "#4b3e42f0",
    ledgeShadow: "#281c20ba",
    ledgeMid: "#574a4d",
    ledgeLit: "#7c6b6d",
    ledgeTop: "#ff9b66",
    icicle: "#ff6a2b99",
  },
  ruins: {
    id: "ruins",
    label: "RUINS",
    rock: [52, 56, 62],
    strata: 0.18,
    outline: "#0b101880",
    rim: "#9ec2de5c",
    cap: "#80949aec",
    capEdge: "#d4e4ea66",
    sand: "#8f8372ce",
    sandEdge: "#c9bea870",
    brick: "#5a6770f0",
    ledgeShadow: "#35444dba",
    ledgeMid: "#62737c",
    ledgeLit: "#8b9da6",
    ledgeTop: "#d4e3ea",
    icicle: "#9eb8c799",
  },
};

export function biomeAt(f: Frame, worldX?: number): BiomeID {
  const list = f.Biomes;
  if (!list || list.length === 0) {
    return "alpine";
  }
  if (f.Compact) {
    return toBiome(list[0]);
  }
  const x = worldX ?? f.Origin.X + 80;
  const idx = Math.max(
    0,
    Math.min(list.length - 1, Math.floor(x / districtWidth)),
  );
  return toBiome(list[idx]);
}

function toBiome(id: string): BiomeID {
  if (id in biomes) {
    return id as BiomeID;
  }
  return "alpine";
}
