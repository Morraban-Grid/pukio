import { useMemo, useState } from "react";
import { api } from "../api/client";
import type { PaymentMethod, Sale } from "../api/types";
import Receipt from "../components/Receipt";
import { useAsync } from "../components/useAsync";
import { addToCart, computeTotals, setQuantity, type CartLine } from "../domain/cart";
import { formatMoney, formatRate, parseMoney } from "../domain/money";

const payments: PaymentMethod[] = ["cash", "card", "transfer"];

export default function Pos() {
  const [search, setSearch] = useState("");
  const [category, setCategory] = useState("All");
  const { data: products, reload } = useAsync(() => api.listProducts(), []);
  const [cart, setCart] = useState<CartLine[]>([]);
  const [discount, setDiscount] = useState("0");
  const [payment, setPayment] = useState<PaymentMethod>("card");
  const [tendered, setTendered] = useState("");
  const [error, setError] = useState<string | null>(null);
  const [receipt, setReceipt] = useState<Sale | null>(null);
  const [busy, setBusy] = useState(false);

  const categories = useMemo(() => ["All", ...new Set((products ?? []).map((p) => p.category))], [products]);
  const visible = (products ?? []).filter(
    (p) =>
      (category === "All" || p.category === category) &&
      (p.name + p.sku).toLowerCase().includes(search.toLowerCase()),
  );

  const discountBp = Math.min(10000, Math.max(0, Math.round((Number(discount) || 0) * 100)));
  const totals = computeTotals(cart, discountBp);
  const tenderedCents = parseMoney(tendered);
  const cashShort = payment === "cash" && !(tenderedCents >= totals.total);

  async function pay() {
    setBusy(true);
    setError(null);
    try {
      const sale = await api.checkout({
        items: cart.map((l) => ({ productId: l.product.id, quantity: l.quantity })),
        payment, discountBp, tendered: payment === "cash" ? tenderedCents : 0,
      });
      setReceipt(sale);
      setCart([]); setDiscount("0"); setTendered("");
      reload();
    } catch (e) {
      setError((e as Error).message);
    } finally {
      setBusy(false);
    }
  }

  return (
    <div className="pos">
      <section>
        <header className="page-head"><h1>Point of Sale</h1></header>
        <input className="input" placeholder="Search by name or SKU…" value={search} onChange={(e) => setSearch(e.target.value)} />
        <div className="chips tabs">
          {categories.map((c) => (
            <button key={c} className={`chip ${c === category ? "selected" : ""}`} onClick={() => setCategory(c)}>{c}</button>
          ))}
        </div>
        <div className="product-grid">
          {visible.map((p) => (
            <button key={p.id} className="tile" disabled={p.stock === 0} onClick={() => setCart((c) => addToCart(c, p))}>
              <span className="tile-cat">{p.category}</span>
              <strong>{p.name}</strong>
              <span className="tile-price">{formatMoney(p.price)}</span>
              <span className={`muted small ${p.stock <= 5 ? "low" : ""}`}>
                {p.stock === 0 ? "Out of stock" : `${p.stock} in stock`} · tax {formatRate(p.taxRateBp)}
              </span>
            </button>
          ))}
        </div>
      </section>

      <aside className="card cart">
        <h2>Current sale</h2>
        {cart.length === 0 ? <p className="muted empty">Select products to start a sale.</p> : (
          <ul className="cart-lines">
            {cart.map((l) => (
              <li key={l.product.id}>
                <div className="grow">
                  <strong>{l.product.name}</strong>
                  <div className="muted small">{formatMoney(l.product.price)} each</div>
                </div>
                <div className="qty">
                  <button aria-label="Decrease" onClick={() => setCart(setQuantity(cart, l.product.id, l.quantity - 1))}>−</button>
                  <span>{l.quantity}</span>
                  <button aria-label="Increase" onClick={() => setCart(setQuantity(cart, l.product.id, l.quantity + 1))}>+</button>
                </div>
                <span className="num">{formatMoney(l.product.price * l.quantity)}</span>
              </li>
            ))}
          </ul>
        )}

        <label className="field">Discount (%)
          <input className="input" type="number" min="0" max="100" step="0.5" value={discount} onChange={(e) => setDiscount(e.target.value)} />
        </label>
        <div className="seg">
          {payments.map((m) => (
            <button key={m} className={m === payment ? "selected" : ""} onClick={() => setPayment(m)}>{m}</button>
          ))}
        </div>
        {payment === "cash" && (
          <label className="field">Cash tendered
            <input className="input" inputMode="decimal" placeholder="0.00" value={tendered} onChange={(e) => setTendered(e.target.value)} />
          </label>
        )}

        <dl className="totals">
          <div><dt>Subtotal</dt><dd>{formatMoney(totals.subtotal)}</dd></div>
          {totals.discount > 0 && <div><dt>Discount</dt><dd>−{formatMoney(totals.discount)}</dd></div>}
          <div><dt>Tax</dt><dd>{formatMoney(totals.tax)}</dd></div>
          <div className="grand"><dt>Total</dt><dd>{formatMoney(totals.total)}</dd></div>
          {payment === "cash" && tenderedCents >= totals.total && totals.total > 0 && (
            <div><dt>Change</dt><dd>{formatMoney(tenderedCents - totals.total)}</dd></div>
          )}
        </dl>
        {error && <p className="error">{error}</p>}
        <button className="btn primary block" disabled={cart.length === 0 || cashShort || busy} onClick={pay}>
          {busy ? "Processing…" : `Charge ${formatMoney(totals.total)}`}
        </button>
        {cart.length > 0 && <button className="btn ghost block" onClick={() => setCart([])}>Clear</button>}
      </aside>
      {receipt && <Receipt sale={receipt} closeLabel="New sale" onClose={() => setReceipt(null)} />}
    </div>
  );
}
