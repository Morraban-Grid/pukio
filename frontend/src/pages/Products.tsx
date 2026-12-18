import { useState, type FormEvent } from "react";
import { api } from "../api/client";
import type { Product, ProductInput } from "../api/types";
import Modal from "../components/Modal";
import { useAuth } from "../auth/AuthContext";
import { useAsync } from "../components/useAsync";
import { internalEan13, validateBarcode } from "../domain/barcode";
import { formatMoney, formatRate, parseMoney } from "../domain/money";

const empty = { sku: "", barcode: "", name: "", category: "", price: "", taxRate: "18", stock: "0" };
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
      <input className="input" placeholder="Search by name, SKU or barcode…" value={search} onChange={(e) => setSearch(e.target.value)} />
      {(error || exportError) && <p className="error">{error ?? exportError}</p>}
      <div className="card flush">
        <table className="data">
          <thead>
            <tr><th>SKU</th><th>Barcode</th><th>Name</th><th>Category</th><th className="num">Price</th><th className="num">Tax</th><th className="num">Stock</th>{isAdmin && <th />}</tr>
          </thead>
          <tbody>
            {(data ?? []).map((p) => (
              <tr key={p.id}>
                <td className="mono">{p.sku}</td>
                <td className="mono">{p.barcode || <span className="muted">—</span>}</td>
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
      ? { sku: product.sku, barcode: product.barcode, name: product.name, category: product.category, price: (product.price / 100).toFixed(2), taxRate: String(product.taxRateBp / 100), stock: String(product.stock) }
      : empty,
  );
  const [error, setError] = useState<string | null>(null);
  const set = (k: keyof FormState) => (e: { target: { value: string } }) => setF({ ...f, [k]: e.target.value });

  async function submit(e: FormEvent) {
    e.preventDefault();
    const input: ProductInput = {
      sku: f.sku, barcode: f.barcode, name: f.name, category: f.category,
      price: parseMoney(f.price), taxRateBp: Math.round(Number(f.taxRate) * 100), stock: Number(f.stock),
    };
    if (Number.isNaN(input.price) || Number.isNaN(input.taxRateBp) || !Number.isInteger(input.stock)) {
      return setError("Price, tax rate and stock must be valid numbers.");
    }
    const barcodeError = validateBarcode(f.barcode);
    if (barcodeError) return setError(barcodeError);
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
          <div className="field span2">
            <label htmlFor="barcode">Barcode (optional)</label>
            <div className="barcode-row">
              <input id="barcode" className="input mono" autoComplete="off" placeholder="Scan it here or type it" value={f.barcode} onChange={set("barcode")}
                onKeyDown={(e) => { if (e.key === "Enter") e.preventDefault(); /* a scanner ends with Enter: do not submit the form */ }} />
              <button type="button" className="btn" onClick={() => setF({ ...f, barcode: internalEan13(Math.floor(Math.random() * 1e9)) })}>Generate</button>
            </div>
            <span className="muted small">Generate creates an in-store EAN-13 (starts with 200) for products without a printed code.</span>
          </div>
          <label className="field span2">Name<input className="input" required value={f.name} onChange={set("name")} /></label>
          <label className="field">Price<input className="input" required inputMode="decimal" value={f.price} onChange={set("price")} /></label>
          <label className="field">Tax rate (%)<input className="input" required type="number" min="0" max="100" step="0.01" value={f.taxRate} onChange={set("taxRate")} /></label>
          <label className="field">Stock<input className="input" required type="number" min="0" step="1" value={f.stock} onChange={set("stock")} /></label>
        </div>
        {error && <p className="error" role="alert">{error}</p>}
        <div className="modal-actions">
          <button type="button" className="btn ghost" onClick={onClose}>Cancel</button>
          <button type="submit" className="btn primary">Save</button>
        </div>
      </form>
    </Modal>
  );
}
