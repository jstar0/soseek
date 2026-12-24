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
  const seconds = Math.max(0, ms) / 1000;
  if (seconds < 60) {
    const text = seconds < 0.1 ? "0.1" : seconds.toFixed(seconds < 10 ? 1 : 0);
    return seconds < 0.1 ? t("under 0.1 s", "不到 0.1 秒") : t(`${text} s`, `${text} 秒`);
  }
  const minutes = Math.floor(seconds / 60), rest = Math.round(seconds % 60);
  return t(`${minutes} min ${rest} s`, `${minutes} 分 ${rest} 秒`);
}
export function clock(value?: string) {
  if (!value) return "—";
  return new Date(value).toLocaleTimeString(locale(), { hour: "2-digit", minute: "2-digit" });
}
/** "Today 14:05", or the date for older things. */
export const moment = (value: string) => `${dayName(value)} ${clock(value)}`;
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
