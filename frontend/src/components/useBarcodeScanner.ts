import { useEffect, useRef } from "react";
import { ScanBuffer } from "../domain/barcode";

const isEditable = (el: EventTarget | null): boolean => {
  if (!(el instanceof HTMLElement)) return false;
  return el.isContentEditable || ["INPUT", "TEXTAREA", "SELECT"].includes(el.tagName);
};

/**
 * Listens for hardware-scanner input anywhere on the page, except while the
 * user is typing in a field (fields handle their own input; the POS has a
 * dedicated scan field). A scan's final Enter is cancelled so it cannot
 * "press" whichever button happens to have the focus.
 */
export function useBarcodeScanner(onScan: (code: string) => void) {
  const handler = useRef(onScan);
  handler.current = onScan;

  useEffect(() => {
    const buffer = new ScanBuffer();
    const onKey = (e: KeyboardEvent) => {
      if (e.ctrlKey || e.altKey || e.metaKey || isEditable(e.target)) return;
      const code = buffer.feed(e.key, performance.now());
      if (code) {
        e.preventDefault();
        handler.current(code);
      }
    };
    window.addEventListener("keydown", onKey);
    return () => window.removeEventListener("keydown", onKey);
  }, []);
}
