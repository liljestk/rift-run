// Shared mock W3C Gamepad harness for Playwright couch-mode specs.
export const dualSenseId =
  "DualSense Wireless Controller (STANDARD GAMEPAD Vendor: 054c Product: 0ce6)";

export async function installMockPad(page, id = dualSenseId) {
  await page.addInitScript((padId) => {
    window.__mapDrawn = false;
    const origFill = CanvasRenderingContext2D.prototype.fillText;
    CanvasRenderingContext2D.prototype.fillText = function (text, ...args) {
      if (this.canvas.id === "overlay" && text === "NEAREST GATE") {
        window.__mapDrawn = true;
      }
      return origFill.call(this, text, ...args);
    };
    const pad = {
      index: 0,
      id: padId,
      connected: false,
      mapping: "standard",
      axes: [0, 0, 0, 0],
      buttons: Array.from({ length: 18 }, () => ({ pressed: false, value: 0 })),
    };
    const emit = (type) => {
      const ev = new Event(type);
      Object.defineProperty(ev, "gamepad", { value: pad });
      window.dispatchEvent(ev);
    };
    Object.defineProperty(navigator, "getGamepads", {
      configurable: true,
      value: () => (pad.connected ? [pad] : []),
    });
    window.__pad = {
      connect() {
        pad.connected = true;
        emit("gamepadconnected");
      },
      disconnect() {
        pad.connected = false;
        emit("gamepaddisconnected");
      },
      setAxes(a0 = 0, a1 = 0, a2 = 0, a3 = 0) {
        pad.axes = [a0, a1, a2, a3];
      },
      setButton(idx, val) {
        const v = typeof val === "number" ? val : val ? 1 : 0;
        pad.buttons[idx] = { pressed: v > 0.25, value: v };
      },
      reset() {
        pad.axes = [0, 0, 0, 0];
        pad.buttons = Array.from({ length: 18 }, () => ({
          pressed: false,
          value: 0,
        }));
      },
    };
  }, id);
}

export async function tapButton(page, idx, holdMs = 60) {
  await page.evaluate((i) => window.__pad.setButton(i, 1), idx);
  await page.waitForTimeout(holdMs);
  await page.evaluate((i) => window.__pad.setButton(i, 0), idx);
  await page.waitForTimeout(50);
}

export function observeInputs(page) {
  const sent = [];
  page.on("websocket", (socket) =>
    socket.on("framesent", ({ payload }) => {
      if (typeof payload === "string" && payload.startsWith("{")) {
        sent.push(JSON.parse(payload));
      }
    }),
  );
  return sent;
}
