import type { CheckoutRequest, Product, ProductInput, Report, Sale } from "./types";

async function request<T>(path: string, init?: RequestInit): Promise<T> {
  const res = await fetch(`/api${path}`, {
    headers: { "Content-Type": "application/json" },
    ...init,
  });
  if (res.status === 204) return undefined as T;
  const body = await res.json().catch(() => ({}));
  if (!res.ok) throw new Error((body as { error?: string }).error ?? `Request failed (${res.status})`);
  return body as T;
}

export const api = {
  listProducts: (search = "") => request<Product[]>(`/products?search=${encodeURIComponent(search)}`),
  createProduct: (p: ProductInput) => request<Product>("/products", { method: "POST", body: JSON.stringify(p) }),
  updateProduct: (id: number, p: ProductInput) =>
    request<Product>(`/products/${id}`, { method: "PUT", body: JSON.stringify(p) }),
  deleteProduct: (id: number) => request<void>(`/products/${id}`, { method: "DELETE" }),
  checkout: (c: CheckoutRequest) => request<Sale>("/sales", { method: "POST", body: JSON.stringify(c) }),
  listSales: (limit = 50) => request<Sale[]>(`/sales?limit=${limit}`),
  report: (days = 7) => request<Report>(`/reports/summary?days=${days}`),
};
