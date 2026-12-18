import type {
  CheckoutRequest, Product, ProductInput, Refund, RefundRequest, Report, Role, Sale, User,
} from "./types";

let onUnauthorized: (() => void) | null = null;

/** Registers what to do when the server says the session is gone (HTTP 401). */
export function setUnauthorizedHandler(fn: (() => void) | null) {
  onUnauthorized = fn;
}

async function request<T>(path: string, init?: RequestInit): Promise<T> {
  const res = await fetch(`/api${path}`, {
    headers: { "Content-Type": "application/json" },
    credentials: "same-origin",
    ...init,
  });
  if (res.status === 401 && !path.startsWith("/auth/login")) onUnauthorized?.();
  if (res.status === 204) return undefined as T;
  const body = await res.json().catch(() => ({}));
  if (!res.ok) throw new Error((body as { error?: string }).error ?? `Request failed (${res.status})`);
  return body as T;
}

const json = (method: string, body: unknown): RequestInit => ({ method, body: JSON.stringify(body) });

export interface NewUser {
  username: string;
  displayName: string;
  password: string;
  role: Role;
}
export interface UserChanges {
  displayName?: string;
  role?: Role;
  active?: boolean;
  newPassword?: string;
}

export const api = {
  // auth
  login: (username: string, password: string) => request<User>("/auth/login", json("POST", { username, password })),
  logout: () => request<void>("/auth/logout", { method: "POST" }),
  me: () => request<User>("/auth/me"),
  changePassword: (current: string, next: string) => request<void>("/auth/password", json("POST", { current, new: next })),
  // users (admin)
  listUsers: () => request<User[]>("/users"),
  createUser: (u: NewUser) => request<User>("/users", json("POST", u)),
  updateUser: (id: number, c: UserChanges) => request<User>(`/users/${id}`, json("PUT", c)),
  // products
  listProducts: (search = "") => request<Product[]>(`/products?search=${encodeURIComponent(search)}`),
  createProduct: (p: ProductInput) => request<Product>("/products", json("POST", p)),
  updateProduct: (id: number, p: ProductInput) => request<Product>(`/products/${id}`, json("PUT", p)),
  deleteProduct: (id: number) => request<void>(`/products/${id}`, { method: "DELETE" }),
  // sales and refunds
  checkout: (c: CheckoutRequest) => request<Sale>("/sales", json("POST", c)),
  listSales: (limit = 50) => request<Sale[]>(`/sales?limit=${limit}`),
  getSale: (id: number) => request<Sale>(`/sales/${id}`),
  refund: (saleId: number, r: RefundRequest) => request<Refund>(`/sales/${saleId}/refunds`, json("POST", r)),
  // reports (admin)
  report: (days = 7) => request<Report>(`/reports/summary?days=${days}`),
};
