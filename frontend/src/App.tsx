import { useState } from "react";
import { NavLink, Navigate, Route, Routes } from "react-router-dom";
import type { Role } from "./api/types";
import { useAuth } from "./auth/AuthContext";
import ChangePassword from "./components/ChangePassword";
import ForcedPasswordChange from "./components/ForcedPasswordChange";
import PrintHost from "./components/PrintHost";
import Dashboard from "./pages/Dashboard";
import Login from "./pages/Login";
import Pos from "./pages/Pos";
import Products from "./pages/Products";
import SalesHistory from "./pages/SalesHistory";
import Settings from "./pages/Settings";
import Users from "./pages/Users";

interface NavItem {
  to: string;
  label: string;
  icon: string;
  roles: Role[];
}

const links: NavItem[] = [
  { to: "/", label: "Dashboard", icon: "▦", roles: ["admin"] },
  { to: "/pos", label: "Point of Sale", icon: "◉", roles: ["admin", "cashier"] },
  { to: "/products", label: "Products", icon: "▤", roles: ["admin", "cashier"] },
  { to: "/sales", label: "Sales", icon: "≡", roles: ["admin", "cashier"] },
  { to: "/users", label: "Users", icon: "☺", roles: ["admin"] },
  { to: "/settings", label: "Settings", icon: "⚙", roles: ["admin"] },
];

export default function App() {
  const { user, loading, logout } = useAuth();
  const [changingPassword, setChangingPassword] = useState(false);

  if (loading) return <p className="muted center-text">Loading…</p>;
  if (!user) return <Login />;
  if (user.mustChangePassword) return <ForcedPasswordChange />;

  const isAdmin = user.role === "admin";
  const home = isAdmin ? "/" : "/pos";

  return (
    <PrintHost>
    <div className="shell">
      <aside className="sidebar">
        <div className="brand"><span className="logo">P</span> Pukio</div>
        <nav>
          {links.filter((l) => l.roles.includes(user.role)).map((l) => (
            <NavLink key={l.to} to={l.to} end={l.to === "/"} className={({ isActive }) => (isActive ? "active" : "")}>
              <span className="icon">{l.icon}</span>
              {l.label}
            </NavLink>
          ))}
        </nav>
        <div className="user-box">
          <div className="user-name">{user.displayName}</div>
          <span className={`role-badge role-${user.role}`}>{user.role}</span>
          <div className="user-actions">
            <button onClick={() => setChangingPassword(true)}>Change password</button>
            <button onClick={logout}>Log out</button>
          </div>
        </div>
      </aside>
      <main className="content">
        <Routes>
          <Route path="/" element={isAdmin ? <Dashboard /> : <Navigate to={home} replace />} />
          <Route path="/pos" element={<Pos />} />
          <Route path="/products" element={<Products />} />
          <Route path="/sales" element={<SalesHistory />} />
          <Route path="/users" element={isAdmin ? <Users /> : <Navigate to={home} replace />} />
          <Route path="/settings" element={isAdmin ? <Settings /> : <Navigate to={home} replace />} />
          <Route path="*" element={<Navigate to={home} replace />} />
        </Routes>
      </main>
      {changingPassword && <ChangePassword onClose={() => setChangingPassword(false)} />}
    </div>
    </PrintHost>
  );
}
