import { NavLink, Route, Routes } from "react-router-dom";
import Dashboard from "./pages/Dashboard";
import Pos from "./pages/Pos";
import Products from "./pages/Products";
import SalesHistory from "./pages/SalesHistory";

const links = [
  { to: "/", label: "Dashboard", icon: "▦" },
  { to: "/pos", label: "Point of Sale", icon: "◉" },
  { to: "/products", label: "Products", icon: "▤" },
  { to: "/sales", label: "Sales", icon: "≡" },
];

export default function App() {
  return (
    <div className="shell">
      <aside className="sidebar">
        <div className="brand"><span className="logo">P</span> Pukio</div>
        <nav>
          {links.map((l) => (
            <NavLink key={l.to} to={l.to} end={l.to === "/"} className={({ isActive }) => (isActive ? "active" : "")}>
              <span className="icon">{l.icon}</span>
              {l.label}
            </NavLink>
          ))}
        </nav>
        <div className="sidebar-foot">Open-source POS</div>
      </aside>
      <main className="content">
        <Routes>
          <Route path="/" element={<Dashboard />} />
          <Route path="/pos" element={<Pos />} />
          <Route path="/products" element={<Products />} />
          <Route path="/sales" element={<SalesHistory />} />
        </Routes>
      </main>
    </div>
  );
}
