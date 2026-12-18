import { useEffect, useMemo, useState } from "react";
import { useSearchParams } from "react-router-dom";
import { api } from "../api/client";
import { useAsync } from "../components/useAsync";
import { alignByPosition, compareFromParams, compareOptions, describeChange, type CompareMode } from "../domain/compare";
import {
  bucketSeries, matchPreset, parseISODate, presetRange, presets, rangeFromParams, validateRange, type PresetId,
} from "../domain/dateRange";
import { formatMoney } from "../domain/money";

const longDate = (iso: string) =>
  (parseISODate(iso) as Date).toLocaleDateString("en-US", { month: "short", day: "numeric", year: "numeric" });

export default function Dashboard() {
  const [params, setParams] = useSearchParams();
  const now = useMemo(() => new Date(), []);
  const range = rangeFromParams(params, now);
  const selected = matchPreset(range, now);

  const compare = compareFromParams(params); // anything unknown is ignored
  const { data: r, error, loading } = useAsync(() => api.report(range.from, range.to, compare), [range.from, range.to, compare]);

  // Custom range inputs follow the active range (presets, back button, links).
  const [draft, setDraft] = useState(range);
  const [draftError, setDraftError] = useState<string | null>(null);
  useEffect(() => { setDraft({ from: range.from, to: range.to }); setDraftError(null); }, [range.from, range.to]);

  const [exportMsg, setExportMsg] = useState<{ ok: boolean; text: string } | null>(null);

  const choose = (from: string, to: string) => setParams(compare !== "none" ? { from, to, compare } : { from, to });
  const changeCompare = (mode: CompareMode) => setParams(mode !== "none" ? { from: range.from, to: range.to, compare: mode } : { from: range.from, to: range.to });
  const pickPreset = (id: PresetId) => { const x = presetRange(id, now); choose(x.from, x.to); };
  const apply = () => {
    const err = validateRange(draft);
    setDraftError(err);
    if (!err) choose(draft.from, draft.to);
  };
  async function exportCsv(kind: "sales" | "refunds") {
    setExportMsg(null);
    try {
      const name = await (kind === "sales" ? api.exportSales(range.from, range.to) : api.exportRefunds(range.from, range.to));
      setExportMsg({ ok: true, text: `Downloaded ${name}` });
    } catch (e) {
      setExportMsg({ ok: false, text: (e as Error).message });
    }
  }

  const header = (
    <>
      <header className="page-head">
        <h1>Dashboard</h1>
        <span className="muted" data-testid="range-label">
          {range.from === range.to ? longDate(range.from) : `${longDate(range.from)} – ${longDate(range.to)}`}
          {r && ` · ${r.days} day${r.days === 1 ? "" : "s"}`}
          {compare !== "none" && r?.previous && <> · vs {longDate(r.previous.from)} – {longDate(r.previous.to)}</>}
        </span>
      </header>
      <section className="card range-bar" aria-label="Date range">
        <div className="chips">
          {presets.map((p) => (
            <button key={p.id} className={`chip ${selected === p.id ? "selected" : ""}`} aria-pressed={selected === p.id} onClick={() => pickPreset(p.id)}>
              {p.label}
            </button>
          ))}
        </div>
        <label className="compare-switch">Compare with
          <select className="input" value={compare} onChange={(e) => changeCompare(e.target.value as CompareMode)}>
            {compareOptions.map((o) => <option key={o.value} value={o.value}>{o.label}</option>)}
          </select>
        </label>
        <div className="range-custom">
          <label className="inline-field">From
            <input className="input" type="date" value={draft.from} onChange={(e) => setDraft({ ...draft, from: e.target.value })} />
          </label>
          <label className="inline-field">To
            <input className="input" type="date" value={draft.to} onChange={(e) => setDraft({ ...draft, to: e.target.value })} />
          </label>
          <button className="btn" onClick={apply}>Apply</button>
          {draftError && <span className="error" role="alert">{draftError}</span>}
        </div>
      </section>
    </>
  );

  if (!r) {
    return <>{header}{error ? <p className="error" role="alert">{error}</p> : <p className="muted">Loading…</p>}</>;
  }

  const { granularity, buckets } = bucketSeries(r.daily);
  const max = Math.max(1, ...buckets.map((b) => b.revenue));
  const days = `${r.days} day${r.days === 1 ? "" : "s"}`;
  const prev = compare !== "none" ? r.previous : null;
  const prevName = compare === "year" ? "Same period last year" : "Previous period";
  const kpis = [
    { label: `Net revenue (${days})`, value: formatMoney(r.revenue), cur: r.revenue, was: prev?.revenue, better: true, fmt: formatMoney },
    { label: "Sales", value: String(r.salesCount), cur: r.salesCount, was: prev?.salesCount, better: true, fmt: String },
    { label: "Average ticket", value: formatMoney(r.avgTicket), cur: r.avgTicket, was: prev?.avgTicket, better: true, fmt: formatMoney },
    { label: "Tax collected", value: formatMoney(r.tax), cur: r.tax, was: prev?.tax, better: true, fmt: formatMoney },
    { label: `Refunded (${r.refundCount})`, value: formatMoney(r.refunded), danger: r.refunded > 0, cur: r.refunded, was: prev?.refunded, better: false, fmt: formatMoney },
  ];
  const prevBuckets = prev ? bucketSeries(prev.daily).buckets : [];
  const pairs = alignByPosition(buckets, prevBuckets);
  const prevMax = Math.max(0, ...prevBuckets.map((b) => b.revenue));
  const scale = Math.max(max, prevMax);

  return (
    <div className={loading ? "dim" : ""}>
      {header}
      {error && <p className="error" role="alert">{error}</p>}
      <section className="kpis">
        {kpis.map((k) => (
          <div className="card kpi" key={k.label}>
            <span className="muted">{k.label}</span>
            <strong className={k.danger ? "refund-amount" : ""}>{k.value}</strong>
            {prev && k.was !== undefined && (() => {
              const c = describeChange(k.cur, k.was, k.better);
              return (
                <span className={`delta ${c.tone}`} data-testid="delta">
                  <span aria-hidden="true">{c.arrow} {c.text}</span>
                  <span className="sr-only">{c.spoken}</span>
                  <span className="muted small"> vs {k.fmt(k.was)}</span>
                </span>
              );
            })()}
          </div>
        ))}
      </section>
      <section className="grid-2">
        <div className="card">
          <h2>Revenue by {granularity}</h2>
          <div className={`chart ${buckets.length > 14 ? "dense" : ""}`} role="img" aria-label={`Revenue by ${granularity}`}>
            {pairs.map(({ current: b, previous: p }, i) => (
              <div className="bar-col" key={i} title={`${b.title}: ${formatMoney(b.revenue)} · ${b.sales} sale${b.sales === 1 ? "" : "s"}${p ? `\nPrevious (${p.title}): ${formatMoney(p.revenue)}` : ""}`}>
                <span className="bar-val">{formatMoney(b.revenue)}</span>
                <div className="bar-area">
                  <div className={`bar ${b.revenue < 0 ? "neg" : ""}`} style={{ height: `${(Math.max(0, b.revenue) / scale) * 100}%` }} />
                  {p && <div className="prev-marker" data-testid="prev-marker" style={{ bottom: `${(Math.max(0, p.revenue) / scale) * 100}%` }} />}
                </div>
                <span className="bar-label">{b.label}</span>
              </div>
            ))}
          </div>
          {prev && <p className="chart-legend"><span><i />{prevName} ({longDate(prev.from)} – {longDate(prev.to)})</span></p>}
        </div>
        <div className="card">
          <h2>Top products</h2>
          {r.topProducts.length === 0 ? <p className="muted">No sales in this range.</p> : (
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
          )}
        </div>
      </section>
      <section className="card">
        <h2>Low stock <span className="muted small">current stock, not affected by the range</span></h2>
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
      <section className="card toolbar" aria-label="Export this range">
        <strong>Export this range</strong>
        <button className="btn" onClick={() => exportCsv("sales")}>Export sales</button>
        <button className="btn" onClick={() => exportCsv("refunds")}>Export refunds</button>
        {exportMsg && <span className={exportMsg.ok ? "ok" : "error"} role="status">{exportMsg.text}</span>}
      </section>
    </div>
  );
}
