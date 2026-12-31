// Compact offline WebRTC signal encoding and deflate-raw compression helpers.
export type SignalPayload = {
  v: 1;
  t: "o" | "a";
  s: string;
  n?: string;
};

const PREFIX = "RIFT1:";
const encoder = new TextEncoder();
const decoder = new TextDecoder();

async function readAll(readable: ReadableStream<Uint8Array>) {
  const reader = readable.getReader();
  const chunks: Uint8Array[] = [];
  let total = 0;
  for (;;) {
    const { done, value } = await reader.read();
    if (done) {
      break;
    }
    chunks.push(value);
    total += value.byteLength;
  }
  const out = new Uint8Array(total);
  let offset = 0;
  for (const chunk of chunks) {
    out.set(chunk, offset);
    offset += chunk.byteLength;
  }
  return out;
}

// Promise.all observes both sides, so corrupt input rejects once and the
// writable side never leaves an unhandled rejection behind.
async function pipeStream(
  bytes: Uint8Array,
  stream: TransformStream<BufferSource, Uint8Array>,
): Promise<Uint8Array> {
  const writer = stream.writable.getWriter();
  const copy = new Uint8Array(bytes.byteLength);
  copy.set(bytes);
  const writing = writer.write(copy).then(() => writer.close());
  const [, out] = await Promise.all([writing, readAll(stream.readable)]);
  return out;
}

export async function compressText(text: string): Promise<Uint8Array> {
  const raw = encoder.encode(text);
  if (typeof CompressionStream === "undefined") {
    return raw;
  }
  return pipeStream(raw, new CompressionStream("deflate-raw"));
}

export async function decompressText(data: Uint8Array): Promise<string> {
  if (typeof DecompressionStream === "undefined") {
    return decoder.decode(data);
  }
  const raw = await pipeStream(data, new DecompressionStream("deflate-raw"));
  return decoder.decode(raw);
}

function toBase64Url(bytes: Uint8Array): string {
  let bin = "";
  for (let i = 0; i < bytes.length; i++) {
    bin += String.fromCharCode(bytes[i]);
  }
  return btoa(bin).replace(/\+/g, "-").replace(/\//g, "_").replace(/=+$/, "");
}

function fromBase64Url(text: string): Uint8Array {
  if (!/^[A-Za-z0-9_-]+$/.test(text)) {
    throw Error("Corrupted invite code");
  }
  const padded = text.replace(/-/g, "+").replace(/_/g, "/");
  const padLen = (4 - (padded.length % 4)) % 4;
  const bin = atob(padded + "=".repeat(padLen));
  const out = new Uint8Array(bin.length);
  for (let i = 0; i < bin.length; i++) {
    out[i] = bin.charCodeAt(i);
  }
  return out;
}

function trimSdp(sdp: string): string {
  return sdp
    .split(/\r?\n/)
    .filter(
      (line) => !line.startsWith("a=extmap") && !line.startsWith("a=msid"),
    )
    .join("\r\n");
}

export async function encodeSignal(payload: SignalPayload): Promise<string> {
  const slim: SignalPayload = {
    v: 1,
    t: payload.t,
    s: trimSdp(payload.s),
  };
  if (payload.n) {
    slim.n = payload.n.slice(0, 18);
  }
  const packed = await compressText(JSON.stringify(slim));
  return PREFIX + toBase64Url(packed);
}

export async function decodeSignal(
  code: string,
  expectedType?: "o" | "a",
): Promise<SignalPayload> {
  const clean = code.trim();
  if (!clean.startsWith(PREFIX)) {
    throw Error("Invalid invite code (must start with " + PREFIX + ")");
  }
  let parsed: unknown;
  try {
    const bytes = fromBase64Url(clean.slice(PREFIX.length));
    parsed = JSON.parse(await decompressText(bytes));
  } catch (error) {
    console.warn("Invite code decode failed", error);
    throw Error("Corrupted or truncated invite code");
  }
  const obj = parsed as Partial<SignalPayload>;
  if (
    obj.v !== 1 ||
    (obj.t !== "o" && obj.t !== "a") ||
    typeof obj.s !== "string"
  ) {
    throw Error("Invalid invite code payload");
  }
  if (expectedType && obj.t !== expectedType) {
    const want = expectedType === "o" ? "Host Offer" : "Player Answer";
    throw Error("Wrong code type: expected a " + want + " code");
  }
  return {
    v: 1,
    t: obj.t,
    s: obj.s,
    n: typeof obj.n === "string" ? obj.n : undefined,
  };
}
