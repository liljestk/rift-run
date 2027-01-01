// Seamless 256x256 procedural pattern for 'v' Ancient Vault Alloy seals.
// Dark riveted armored steel panels with subtle bronze/amber hazard trim.
type Paint = CanvasRenderingContext2D;

const PANEL = 64;
const RIVET_OFFSET = 6;

function drawPanel(c: Paint, ox: number, oy: number, odd: boolean) {
  const shade = odd ? "#1a222b" : "#1f2833";
  c.fillStyle = shade;
  c.fillRect(ox, oy, PANEL, PANEL);
  // Subtle brushed gunmetal horizontal grain.
  for (let y = 2; y < PANEL; y += 4) {
    c.fillStyle = y % 8 === 0 ? "#ffffff08" : "#00000018";
    c.fillRect(ox, oy + y, PANEL, 2);
  }
  // Recessed beveled panel border.
  c.strokeStyle = "#0a0f14";
  c.lineWidth = 2;
  c.strokeRect(ox + 1, oy + 1, PANEL - 2, PANEL - 2);
  c.fillStyle = "#5c6f8238";
  c.fillRect(ox + 2, oy + 2, PANEL - 4, 2);
  c.fillStyle = "#080c1199";
  c.fillRect(ox + 2, oy + PANEL - 4, PANEL - 4, 2);
  // Inner reinforcing rib.
  c.strokeStyle = "#3a4a5955";
  c.lineWidth = 1.5;
  c.strokeRect(ox + 10, oy + 10, PANEL - 20, PANEL - 20);
  // Bronze/amber hazard corner brackets.
  c.fillStyle = "#a8743299";
  c.fillRect(ox + 3, oy + 3, 12, 2.5);
  c.fillRect(ox + PANEL - 15, oy + PANEL - 5.5, 12, 2.5);
  // Subtle diagonal bronze stripe along panel base.
  if (odd) {
    c.save();
    c.beginPath();
    c.rect(ox, oy, PANEL, PANEL);
    c.clip();
    c.fillStyle = "#c98b3c33";
    for (let dx = -8; dx < PANEL; dx += 16) {
      c.beginPath();
      c.moveTo(ox + dx, oy + PANEL - 2);
      c.lineTo(ox + dx + 6, oy + PANEL - 2);
      c.lineTo(ox + dx + 10, oy + PANEL - 8);
      c.lineTo(ox + dx + 4, oy + PANEL - 8);
      c.closePath();
      c.fill();
    }
    c.restore();
  }
  // Corner steel rivets.
  for (const rx of [RIVET_OFFSET, PANEL - RIVET_OFFSET]) {
    for (const ry of [RIVET_OFFSET, PANEL - RIVET_OFFSET]) {
      c.fillStyle = "#0a0f15";
      c.beginPath();
      c.arc(ox + rx, oy + ry + 0.6, 2.3, 0, Math.PI * 2);
      c.fill();
      c.fillStyle = "#6c7f91";
      c.beginPath();
      c.arc(ox + rx, oy + ry, 1.8, 0, Math.PI * 2);
      c.fill();
      c.fillStyle = "#bfd1de99";
      c.fillRect(ox + rx - 0.8, oy + ry - 0.8, 1.1, 1.1);
    }
  }
}

export function vaultTile(size: number): HTMLCanvasElement {
  const canvas = document.createElement("canvas");
  canvas.width = size;
  canvas.height = size;
  const c = canvas.getContext("2d");
  if (!c) {
    throw Error("Missing vault alloy texture context");
  }
  const cols = Math.ceil(size / PANEL);
  for (let row = 0; row < cols; row++) {
    for (let col = 0; col < cols; col++) {
      const stagger = (row & 1) * (PANEL / 2);
      const x = col * PANEL - stagger;
      const odd = ((row + col) & 1) === 1;
      drawPanel(c, x, row * PANEL, odd);
      if (x < 0) {
        drawPanel(c, x + size, row * PANEL, odd);
      }
    }
  }
  return canvas;
}
