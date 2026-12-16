// High-DPI layered human-cyborg pilot renderer driven by PilotPose.
import { scale } from "./art";
import type { Frame } from "./scene";
import type { GhostPose, LegPose, PilotPose, Vec2 } from "./pilot_rig";

type Paint = CanvasRenderingContext2D;
type PilotData = Frame["Players"][string];

function seg(c: Paint, a: Vec2, b: Vec2, w: number, color: string) {
  c.strokeStyle = color;
  c.lineWidth = w;
  c.lineCap = "round";
  c.beginPath();
  c.moveTo(a.x, a.y);
  c.lineTo(b.x, b.y);
  c.stroke();
}

function outlinedSeg(
  c: Paint,
  a: Vec2,
  b: Vec2,
  w: number,
  fill: string,
  rim = "#091016",
) {
  seg(c, a, b, w + 1.1, rim);
  seg(c, a, b, w, fill);
}

function dot(c: Paint, x: number, y: number, r: number, color: string) {
  c.fillStyle = color;
  c.beginPath();
  c.arc(x, y, r, 0, Math.PI * 2);
  c.fill();
}

function drawGhosts(c: Paint, ghosts: GhostPose[], accent: string) {
  for (const g of ghosts) {
    c.save();
    c.globalAlpha = g.alpha * 0.45;
    c.translate(g.x, g.y);
    c.scale(g.facing, 1);
    c.rotate(g.lean);
    c.fillStyle = accent;
    c.beginPath();
    c.ellipse(0, -3, 3.6, 7.2, 0, 0, Math.PI * 2);
    c.fill();
    c.restore();
  }
}

function drawScarf(c: Paint, scarf: Vec2[], accent: string) {
  if (scarf.length < 3) {
    return;
  }
  c.save();
  c.lineCap = "round";
  c.lineJoin = "round";
  c.beginPath();
  c.moveTo(scarf[0].x, scarf[0].y);
  c.quadraticCurveTo(scarf[1].x, scarf[1].y, scarf[2].x, scarf[2].y);
  c.strokeStyle = "#091016";
  c.lineWidth = 3.1;
  c.stroke();
  c.strokeStyle = "#1f2e38";
  c.lineWidth = 2.0;
  c.stroke();
  c.strokeStyle = accent;
  c.globalAlpha = 0.85;
  c.lineWidth = 0.8;
  c.stroke();
  c.restore();
}

function drawLeg(
  c: Paint,
  leg: LegPose,
  front: boolean,
  accent: string,
  greave: string,
) {
  const thighCol = front ? "#3d4f59" : "#222e36";
  const shinCol = greave || (front ? "#768992" : "#303f48");
  outlinedSeg(c, leg.hip, leg.knee, front ? 2.5 : 2.3, thighCol);
  outlinedSeg(c, leg.knee, leg.foot, front ? 2.2 : 2.0, shinCol);
  if (front) {
    seg(
      c,
      { x: leg.knee.x + 0.5, y: leg.knee.y + 0.6 },
      { x: leg.foot.x + 0.4, y: leg.foot.y - 0.8 },
      0.7,
      "#a9bcc4",
    );
  }
  dot(c, leg.knee.x, leg.knee.y, 1.35, "#0b1218");
  dot(c, leg.knee.x + 0.25, leg.knee.y, 0.65, front ? accent : "#4e626d");
  c.save();
  c.translate(leg.foot.x, leg.foot.y);
  c.rotate(leg.footAngle);
  c.fillStyle = "#091016";
  c.beginPath();
  c.roundRect(-2.1, -1.4, 5.0, 2.7, 0.9);
  c.fill();
  c.fillStyle = front ? "#283740" : "#182229";
  c.beginPath();
  c.roundRect(-1.7, -1.0, 4.2, 1.9, 0.7);
  c.fill();
  if (front) {
    c.fillStyle = "#a5b8bf";
    c.fillRect(0.6, -0.9, 1.6, 0.75);
    c.fillStyle = accent;
    c.fillRect(-1.4, -0.3, 0.9, 0.5);
  }
  c.restore();
}

function drawThruster(c: Paint, thruster: number, accent: string, now: number) {
  c.fillStyle = "#091016";
  c.beginPath();
  c.roundRect(-5.6, -7.6, 3.6, 5.8, 1.1);
  c.fill();
  c.fillStyle = "#24323b";
  c.beginPath();
  c.roundRect(-5.1, -7.1, 2.6, 4.8, 0.8);
  c.fill();
  c.fillStyle = "#7a8d96";
  c.fillRect(-4.8, -6.7, 1.0, 2.0);
  const flame = thruster * (3.8 + Math.sin(now * 0.05) * 1.1);
  if (flame <= 0.7) {
    return;
  }
  c.fillStyle = accent;
  c.beginPath();
  c.moveTo(-4.8, -2.0);
  c.lineTo(-2.8, -2.0);
  c.lineTo(-4.1, -2.0 + flame);
  c.closePath();
  c.fill();
  c.fillStyle = "#ffffff";
  c.beginPath();
  c.moveTo(-4.3, -2.0);
  c.lineTo(-3.3, -2.0);
  c.lineTo(-3.9, -2.0 + flame * 0.55);
  c.closePath();
  c.fill();
}

