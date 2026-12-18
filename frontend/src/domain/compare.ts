export type CompareMode = "none" | "previous" | "year";

export const compareOptions: { value: CompareMode; label: string }[] = [
  { value: "none", label: "No comparison" },
  { value: "previous", label: "Previous period" },
  { value: "year", label: "Same period last year" },
];

/** Reads ?compare=; anything unknown means no comparison. */
export function compareFromParams(params: URLSearchParams): CompareMode {
  const v = params.get("compare");
  return v === "previous" || v === "year" ? v : "none";
}

/** How a KPI changed against the previous period. */
export type Change =
  | { kind: "none" } // both periods are 0
  | { kind: "new" } // previous was 0: a percentage would be infinite
  | { kind: "pct"; pct: number }; // rounded to one decimal, half away from zero

export function changeOf(current: number, previous: number): Change {
  if (previous === 0) return current === 0 ? { kind: "none" } : { kind: "new" };
  const raw = ((current - previous) / Math.abs(previous)) * 100;
  const pct = Math.sign(raw) * Math.round(Math.abs(raw) * 10 + 1e-9) / 10;
  return { kind: "pct", pct: pct === 0 ? 0 : pct };
}

export type Direction = "up" | "down" | "flat";
export type Tone = "good" | "bad" | "neutral";

export const directionOf = (c: Change, current: number, previous: number): Direction =>
  c.kind === "pct" ? (c.pct > 0 ? "up" : c.pct < 0 ? "down" : "flat") : c.kind === "new" ? (current > previous ? "up" : "down") : "flat";

/** More sales is good, more refunds is bad; no movement is neutral. */
export const toneOf = (d: Direction, higherIsBetter: boolean): Tone =>
  d === "flat" ? "neutral" : (d === "up") === higherIsBetter ? "good" : "bad";

const arrow = { up: "▲", down: "▼", flat: "■" } as const;

export interface ChangeView {
  arrow: string;
  text: string; // "+12.5%", "new", "no change"
  /** Spoken version, so colour is never the only signal. */
  spoken: string;
  tone: Tone;
}

export function describeChange(current: number, previous: number, higherIsBetter: boolean): ChangeView {
  const c = changeOf(current, previous);
  const dir = directionOf(c, current, previous);
  const tone = toneOf(dir, higherIsBetter);
  if (c.kind === "none") return { arrow: arrow.flat, text: "no change", spoken: "no change", tone };
  if (c.kind === "new") return { arrow: arrow[dir], text: "new", spoken: `new, previous period had none`, tone };
  const abs = Math.abs(c.pct).toFixed(1);
  if (c.pct === 0) return { arrow: arrow.flat, text: "0.0%", spoken: "no change", tone };
  return { arrow: arrow[dir], text: `${c.pct > 0 ? "+" : "−"}${abs}%`, spoken: `${dir} ${abs} percent`, tone };
}

export interface PointPair<T> { current: T; previous: T | undefined }

/** Aligns the previous buckets with the current ones by position; missing ones stay undefined. */
export const alignByPosition = <T,>(current: T[], previous: T[]): PointPair<T>[] =>
  current.map((c, i) => ({ current: c, previous: previous[i] }));
