import { useEffect, useState, type FormEvent } from "react";
import { api } from "../api/client";
import type { StoreSettings } from "../api/types";
import { usePrinter } from "../components/PrintHost";
import PrintOptions from "../components/PrintOptions";
import { sampleSale } from "../domain/print";

export default function Settings() {
  const { ready, settings, reloadSettings, print } = usePrinter();
  const [f, setF] = useState<StoreSettings>(settings);
  const [error, setError] = useState<string | null>(null);
  const [saved, setSaved] = useState(false);
  useEffect(() => setF(settings), [settings]);

  const set = (k: keyof StoreSettings) => (e: { target: { value: string } }) => { setF({ ...f, [k]: e.target.value }); setSaved(false); setError(null); };

  async function save(e: FormEvent) {
    e.preventDefault();
    setError(null);
    try {
      setF(await api.updateSettings(f));
      reloadSettings();
      setSaved(true);
    } catch (err) {
      setError((err as Error).message);
    }
  }

  if (!ready) return <p className="muted">Loading…</p>;
  return (
    <>
      <header className="page-head"><h1>Settings</h1></header>
      <div className="settings-grid">
        <form className="card" onSubmit={save}>
          <h2>Store information</h2>
          <p className="muted small">Printed at the top and bottom of every receipt.</p>
          <label className="field">Store name<input className="input" maxLength={60} value={f.name} onChange={set("name")} /></label>
          <label className="field">Address<textarea className="input" rows={3} maxLength={200} value={f.address} onChange={set("address")} /></label>
          <div className="grid2">
            <label className="field">Phone<input className="input" maxLength={30} value={f.phone} onChange={set("phone")} /></label>
            <label className="field">Tax ID<input className="input" maxLength={30} value={f.taxId} onChange={set("taxId")} /></label>
          </div>
          <label className="field">Footer message<input className="input" maxLength={120} value={f.footer} onChange={set("footer")} /></label>
          {error && <p className="error" role="alert">{error}</p>}
          {saved && <p className="ok" role="status">Saved</p>}
          <button className="btn primary" type="submit">Save</button>
        </form>
        <section className="card">
          <h2>Printing on this device</h2>
          <p className="muted small">Each workstation keeps its own paper size and auto-print choice.</p>
          <PrintOptions />
          <button className="btn" type="button" onClick={() => print({ kind: "sale", sale: sampleSale() })}>Print test receipt</button>
        </section>
      </div>
    </>
  );
}
