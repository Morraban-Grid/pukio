import { describe, expect, it } from "vitest";
import type { Product } from "../api/types";
import { addToCart, computeTotals, scanToCart, setQuantity } from "./cart";
import { formatMoney, parseMoney } from "./money";

const p = (id: number, price: number, taxRateBp: number, stock = 10): Product => ({
  id, sku: `P${id}`, barcode: "", name: `P${id}`, category: "General", price, taxRateBp, stock, active: true,
});

describe("cart totals", () => {
  it("matches the backend rules for discount and tax", () => {
    const lines = [
      { product: p(1, 1000, 1800), quantity: 2 },
      { product: p(2, 333, 0), quantity: 3 },
    ];
    expect(computeTotals(lines, 1000)).toEqual({ subtotal: 2699, discount: 300, tax: 324, total: 3023 });
  });
});

describe("cart operations", () => {
  it("increments existing lines and clamps to stock", () => {
    let lines = addToCart([], p(1, 100, 0, 2));
    lines = addToCart(lines, p(1, 100, 0, 2));
    lines = addToCart(lines, p(1, 100, 0, 2));
    expect(lines[0].quantity).toBe(2);
  });
  it("removes a line when quantity reaches zero", () => {
    expect(setQuantity(addToCart([], p(1, 100, 0)), 1, 0)).toEqual([]);
  });
  it("does not add out-of-stock products", () => {
    expect(addToCart([], p(1, 100, 0, 0))).toEqual([]);
  });
});

describe("money", () => {
  it("formats and parses", () => {
    expect(formatMoney(123456)).toBe("$1,234.56");
    expect(parseMoney("12.5")).toBe(1250);
    expect(parseMoney("abc")).toBeNaN();
  });
});

describe("scanning into the cart", () => {
  it("adds one unit per scan and increments repeated scans", () => {
    const a = p(1, 100, 0, 5);
    let r = scanToCart([], a);
    expect([r.outcome, r.quantity]).toEqual(["added", 1]);
    r = scanToCart(r.lines, a);
    r = scanToCart(r.lines, a);
    expect([r.outcome, r.quantity, r.lines]).toEqual(["added", 3, [{ product: a, quantity: 3 }]]);
  });
  it("refuses out-of-stock products", () => {
    const r = scanToCart([], p(1, 100, 0, 0));
    expect([r.outcome, r.lines]).toEqual(["out_of_stock", []]);
  });
  it("stops at the available stock and leaves the cart unchanged", () => {
    const a = p(1, 100, 0, 2);
    let r = scanToCart([], a);
    r = scanToCart(r.lines, a);
    const before = r.lines;
    r = scanToCart(r.lines, a);
    expect([r.outcome, r.quantity]).toEqual(["limit", 2]);
    expect(r.lines).toBe(before);
  });
  it("uses the fresh stock of the scanned product", () => {
    const stale = p(1, 100, 0, 10);
    const fresh = { ...stale, stock: 1 };
    const first = scanToCart([{ product: stale, quantity: 1 }], fresh);
    expect(first.outcome).toBe("limit"); // the shelf now only has 1 and one is already in the cart
  });
  it("keeps other lines untouched", () => {
    const a = p(1, 100, 0, 5);
    const b = p(2, 200, 0, 5);
    const r = scanToCart([{ product: b, quantity: 2 }], a);
    expect(r.lines).toEqual([{ product: b, quantity: 2 }, { product: a, quantity: 1 }]);
  });
});
