import { locale, t } from "./i18n.ts";

/** Micro-USD as text. Missing is not zero, and small charges keep their digits. */
export function money(value?: number) {
  if (value === undefined || value === null || Number.isNaN(value)) return "—";
  if (value > 0 && value < 50) return "$0.00"; // a free service counts as one millionth
  const usd = value / 1_000_000;
  if (usd !== 0 && usd < 0.1) return "$" + usd.toFixed(4).replace(/0{1,2}$/, "");
  return "$" + usd.toFixed(2);
}
export function duration(ms?: number) {
  if (ms === undefined || Number.isNaN(ms)) return "—";
  if (ms < 1000) return `${Math.max(0, Math.round(ms))} ms`;
  if (ms < 60_000) return `${(ms / 1000).toFixed(ms < 10_000 ? 1 : 0)} s`;
  return `${Math.floor(ms / 60_000)} min ${Math.round((ms % 60_000) / 1000)} s`;
}
export function clock(value?: string) {
  if (!value) return "—";
  return new Date(value).toLocaleTimeString(locale(), { hour: "2-digit", minute: "2-digit" });
}
export function moment(value?: string) {
  if (!value) return "—";
  return new Date(value).toLocaleString(locale(), { month: "short", day: "numeric", hour: "2-digit", minute: "2-digit", second: "2-digit" });
}
export function ago(value?: string) {
  if (!value) return t("never", "从未");
  const seconds = Math.max(0, (Date.now() - new Date(value).getTime()) / 1000);
  const f = new Intl.RelativeTimeFormat(locale(), { numeric: "auto", style: "short" });
  if (seconds < 60) return t("just now", "刚刚");
  if (seconds < 3600) return f.format(-Math.floor(seconds / 60), "minute");
  if (seconds < 86400) return f.format(-Math.floor(seconds / 3600), "hour");
  return f.format(-Math.floor(seconds / 86400), "day");
}
export function dayName(value: string) {
  const day = new Date(value);
  const start = (d: Date) => new Date(d.getFullYear(), d.getMonth(), d.getDate()).getTime();
  const distance = Math.round((start(new Date()) - start(day)) / 86_400_000);
  if (distance === 0) return t("Today", "今天");
  if (distance === 1) return t("Yesterday", "昨天");
  return day.toLocaleDateString(locale(), { weekday: "short", month: "short", day: "numeric" });
}
export const count = (n: number) => n.toLocaleString(locale());
