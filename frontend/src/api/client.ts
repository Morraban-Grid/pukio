import type { CompareMode } from "../domain/compare";
import { filenameFromDisposition } from "./download";
import type {
  CheckoutRequest, Product, ProductInput, Refund, RefundRequest, Report, Role, Sale, StoreSettings, User,
} from "./types";

/** An API error that keeps the HTTP status, so callers can tell "not found" from a failure. */
export class ApiError extends Error {
  constructor(message: string, readonly status: number) {
    super(message);
  }
}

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
  if (!res.ok) throw new ApiError((body as { error?: string }).error ?? `Request failed (${res.status})`, res.status);
  return body as T;
}

function dateQuery(from: string, to: string, compare: CompareMode = "none"): string {
  const q = new URLSearchParams();
  if (from) q.set("from", from);
  if (to) q.set("to", to);
  if (compare !== "none") q.set("compare", compare);
  const text = q.toString();
  return text ? `?${text}` : "";
}

const json = (method: string, body: unknown): RequestInit => ({ method, body: JSON.stringify(body) });

export interface NewUser {
  username: string;
  displayName: string;
  password: string;
  role: Role;
  /** Server default: true. */
  mustChangePassword?: boolean;
}
export interface UserChanges {
  displayName?: string;
  role?: Role;
  active?: boolean;
  newPassword?: string;
}

/** Downloads a CSV export through fetch, so errors (401/403/400) are shown instead of saved as a file. */
export async function downloadCsv(path: string, fallbackName: string): Promise<string> {
  const res = await fetch(`/api${path}`, { credentials: "same-origin" });
  if (res.status === 401) onUnauthorized?.();
  if (!res.ok) {
    const body = await res.json().catch(() => ({}));
    throw new Error((body as { error?: string }).error ?? `Export failed (${res.status})`);
  }
  const name = filenameFromDisposition(res.headers.get("Content-Disposition"), fallbackName);
  const url = URL.createObjectURL(await res.blob());
  const a = document.createElement("a");
  a.href = url;
  a.download = name;
  document.body.appendChild(a);
  a.click();
  a.remove();
  URL.revokeObjectURL(url);
  return name;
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
  getSettings: () => request<StoreSettings>("/settings"),
  updateSettings: (st: StoreSettings) => request<StoreSettings>("/settings", json("PUT", st)),
  /** Returns the active product with that barcode, or null when none matches. */
  getByBarcode: async (code: string): Promise<Product | null> => {
    try {
      return await request<Product>(`/products/by-barcode/${encodeURIComponent(code)}`);
    } catch (e) {
      if (e instanceof ApiError && e.status === 404) return null;
      throw e;
    }
  },
  createProduct: (p: ProductInput) => request<Product>("/products", json("POST", p)),
  updateProduct: (id: number, p: ProductInput) => request<Product>(`/products/${id}`, json("PUT", p)),
  deleteProduct: (id: number) => request<void>(`/products/${id}`, { method: "DELETE" }),
  // sales and refunds
  checkout: (c: CheckoutRequest) => request<Sale>("/sales", json("POST", c)),
  listSales: (limit = 50) => request<Sale[]>(`/sales?limit=${limit}`),
  getSale: (id: number) => request<Sale>(`/sales/${id}`),
  refund: (saleId: number, r: RefundRequest) => request<Refund>(`/sales/${saleId}/refunds`, json("POST", r)),
  // CSV export (admin)
  exportProducts: () => downloadCsv("/export/products.csv", "pukio-products.csv"),
  exportSales: (from: string, to: string) => downloadCsv(`/export/sales.csv${dateQuery(from, to)}`, "pukio-sales.csv"),
  exportRefunds: (from: string, to: string) => downloadCsv(`/export/refunds.csv${dateQuery(from, to)}`, "pukio-refunds.csv"),
  // reports (admin)
  report: (from: string, to: string, compare: CompareMode = "none") => request<Report>(`/reports/summary${dateQuery(from, to, compare)}`),
};
