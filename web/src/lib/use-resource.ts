import { useCallback, useEffect, useRef, useState } from "react";
import { api, type APIError } from "@/lib/api";

/**
 * Loads an endpoint and keeps showing what it has while loading again, so a
 * refresh never empties the page. With an interval it keeps up to date, but only
 * while the page is visible.
 */
export function useResource<T>(endpoint: string | null, interval?: number) {
  const [state, setState] = useState<{ endpoint: string | null; data: T | null; error: APIError | null }>({ endpoint, data: null, error: null });
  const running = useRef<AbortController | null>(null);
  const load = useCallback(async () => {
    if (!endpoint) return;
    running.current?.abort();
    const controller = new AbortController();
    running.current = controller;
    try {
      const data = await api<T>(endpoint, { signal: controller.signal });
      if (!controller.signal.aborted) setState({ endpoint, data, error: null });
    } catch (error) {
      if (!controller.signal.aborted) setState((old) => ({ endpoint, data: old.endpoint === endpoint ? old.data : null, error: error as APIError }));
    }
  }, [endpoint]);
  useEffect(() => {
    void load();
    return () => running.current?.abort();
  }, [load]);
  useEffect(() => {
    const again = () => void load();
    addEventListener("soseek:changed", again);
    return () => removeEventListener("soseek:changed", again);
  }, [load]);
  useEffect(() => {
    if (!interval) return;
    const again = () => !document.hidden && void load();
    const timer = setInterval(again, interval);
    document.addEventListener("visibilitychange", again);
    return () => {
      clearInterval(timer);
      document.removeEventListener("visibilitychange", again);
    };
  }, [load, interval]);
  const current = state.endpoint === endpoint;
  return { data: state.data, fresh: current, error: current ? state.error : null, reload: load };
}

/** Tells every list on the page that something it may show has changed. */
export const announceChange = () => void dispatchEvent(new Event("soseek:changed"));

/** Keeps the last value while a dialog fades out, so its text does not vanish first. */
export function useLast<T>(value: T | null) {
  const [last, setLast] = useState(value);
  if (value !== null && value !== last) setLast(value);
  return value ?? last;
}
