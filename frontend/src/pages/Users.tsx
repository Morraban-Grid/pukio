import { useState, type FormEvent } from "react";
import { api } from "../api/client";
import type { Role, User } from "../api/types";
import { useAuth } from "../auth/AuthContext";
import Modal from "../components/Modal";
import { useAsync } from "../components/useAsync";

export default function Users() {
  const { user: me } = useAuth();
  const { data, error, reload } = useAsync(() => api.listUsers());
  const [editing, setEditing] = useState<User | "new" | null>(null);

  return (
    <>
      <header className="page-head">
        <h1>Users</h1>
        <button className="btn primary" onClick={() => setEditing("new")}>+ New user</button>
      </header>
      {error && <p className="error" role="alert">{error}</p>}
      <div className="card flush">
        <table className="data">
          <thead>
            <tr><th>Username</th><th>Name</th><th>Role</th><th>Status</th><th /></tr>
          </thead>
          <tbody>
            {(data ?? []).map((u) => (
              <tr key={u.id}>
                <td className="mono">{u.username}{u.id === me?.id && <span className="muted small"> (you)</span>}</td>
                <td>{u.displayName}</td>
                <td><span className={`role-badge role-${u.role}`}>{u.role}</span></td>
                <td><span className={`chip ${u.active ? "status-completed" : "status-refunded"}`}>{u.active ? "active" : "inactive"}</span>{u.mustChangePassword && <span className="chip warn pending-pw"> must change password</span>}</td>
                <td className="actions"><button className="btn small" onClick={() => setEditing(u)}>Edit</button></td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
      {editing && (
        <UserForm
          user={editing === "new" ? null : editing}
          isSelf={editing !== "new" && editing.id === me?.id}
          onClose={() => setEditing(null)}
          onSaved={() => { setEditing(null); reload(); }}
        />
      )}
    </>
  );
}

function UserForm({ user, isSelf, onClose, onSaved }: { user: User | null; isSelf: boolean; onClose: () => void; onSaved: () => void }) {
  const [username, setUsername] = useState(user?.username ?? "");
  const [displayName, setDisplayName] = useState(user?.displayName ?? "");
  const [role, setRole] = useState<Role>(user?.role ?? "cashier");
  const [active, setActive] = useState(user?.active ?? true);
  const [password, setPassword] = useState("");
  const [mustChange, setMustChange] = useState(true);
  const [error, setError] = useState<string | null>(null);

  async function submit(e: FormEvent) {
    e.preventDefault();
    try {
      if (user) {
        await api.updateUser(user.id, { displayName, role, active, ...(password ? { newPassword: password } : {}) });
      } else {
        await api.createUser({ username, displayName, password, role, mustChangePassword: mustChange });
      }
      onSaved();
    } catch (err) {
      setError((err as Error).message);
    }
  }

  return (
    <Modal onClose={onClose}>
      <form onSubmit={submit}>
        <h2>{user ? `Edit ${user.username}` : "New user"}</h2>
        {!user && (
          <label className="field">Username
            <input className="input" required value={username} onChange={(e) => setUsername(e.target.value)} placeholder="e.g. maria.lopez" />
          </label>
        )}
        <label className="field">Display name
          <input className="input" required value={displayName} onChange={(e) => setDisplayName(e.target.value)} />
        </label>
        <label className="field">Role
          <select className="input" value={role} disabled={isSelf} onChange={(e) => setRole(e.target.value as Role)}>
            <option value="cashier">Cashier</option>
            <option value="admin">Admin</option>
          </select>
        </label>
        {user && (
          <label className="check">
            <input type="checkbox" checked={active} disabled={isSelf} onChange={(e) => setActive(e.target.checked)} /> Active
          </label>
        )}
        <label className="field">{user ? "Reset password (leave empty to keep it)" : "Password (min. 8 characters)"}
          <input className="input" type="password" autoComplete="new-password" required={!user} minLength={8} value={password} onChange={(e) => setPassword(e.target.value)} />
        </label>
        {!user && (
          <label className="check">
            <input type="checkbox" checked={mustChange} onChange={(e) => setMustChange(e.target.checked)} /> Require a password change at first sign-in
          </label>
        )}
        {user && password && <p className="muted small">The user will have to choose a new password at the next sign-in.</p>}
        {isSelf && <p className="muted small">You cannot change your own role or deactivate yourself.</p>}
        {error && <p className="error" role="alert">{error}</p>}
        <div className="modal-actions">
          <button type="button" className="btn ghost" onClick={onClose}>Cancel</button>
          <button type="submit" className="btn primary">Save</button>
        </div>
      </form>
    </Modal>
  );
}
