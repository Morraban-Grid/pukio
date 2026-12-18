import { describe, expect, it } from "vitest";
import type { Refund, Sale } from "../api/types";
import { previewRefund, remainingUnits } from "./refund";

const sale = (quantity: number, subtotal: number, tax: number, refunds: Refund[] = []): Sale =>
  ({
    id: 1, number: "S-1", subtotal, discount: 0, tax, total: subtotal + tax, payment: "card", tendered: 0, change: 0,
    createdAt: "", status: "completed", cashierName: "", refunds,
    items: [{ id: 10, productId: 1, sku: "A", name: "A", unitPrice: 0, quantity, taxRateBp: 0, discount: 0, subtotal, tax }],
  }) as Sale;

const refundOf = (qty: number, subtotal: number, tax: number): Refund =>
  ({ items: [{ saleItemId: 10, sku: "A", name: "A", quantity: qty, subtotal, tax }] }) as Refund;

describe("refund preview (spec 6.2)", () => {
  it("refunds half of a 2-unit item with discount and tax", () => {
    expect(previewRefund(sale(2, 1800, 324), { 10: 1 })).toEqual({ subtotal: 900, tax: 162, total: 1062 });
  });

  it("makes 1+1+1 of a 3-unit item add up exactly", () => {
    const s0 = sale(3, 1000, 180);
    const r1 = previewRefund(s0, { 10: 1 });
    const s1 = sale(3, 1000, 180, [refundOf(1, r1.subtotal, r1.tax)]);
    const r2 = previewRefund(s1, { 10: 1 });
    const s2 = sale(3, 1000, 180, [refundOf(1, r1.subtotal, r1.tax), refundOf(1, r2.subtotal, r2.tax)]);
    const r3 = previewRefund(s2, { 10: 1 });
    expect([r1.subtotal, r2.subtotal, r3.subtotal]).toEqual([333, 333, 334]);
    expect(r1.subtotal + r2.subtotal + r3.subtotal).toBe(1000);
    expect(r1.tax + r2.tax + r3.tax).toBe(180);
  });

  it("ignores zero quantities and reports remaining units", () => {
    const s = sale(3, 1000, 0, [refundOf(2, 667, 0)]);
    expect(previewRefund(s, { 10: 0 }).total).toBe(0);
    expect(remainingUnits(s)).toEqual({ 10: 1 });
    expect(previewRefund(s, { 10: 1 }).subtotal).toBe(333);
  });
});
