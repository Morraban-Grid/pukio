/** Extracts the file name from a Content-Disposition header, or returns the fallback. */
export function filenameFromDisposition(header: string | null, fallback: string): string {
  const match = header && /filename\*?=(?:UTF-8'')?"?([^";]+)"?/i.exec(header);
  if (!match) return fallback;
  try {
    const name = decodeURIComponent(match[1]).replace(/[\\/]/g, "_"); // never let the server pick a path
    return name || fallback;
  } catch {
    return fallback;
  }
}
