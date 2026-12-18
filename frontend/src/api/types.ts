/** Money values are integers in cents; rates are in basis points (1800 = 18%). */
export interface Product {
  id: number;
  sku: string;
  /** Optional, normalized by the server (uppercase). */
  barcode: string;
  name: string;
  category: string;
  price: number;
  taxRateBp: number;
  stock: number;
  active: boolean;
}
export type ProductInput = Pick<Product, "sku" | "barcode" | "name" | "category" | "price" | "taxRateBp" | "stock">;

export type PaymentMethod = "cash" | "card" | "transfer";

export type Role = "admin" | "cashier";

export interface User {
  id: number;
  username: string;
  displayName: string;
  role: Role;
  active: boolean;
  /** The session is restricted to changing the password until it is done. */
  mustChangePassword: boolean;
}

export type SaleStatus = "completed" | "partially_refunded" | "refunded";

export interface RefundItem {
  saleItemId: number;
  sku: string;
  name: string;
  quantity: number;
  subtotal: number;
  tax: number;
}

export interface Refund {
  id: number;
  number: string;
  saleId: number;
  items: RefundItem[];
  subtotal: number;
  tax: number;
  total: number;
  reason: string;
  restock: boolean;
  method: PaymentMethod;
  userName: string;
  createdAt: string;
}

export interface RefundRequest {
  items: { saleItemId: number; quantity: number }[];
  reason: string;
  restock: boolean;
}

export interface SaleItem {
  id: number;
  productId: number;
  sku: string;
  name: string;
  unitPrice: number;
  quantity: number;
  taxRateBp: number;
  discount: number;
  subtotal: number;
  tax: number;
}
export interface Sale {
  id: number;
  number: string;
  items: SaleItem[];
  subtotal: number;
  discount: number;
  tax: number;
  total: number;
  payment: PaymentMethod;
  tendered: number;
  change: number;
  createdAt: string;
  status: SaleStatus;
  cashierName: string;
  refunds: Refund[];
}
export interface CheckoutRequest {
  items: { productId: number; quantity: number }[];
  payment: PaymentMethod;
  discountBp: number;
  tendered: number;
}
export interface Report {
  /** The range the server actually used. */
  from: string;
  to: string;
  days: number;
  revenue: number;
  subtotal: number;
  tax: number;
  discount: number;
  refunded: number;
  refundCount: number;
  salesCount: number;
  avgTicket: number;
  daily: { date: string; revenue: number; tax: number; sales: number }[];
  topProducts: { sku: string; name: string; units: number; revenue: number }[];
  lowStock: Product[];
  /** Present only when the comparison was requested. */
  previous: PreviousPeriod | null;
}

export interface PreviousPeriod {
  from: string;
  to: string;
  days: number;
  revenue: number;
  subtotal: number;
  tax: number;
  discount: number;
  refunded: number;
  refundCount: number;
  salesCount: number;
  avgTicket: number;
  daily: Report["daily"];
}

export interface StoreSettings {
  name: string;
  address: string;
  phone: string;
  taxId: string;
  footer: string;
}
