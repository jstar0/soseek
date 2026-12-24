import { useSyncExternalStore } from "react";

export type Language = "en" | "zh";
const key = "soseek.language";
const listeners = new Set<() => void>();

function initial(): Language {
  try {
    const saved = localStorage.getItem(key);
    if (saved === "en" || saved === "zh") return saved;
  } catch {}
  return typeof navigator !== "undefined" && navigator.language.toLowerCase().startsWith("zh") ? "zh" : "en";
}
let current: Language = initial();

export function setLanguage(next: Language) {
  current = next;
  try {
    localStorage.setItem(key, next);
  } catch {}
  document.documentElement.lang = next === "zh" ? "zh-CN" : "en";
  listeners.forEach((f) => f());
}
export const language = () => current;
export function useLanguage() {
  return useSyncExternalStore(
    (f) => (listeners.add(f), () => listeners.delete(f)),
    () => current,
  );
}

/** Picks the text for the current language: t("Tasks", "任务"). */
export const t = (en: string, zh: string) => (current === "zh" ? zh : en);
export const locale = () => (current === "zh" ? "zh-CN" : "en");
