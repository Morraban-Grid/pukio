import { useState, type FormEvent } from "react";
import { api } from "../api/client";
import type { Sale } from "../api/types";
import { previewRefund, remainingUnits } from "../domain/refund";
import { formatMoney } from "../domain/money";
import Modal from "./Modal";

interface Props {
  sale: Sale;
  onClose: () => void;
  onRefunded: () => void;
}

export default function RefundDialog({ sale, onClose, onRefunded }: Props) {
  const remaining = remainingUnits(sale);
  const [qty, setQty] = useState<Record<number, number>>({});
  const [reason, setReason] = useState("");
  const [restock, setRestock] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [busy, setBusy] = useState(false);

  const preview = previewRefund(sale, qty);
  const selected = Object.values(qty).some((q) => q > 0);

  const setItem = (id: number, value: number) =>
    setQty((q) => ({ ...q, [id]: Math.max(0, Math.min(remaining[id] ?? 0, Number.isFinite(value) ? value : 0)) }));

  async function submit(e: FormEvent) {
    e.preventDefault();
    setBusy(true);
    setError(null);
    try {
      await api.refund(sale.id, {
        items: sale.items.filter((i) => (qty[i.id] ?? 0) > 0).map((i) => ({ saleItemId: i.id, quantity: qty[i.id] })),
        reason,
        restock,
      });
      onRefunded();
    } catch (err) {
      setError((err as Error).message);
    } finally {
      setBusy(false);
    }
  }

  return (
    <Modal onClose={onClose} className="wide">
      <form onSubmit={submit}>
        <h2>Refund {sale.number}</h2>
        <p className="muted">Money goes back through the original payment method ({sale.payment}).</p>
        <table className="refund-table">
          <tbody>
            {sale.items.map((i) => (
              <tr key={i.id}>
                <td>{i.name}<div className="muted small">{i.quantity} sold · {remaining[i.id]} refundable</div></td>
                <td className="num">
                  <div className="qty">
                    <button type="button" aria-label={`Decrease ${i.name}`} disabled={remaining[i.id] === 0} onClick={() => setItem(i.id, (qty[i.id] ?? 0) - 1)}>−</button>
                    <input
                      className="qty-input" type="number" min={0} max={remaining[i.id]} aria-label={`Quantity to refund of ${i.name}`}
                      disabled={remaining[i.id] === 0} value={qty[i.id] ?? 0} onChange={(e) => setItem(i.id, Number(e.target.value))}
                    />
                    <button type="button" aria-label={`Increase ${i.name}`} disabled={remaining[i.id] === 0} onClick={() => setItem(i.id, (qty[i.id] ?? 0) + 1)}>+</button>
                  </div>
                </td>
              </tr>
            ))}
          </tbody>
        </table>
        <label className="field">Reason (required)
          <input className="input" required maxLength={200} value={reason} onChange={(e) => setReason(e.target.value)} placeholder="e.g. Product arrived damaged" />
        </label>
        <label className="check">
          <input type="checkbox" checked={restock} onChange={(e) => setRestock(e.target.checked)} /> Return the units to stock
        </label>
        <dl className="totals">
          <div><dt>Subtotal</dt><dd>{formatMoney(preview.subtotal)}</dd></div>
          <div><dt>Tax</dt><dd>{formatMoney(preview.tax)}</dd></div>
          <div className="grand"><dt>Refund total</dt><dd>{formatMoney(preview.total)}</dd></div>
        </dl>
        {error && <p className="error" role="alert">{error}</p>}
        <div className="modal-actions">
          <button type="button" className="btn ghost" onClick={onClose}>Cancel</button>
          <button type="submit" className="btn danger-solid" disabled={!selected || !reason.trim() || busy}>
            {busy ? "Refunding…" : `Refund ${formatMoney(preview.total)}`}
          </button>
        </div>
      </form>
    </Modal>
  );
}
