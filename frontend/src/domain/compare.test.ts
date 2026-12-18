import { describe, expect, it } from "vitest";
import { alignByPosition, changeOf, compareFromParams, describeChange } from "./compare";

describe("changeOf", () => {
  it("computes the percentage, rounded to one decimal", () => {
    expect(changeOf(112, 100)).toEqual({ kind: "pct", pct: 12 });
    expect(changeOf(1125, 1000)).toEqual({ kind: "pct", pct: 12.5 });
    expect(changeOf(50, 100)).toEqual({ kind: "pct", pct: -50 });
    expect(changeOf(1, 3)).toEqual({ kind: "pct", pct: -66.7 });
    expect(changeOf(2, 3)).toEqual({ kind: "pct", pct: -33.3 });
    expect(changeOf(1005, 1000)).toEqual({ kind: "pct", pct: 0.5 });
    expect(changeOf(100, 100)).toEqual({ kind: "pct", pct: 0 });
  });
  it("rounds half away from zero in both directions", () => {
    expect(changeOf(100.25, 100)).toEqual({ kind: "pct", pct: 0.3 });
    expect(changeOf(99.75, 100)).toEqual({ kind: "pct", pct: -0.3 });
  });
  it("never produces infinity or NaN", () => {
    expect(changeOf(0, 0)).toEqual({ kind: "none" });
    expect(changeOf(500, 0)).toEqual({ kind: "new" });
    expect(changeOf(-500, 0)).toEqual({ kind: "new" });
  });
  it("uses the magnitude of a negative previous value", () => {
    expect(changeOf(-50, -100)).toEqual({ kind: "pct", pct: 50 }); // refunds shrank: closer to zero is an increase of the value
    expect(changeOf(50, -100)).toEqual({ kind: "pct", pct: 150 });
  });
  it("a drop to zero is -100%", () => expect(changeOf(0, 40)).toEqual({ kind: "pct", pct: -100 }));
});

describe("describeChange", () => {
  it("revenue up is good, refunds up is bad", () => {
    expect(describeChange(1125, 1000, true)).toMatchObject({ arrow: "▲", text: "+12.5%", spoken: "up 12.5 percent", tone: "good" });
    expect(describeChange(1125, 1000, false)).toMatchObject({ tone: "bad" });
    expect(describeChange(80, 100, true)).toMatchObject({ arrow: "▼", text: "−20.0%", spoken: "down 20.0 percent", tone: "bad" });
    expect(describeChange(80, 100, false)).toMatchObject({ tone: "good" });
  });
  it("flat is neutral whichever way is better", () => {
    for (const better of [true, false]) {
      expect(describeChange(100, 100, better)).toMatchObject({ arrow: "■", tone: "neutral", spoken: "no change" });
      expect(describeChange(0, 0, better)).toMatchObject({ text: "no change", tone: "neutral" });
    }
  });
  it("a change that rounds to 0.0% is neutral", () => {
    expect(describeChange(100001, 100000, true)).toMatchObject({ arrow: "■", tone: "neutral" });
  });
  it("new activity has no percentage", () => {
    expect(describeChange(500, 0, true)).toMatchObject({ arrow: "▲", text: "new", tone: "good" });
    expect(describeChange(500, 0, false)).toMatchObject({ arrow: "▲", text: "new", tone: "bad" });
  });
});

describe("alignByPosition", () => {
  it("pairs by index and tolerates a shorter or longer previous series", () => {
    expect(alignByPosition([1, 2, 3], [10, 20])).toEqual([
      { current: 1, previous: 10 }, { current: 2, previous: 20 }, { current: 3, previous: undefined },
    ]);
    expect(alignByPosition([1], [10, 20])).toEqual([{ current: 1, previous: 10 }]);
    expect(alignByPosition([], [])).toEqual([]);
  });
});

describe("compareFromParams", () => {
  it("accepts only the known modes", () => {
    const mode = (q: string) => compareFromParams(new URLSearchParams(q));
    expect(mode("compare=previous")).toBe("previous");
    expect(mode("compare=year")).toBe("year");
    for (const q of ["", "compare=", "compare=bogus", "compare=PREVIOUS", "compare=none", "compare=year,previous"]) expect(mode(q)).toBe("none");
  });
});
