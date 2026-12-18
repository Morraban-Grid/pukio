/** Barcode rules, mirrored from the backend (domain/barcode.go). The server stays the source of truth. */

export const normalizeBarcode = (s: string): string => s.trim().toUpperCase();

const GTIN_LENGTHS = [8, 12, 13, 14];
const isDigits = (s: string) => /^\d+$/.test(s);

/** Check digit for a numeric body: digits weighted 3,1,3,1... from the right. */
export function gtinCheckDigit(body: string): number {
  let sum = 0;
  for (let i = 0; i < body.length; i++) {
    const d = Number(body[body.length - 1 - i]);
    sum += i % 2 === 0 ? d * 3 : d;
  }
  return (10 - (sum % 10)) % 10;
}

export function isValidGtin(code: string): boolean {
  if (!isDigits(code) || !GTIN_LENGTHS.includes(code.length)) return false;
  return gtinCheckDigit(code.slice(0, -1)) === Number(code[code.length - 1]);
}

/** Returns an error message, or null when the (normalized, non-empty) barcode is acceptable. */
export function validateBarcode(raw: string): string | null {
  const code = normalizeBarcode(raw);
  if (code === "") return null; // the barcode is optional
  if (!/^[A-Z0-9-]{4,32}$/.test(code)) return "Barcode must have 4-32 characters: letters, digits or hyphen.";
  if (isDigits(code) && GTIN_LENGTHS.includes(code.length) && !isValidGtin(code)) return "Invalid barcode check digit.";
  return null;
}

/** A valid in-store EAN-13: prefix 200 (reserved by GS1 for internal use), 9-digit serial, check digit. */
export function internalEan13(serial: number): string {
  const body = "200" + String(Math.abs(Math.trunc(serial)) % 1_000_000_000).padStart(9, "0");
  return body + gtinCheckDigit(body);
}

// ---------------------------------------------------------------- scan detection

export interface ScanOptions {
  /** Shortest sequence that counts as a scan. */
  minLength: number;
  /** Largest pause between two characters of a scan, in ms. */
  maxGapMs: number;
  /** A longer pause starts a new sequence. */
  resetGapMs: number;
}

export const defaultScanOptions: ScanOptions = { minLength: 4, maxGapMs: 50, resetGapMs: 100 };

/**
 * Tells a hardware scanner (keyboard emulation: characters typed very fast and
 * ended with Enter) from a person typing. Feed it every key press with its
 * timestamp; it returns the scanned code when the sequence ends with Enter.
 */
export class ScanBuffer {
  private chars = "";
  private last = 0;
  private tooSlow = false;

  constructor(private readonly opts: ScanOptions = defaultScanOptions) {}

  feed(key: string, now: number): string | null {
    if (key === "Enter") {
      const ok = this.chars.length >= this.opts.minLength && !this.tooSlow && now - this.last <= this.opts.maxGapMs;
      const code = this.chars;
      this.reset();
      return ok ? code : null;
    }
    if (key.length !== 1) return null; // Shift, arrows, F-keys... never break a scan
    if (this.chars !== "" && now - this.last > this.opts.resetGapMs) this.reset();
    if (this.chars !== "" && now - this.last > this.opts.maxGapMs) this.tooSlow = true;
    this.chars += key;
    this.last = now;
    return null;
  }

  reset() {
    this.chars = "";
    this.tooSlow = false;
  }
}
