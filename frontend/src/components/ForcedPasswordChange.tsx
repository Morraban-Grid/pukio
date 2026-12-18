import { useState, type FormEvent } from "react";
import { api } from "../api/client";
import { useAuth } from "../auth/AuthContext";

/** Full-page form shown while the account must set its own password. Nothing else is reachable (the server enforces it too). */
export default function ForcedPasswordChange() {
  const { user, logout, refresh } = useAuth();
  const [current, setCurrent] = useState("");
  const [next, setNext] = useState("");
  const [confirm, setConfirm] = useState("");
  const [error, setError] = useState<string | null>(null);
  const [busy, setBusy] = useState(false);

  async function submit(e: FormEvent) {
    e.preventDefault();
    if (next !== confirm) return setError("The new passwords do not match.");
    if (next === current) return setError("The new password must be different from the current one.");
    setBusy(true);
    try {
      await api.changePassword(current, next);
      await refresh();
    } catch (err) {
      setError((err as Error).message);
    } finally {
      setBusy(false);
    }
  }

  return (
    <div className="login-screen">
      <form className="login-card" onSubmit={submit}>
        <div className="brand dark"><span className="logo">P</span> Pukio</div>
        <h1>Choose a new password</h1>
        <p className="muted">Hello {user?.displayName}. Before you continue, replace the temporary password you were given.</p>
        <label className="field">Current (temporary) password
          <input className="input" type="password" autoFocus autoComplete="current-password" required value={current} onChange={(e) => { setCurrent(e.target.value); setError(null); }} />
        </label>
        <label className="field">New password (min. 8 characters)
          <input className="input" type="password" autoComplete="new-password" required minLength={8} value={next} onChange={(e) => { setNext(e.target.value); setError(null); }} />
        </label>
        <label className="field">Repeat new password
          <input className="input" type="password" autoComplete="new-password" required value={confirm} onChange={(e) => { setConfirm(e.target.value); setError(null); }} />
        </label>
        {error && <p className="error" role="alert">{error}</p>}
        <button className="btn primary block" type="submit" disabled={busy}>{busy ? "Saving…" : "Save and continue"}</button>
        <button className="btn ghost block" type="button" onClick={logout}>Log out</button>
      </form>
    </div>
  );
}
