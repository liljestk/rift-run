// Transport abstraction shared by server WebSocket, P2P host worker, and P2P WebRTC peer.
export type TransportMode = "server" | "p2p-host" | "p2p-peer";

export type GameTransport = {
  mode: TransportMode;
  send: (raw: string) => void;
  onFrame: (cb: (raw: string) => void) => void;
  onClose: (cb: (reason: string) => void) => void;
  close: () => void;
};

export function createServerTransport(): GameTransport {
  const wsProto = location.protocol === "https:" ? "wss:" : "ws:";
  const url = new URL("./raid", location.href);
  url.protocol = wsProto;
  const socket = new WebSocket(url.href);
  let frameCb: ((raw: string) => void) | undefined;
  let closeCb: ((reason: string) => void) | undefined;
  let closed = false;

  socket.onmessage = (e) => {
    if (typeof e.data === "string") {
      frameCb?.(e.data);
    }
  };
  socket.onclose = () => {
    if (!closed) {
      closed = true;
      closeCb?.(
        "Disconnected. Use one tab per profile. The room holds 20 pilots.",
      );
    }
  };

  return {
    mode: "server",
    send(raw: string) {
      if (socket.readyState === WebSocket.OPEN) {
        socket.send(raw);
      }
    },
    onFrame(cb) {
      frameCb = cb;
    },
    onClose(cb) {
      closeCb = cb;
    },
    close() {
      closed = true;
      socket.close();
    },
  };
}
