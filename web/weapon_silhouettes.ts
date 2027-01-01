// Detailed grounded weapon silhouettes drawn inside open tactical weapon cases.
type Paint = CanvasRenderingContext2D;
type DrawFn = (c: Paint, accent: string) => void;

const ink = "#0c1319";
const body = "#2a3640";
const steel = "#596c78";
const spec = "#a7bac4";
const olive = "#3c4b42";
const grip = "#1a2229";

function bar(
  c: Paint,
  x: number,
  y: number,
  w: number,
  h: number,
  color: string,
) {
  c.fillStyle = color;
  c.fillRect(x, y, w, h);
}

function dot(c: Paint, x: number, y: number, r: number, color: string) {
  c.fillStyle = color;
  c.beginPath();
  c.arc(x, y, r, 0, Math.PI * 2);
  c.fill();
}

function drawPistol(c: Paint, accent: string) {
  c.fillStyle = ink;
  c.beginPath();
  c.moveTo(-6, -3);
  c.lineTo(7, -3);
  c.lineTo(7, 0.5);
  c.lineTo(1, 0.5);
  c.lineTo(-1, 4.5);
  c.lineTo(-5.5, 4.5);
  c.lineTo(-4.5, 0.2);
  c.lineTo(-6, 0.2);
  c.closePath();
  c.fill();
  bar(c, -5, -2.5, 11.2, 2.3, steel);
  bar(c, -4.6, -2.5, 10.4, 0.7, spec);
  bar(c, -4.4, 0.2, 3.2, 3.6, grip);
  bar(c, -0.8, 0.4, 2.6, 1.3, body);
  bar(c, 3.8, -1.8, 2.4, 0.9, accent);
}

function drawPulseCarbine(c: Paint, accent: string) {
  bar(c, -10.5, -2.6, 20.8, 4.4, ink);
  bar(c, -10, -1.8, 4.2, 3.8, olive);
  bar(c, -5.8, -2.2, 9.6, 3.4, body);
  bar(c, -5.4, -2.2, 8.8, 0.9, spec);
  bar(c, -2.4, 1.2, 2.2, 3.2, grip);
  bar(c, 1.2, 1.1, 2.1, 2.6, steel);
  bar(c, 3.8, -1.8, 6.2, 2.4, steel);
  bar(c, 4.4, -1.0, 4.8, 0.9, accent);
  bar(c, 9.4, -1.4, 1.2, 1.6, spec);
}

function drawLaserRifle(c: Paint, accent: string) {
  bar(c, -10.8, -2.2, 21.8, 3.6, ink);
  bar(c, -10.4, -1.4, 4.8, 3.4, body);
  bar(c, -5.6, -1.8, 8.4, 2.8, steel);
  bar(c, -5.2, -1.8, 7.6, 0.7, spec);
  bar(c, -3.6, -3.7, 5.8, 1.6, ink);
  bar(c, -3.2, -3.4, 5.0, 1.0, steel);
  bar(c, -2.2, 1.0, 2.0, 3.0, grip);
  bar(c, 2.8, -1.3, 8.0, 1.7, steel);
  bar(c, 5.2, -1.7, 1.2, 2.5, body);
  bar(c, 8.2, -1.7, 1.2, 2.5, body);
  bar(c, -3.4, -0.7, 4.4, 1.0, accent);
  bar(c, 10.2, -1.0, 1.0, 1.1, accent);
}

function drawRocketLauncher(c: Paint, accent: string) {
  bar(c, -11, -3.2, 20.5, 5.2, ink);
  bar(c, -11.4, -3.7, 2.4, 6.2, body);
  bar(c, -9, -2.6, 17.8, 4.0, olive);
  bar(c, -8.5, -2.6, 16.8, 1.1, "#6f8274");
  bar(c, -2.5, 1.4, 2.0, 2.8, grip);
  bar(c, 3.2, 1.4, 1.8, 2.6, grip);
  bar(c, -3.8, -4.1, 3.8, 1.5, steel);
  bar(c, 5.0, -2.6, 2.0, 4.0, accent);
  c.fillStyle = steel;
  c.beginPath();
  c.moveTo(8.8, -2.2);
  c.lineTo(11.6, -0.6);
  c.lineTo(8.8, 1.0);
  c.closePath();
  c.fill();
}

