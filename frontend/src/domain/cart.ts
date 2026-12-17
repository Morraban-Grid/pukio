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
