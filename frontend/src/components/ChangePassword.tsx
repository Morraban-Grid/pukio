import { useState, type FormEvent } from "react";
import { api } from "../api/client";
import Modal from "./Modal";

export default function ChangePassword({ onClose }: { onClose: () => void }) {
  const [current, setCurrent] = useState("");
  const [next, setNext] = useState("");
  const [confirm, setConfirm] = useState("");
  const [error, setError] = useState<string | null>(null);
  const [done, setDone] = useState(false);

  async function submit(e: FormEvent) {
    e.preventDefault();
    if (next !== confirm) return setError("The new passwords do not match.");
    try {
      await api.changePassword(current, next);
      setDone(true);
      setError(null);
    } catch (err) {
      setError((err as Error).message);
    }
  }

  return (
    <Modal onClose={onClose}>
      <form onSubmit={submit}>
        <h2>Change password</h2>
        {done ? (
          <>
            <p>Your password was updated. Your other sessions were signed out.</p>
            <button type="button" className="btn primary block" onClick={onClose}>Close</button>
          </>
        ) : (
          <>
            <label className="field">Current password
              <input className="input" type="password" autoComplete="current-password" required value={current} onChange={(e) => setCurrent(e.target.value)} />
            </label>
            <label className="field">New password (min. 8 characters)
              <input className="input" type="password" autoComplete="new-password" required minLength={8} value={next} onChange={(e) => setNext(e.target.value)} />
            </label>
            <label className="field">Repeat new password
              <input className="input" type="password" autoComplete="new-password" required value={confirm} onChange={(e) => setConfirm(e.target.value)} />
            </label>
            {error && <p className="error" role="alert">{error}</p>}
            <div className="modal-actions">
              <button type="button" className="btn ghost" onClick={onClose}>Cancel</button>
              <button type="submit" className="btn primary">Update password</button>
            </div>
          </>
        )}
      </form>
    </Modal>
  );
}
