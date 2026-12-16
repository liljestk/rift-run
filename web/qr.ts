// Offline QR rendering and camera scanning for WebRTC invite codes.
import QRCode from "qrcode";
import jsQR from "jsqr";

export async function renderQR(
  canvas: HTMLCanvasElement,
  text: string,
): Promise<void> {
  await QRCode.toCanvas(canvas, text, {
    errorCorrectionLevel: "L",
    margin: 2,
    width: 240,
    color: { dark: "#0b141a", light: "#f5f7f5" },
  });
}

function decodeVideoFrame(
  video: HTMLVideoElement,
  scratch: HTMLCanvasElement,
  ctx: CanvasRenderingContext2D,
): string | null {
  if (video.readyState < 2 || video.videoWidth <= 0) {
    return null;
  }
  scratch.width = video.videoWidth;
  scratch.height = video.videoHeight;
  ctx.drawImage(video, 0, 0, scratch.width, scratch.height);
  const img = ctx.getImageData(0, 0, scratch.width, scratch.height);
  return (
    jsQR(img.data, img.width, img.height, { inversionAttempts: "dontInvert" })
      ?.data ?? null
  );
}

export function startScanner(
  video: HTMLVideoElement,
  onCode: (code: string) => void,
  onError: (msg: string) => void,
): () => void {
  let stopped = false;
  let raf = 0;
  let stream: MediaStream | undefined;
  const scratch = document.createElement("canvas");
  const ctx = scratch.getContext("2d", { willReadFrequently: true });

  const stop = () => {
    stopped = true;
    cancelAnimationFrame(raf);
    stream?.getTracks().forEach((t) => t.stop());
    stream = undefined;
    video.srcObject = null;
  };
  if (!navigator.mediaDevices?.getUserMedia || !ctx) {
    onError("Camera unavailable here (use Copy/Paste code instead).");
    return stop;
  }
  const scan = () => {
    if (stopped) {
      return;
    }
    const hit = decodeVideoFrame(video, scratch, ctx);
    if (hit) {
      stop();
      onCode(hit);
      return;
    }
    raf = requestAnimationFrame(scan);
  };
  navigator.mediaDevices
    .getUserMedia({ video: { facingMode: "environment" }, audio: false })
    .then((media) => {
      if (stopped) {
        media.getTracks().forEach((t) => t.stop());
        return;
      }
      stream = media;
      video.srcObject = media;
      video.setAttribute("playsinline", "true");
      return video.play().then(() => {
        raf = requestAnimationFrame(scan);
      });
    })
    .catch(() => {
      if (!stopped) {
        onError("Camera access denied or requires HTTPS. Paste code instead.");
      }
    });
  return stop;
}
