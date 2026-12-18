import { useCallback, useEffect, useRef, useState } from "react";

/**
 * Loads data with loading and error state, and exposes a reload function.
 * Only the latest request may update the state, so a slow response for an
 * old input (e.g. a previous date range) can never overwrite a newer one.
 */
export function useAsync<T>(fn: () => Promise<T>, deps: unknown[] = []) {
  const [data, setData] = useState<T | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [loading, setLoading] = useState(true);
  const latest = useRef(0);

  // eslint-disable-next-line react-hooks/exhaustive-deps
  const load = useCallback(() => {
    const id = ++latest.current;
    setLoading(true);
    fn()
      .then((d) => { if (id === latest.current) { setData(d); setError(null); } })
      .catch((e: Error) => { if (id === latest.current) setError(e.message); })
      .finally(() => { if (id === latest.current) setLoading(false); });
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, deps);

  useEffect(load, [load]);
  useEffect(() => () => { latest.current++; }, []); // ignore responses after unmount
  return { data, error, loading, reload: load };
}
