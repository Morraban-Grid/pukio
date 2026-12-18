import { api } from "../api/client";
import { useAsync } from "../components/useAsync";
import { formatMoney } from "../domain/money";

export default function Dashboard() {
  const { data: r, error, loading } = useAsync(() => api.report(7));
  if (loading) return <p className="muted">Loading…</p>;
  if (error || !r) return <p className="error">{error}</p>;

  const max = Math.max(1, ...r.daily.map((d) => d.revenue));
  const kpis = [
    { label: "Net revenue (7 days)", value: formatMoney(r.revenue) },
    { label: "Sales", value: String(r.salesCount) },
    { label: "Average ticket", value: formatMoney(r.avgTicket) },
    { label: "Tax collected", value: formatMoney(r.tax) },
    { label: `Refunded (${r.refundCount})`, value: formatMoney(r.refunded), danger: r.refunded > 0 },
  ];

  return (
    <>
      <header className="page-head"><h1>Dashboard</h1><span className="muted">Last 7 days</span></header>
      <section className="kpis">
        {kpis.map((k) => (
          <div className="card kpi" key={k.label}>
            <span className="muted">{k.label}</span>
            <strong className={k.danger ? "refund-amount" : ""}>{k.value}</strong>
          </div>
        ))}
      </section>
      <section className="grid-2">
        <div className="card">
          <h2>Daily revenue</h2>
          <div className="chart" role="img" aria-label="Daily revenue bar chart">
            {r.daily.map((d) => (
              <div className="bar-col" key={d.date}>
                <span className="bar-val">{formatMoney(d.revenue)}</span>
                <div className="bar" style={{ height: `${(d.revenue / max) * 100}%` }} />
                <span className="bar-label">
                  {new Date(d.date + "T00:00:00").toLocaleDateString("en-US", { weekday: "short" })}
                </span>
              </div>
            ))}
          </div>
        </div>
        <div className="card">
          <h2>Top products</h2>
          <table>
            <tbody>
              {r.topProducts.map((p, i) => (
                <tr key={p.sku}>
                  <td className="rank">{i + 1}</td>
                  <td>{p.name}<div className="muted small">{p.units} units</div></td>
                  <td className="num">{formatMoney(p.revenue)}</td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      </section>
      <section className="card">
        <h2>Low stock</h2>
        {r.lowStock.length === 0 ? <p className="muted">All products are well stocked.</p> : (
          <div className="chips">
            {r.lowStock.map((p) => (
              <span key={p.id} className={`chip ${p.stock <= 5 ? "danger" : "warn"}`}>
                {p.name} · {p.stock} left
              </span>
            ))}
          </div>
        )}
      </section>
    </>
  );
}
