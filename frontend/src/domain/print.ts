import type { Sale, SaleItem } from "../api/types";

export type PaperSize = "58mm" | "80mm" | "a4";
export const paperSizes: { value: PaperSize; label: string }[] = [
  { value: "58mm", label: "58 mm thermal" },
  { value: "80mm", label: "80 mm thermal" },
  { value: "a4", label: "A4" },
];

export interface PrintPrefs {
  paper: PaperSize;
  autoPrint: boolean;
}
export const defaultPrintPrefs: PrintPrefs = { paper: "80mm", autoPrint: false };
const KEY = "pukio.print";

/** Per-device printing preferences; invalid or missing values fall back to the defaults. */
export function loadPrintPrefs(storage: Pick<Storage, "getItem"> | null = safeStorage()): PrintPrefs {
  try {
    const raw = JSON.parse(storage?.getItem(KEY) ?? "null") as Partial<PrintPrefs> | null;
    return {
      paper: paperSizes.some((p) => p.value === raw?.paper) ? (raw!.paper as PaperSize) : defaultPrintPrefs.paper,
      autoPrint: raw?.autoPrint === true,
    };
  } catch {
    return defaultPrintPrefs;
  }
}

export function savePrintPrefs(prefs: PrintPrefs, storage: Pick<Storage, "setItem"> | null = safeStorage()) {
  try {
    storage?.setItem(KEY, JSON.stringify(prefs));
  } catch {
    /* private mode: preferences are just not remembered */
  }
}

function safeStorage(): Storage | null {
  try {
    return localStorage;
  } catch {
    return null;
  }
}

export interface TaxLine {
  rateBp: number;
  base: number;
  tax: number;
}

/** Taxable base and tax per rate, ascending by rate. The tax column adds up to the sale's tax exactly. */
export function taxBreakdown(items: Pick<SaleItem, "taxRateBp" | "subtotal" | "tax">[]): TaxLine[] {
  const byRate = new Map<number, TaxLine>();
  for (const i of items) {
    const line = byRate.get(i.taxRateBp) ?? { rateBp: i.taxRateBp, base: 0, tax: 0 };
    line.base += i.subtotal;
    line.tax += i.tax;
    byRate.set(i.taxRateBp, line);
  }
  return [...byRate.values()].sort((a, b) => a.rateBp - b.rateBp);
}

/** Sample data to check the layout and the printer without making a sale. */
export function sampleSale(now = new Date()): Sale {
  const item = (id: number, name: string, unitPrice: number, quantity: number, taxRateBp: number, discount: number): SaleItem => {
    const subtotal = unitPrice * quantity - discount;
    return { id, productId: id, sku: `SAMPLE-${id}`, name, unitPrice, quantity, taxRateBp, discount, subtotal, tax: Math.round((subtotal * taxRateBp) / 10000) };
  };
  const items = [item(1, "Sample coffee", 320, 2, 1800, 64), item(2, "Sample organic honey 350 g with a long name", 1480, 1, 0, 0)];
  const subtotal = items.reduce((n, i) => n + i.subtotal, 0);
  const tax = items.reduce((n, i) => n + i.tax, 0);
  return {
    id: 0, number: "TEST-0001", items, subtotal, discount: 64, tax, total: subtotal + tax, payment: "cash",
    tendered: 2500, change: 2500 - (subtotal + tax), createdAt: now.toISOString(), status: "completed", cashierName: "Test", refunds: [],
  };
}
