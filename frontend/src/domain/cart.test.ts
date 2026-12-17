import { describe, expect, it } from "vitest";
import type { Product } from "../api/types";
import { addToCart, computeTotals, setQuantity } from "./cart";
import { formatMoney, parseMoney } from "./money";

const p = (id: number, price: number, taxRateBp: number, stock = 10): Product => ({
  id, sku: `P${id}`, name: `P${id}`, category: "General", price, taxRateBp, stock, active: true,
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
