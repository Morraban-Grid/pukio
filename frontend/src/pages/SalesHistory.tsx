import { useState } from "react";
import { api } from "../api/client";
import type { Sale } from "../api/types";
import { useAuth } from "../auth/AuthContext";
import Receipt from "../components/Receipt";
import RefundDialog from "../components/RefundDialog";
import StatusChip from "../components/StatusChip";
import { useAsync } from "../components/useAsync";
import { formatMoney } from "../domain/money";

export default function SalesHistory() {
  const { user } = useAuth();
  const { data, error, reload } = useAsync(() => api.listSales(50));
  const [selected, setSelected] = useState<Sale | null>(null);
  const [refunding, setRefunding] = useState(false);
  const isAdmin = user?.role === "admin";

  async function refunded() {
    if (!selected) return;
    setSelected(await api.getSale(selected.id)); // fresh status and refunds
    setRefunding(false);
    reload();
  }

  return (
    <>
      <header className="page-head"><h1>Sales</h1><span className="muted">Latest 50</span></header>
      {error && <p className="error">{error}</p>}
      <div className="card flush">
        <table className="data">
          <thead>
            <tr><th>Number</th><th>Date</th><th>Cashier</th><th>Items</th><th>Payment</th><th>Status</th><th className="num">Total</th></tr>
          </thead>
          <tbody>
            {(data ?? []).map((s) => (
              <tr key={s.id} className="clickable" onClick={() => setSelected(s)}>
                <td className="mono">{s.number}</td>
                <td>{new Date(s.createdAt).toLocaleString("en-US", { dateStyle: "medium", timeStyle: "short" })}</td>
                <td>{s.cashierName || "—"}</td>
                <td>{s.items.reduce((n, i) => n + i.quantity, 0)}</td>
                <td><span className={`chip pay-${s.payment}`}>{s.payment}</span></td>
                <td><StatusChip status={s.status} /></td>
                <td className="num"><strong>{formatMoney(s.total)}</strong></td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
      {selected && !refunding && (
        <Receipt sale={selected} onClose={() => setSelected(null)} onRefund={isAdmin ? () => setRefunding(true) : undefined} />
      )}
      {selected && refunding && <RefundDialog sale={selected} onClose={() => setRefunding(false)} onRefunded={refunded} />}
    </>
  );
}