function drawTorso(
  c: Paint,
  pose: PilotPose,
  accent: string,
  vest: string,
  now: number,
) {
  const hip = pose.frontLeg.hip;
  c.save();
  c.translate(hip.x, hip.y);
  c.rotate(pose.lean);
  drawThruster(c, pose.thruster, accent, now);
  // Sculpted humanoid torso & armor carapace
  c.fillStyle = "#091016";
  c.beginPath();
  c.roundRect(-3.0, -8.1, 6.2, 9.0, 2.2);
  c.fill();
  c.fillStyle = "#1b262e";
  c.beginPath();
  c.roundRect(-2.4, -7.5, 5.0, 7.8, 1.8);
  c.fill();
  c.fillStyle = vest || "#6b7d85";
  c.beginPath();
  c.roundRect(-1.8, -7.2, 4.4, 4.7, 1.4);
  c.fill();
  c.fillStyle = "#b4c5cb";
  c.fillRect(-1.1, -6.9, 3.0, 1.15);
  // Cybernetic chest core & spine LEDs
  c.fillStyle = "#0a141c";
  c.fillRect(0.8, -5.4, 1.7, 2.3);
  c.fillStyle = accent;
  c.fillRect(1.1, -5.1, 1.1, 1.7);
  c.fillStyle = "#ffffff";
  c.fillRect(1.4, -4.8, 0.5, 0.6);
  // Waist belt & hip servo
  c.fillStyle = "#2d3d46";
  c.fillRect(-2.3, -2.0, 4.8, 1.4);
  c.fillStyle = "#8a9ca3";
  c.fillRect(0.2, -1.8, 1.3, 0.9);
  c.restore();
}

function drawHead(c: Paint, pose: PilotPose, accent: string, helmet: string) {
  c.save();
  c.translate(pose.head.x, pose.head.y);
  c.rotate(pose.headAngle);
  // Swept comms antenna with tip indicator
  seg(c, { x: -1.6, y: -2.2 }, { x: -3.0, y: -5.0 }, 0.95, "#7c8f96");
  dot(c, -3.0, -5.0, 0.65, accent);
  // Neck & helmet outer silhouette
  c.fillStyle = "#091016";
  c.fillRect(-1.7, 1.0, 3.2, 2.1);
  c.fillStyle = "#1f2c34";
  c.fillRect(-1.2, 1.2, 2.2, 1.6);
  dot(c, 0, 0, 3.6, "#091016");
  c.fillStyle = "#23313a";
  c.beginPath();
  c.ellipse(0, 0.1, 3.0, 3.1, 0, 0, Math.PI * 2);
  c.fill();
  // Sculpted helmet dome + specular ridge
  c.fillStyle = helmet || "#94a6ac";
  c.beginPath();
  c.ellipse(-0.3, -1.2, 2.9, 1.9, -0.1, 0, Math.PI * 2);
  c.fill();
  c.fillStyle = "#d5e4e8";
  c.beginPath();
  c.ellipse(-0.5, -2.1, 1.6, 0.65, -0.12, 0, Math.PI * 2);
  c.fill();
  // Temple cyber-ear pod
  dot(c, -1.3, 0.1, 1.0, "#101920");
  dot(c, -1.3, 0.1, 0.5, "#6f828a");
  // Recessed dark visor housing + glowing cyborg optic slit
  c.fillStyle = "#071017";
  c.beginPath();
  c.roundRect(0.1, -1.2, 3.3, 2.0, 0.5);
  c.fill();
  c.fillStyle = accent;
  c.fillRect(0.6, -0.75, 2.5, 1.1);
  c.fillStyle = "#ffffff";
  c.fillRect(1.9, -0.65, 0.9, 0.55);
  c.restore();
}

function drawWeaponArm(c: Paint, pose: PilotPose, toolColor: string) {
  outlinedSeg(c, pose.shoulder, pose.frontElbow, 2.0, "#374750");
  outlinedSeg(c, pose.frontElbow, pose.frontHand, 1.85, "#63767f");
  dot(c, pose.shoulder.x, pose.shoulder.y, 1.95, "#091016");
  dot(c, pose.shoulder.x, pose.shoulder.y, 1.45, "#a3b5bc");
  c.save();
  c.translate(pose.frontHand.x, pose.frontHand.y);
  c.rotate(pose.aimAngle);
  c.fillStyle = "#080f14";
  c.beginPath();
  c.roundRect(-2.3, -1.8, 8.2, 3.5, 0.8);
  c.fill();
  c.fillStyle = "#25323a";
  c.fillRect(-1.8, -1.3, 7.1, 2.5);
  c.fillStyle = "#889ba3";
  c.fillRect(-1.0, -1.3, 5.2, 0.85);
  c.fillStyle = toolColor;
  c.fillRect(0.8, 0.1, 1.9, 0.85);
  c.fillRect(4.8, -0.9, 1.4, 1.7);
  c.fillStyle = "#ffffff";
  c.fillRect(5.4, -0.5, 0.6, 0.7);
  c.restore();
}

export function drawPilot(
  c: Paint,
  p: PilotData,
  pose: PilotPose,
  accent: string,
  toolColor: string,
  armorColors: [string, string, string],
  now: number,
) {
  drawGhosts(c, pose.ghosts, accent);
  drawScarf(c, pose.scarf, accent);
  const px = p.X * scale;
  const py = p.Y * scale;
  c.save();
  c.translate(px, py);
  const hpPct = Math.max(0, Math.min(100, p.HP / (p.Suit === 1 ? 1.35 : 1)));
  c.fillStyle = "rgba(8,15,22,0.85)";
  c.fillRect(-10.5, -20.5, 21, 2.6);
  c.fillStyle = accent;
  c.fillRect(-10, -20, hpPct * 0.2, 1.6);
  c.scale(pose.facing, 1);
  outlinedSeg(c, pose.shoulder, pose.backHand, 1.7, "#1e2930");
  drawLeg(c, pose.backLeg, false, accent, armorColors[2]);
  drawTorso(c, pose, accent, armorColors[1], now);
  drawHead(c, pose, accent, armorColors[0]);
  drawLeg(c, pose.frontLeg, true, accent, armorColors[2]);
  drawWeaponArm(c, pose, toolColor);
  c.restore();
}
