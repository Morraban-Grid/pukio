const MUTE_KEY = "pukio.mute";

export const isMuted = (): boolean => {
  try {
    return localStorage.getItem(MUTE_KEY) === "1";
  } catch {
    return false;
  }
};

export const setMuted = (muted: boolean) => {
  try {
    localStorage.setItem(MUTE_KEY, muted ? "1" : "0");
  } catch {
    /* private mode: the preference just is not remembered */
  }
};

let ctx: AudioContext | null = null;

/** A short high beep for success and a longer low one for errors. Silent if muted or unsupported. */
export function beep(ok: boolean) {
  if (isMuted() || typeof AudioContext === "undefined") return;
  try {
    ctx ??= new AudioContext();
    const osc = ctx.createOscillator();
    const gain = ctx.createGain();
    osc.frequency.value = ok ? 880 : 220;
    gain.gain.value = 0.08;
    osc.connect(gain).connect(ctx.destination);
    osc.start();
    osc.stop(ctx.currentTime + (ok ? 0.08 : 0.25));
  } catch {
    /* the browser blocked audio: the visual message is still shown */
  }
}
