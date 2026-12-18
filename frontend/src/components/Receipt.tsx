import type { Sale } from "../api/types";
import { formatMoney, formatRate } from "../domain/money";
import Modal from "./Modal";

export default function Receipt({ sale, onClose, closeLabel = "Close" }: { sale: Sale; onClose: () => void; closeLabel?: string }) {
  return (
    <Modal onClose={onClose} className="receipt">
      <>
        <h2>Receipt</h2>
        <p className="muted">{sale.number} · {new Date(sale.createdAt).toLocaleString("en-US")}</p>
        <table>
          <tbody>
            {sale.items.map((i) => (
              <tr key={i.productId}>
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
        <button className="btn primary block" onClick={onClose}>{closeLabel}</button>
      </>
    </Modal>
  );
}
