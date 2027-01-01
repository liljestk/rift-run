// Visual overlays for Surge-sealed extraction shutters, countdown tags, and final evac beacons.
type Paint = CanvasRenderingContext2D;

export function drawSealedShutter(c: Paint) {
  c.fillStyle = "#182029";
  c.fillRect(-16, -25, 32, 47);
  for (let y = -21; y < 20; y += 7) {
    c.fillStyle = y % 14 === 0 ? "#2a3542" : "#222b36";
    c.fillRect(-15, y, 30, 5);
    c.fillStyle = "#48586844";
    c.fillRect(-15, y, 30, 1);
  }
  c.strokeStyle = "#8a3244";
  c.lineWidth = 2;
  c.beginPath();
  c.moveTo(-14, -22);
  c.lineTo(14, 19);
  c.moveTo(14, -22);
  c.lineTo(-14, 19);
  c.stroke();
  c.fillStyle = "#4a0f1f";
  c.fillRect(-19, -7, 38, 12);
  c.strokeStyle = "#ff4f6d";
  c.lineWidth = 1;
  c.strokeRect(-18.5, -6.5, 37, 11);
  c.fillStyle = "#ffdce3";
  c.textAlign = "center";
  c.font = '700 8px "IBM Plex Mono",monospace';
  c.fillText("SEALED", 0, 2);
}

export function drawSealTag(c: Paint, secs: number) {
  c.fillStyle = "#3b230ae8";
  c.fillRect(-15, -45, 30, 11);
  c.strokeStyle = "#ffad42";
  c.lineWidth = 1;
  c.strokeRect(-14.5, -44.5, 29, 10);
  c.fillStyle = "#ffe6ad";
  c.textAlign = "center";
  c.font = '700 8px "IBM Plex Mono",monospace';
  c.fillText(`${secs}s`, 0, -37);
}

export function drawFinalBeacon(c: Paint, now: number) {
  const pulse = 0.55 + 0.45 * Math.sin(now * 0.009);
  const beam = c.createLinearGradient(0, -28, 0, -170);
  beam.addColorStop(
    0,
    `rgba(103, 255, 218, ${(0.28 + 0.18 * pulse).toFixed(2)})`,
  );
  beam.addColorStop(1, "rgba(103, 255, 218, 0)");
  c.fillStyle = beam;
  c.fillRect(-12, -170, 24, 142);
  c.strokeStyle = `rgba(117, 255, 220, ${(0.4 + 0.5 * pulse).toFixed(2)})`;
  c.lineWidth = 2;
  c.beginPath();
  c.arc(0, 0, 28 + pulse * 10, 0, Math.PI * 2);
  c.stroke();
}
