import type { PaymentMethod, Refund, Sale, StoreSettings } from "../api/types";
import { taxBreakdown } from "../domain/print";
import { formatMoney, formatRate } from "../domain/money";

const when = (iso: string) => new Date(iso).toLocaleString("en-US", { dateStyle: "medium", timeStyle: "short" });
const method = (m: PaymentMethod) => m[0].toUpperCase() + m.slice(1);

function Header({ settings }: { settings: StoreSettings }) {
  return (
    <header className="pr-head">
      <h1>{settings.name}</h1>
      {settings.address && <p className="pr-lines">{settings.address}</p>}
      {(settings.phone || settings.taxId) && <p>{[settings.phone, settings.taxId].filter(Boolean).join("  |  ")}</p>}
    </header>
  );
}

const Row = ({ label, value, strong }: { label: string; value: string; strong?: boolean }) => (
  <div className={`pr-row${strong ? " strong" : ""}`}><span>{label}</span><span>{value}</span></div>
);

/** All text is rendered by React as text nodes, so store and product names can never inject HTML. */
export function PrintableReceipt({ sale, settings }: { sale: Sale; settings: StoreSettings }) {
  const taxes = taxBreakdown(sale.items);
  return (
    <article className="printable">
      <Header settings={settings} />
      <hr />
      <p>Receipt {sale.number}</p>
      <p>{when(sale.createdAt)}</p>
      {sale.cashierName && <p>Cashier: {sale.cashierName}</p>}
      <hr />
      {sale.items.map((i) => (
        <div className="pr-item" key={i.id || i.productId}>
          <div className="pr-name">{i.name}</div>
          <Row label={`${i.quantity} x ${formatMoney(i.unitPrice)}`} value={formatMoney(i.subtotal)} />
          {i.discount > 0 && <div className="pr-sub">discount −{formatMoney(i.discount)}</div>}
        </div>
      ))}
      <hr />
      <Row label="Subtotal" value={formatMoney(sale.subtotal)} />
      {sale.discount > 0 && <Row label="Discount" value={`−${formatMoney(sale.discount)}`} />}
      <Row label="Tax" value={formatMoney(sale.tax)} />
      <Row label="TOTAL" value={formatMoney(sale.total)} strong />
      <Row label={method(sale.payment)} value={formatMoney(sale.payment === "cash" ? sale.tendered : sale.total)} />
      {sale.change > 0 && <Row label="Change" value={formatMoney(sale.change)} />}
      <hr />
      {taxes.map((t) => (
        <Row key={t.rateBp} label={`Tax ${formatRate(t.rateBp)}  base ${formatMoney(t.base)}`} value={formatMoney(t.tax)} />
      ))}
      {settings.footer && (<><hr /><p className="pr-footer">{settings.footer}</p></>)}
    </article>
  );
}

export function PrintableRefund({ sale, refund, settings }: { sale: Sale; refund: Refund; settings: StoreSettings }) {
  return (
    <article className="printable">
      <Header settings={settings} />
      <hr />
      <h2 className="pr-title">REFUND</h2>
      <p>{refund.number}  ·  Sale {sale.number}</p>
      <p>{when(refund.createdAt)}  ·  {refund.userName}</p>
      <hr />
      {refund.items.map((i) => (
        <div className="pr-item" key={i.saleItemId}>
          <div className="pr-name">{i.name}</div>
          <Row label={`${i.quantity} returned`} value={`−${formatMoney(i.subtotal)}`} />
        </div>
      ))}
      <hr />
      <Row label="Subtotal" value={`−${formatMoney(refund.subtotal)}`} />
      <Row label="Tax" value={`−${formatMoney(refund.tax)}`} />
      <Row label="TOTAL REFUNDED" value={`−${formatMoney(refund.total)}`} strong />
      <Row label={`Returned by ${refund.method}`} value={formatMoney(refund.total)} />
      <p className="pr-sub">Reason: {refund.reason}</p>
      {settings.footer && (<><hr /><p className="pr-footer">{settings.footer}</p></>)}
    </article>
  );
}
