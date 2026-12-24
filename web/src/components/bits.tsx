import { useEffect, useState, type ReactNode } from "react";
import { Ban, Check, CircleAlert, CircleX, Clock, Copy, LoaderCircle, RotateCw } from "lucide-react";
import { Button } from "@/components/ui/button";
import type { APIError, Status } from "@/lib/api";
import { t } from "@/lib/i18n";
import { cn } from "@/lib/utils";
import { statusName } from "@/lib/words";

const look = {
  queued: [Clock, "text-ink-3"],
  running: [LoaderCircle, "text-focus animate-spin"],
  succeeded: [Check, "text-ink-3"],
  partial: [CircleAlert, "text-warn"],
  failed: [CircleX, "text-bad"],
  cancelled: [Ban, "text-ink-3"],
} as const;

/** Success stays quiet; only what needs a look has a strong color. */
export function StatusMark({ status, label = false }: { status: Status; label?: boolean }) {
  const [Icon, color] = look[status] ?? look.queued;
  return (
    <span className="inline-flex items-center gap-1.5 whitespace-nowrap">
      <Icon aria-hidden className={cn("size-4 shrink-0", color)} strokeWidth={2} />
      <span className={label ? cn("text-sm", status !== "succeeded" && color.replace(" animate-spin", "")) : "sr-only"}>{statusName(status)}</span>
    </span>
  );
}

export function Problem({ error, retry, className }: { error: APIError; retry?: () => void; className?: string }) {
  return (
    <div role="alert" className={cn("flex flex-wrap items-center gap-x-4 gap-y-2 rounded-lg bg-panel px-4 py-3 text-sm", className)}>
      <CircleX aria-hidden className="size-4 shrink-0 text-bad" />
      <span className="min-w-0 flex-1 basis-60">
        {error.message}
        {error.code === "unreachable" && <> {t("On your own computer it stops after 10 idle minutes; run", "在自己电脑上，它空闲 10 分钟会自动停止；请运行")} <Code>soseek open</Code>{t(".", "。")}</>}
      </span>
      {retry && (
        <Button size="sm" variant="outline" onClick={retry}>
          <RotateCw />
          {t("Try again", "重试")}
        </Button>
      )}
    </div>
  );
}

export function Empty({ title, children }: { title: string; children?: ReactNode }) {
  return (
    <div className="mx-auto max-w-md px-6 py-20 text-center">
      <p className="text-lg font-semibold">{title}</p>
      {children && <div className="mt-2 text-ink-2">{children}</div>}
    </div>
  );
}

export const Code = ({ children }: { children: ReactNode }) => <code className="rounded-sm bg-panel px-1.5 py-0.5 font-mono text-[0.92em] whitespace-nowrap">{children}</code>;

/** Browsers offer the clipboard only on https and localhost; elsewhere the old way still works. */
async function copy(text: string) {
  try {
    await navigator.clipboard.writeText(text);
    return true;
  } catch {
    const field = Object.assign(document.createElement("textarea"), { value: text });
    field.style.cssText = "position:fixed;opacity:0";
    (document.activeElement?.closest("[role=dialog]") ?? document.body).append(field); // a dialog keeps focus inside
    const back = document.activeElement as HTMLElement | null;
    field.select();
    const done = document.execCommand("copy");
    field.remove();
    back?.focus();
    return done;
  }
}

export function CopyButton({ text, label, className, ...props }: { text: string; label?: string } & React.ComponentProps<typeof Button>) {
  const [done, setDone] = useState(false);
  useEffect(() => {
    if (!done) return;
    const timer = setTimeout(() => setDone(false), 1600);
    return () => clearTimeout(timer);
  }, [done]);
  const name = done ? t("Copied", "已复制") : (label || t("Copy", "复制"));
  return (
    <Button size="sm" variant="ghost" className={className} aria-label={name} onClick={() => void copy(text).then(setDone)} {...props}>
      {done ? <Check /> : <Copy />}
      {label !== "" && name}
    </Button>
  );
}

/** Lines that hold the place of a list while it loads for the first time. */
export function Loading({ rows = 8, className }: { rows?: number; className?: string }) {
  return (
    <div aria-busy className={cn("divide-y divide-line", className)}>
      <span className="sr-only">{t("Loading", "加载中")}</span>
      {Array.from({ length: rows }, (_, i) => (
        <div key={i} className="flex h-14 items-center gap-4 px-4 sm:px-6">
          <span className="h-3 animate-pulse rounded-sm bg-panel" style={{ width: `${26 + ((i * 17) % 30)}%` }} />
          <span className="ml-auto h-3 w-20 animate-pulse rounded-sm bg-panel" />
        </div>
      ))}
    </div>
  );
}

export function PageHeader({ title, children }: { title: string; children?: ReactNode }) {
  return (
    <header className="flex min-h-16 flex-wrap items-center gap-x-6 gap-y-3 px-4 pt-5 pb-3 sm:px-6">
      <h1 className="text-xl font-semibold tracking-[-0.015em]">{title}</h1>
      {children}
    </header>
  );
}

/** Spending against a limit. The number says it; the bar shows how close it is. */
export function Limit({ used, limit, className }: { used: number; limit?: number; className?: string }) {
  if (!limit) return null;
  const share = Math.min(1, used / limit);
  return (
    <span aria-hidden className={cn("inline-block h-1.5 w-20 overflow-hidden rounded-full bg-line align-middle", className)}>
      <span className={cn("block h-full rounded-full", share >= 0.9 ? "bg-bad" : share >= 0.7 ? "bg-warn" : "bg-ink-2")} style={{ width: `${Math.max(share * 100, used > 0 ? 3 : 0)}%` }} />
    </span>
  );
}
