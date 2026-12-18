import type { Sale } from "../api/types";
import { formatMoney, formatRate } from "../domain/money";
import Modal from "./Modal";
import { usePrinter } from "./PrintHost";
import PrintOptions from "./PrintOptions";
import StatusChip from "./StatusChip";

interface Props {
  sale: Sale;
  onClose: () => void;
  closeLabel?: string;
  /** Provided only to users allowed to refund (admins). */
  onRefund?: () => void;
}

export default function Receipt({ sale, onClose, closeLabel = "Close", onRefund }: Props) {
  const { print } = usePrinter();
  const refundedTotal = sale.refunds.reduce((n, r) => n + r.total, 0);
  return (
    <Modal onClose={onClose} className="receipt">
      <h2>Receipt <StatusChip status={sale.status} /></h2>
      <p className="muted">
        {sale.number} · {new Date(sale.createdAt).toLocaleString("en-US")}
        {sale.cashierName && <> · {sale.cashierName}</>}
      </p>
      <table>
        <tbody>
          {sale.items.map((i) => (
            <tr key={i.id || i.productId}>
              <td>{i.quantity} × {i.name}<div className="muted small">tax {formatRate(i.taxRateBp)}</div></td>
              <td className="num">{formatMoney(i.subtotal)}</td>
            </tr>
          ))}
        </tbody>
      </table>
      <dl className="totals">
        <div><dt>Subtotal</dt><dd>{formatMoney(sale.subtotal)}</dd></div>
        {sale.discount > 0 && <div><dt>Discount</dt><dd>−{formatMoney(sale.discount)}</dd></div>}
        <div><dt>Tax</dt><dd>{formatMoney(sale.tax)}</dd></div>
        <div className="grand"><dt>Total</dt><dd>{formatMoney(sale.total)}</dd></div>
        <div><dt>Paid ({sale.payment})</dt><dd>{formatMoney(sale.tendered)}</dd></div>
        {sale.change > 0 && <div><dt>Change</dt><dd>{formatMoney(sale.change)}</dd></div>}
      </dl>

      {sale.refunds.length > 0 && (
        <section className="refunds">
          <h3>Refunds</h3>
          {sale.refunds.map((r) => (
            <div className="refund-row" key={r.id}>
              <div>
                <strong>{r.number}</strong> · {r.items.map((i) => `${i.quantity} × ${i.name}`).join(", ")}
                <div className="muted small">
                  “{r.reason}” · {r.userName} · {new Date(r.createdAt).toLocaleString("en-US", { dateStyle: "medium", timeStyle: "short" })}
                  {!r.restock && " · not restocked"}
                </div>
              </div>
              <span className="num refund-amount">−{formatMoney(r.total)}</span>
              <button className="btn small" type="button" onClick={() => print({ kind: "refund", sale, refund: r })}>Print slip</button>
            </div>
          ))}
          <div className="refund-row total"><span>Net after refunds</span><span className="num">{formatMoney(sale.total - refundedTotal)}</span></div>
        </section>
      )}

      <PrintOptions />
      <div className="modal-actions stack">
        {onRefund && sale.status !== "refunded" && (
          <button className="btn danger block" onClick={onRefund}>Refund…</button>
        )}
        <button className="btn block" type="button" onClick={() => print({ kind: "sale", sale })}>Print</button>
        <button className="btn primary block" onClick={onClose}>{closeLabel}</button>
      </div>
    </Modal>
  );
}
