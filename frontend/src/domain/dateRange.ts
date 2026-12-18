import type { Report } from "../api/types";

/** Inclusive range of local calendar days, formatted YYYY-MM-DD. */
export interface DateRange {
  from: string;
  to: string;
}

export const MAX_RANGE_DAYS = 366;

const pad = (n: number) => String(n).padStart(2, "0");

/** Formats a Date as its local calendar day (never via UTC, which can shift the day). */
export function toISODate(d: Date): string {
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}`;
}

/** Parses YYYY-MM-DD strictly into a local midnight, or null when it is not a real date. */
export function parseISODate(s: string): Date | null {
  const m = /^(\d{4})-(\d{2})-(\d{2})$/.exec(s);
  if (!m) return null;
  const d = new Date(Number(m[1]), Number(m[2]) - 1, Number(m[3]));
  return toISODate(d) === s ? d : null; // rejects 2026-02-30
}

const midnight = (d: Date) => new Date(d.getFullYear(), d.getMonth(), d.getDate());
const addDays = (d: Date, n: number) => new Date(d.getFullYear(), d.getMonth(), d.getDate() + n);

/** Number of calendar days in the range, inclusive. DST-safe. */
export function daysInRange(r: DateRange): number {
  const a = parseISODate(r.from);
  const b = parseISODate(r.to);
  if (!a || !b) return 0;
  return Math.round((Date.UTC(b.getFullYear(), b.getMonth(), b.getDate()) - Date.UTC(a.getFullYear(), a.getMonth(), a.getDate())) / 864e5) + 1;
}

/** Returns an error message, or null when the range can be requested. */
export function validateRange(r: DateRange): string | null {
  if (!r.from || !r.to) return "Choose both a start and an end date.";
  if (!parseISODate(r.from) || !parseISODate(r.to)) return "Dates must be valid.";
  const n = daysInRange(r);
  if (n < 1) return "The start date must not be after the end date.";
  if (n > MAX_RANGE_DAYS) return `The range must not exceed ${MAX_RANGE_DAYS} days.`;
  return null;
}

export type PresetId = "today" | "7d" | "30d" | "month" | "last-month" | "ytd";

export const presets: { id: PresetId; label: string }[] = [
  { id: "today", label: "Today" },
  { id: "7d", label: "Last 7 days" },
  { id: "30d", label: "Last 30 days" },
  { id: "month", label: "This month" },
  { id: "last-month", label: "Last month" },
  { id: "ytd", label: "Year to date" },
];

export function presetRange(id: PresetId, now: Date): DateRange {
  const today = midnight(now);
  const first = (d: Date) => new Date(d.getFullYear(), d.getMonth(), 1);
  switch (id) {
    case "today":
      return { from: toISODate(today), to: toISODate(today) };
    case "7d":
      return { from: toISODate(addDays(today, -6)), to: toISODate(today) };
    case "30d":
      return { from: toISODate(addDays(today, -29)), to: toISODate(today) };
    case "month":
      return { from: toISODate(first(today)), to: toISODate(today) };
    case "last-month": {
      const start = new Date(today.getFullYear(), today.getMonth() - 1, 1);
      return { from: toISODate(start), to: toISODate(addDays(first(today), -1)) };
    }
    case "ytd":
      return { from: toISODate(new Date(today.getFullYear(), 0, 1)), to: toISODate(today) };
  }
}

export const defaultRange = (now: Date): DateRange => presetRange("7d", now);

/** Which preset the range equals today, if any (to highlight it). */
export function matchPreset(r: DateRange, now: Date): PresetId | null {
  return presets.find((p) => {
    const x = presetRange(p.id, now);
    return x.from === r.from && x.to === r.to;
  })?.id ?? null;
}

/** Reads the range from the URL; anything invalid or incomplete falls back to the default. */
export function rangeFromParams(params: URLSearchParams, now: Date): DateRange {
  const r = { from: params.get("from") ?? "", to: params.get("to") ?? "" };
  return validateRange(r) === null ? r : defaultRange(now);
}

// ---------------------------------------------------------------- chart buckets

export type Granularity = "day" | "week" | "month";

export interface Bucket {
  label: string;
  title: string;
  revenue: number;
  tax: number;
  sales: number;
}

type Daily = Report["daily"][number];

const DAILY_MAX = 31;
const WEEKLY_MAX = 120;

export function granularityFor(days: number): Granularity {
  return days <= DAILY_MAX ? "day" : days <= WEEKLY_MAX ? "week" : "month";
}

const fmt = (d: Date, o: Intl.DateTimeFormatOptions) => d.toLocaleDateString("en-US", o);

/** Groups the daily series into days, weeks (Monday start) or months so the chart stays readable. */
export function bucketSeries(daily: Daily[]): { granularity: Granularity; buckets: Bucket[] } {
  const granularity = granularityFor(daily.length);
  const dated = daily.map((d) => ({ ...d, date: parseISODate(d.date) as Date }));
  const multiYear = dated.length > 0 && dated[0].date.getFullYear() !== dated[dated.length - 1].date.getFullYear();

  const groups = new Map<string, typeof dated>();
  for (const d of dated) {
    let key: string;
    if (granularity === "day") key = d.date.toISOString();
    else if (granularity === "week") key = toISODate(addDays(d.date, -((d.date.getDay() + 6) % 7))); // Monday
    else key = `${d.date.getFullYear()}-${pad(d.date.getMonth() + 1)}`;
    groups.set(key, [...(groups.get(key) ?? []), d]);
  }

  const buckets = [...groups.values()].map((days): Bucket => {
    const first = days[0].date;
    const last = days[days.length - 1].date;
    let label: string;
    let title: string;
    if (granularity === "day") {
      label = dated.length <= 7 ? fmt(first, { weekday: "short" }) : String(first.getDate());
      title = fmt(first, { weekday: "short", month: "short", day: "numeric", year: "numeric" });
    } else {
      const span = `${fmt(first, { month: "short", day: "numeric" })} – ${fmt(last, { month: "short", day: "numeric", year: "numeric" })}`;
      title = days.length === 1 ? fmt(first, { month: "short", day: "numeric", year: "numeric" }) : span;
      label = granularity === "week" ? fmt(first, { month: "short", day: "numeric" }) : fmt(first, multiYear ? { month: "short", year: "2-digit" } : { month: "short" });
    }
    return {
      label,
      title,
      revenue: days.reduce((n, d) => n + d.revenue, 0),
      tax: days.reduce((n, d) => n + d.tax, 0),
      sales: days.reduce((n, d) => n + d.sales, 0),
    };
  });
  return { granularity, buckets };
}