function drawRailBow(c: Paint, accent: string) {
  c.strokeStyle = ink;
  c.lineWidth = 2.6;
  c.beginPath();
  c.moveTo(-7, -3.8);
  c.quadraticCurveTo(3, -4.6, 8, -2.6);
  c.moveTo(-7, 3.8);
  c.quadraticCurveTo(3, 4.6, 8, 2.6);
  c.stroke();
  c.strokeStyle = steel;
  c.lineWidth = 1.3;
  c.stroke();
  c.strokeStyle = spec;
  c.lineWidth = 0.7;
  c.beginPath();
  c.moveTo(-7, -3.5);
  c.lineTo(-7, 3.5);
  c.stroke();
  dot(c, -7, -3.6, 1.2, body);
  dot(c, -7, 3.6, 1.2, body);
  bar(c, -8.5, -0.5, 16.5, 1.1, body);
  c.fillStyle = accent;
  c.beginPath();
  c.moveTo(7.4, -2.0);
  c.lineTo(11.2, 0);
  c.lineTo(7.4, 2.0);
  c.closePath();
  c.fill();
}

function drawGrenadeLauncher(c: Paint, accent: string) {
  bar(c, -10.5, -2.3, 19.5, 4.0, ink);
  bar(c, -10, -1.6, 4.6, 2.8, body);
  bar(c, -5.2, 1.1, 2.0, 3.0, grip);
  dot(c, -0.5, 0.2, 3.4, ink);
  dot(c, -0.5, 0.2, 2.7, steel);
  bar(c, -2.8, -0.5, 4.6, 1.2, accent);
  bar(c, 2.6, -2.1, 6.8, 3.0, body);
  bar(c, 3.0, -2.1, 6.0, 0.8, spec);
  bar(c, 5.2, 0.9, 1.8, 2.5, grip);
}

function drawShotgun(c: Paint, accent: string) {
  bar(c, -10.6, -2.2, 21.2, 3.8, ink);
  c.fillStyle = olive;
  c.beginPath();
  c.moveTo(-10.2, -1.4);
  c.lineTo(-5.2, -1.8);
  c.lineTo(-4.4, 1.4);
  c.lineTo(-10.2, 2.6);
  c.closePath();
  c.fill();
  bar(c, -5.2, -1.9, 6.4, 2.8, body);
  bar(c, -4.6, -1.9, 5.4, 0.8, spec);
  bar(c, 1.2, -1.8, 9.2, 1.2, steel);
  bar(c, 1.2, -0.3, 7.6, 1.1, body);
  bar(c, 2.2, -0.5, 4.4, 1.7, grip);
  bar(c, -3.2, -0.6, 2.8, 0.9, accent);
}

function drawSiegeCannon(c: Paint, accent: string) {
  bar(c, -10.6, -3.6, 21.4, 6.4, ink);
  bar(c, -10, -2.8, 7.2, 4.8, body);
  bar(c, -9.4, -2.8, 6.2, 1.1, steel);
  bar(c, -2.8, -3.0, 10.2, 4.8, steel);
  bar(c, -2.2, -3.0, 9.2, 1.1, spec);
  bar(c, -6.2, -1.4, 5.0, 2.0, accent);
  bar(c, 7.4, -3.5, 3.4, 5.8, body);
  bar(c, 8.4, -2.8, 1.2, 4.4, ink);
  bar(c, -5.2, 2.0, 9.6, 1.6, grip);
}

function drawRotaryDrill(c: Paint, accent: string) {
  bar(c, -10.2, -3.1, 11.8, 6.0, ink);
  bar(c, -9.6, -2.2, 2.4, 4.2, grip);
  bar(c, -7.2, -2.6, 8.0, 5.0, olive);
  bar(c, -6.6, -2.6, 6.8, 1.2, "#718577");
  bar(c, 0.8, -2.7, 2.2, 5.2, accent);
  c.fillStyle = steel;
  c.beginPath();
  c.moveTo(3.0, -2.4);
  c.lineTo(11.4, 0);
  c.lineTo(3.0, 2.4);
  c.closePath();
  c.fill();
  c.strokeStyle = spec;
  c.lineWidth = 0.8;
  c.beginPath();
  c.moveTo(4.2, -1.8);
  c.lineTo(5.6, 1.6);
  c.moveTo(6.8, -1.2);
  c.lineTo(8.0, 1.0);
  c.stroke();
}

