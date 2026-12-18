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
  const [from, setFrom] = useState("");
  const [to, setTo] = useState("");
  const [exportError, setExportError] = useState<string | null>(null);
  const [exported, setExported] = useState<string | null>(null);

  async function exportCsv(kind: "sales" | "refunds") {
    setExportError(null);
    setExported(null);
    try {
      setExported(await (kind === "sales" ? api.exportSales(from, to) : api.exportRefunds(from, to)));
    } catch (e) {
      setExportError((e as Error).message);
    }
  }

  async function refunded() {
    if (!selected) return;
    setSelected(await api.getSale(selected.id)); // fresh status and refunds
    setRefunding(false);
    reload();
  }

  return (
    <>
      <header className="page-head"><h1>Sales</h1><span className="muted">Latest 50</span></header>
      {isAdmin && (
        <section className="card toolbar" aria-label="CSV export">
          <strong>Export CSV</strong>
          <label className="inline-field">From
            <input className="input" type="date" value={from} max={to || undefined} onChange={(e) => setFrom(e.target.value)} />
          </label>
          <label className="inline-field">To
            <input className="input" type="date" value={to} min={from || undefined} onChange={(e) => setTo(e.target.value)} />
          </label>
          <button className="btn" onClick={() => exportCsv("sales")}>Export sales</button>
          <button className="btn" onClick={() => exportCsv("refunds")}>Export refunds</button>
          <span className="muted small grow-text">Leave the dates empty to export everything.</span>
          {exported && <span className="ok" role="status">Downloaded {exported}</span>}
          {exportError && <span className="error" role="alert">{exportError}</span>}
        </section>
      )}
      {error && <p className="error" role="alert">{error}</p>}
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
