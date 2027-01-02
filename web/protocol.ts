// Per-transport decoder. Never borrow inventory or receipts across reconnects.
import type { Frame, RunReport } from "./scene";

const VERSION = 2;
export type GameCatalog = Pick<
  Frame,
  | "Regions"
  | "Elements"
  | "Formats"
  | "Contracts"
  | "Tools"
  | "RealStarter"
  | "Workshop"
  | "Suits"
  | "ArmorShop"
  | "Campaign"
  | "Depth"
  | "RouteXP"
  | "Skills"
  | "Gadgets"
  | "Named"
  | "Sectors"
  | "Loot"
  | "Hideout"
  | "Chapters"
  | "Endgame"
> & { V: number; Type: "catalog" };
type Profile = Pick<
  Frame,
  | "Name"
  | "XP"
  | "Bank"
  | "Earned"
  | "Runs"
  | "Completed"
  | "Locker"
  | "Stash"
  | "CampaignStage"
  | "Career"
  | "Repeats"
  | "RealTier"
>;

export function command(
  Type: "join" | "shop" | "workshop" | "loadout" | "watch" | "move" | "loot",
  data: object,
) {
  return JSON.stringify({ V: VERSION, Type, ...data });
}

export function checkedCatalog(raw: string): GameCatalog {
  const catalog = JSON.parse(raw) as GameCatalog;
  if (
    catalog.V !== VERSION ||
    catalog.Type !== "catalog" ||
    !catalog.Tools?.length
  ) {
    throw Error("Incompatible catalog. Reload both clients.");
  }
  return catalog;
}

type Packet = {
  V: number;
  Seq: number;
  Revision: number;
  Type: string;
  Profile?: Profile;
  Receipt?: RunReport;
  Death?: RunReport;
  Chart?: Frame["Chart"];
  Layers?: Frame["Layers"];
  Board?: Frame["Board"];
  SectorPop?: Frame["SectorPop"];
  Anomalies?: Frame["Anomalies"];
  Community?: Frame["Community"];
  Error?: string;
  ID?: string;
  Players?: Partial<Frame["Players"]>;
};

const KNOWN_TYPES = new Set([
  "profile",
  "receipt",
  "error",
  "enter",
  "lobby",
  "raid",
]);
const FRAME_TYPES = new Set(["enter", "lobby", "raid"]);
/** Messages buffered before a transport consumer attaches. */
const EARLY_LIMIT = 8;
const RAID_MARKER = '"Type":"raid"';

function parsePacket(raw: string): Packet | undefined {
  try {
    const packet = JSON.parse(raw) as Packet | null;
    if (packet && typeof packet === "object") {
      return packet;
    }
  } catch (error) {
    console.warn("Dropped malformed packet", error);
    return;
  }
  console.warn("Dropped non-object packet");
}

// Frames must carry the local pilot; reject them before any decoder state changes.
function acceptable(packet: Packet): boolean {
  if (!KNOWN_TYPES.has(packet.Type)) {
    return false;
  }
  if (FRAME_TYPES.has(packet.Type) && !packet.Players?.[packet.ID ?? ""]) {
    console.warn("Dropped " + packet.Type + " frame without local pilot");
    return false;
  }
  return true;
}

function stale(packet: Packet, revision: number, seq: number) {
  return (
    packet.Seq <= seq ||
    packet.Revision < revision ||
    (packet.Type === "raid" && packet.Revision !== revision)
  );
}

type FeedState = {
  profile?: Profile;
  receipt?: RunReport;
  chart: Frame["Chart"];
  layers: Frame["Layers"];
  board: Frame["Board"];
  sectorPop: Frame["SectorPop"];
  anomalies: Frame["Anomalies"];
  community: Frame["Community"];
  lastError?: string;
  revision: number;
  seq: number;
};

function applyMetaPacket(
  st: FeedState,
  packet: Packet,
  showError: (message: string) => void,
): boolean {
  switch (packet.Type) {
    case "profile":
      st.profile = packet.Profile;
      return true;
    case "receipt":
      st.receipt = packet.Receipt;
      return true;
    case "error":
      st.lastError = packet.Error ?? "Server error";
      showError(st.lastError);
      return true;
    case "enter":
    case "lobby":
      st.revision = packet.Revision;
      st.chart = packet.Chart;
      st.layers = packet.Layers;
      st.board = packet.Board ?? st.board;
      st.sectorPop = packet.SectorPop ?? st.sectorPop;
      st.anomalies = packet.Anomalies ?? st.anomalies;
      st.community = packet.Community ?? st.community;
      st.receipt = packet.Death ?? st.receipt;
      break;
  }
  return false;
}

export function createFeed(
  catalog: GameCatalog,
  showError: (message: string) => void,
) {
  const st: FeedState = {
    chart: undefined,
    layers: undefined,
    board: undefined,
    sectorPop: undefined,
    anomalies: undefined,
    community: undefined,
    revision: 0,
    seq: 0,
  };
  return function decode(raw: string): Frame | undefined {
    const packet = parsePacket(raw);
    if (!packet || !currentPacket(packet, st.revision, st.seq, showError)) {
      return;
    }
    st.seq = packet.Seq;
    if (applyMetaPacket(st, packet, showError) || !st.profile) {
      return;
    }
    const frame = {
      ...catalog,
      ...st.profile,
      ...packet,
    } as unknown as Frame;
    frame.Chart = st.chart;
    frame.Layers = st.layers;
    frame.Board = st.board;
    frame.SectorPop = st.sectorPop;
    frame.Anomalies = st.anomalies;
    frame.Community = st.community;
    frame.WorkError = st.lastError;
    st.lastError = undefined;
    const me = frame.Players[frame.ID];
    if (me.Status === "live") {
      st.receipt = undefined;
    }
    if (st.receipt) {
      me.Report = st.receipt;
    }
    return frame;
  };
}

// A peer can receive its initial lobby while the second channel is opening.
// On overflow the oldest replaceable raid frame (else the oldest entry) is dropped.
export function inbox() {
  let deliver: ((raw: string) => void) | undefined;
  const early: string[] = [];
  return {
    push(raw: string) {
      if (deliver) {
        deliver(raw);
        return;
      }
      if (early.length >= EARLY_LIMIT) {
        const raid = early.findIndex((m) => m.includes(RAID_MARKER));
        early.splice(Math.max(raid, 0), 1);
        console.warn("Early message buffer full; dropped one message");
      }
      early.push(raw);
    },
    attach(cb: (raw: string) => void) {
      deliver = cb;
      for (const raw of early.splice(0)) {
        cb(raw);
      }
    },
  };
}

function currentPacket(
  packet: Packet,
  revision: number,
  seq: number,
  showError: (message: string) => void,
) {
  if (packet.V !== VERSION) {
    showError("Incompatible game version. Reload both clients.");
    return false;
  }
  // The unreliable stream can lag behind a debrief, or arrive before
  // the reliable state that supplies the profile for a new deployment.
  if (stale(packet, revision, seq) || !acceptable(packet)) {
    return false;
  }
  return true;
}