function drawDiscLauncher(c: Paint, accent: string) {
  bar(c, -10.2, -2.6, 16.0, 4.6, ink);
  bar(c, -9.6, -2.0, 14.8, 3.4, body);
  bar(c, -9.0, -2.0, 13.6, 0.9, spec);
  bar(c, -5.8, 1.4, 2.2, 2.8, grip);
  bar(c, 3.4, -2.2, 6.4, 1.1, steel);
  bar(c, 3.4, 0.9, 6.4, 1.1, steel);
  dot(c, 7.6, -0.1, 3.2, ink);
  dot(c, 7.6, -0.1, 2.5, spec);
  dot(c, 7.6, -0.1, 1.1, accent);
}

function drawPlasmaRifle(c: Paint, accent: string) {
  bar(c, -10.4, -2.6, 20.6, 4.6, ink);
  bar(c, -9.8, -1.8, 5.0, 3.6, body);
  bar(c, -4.8, -2.1, 14.4, 1.3, steel);
  bar(c, -4.8, 0.6, 14.4, 1.1, steel);
  bar(c, -4.4, -2.1, 13.6, 0.6, spec);
  bar(c, -2.6, 1.6, 2.2, 2.6, grip);
  dot(c, 2.8, -0.1, 2.2, accent);
  dot(c, 2.8, -0.1, 1.0, "#ffffff");
}

function drawCoilRifle(c: Paint, accent: string) {
  bar(c, -10.4, -2.4, 20.8, 4.2, ink);
  bar(c, -9.8, -1.8, 6.8, 3.4, body);
  bar(c, -9.4, -1.8, 6.0, 0.8, spec);
  bar(c, -3.4, 1.4, 2.1, 2.8, grip);
  bar(c, -3.0, -1.1, 13.0, 1.8, steel);
  for (let x = -1.2; x <= 6.8; x += 2.6) {
    bar(c, x, -2.4, 1.4, 4.4, accent);
    bar(c, x, -2.4, 1.4, 0.9, "#ffffffaa");
  }
}

function drawSwarmPod(c: Paint, accent: string) {
  bar(c, -10.2, -3.0, 20.2, 5.4, ink);
  bar(c, -9.6, -1.8, 7.6, 3.6, olive);
  bar(c, -6.2, 1.6, 2.2, 2.6, grip);
  bar(c, -2.0, -2.7, 11.4, 4.8, body);
  bar(c, -1.6, -2.7, 10.6, 0.9, spec);
  for (let dy = -1.7; dy <= 0.7; dy += 1.2) {
    bar(c, 7.4, dy, 2.0, 0.8, accent);
  }
  bar(c, 1.0, -1.4, 4.2, 2.0, steel);
}

function drawHeavyLauncher(c: Paint, accent: string) {
  bar(c, -10.2, -3.0, 19.6, 5.2, ink);
  bar(c, -9.6, -2.2, 4.6, 3.8, olive);
  bar(c, -5.0, -2.5, 13.8, 4.0, body);
  bar(c, -4.6, -2.5, 13.0, 1.0, spec);
  bar(c, 7.4, -3.2, 2.6, 5.4, steel);
  bar(c, 4.2, -2.4, 1.8, 3.8, accent);
  dot(c, -0.8, 1.8, 2.5, steel);
  bar(c, -5.4, 1.5, 2.0, 2.7, grip);
}

const silhouettes: Record<string, DrawFn> = {
  pistol: drawPistol,
  pulse: drawPulseCarbine,
  laser: drawLaserRifle,
  rocket: drawRocketLauncher,
  arrow: drawRailBow,
  grenade: drawGrenadeLauncher,
  hail: drawShotgun,
  meteor: drawSiegeCannon,
  borer: drawRotaryDrill,
  disc: drawDiscLauncher,
  orb: drawPlasmaRifle,
  bubble: drawPlasmaRifle,
  spiral: drawCoilRifle,
  prism: drawCoilRifle,
  swarm: drawSwarmPod,
  chicken: drawHeavyLauncher,
  egg: drawHeavyLauncher,
};

export function drawWeaponSilhouette(c: Paint, kind: string, accent: string) {
  c.save();
  const fn = silhouettes[kind] ?? drawPulseCarbine;
  fn(c, accent);
  c.restore();
}
