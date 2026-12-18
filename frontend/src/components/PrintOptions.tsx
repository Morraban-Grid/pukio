import { useState } from "react";
import { loadPrintPrefs, paperSizes, savePrintPrefs, type PaperSize } from "../domain/print";

/** Paper size and auto-print, stored per device (each workstation has its own printer). */
export default function PrintOptions() {
  const [prefs, setPrefs] = useState(loadPrintPrefs());
  const update = (next: typeof prefs) => { setPrefs(next); savePrintPrefs(next); };
  return (
    <div className="print-options">
      <label>
        Paper
        <select className="input" value={prefs.paper} onChange={(e) => update({ ...prefs, paper: e.target.value as PaperSize })}>
          {paperSizes.map((p) => <option key={p.value} value={p.value}>{p.label}</option>)}
        </select>
      </label>
      <label className="check">
        <input type="checkbox" checked={prefs.autoPrint} onChange={(e) => update({ ...prefs, autoPrint: e.target.checked })} />
        Print automatically after each sale
      </label>
    </div>
  );
}
