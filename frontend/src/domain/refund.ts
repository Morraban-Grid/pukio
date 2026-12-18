import type { Sale } from "../api/types";

/** Round-half-up integer division for non-negative numbers (matches the backend). */
const divRound = (a: number, b: number) => Math.floor((2 * a + b) / (2 * b));

interface Done {
  qty: number;
  subtotal: number;
  tax: number;
}

function refundedSoFar(sale: Sale): Map<number, Done> {
  const done = new Map<number, Done>();
  for (const r of sale.refunds)
    for (const it of r.items) {
      const d = done.get(it.saleItemId) ?? { qty: 0, subtotal: 0, tax: 0 };
      done.set(it.saleItemId, { qty: d.qty + it.quantity, subtotal: d.subtotal + it.subtotal, tax: d.tax + it.tax });
    }
  return done;
}

/** Units of each sale item that can still be refunded. */
export function remainingUnits(sale: Sale): Record<number, number> {
  const done = refundedSoFar(sale);
  return Object.fromEntries(sale.items.map((i) => [i.id, i.quantity - (done.get(i.id)?.qty ?? 0)]));
}

export interface RefundPreview {
  subtotal: number;
  tax: number;
  total: number;
}

/**
 * Estimates a refund with the same rules as the backend: proportional to the
 * original net/tax, and the last remaining units return the exact remainder.
 * The server remains the source of truth.
 */
export function previewRefund(sale: Sale, qtyByItem: Record<number, number>): RefundPreview {
  const done = refundedSoFar(sale);
  let subtotal = 0;
  let tax = 0;
  for (const item of sale.items) {
    const qty = qtyByItem[item.id] ?? 0;
    if (qty <= 0) continue;
    const d = done.get(item.id) ?? { qty: 0, subtotal: 0, tax: 0 };
    const remaining = item.quantity - d.qty;
    const remSub = item.subtotal - d.subtotal;
    const remTax = item.tax - d.tax;
    let sub = divRound(item.subtotal * qty, item.quantity);
    let tx = divRound(item.tax * qty, item.quantity);
    if (qty >= remaining || sub > remSub) sub = remSub;
    if (qty >= remaining || tx > remTax) tx = remTax;
    subtotal += sub;
    tax += tx;
  }
  return { subtotal, tax, total: subtotal + tax };
}
