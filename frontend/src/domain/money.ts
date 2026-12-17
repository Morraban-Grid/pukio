/** Formats cents as currency, e.g. 123456 -> "$1,234.56". */
export function formatMoney(cents: number): string {
  return new Intl.NumberFormat("en-US", { style: "currency", currency: "USD" }).format(cents / 100);
}

export function formatRate(bp: number): string {
  return `${(bp / 100).toFixed(bp % 100 === 0 ? 0 : 2)}%`;
}

/** Parses "12.5" into 1250 cents; returns NaN for invalid input. */
export function parseMoney(text: string): number {
  const n = Number(text.replace(",", "."));
  return Number.isFinite(n) ? Math.round(n * 100) : NaN;
}

/** Percentage of an amount, rounded half up, matching the backend. */
export function percent(cents: number, bp: number): number {
  return Math.floor((cents * bp + 5000) / 10000);
}
