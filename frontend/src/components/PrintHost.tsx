import { createContext, useCallback, useContext, useEffect, useMemo, useState, type ReactNode } from "react";
import { createPortal } from "react-dom";
import { api } from "../api/client";
import type { Refund, Sale, StoreSettings } from "../api/types";
import { loadPrintPrefs, type PaperSize } from "../domain/print";
import { PrintableReceipt, PrintableRefund } from "./PrintableReceipt";
import { useAsync } from "./useAsync";

export type PrintJob = { kind: "sale"; sale: Sale } | { kind: "refund"; sale: Sale; refund: Refund };

interface Printer {
  /** False until the store information has been loaded from the server. */
  ready: boolean;
  settings: StoreSettings;
  /** Reloads the store information after it was edited. */
  reloadSettings: () => void;
  print: (job: PrintJob, paper?: PaperSize) => void;
}

const defaults: StoreSettings = { name: "My Store", address: "", phone: "", taxId: "", footer: "" };
const Ctx = createContext<Printer | null>(null);

export const usePrinter = (): Printer => {
  const c = useContext(Ctx);
  if (!c) throw new Error("usePrinter must be used inside PrintHost");
  return c;
};

const PAGE_CSS: Record<PaperSize, string> = {
  "58mm": "@page { margin: 0 }",
  "80mm": "@page { margin: 0 }",
  a4: "@page { size: A4; margin: 12mm }",
};

/**
 * Owns the store information and the print area. The receipt to print is
 * rendered (as plain text, never HTML) into #print-root, which is hidden on
 * screen and is the only thing visible in the printed page.
 */
export default function PrintHost({ children }: { children: ReactNode }) {
  const { data, reload } = useAsync(() => api.getSettings());
  const settings = data ?? defaults;
  const [job, setJob] = useState<{ job: PrintJob; paper: PaperSize; n: number } | null>(null);

  const print = useCallback((j: PrintJob, paper: PaperSize = loadPrintPrefs().paper) => {
    setJob((prev) => ({ job: j, paper, n: (prev?.n ?? 0) + 1 }));
  }, []);

  // Print once the new job is in the DOM. The last job stays rendered (hidden on screen).
  useEffect(() => {
    if (job) window.print();
  }, [job?.n]); // eslint-disable-line react-hooks/exhaustive-deps

  const value = useMemo(() => ({ ready: data !== null, settings, reloadSettings: reload, print }), [data, settings, reload, print]);

  return (
    <Ctx.Provider value={value}>
      {children}
      {createPortal(
        <div id="print-root" data-paper={job?.paper ?? "80mm"}>
          <style>{PAGE_CSS[job?.paper ?? "80mm"]}</style>
          {job?.job.kind === "sale" && <PrintableReceipt sale={job.job.sale} settings={settings} />}
          {job?.job.kind === "refund" && <PrintableRefund sale={job.job.sale} refund={job.job.refund} settings={settings} />}
        </div>,
        document.body,
      )}
    </Ctx.Provider>
  );
}
