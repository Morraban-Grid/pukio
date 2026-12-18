import { describe, expect, it } from "vitest";
import { defaultPrintPrefs, loadPrintPrefs, sampleSale, savePrintPrefs, taxBreakdown } from "./print";

const mem = (initial: string | null = null) => {
  let v = initial;
  return { getItem: () => v, setItem: (_: string, x: string) => { v = x; } };
};

describe("taxBreakdown", () => {
  it("groups by rate, sorted, and adds up exactly", () => {
    const items = [
      { taxRateBp: 1800, subtotal: 576, tax: 104 },
      { taxRateBp: 0, subtotal: 1480, tax: 0 },
      { taxRateBp: 1800, subtotal: 275, tax: 50 },
    ];
    const b = taxBreakdown(items);
    expect(b).toEqual([
      { rateBp: 0, base: 1480, tax: 0 },
      { rateBp: 1800, base: 851, tax: 154 },
    ]);
    expect(b.reduce((n, l) => n + l.tax, 0)).toBe(154);
  });
  it("handles no items", () => expect(taxBreakdown([])).toEqual([]));
  it("matches the sale totals for the sample receipt", () => {
    const s = sampleSale();
    const b = taxBreakdown(s.items);
    expect(b.reduce((n, l) => n + l.tax, 0)).toBe(s.tax);
    expect(b.reduce((n, l) => n + l.base, 0)).toBe(s.subtotal);
    expect(s.subtotal + s.tax).toBe(s.total);
    expect(s.change).toBe(s.tendered - s.total);
  });
});

describe("print preferences", () => {
  it("defaults to 80 mm without auto-print", () => {
    expect(loadPrintPrefs(mem())).toEqual(defaultPrintPrefs);
    expect(defaultPrintPrefs).toEqual({ paper: "80mm", autoPrint: false });
  });
  it("round-trips", () => {
    const m = mem();
    savePrintPrefs({ paper: "58mm", autoPrint: true }, m);
    expect(loadPrintPrefs(m)).toEqual({ paper: "58mm", autoPrint: true });
  });
  it("ignores corrupt or invalid stored values", () => {
    expect(loadPrintPrefs(mem("{not json"))).toEqual(defaultPrintPrefs);
    expect(loadPrintPrefs(mem('{"paper":"letter","autoPrint":"yes"}'))).toEqual(defaultPrintPrefs);
    expect(loadPrintPrefs(mem('{"paper":"a4"}'))).toEqual({ paper: "a4", autoPrint: false });
    expect(loadPrintPrefs(null)).toEqual(defaultPrintPrefs);
  });
});
