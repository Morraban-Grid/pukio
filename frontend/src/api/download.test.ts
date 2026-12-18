import { describe, expect, it } from "vitest";
import { filenameFromDisposition } from "./download";

describe("filenameFromDisposition", () => {
  it("reads quoted and unquoted names", () => {
    expect(filenameFromDisposition('attachment; filename="pukio-sales.csv"', "x.csv")).toBe("pukio-sales.csv");
    expect(filenameFromDisposition("attachment; filename=pukio-refunds.csv", "x.csv")).toBe("pukio-refunds.csv");
  });
  it("falls back when missing", () => {
    expect(filenameFromDisposition(null, "x.csv")).toBe("x.csv");
    expect(filenameFromDisposition("attachment", "x.csv")).toBe("x.csv");
  });
  it("never allows path separators", () => {
    expect(filenameFromDisposition('attachment; filename="../../etc/passwd"', "x.csv")).toBe(".._.._etc_passwd");
  });
});
