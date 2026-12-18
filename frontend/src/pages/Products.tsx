import { useState, type FormEvent } from "react";
import { api } from "../api/client";
import type { Product, ProductInput } from "../api/types";
import Modal from "../components/Modal";
import { useAuth } from "../auth/AuthContext";
import { useAsync } from "../components/useAsync";
import { formatMoney, formatRate, parseMoney } from "../domain/money";

const empty = { sku: "", name: "", category: "", price: "", taxRate: "18", stock: "0" };
type FormState = typeof empty;

export default function Products() {
  const isAdmin = useAuth().user?.role === "admin";
  const [search, setSearch] = useState("");
  const { data, error, reload } = useAsync(() => api.listProducts(search), [search]);
  const [editing, setEditing] = useState<Product | "new" | null>(null);

  const [exportError, setExportError] = useState<string | null>(null);

  async function exportCsv() {
    setExportError(null);
    try {
      await api.exportProducts();
    } catch (e) {
      setExportError((e as Error).message);
    }
  }

  async function remove(p: Product) {
    if (confirm(`Deactivate "${p.name}"? Sales history is kept.`)) {
      await api.deleteProduct(p.id);
      reload();
    }
  }

  return (
    <>
      <header className="page-head">
        <h1>Products</h1>
        {isAdmin && (
          <div className="head-actions">
            <button className="btn" onClick={exportCsv}>Export CSV</button>
            <button className="btn primary" onClick={() => setEditing("new")}>+ New product</button>
          </div>
        )}
      </header>
      <input className="input" placeholder="Search by name or SKU…" value={search} onChange={(e) => setSearch(e.target.value)} />
      {(error || exportError) && <p className="error">{error ?? exportError}</p>}
      <div className="card flush">
        <table className="data">
          <thead>
            <tr><th>SKU</th><th>Name</th><th>Category</th><th className="num">Price</th><th className="num">Tax</th><th className="num">Stock</th>{isAdmin && <th />}</tr>
          </thead>
          <tbody>
            {(data ?? []).map((p) => (
              <tr key={p.id}>
                <td className="mono">{p.sku}</td>
                <td>{p.name}</td>
                <td><span className="chip">{p.category}</span></td>
                <td className="num">{formatMoney(p.price)}</td>
                <td className="num">{formatRate(p.taxRateBp)}</td>
                <td className={`num ${p.stock <= 5 ? "low" : ""}`}>{p.stock}</td>
                {isAdmin && (
                  <td className="actions">
                    <button className="btn small" onClick={() => setEditing(p)}>Edit</button>
                    <button className="btn small danger" onClick={() => remove(p)}>Deactivate</button>
                  </td>
                )}
              </tr>
            ))}
          </tbody>
        </table>
      </div>
      {editing && (
        <ProductForm
          product={editing === "new" ? null : editing}
          onClose={() => setEditing(null)}
          onSaved={() => { setEditing(null); reload(); }}
        />
      )}
    </>
  );
}

function ProductForm({ product, onClose, onSaved }: { product: Product | null; onClose: () => void; onSaved: () => void }) {
  const [f, setF] = useState<FormState>(
    product
      ? { sku: product.sku, name: product.name, category: product.category, price: (product.price / 100).toFixed(2), taxRate: String(product.taxRateBp / 100), stock: String(product.stock) }
      : empty,
  );
  const [error, setError] = useState<string | null>(null);
  const set = (k: keyof FormState) => (e: { target: { value: string } }) => setF({ ...f, [k]: e.target.value });

  async function submit(e: FormEvent) {
    e.preventDefault();
    const input: ProductInput = {
      sku: f.sku, name: f.name, category: f.category,
      price: parseMoney(f.price), taxRateBp: Math.round(Number(f.taxRate) * 100), stock: Number(f.stock),
    };
    if (Number.isNaN(input.price) || Number.isNaN(input.taxRateBp) || !Number.isInteger(input.stock)) {
      return setError("Price, tax rate and stock must be valid numbers.");
    }
    try {
      await (product ? api.updateProduct(product.id, input) : api.createProduct(input));
      onSaved();
    } catch (err) {
      setError((err as Error).message);
    }
  }

  return (
    <Modal onClose={onClose}>
      <form onSubmit={submit}>
        <h2>{product ? "Edit product" : "New product"}</h2>
        <div className="form-grid">
          <label className="field">SKU<input className="input" required value={f.sku} onChange={set("sku")} /></label>
          <label className="field">Category<input className="input" placeholder="General" value={f.category} onChange={set("category")} /></label>
          <label className="field span2">Name<input className="input" required value={f.name} onChange={set("name")} /></label>
          <label className="field">Price<input className="input" required inputMode="decimal" value={f.price} onChange={set("price")} /></label>
          <label className="field">Tax rate (%)<input className="input" required type="number" min="0" max="100" step="0.01" value={f.taxRate} onChange={set("taxRate")} /></label>
          <label className="field">Stock<input className="input" required type="number" min="0" step="1" value={f.stock} onChange={set("stock")} /></label>
        </div>
        {error && <p className="error">{error}</p>}
        <div className="modal-actions">
          <button type="button" className="btn ghost" onClick={onClose}>Cancel</button>
          <button type="submit" className="btn primary">Save</button>
        </div>
      </form>
    </Modal>
  );
}
