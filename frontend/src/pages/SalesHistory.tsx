import { useState } from "react";
import { api } from "../api/client";
import type { Sale } from "../api/types";
import Receipt from "../components/Receipt";
import { useAsync } from "../components/useAsync";
import { formatMoney } from "../domain/money";

export default function SalesHistory() {
  const { data, error } = useAsync(() => api.listSales(50));
  const [selected, setSelected] = useState<Sale | null>(null);
  return (
    <>
      <header className="page-head"><h1>Sales</h1><span className="muted">Latest 50</span></header>
      {error && <p className="error">{error}</p>}
      <div className="card flush">
        <table className="data">
          <thead>
            <tr><th>Number</th><th>Date</th><th>Items</th><th>Payment</th><th className="num">Tax</th><th className="num">Total</th></tr>
          </thead>
          <tbody>
            {(data ?? []).map((s) => (
              <tr key={s.id} className="clickable" onClick={() => setSelected(s)}>
                <td className="mono">{s.number}</td>
                <td>{new Date(s.createdAt).toLocaleString("en-US", { dateStyle: "medium", timeStyle: "short" })}</td>
                <td>{s.items.reduce((n, i) => n + i.quantity, 0)}</td>
                <td><span className={`chip pay-${s.payment}`}>{s.payment}</span></td>
                <td className="num">{formatMoney(s.tax)}</td>
                <td className="num"><strong>{formatMoney(s.total)}</strong></td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
      {selected && <Receipt sale={selected} onClose={() => setSelected(null)} />}
    </>
  );
}
