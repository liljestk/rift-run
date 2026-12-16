// Device-local P2P session stats. Never synced or used for permanent progression.
export type LocalStats = {
  runs: number;
  extractions: number;
  kills: number;
  bestAmber: number;
  callsign: string;
};

const KEY = "rift_p2p_stats_v1";

function emptyStats(): LocalStats {
  return { runs: 0, extractions: 0, kills: 0, bestAmber: 0, callsign: "" };
}

function getStore(storage?: Storage): Storage | undefined {
  if (storage) {
    return storage;
  }
  return typeof localStorage !== "undefined" ? localStorage : undefined;
}

export function loadStats(storage?: Storage): LocalStats {
  const store = getStore(storage);
  if (!store) {
    return emptyStats();
  }
  try {
    const raw = store.getItem(KEY);
    if (!raw) {
      return emptyStats();
    }
    const parsed = JSON.parse(raw) as Partial<LocalStats>;
    return {
      runs: Math.max(0, Number(parsed.runs) || 0),
      extractions: Math.max(0, Number(parsed.extractions) || 0),
      kills: Math.max(0, Number(parsed.kills) || 0),
      bestAmber: Math.max(0, Number(parsed.bestAmber) || 0),
      callsign:
        typeof parsed.callsign === "string" ? parsed.callsign.slice(0, 18) : "",
    };
  } catch {
    return emptyStats();
  }
}

function writeStats(stats: LocalStats, storage?: Storage): LocalStats {
  const store = getStore(storage);
  if (store) {
    try {
      store.setItem(KEY, JSON.stringify(stats));
    } catch {
      return stats;
    }
  }
  return stats;
}

export function saveCallsign(name: string, storage?: Storage): LocalStats {
  const current = loadStats(storage);
  current.callsign = name.trim().slice(0, 18);
  return writeStats(current, storage);
}

export function recordRun(
  extracted: boolean,
  amber: number,
  kills: number,
  storage?: Storage,
): LocalStats {
  const current = loadStats(storage);
  current.runs += 1;
  if (extracted) {
    current.extractions += 1;
  }
  current.kills += Math.max(0, Math.floor(kills));
  current.bestAmber = Math.max(
    current.bestAmber,
    Math.max(0, Math.floor(amber)),
  );
  return writeStats(current, storage);
}

export function resetStats(storage?: Storage): LocalStats {
  const current = loadStats(storage);
  const next = emptyStats();
  next.callsign = current.callsign;
  return writeStats(next, storage);
}
