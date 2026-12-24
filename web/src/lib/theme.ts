import { useSyncExternalStore } from "react";

export type Theme = "system" | "light" | "dark";
const key = "soseek.theme"; // public/theme.js reads it before the first paint
const listeners = new Set<() => void>();
const system = typeof matchMedia === "function" ? matchMedia("(prefers-color-scheme: dark)") : undefined;

const saved = (): Theme => {
  try {
    const value = localStorage.getItem(key);
    if (value === "light" || value === "dark") return value;
  } catch {}
  return "system";
};
let current: Theme = typeof localStorage === "undefined" ? "system" : saved();

export const isDark = () => (current === "system" ? !!system?.matches : current === "dark");
const apply = () => {
  document.documentElement.classList.toggle("dark", isDark());
  listeners.forEach((f) => f());
  dispatchEvent(new Event("soseek:repaint"));
};
system?.addEventListener("change", apply);

export function setTheme(next: Theme) {
  current = next;
  try {
    if (next === "system") localStorage.removeItem(key);
    else localStorage.setItem(key, next);
  } catch {}
  apply();
}
export const useTheme = () =>
  useSyncExternalStore(
    (f) => (listeners.add(f), () => listeners.delete(f)),
    () => current,
  );
