/** Money values are integers in cents; rates are in basis points (1800 = 18%). */
export interface Product {
  id: number;
  sku: string;
  name: string;
  category: string;
  price: number;
  taxRateBp: number;
  stock: number;
  active: boolean;
}
export type ProductInput = Pick<Product, "sku" | "name" | "category" | "price" | "taxRateBp" | "stock">;

export type PaymentMethod = "cash" | "card" | "transfer";

export interface SaleItem {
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
}
export interface CheckoutRequest {
  items: { productId: number; quantity: number }[];
  payment: PaymentMethod;
  discountBp: number;
  tendered: number;
}
export interface Report {
  revenue: number;
  subtotal: number;
  tax: number;
  discount: number;
  salesCount: number;
  avgTicket: number;
  daily: { date: string; revenue: number; tax: number; sales: number }[];
  topProducts: { sku: string; name: string; units: number; revenue: number }[];
  lowStock: Product[];
}
