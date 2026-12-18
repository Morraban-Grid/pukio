import { describe, expect, it } from "vitest";
import {
  bucketSeries, daysInRange, defaultRange, granularityFor, matchPreset, parseISODate, presetRange,
  rangeFromParams, toISODate, validateRange,
} from "./dateRange";

const thursday = new Date(2026, 11, 17, 15, 30); // 2026-12-17 15:30 local

describe("dates", () => {
  it("round-trips local days and rejects impossible ones", () => {
    expect(toISODate(new Date(2026, 0, 5))).toBe("2026-01-05");
    expect(parseISODate("2026-02-28")).not.toBeNull();
    expect(parseISODate("2026-02-30")).toBeNull();
    expect(parseISODate("2026-2-3")).toBeNull();
    expect(parseISODate("nope")).toBeNull();
  });
  it("counts days inclusively, including leap years", () => {
    expect(daysInRange({ from: "2026-12-17", to: "2026-12-17" })).toBe(1);
    expect(daysInRange({ from: "2026-12-11", to: "2026-12-17" })).toBe(7);
    expect(daysInRange({ from: "2024-02-28", to: "2024-03-01" })).toBe(3);
    expect(daysInRange({ from: "2026-03-07", to: "2026-03-09" })).toBe(3); // around a DST change in some zones
  });
});

describe("presets", () => {
  it("computes every preset from a fixed day", () => {
    const r = (id: Parameters<typeof presetRange>[0]) => presetRange(id, thursday);
    expect(r("today")).toEqual({ from: "2026-12-17", to: "2026-12-17" });
    expect(r("7d")).toEqual({ from: "2026-12-11", to: "2026-12-17" });
    expect(r("30d")).toEqual({ from: "2026-11-18", to: "2026-12-17" });
    expect(r("month")).toEqual({ from: "2026-12-01", to: "2026-12-17" });
    expect(r("last-month")).toEqual({ from: "2026-11-01", to: "2026-11-30" });
    expect(r("ytd")).toEqual({ from: "2026-01-01", to: "2026-12-17" });
  });
  it("handles January and leap-year February for last month", () => {
    expect(presetRange("last-month", new Date(2026, 0, 15))).toEqual({ from: "2025-12-01", to: "2025-12-31" });
    expect(presetRange("last-month", new Date(2024, 2, 1))).toEqual({ from: "2024-02-01", to: "2024-02-29" });
  });
  it("every preset is within the backend limit", () => {
    for (const id of ["today", "7d", "30d", "month", "last-month", "ytd"] as const) {
      expect(validateRange(presetRange(id, new Date(2026, 11, 31)))).toBeNull();
    }
  });
  it("detects which preset is selected", () => {
    expect(matchPreset(presetRange("30d", thursday), thursday)).toBe("30d");
    expect(matchPreset({ from: "2026-12-01", to: "2026-12-02" }, thursday)).toBeNull();
  });
});

describe("validation and URL parsing", () => {
  it("validates ranges like the backend", () => {
    expect(validateRange({ from: "2026-01-01", to: "2026-01-31" })).toBeNull();
    expect(validateRange({ from: "", to: "2026-01-31" })).toMatch(/both/);
    expect(validateRange({ from: "2026-02-01", to: "2026-01-01" })).toMatch(/after/);
    expect(validateRange({ from: "2025-01-01", to: "2026-01-02" })).toMatch(/366/);
    expect(validateRange({ from: "2025-01-02", to: "2026-01-02" })).toBeNull(); // exactly 366 days
    expect(validateRange({ from: "2026-02-30", to: "2026-03-01" })).toMatch(/valid/);
  });
  it("uses the URL range when valid and the default otherwise", () => {
    const ok = rangeFromParams(new URLSearchParams("from=2026-12-01&to=2026-12-10"), thursday);
    expect(ok).toEqual({ from: "2026-12-01", to: "2026-12-10" });
    for (const bad of ["", "from=2026-12-01", "to=2026-12-01", "from=x&to=y", "from=2026-12-10&to=2026-12-01", "from=2020-01-01&to=2026-01-01"]) {
      expect(rangeFromParams(new URLSearchParams(bad), thursday)).toEqual(defaultRange(thursday));
    }
  });
});

const series = (from: string, n: number, revenue = 100) => {
  const start = parseISODate(from) as Date;
  return Array.from({ length: n }, (_, i) => ({
    date: toISODate(new Date(start.getFullYear(), start.getMonth(), start.getDate() + i)),
    revenue, tax: 10, sales: 1,
  }));
};

describe("chart buckets", () => {
  it("picks the granularity at the documented thresholds", () => {
    expect([1, 7, 31].map(granularityFor)).toEqual(["day", "day", "day"]);
    expect([32, 90, 120].map(granularityFor)).toEqual(["week", "week", "week"]);
    expect([121, 366].map(granularityFor)).toEqual(["month", "month"]);
  });
  it("keeps one bar per day up to 31 days, with short labels", () => {
    const week = bucketSeries(series("2026-12-11", 7));
    expect(week.granularity).toBe("day");
    expect(week.buckets.map((b) => b.label)).toEqual(["Fri", "Sat", "Sun", "Mon", "Tue", "Wed", "Thu"]);
    const month = bucketSeries(series("2026-12-01", 31));
    expect(month.buckets).toHaveLength(31);
    expect(month.buckets[0].label).toBe("1");
  });
  it("groups weeks starting on Monday and keeps partial edge weeks", () => {
    // 2026-12-01 is a Tuesday; 40 days -> weeks of Nov 30, Dec 7, 14, 21, 28, Jan 4
    const { granularity, buckets } = bucketSeries(series("2026-12-01", 40));
    expect(granularity).toBe("week");
    expect(buckets.map((b) => b.sales)).toEqual([6, 7, 7, 7, 7, 6]);
    expect(buckets[0].label).toBe("Dec 1");
    expect(buckets[1].label).toBe("Dec 7");
  });
  it("groups months and labels the year when the range crosses one", () => {
    const { granularity, buckets } = bucketSeries(series("2026-01-01", 200));
    expect(granularity).toBe("month");
    expect(buckets[0].label).toBe("Jan");
    expect(buckets).toHaveLength(7);
    const cross = bucketSeries(series("2025-11-01", 200));
    expect(cross.buckets[0].label).toBe("Nov 25");
  });
  it("never loses money, tax or sales when grouping", () => {
    for (const n of [1, 7, 31, 32, 100, 121, 366]) {
      const daily = series("2026-01-01", n, 137);
      const { buckets } = bucketSeries(daily);
      expect(buckets.reduce((s, b) => s + b.revenue, 0)).toBe(137 * n);
      expect(buckets.reduce((s, b) => s + b.tax, 0)).toBe(10 * n);
      expect(buckets.reduce((s, b) => s + b.sales, 0)).toBe(n);
    }
  });
  it("copes with an empty series", () => {
    expect(bucketSeries([]).buckets).toEqual([]);
  });
});
