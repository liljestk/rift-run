// Wait for local WebRTC ICE candidates to finish gathering for offline SDP exchange.
export function waitForIce(pc: RTCPeerConnection): Promise<void> {
  if (pc.iceGatheringState === "complete") {
    return Promise.resolve();
  }
  return new Promise((resolve) => {
    let settled = false;
    let firstTimer: number | undefined;
    const finish = () => {
      if (settled) {
        return;
      }
      settled = true;
      clearTimeout(hardTimer);
      clearTimeout(firstTimer);
      pc.removeEventListener("icegatheringstatechange", onState);
      pc.removeEventListener("icecandidate", onCand);
      resolve();
    };
    const onState = () => {
      if (pc.iceGatheringState === "complete") {
        finish();
      }
    };
    const onCand = (e: RTCPeerConnectionIceEvent) => {
      if (!e.candidate) {
        finish();
      } else if (firstTimer === undefined) {
        firstTimer = window.setTimeout(finish, 1500);
      }
    };
    const hardTimer = window.setTimeout(finish, 3000);
    pc.addEventListener("icegatheringstatechange", onState);
    pc.addEventListener("icecandidate", onCand);
  });
}
