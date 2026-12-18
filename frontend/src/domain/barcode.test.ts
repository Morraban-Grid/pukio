import { describe, expect, it } from "vitest";
import { gtinCheckDigit, internalEan13, isValidGtin, normalizeBarcode, ScanBuffer, validateBarcode } from "./barcode";

describe("GTIN", () => {
  it("validates real codes of every length", () => {
    for (const ok of ["5901234123457", "036000291452", "96385074", "00012345678905", "4006381333931"]) expect(isValidGtin(ok)).toBe(true);
    for (const bad of ["5901234123458", "036000291453", "123", "59012341234a7", ""]) expect(isValidGtin(bad)).toBe(false);
    expect(gtinCheckDigit("590123412345")).toBe(7);
  });
  it("validates like the backend", () => {
    expect(validateBarcode("")).toBeNull();
    expect(validateBarcode("  ")).toBeNull();
    expect(validateBarcode("abc-1234")).toBeNull();
    expect(validateBarcode("1234567890")).toBeNull(); // 10 digits: internal code, no check digit
    expect(validateBarcode("5901234123457")).toBeNull();
    expect(validateBarcode("5901234123458")).toMatch(/check digit/);
    expect(validateBarcode("123")).toMatch(/4-32/);
    expect(validateBarcode("with space")).toMatch(/4-32/);
    expect(normalizeBarcode(" abc-1234\n")).toBe("ABC-1234");
  });
  it("generates valid internal EAN-13 codes, identical to the backend", () => {
    expect(internalEan13(1)).toBe("2000000000015");
    for (const n of [0, 1, 2, 123456789, 999999999, Math.floor(Math.random() * 1e9)]) {
      const c = internalEan13(n);
      expect(c).toHaveLength(13);
      expect(c.startsWith("200")).toBe(true);
      expect(isValidGtin(c)).toBe(true);
    }
  });
});

/** Types a string with a fixed gap between keys and returns what the buffer emitted. */
function type(buf: ScanBuffer, text: string, gap: number, start = 1000, enter = true): { code: string | null; end: number } {
  let t = start;
  for (const ch of text) {
    buf.feed(ch, t);
    t += gap;
  }
  return { code: enter ? buf.feed("Enter", t) : null, end: t };
}

describe("ScanBuffer", () => {
  it("accepts a fast sequence ended by Enter", () => {
    expect(type(new ScanBuffer(), "5901234123457", 5).code).toBe("5901234123457");
    expect(type(new ScanBuffer(), "5901234123457", 50).code).toBe("5901234123457"); // exactly at the limit
  });
  it("rejects a person typing", () => {
    expect(type(new ScanBuffer(), "5901234123457", 300).code).toBeNull();
    expect(type(new ScanBuffer(), "5901234123457", 80).code).toBeNull(); // between 50 and 100 ms: still too slow
  });
  it("rejects short and empty sequences", () => {
    expect(type(new ScanBuffer(), "123", 5).code).toBeNull();
    expect(new ScanBuffer().feed("Enter", 1000)).toBeNull();
  });
  it("needs the final Enter right after the last character", () => {
    const buf = new ScanBuffer();
    const { end } = type(buf, "5901234123457", 5, 1000, false);
    expect(buf.feed("Enter", end + 500)).toBeNull();
  });
  it("starts a new sequence after a pause", () => {
    const buf = new ScanBuffer();
    type(buf, "9999", 5, 1000, false); // abandoned half sequence
    const { code } = type(buf, "5901234123457", 5, 5000);
    expect(code).toBe("5901234123457");
  });
  it("ignores non-printable keys such as Shift in the middle of a scan", () => {
    const buf = new ScanBuffer();
    let t = 1000;
    for (const k of ["A", "B", "Shift", "C", "D", "E"]) buf.feed(k, (t += 5));
    expect(buf.feed("Enter", t + 5)).toBe("ABCDE");
  });
  it("handles consecutive scans", () => {
    const buf = new ScanBuffer();
    const first = type(buf, "5901234123457", 4, 1000);
    const second = type(buf, "ABC-1234", 4, first.end + 200);
    expect([first.code, second.code]).toEqual(["5901234123457", "ABC-1234"]);
  });
  it("a slow sequence never turns into a scan by itself", () => {
    const buf = new ScanBuffer();
    type(buf, "abcd", 300, 1000, false);
    expect(buf.feed("Enter", 100000)).toBeNull();
  });
});
