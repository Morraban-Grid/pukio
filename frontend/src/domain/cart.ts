import type { Product } from "../api/types";
import { percent } from "./money";

export interface CartLine {
  product: Product;
  quantity: number;
}

export interface CartTotals {
  subtotal: number;
  discount: number;
  tax: number;
  total: number;
}

/** Preview of the totals; the backend remains the source of truth. */
export function computeTotals(lines: CartLine[], discountBp: number): CartTotals {
  let subtotal = 0;
  let discount = 0;
  let tax = 0;
  for (const { product, quantity } of lines) {
    const gross = product.price * quantity;
    const disc = percent(gross, discountBp);
    const net = gross - disc;
    discount += disc;
    subtotal += net;
    tax += percent(net, product.taxRateBp);
  }
  return { subtotal, discount, tax, total: subtotal + tax };
}

export function addToCart(lines: CartLine[], product: Product): CartLine[] {
  const existing = lines.find((l) => l.product.id === product.id);
  if (!existing) return product.stock > 0 ? [...lines, { product, quantity: 1 }] : lines;
  return setQuantity(lines, product.id, existing.quantity + 1);
}

/** Sets a quantity clamped to the available stock; zero removes the line. */
export function setQuantity(lines: CartLine[], productId: number, quantity: number): CartLine[] {
  return lines
    .map((l) => (l.product.id === productId ? { ...l, quantity: Math.min(quantity, l.product.stock) } : l))
    .filter((l) => l.quantity > 0);
}

export type ScanOutcome = "added" | "out_of_stock" | "limit";

/**
 * Adds one unit of a scanned product, with the same stock rules as clicking
 * the product. The fresh product replaces the cached one so the limit uses
 * the latest stock.
 */
export function scanToCart(lines: CartLine[], product: Product): { lines: CartLine[]; outcome: ScanOutcome; quantity: number } {
  if (product.stock <= 0) return { lines, outcome: "out_of_stock", quantity: 0 };
  const existing = lines.find((l) => l.product.id === product.id);
  const next = (existing?.quantity ?? 0) + 1;
  if (next > product.stock) return { lines, outcome: "limit", quantity: existing?.quantity ?? 0 };
  const updated = existing
    ? lines.map((l) => (l.product.id === product.id ? { product, quantity: next } : l))
    : [...lines, { product, quantity: 1 }];
  return { lines: updated, outcome: "added", quantity: next };
}
