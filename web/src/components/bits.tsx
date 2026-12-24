import { useEffect, useState, type ReactNode } from "react";
import { Check, ChevronDown } from "lucide-react";
import { Button } from "@/components/ui/button";
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select";
import type { APIError } from "@/lib/api";
import { t } from "@/lib/i18n";
import { cn } from "@/lib/utils";

export function Problem({ error, retry, className }: { error: APIError; retry?: () => void; className?: string }) {
  return (
    <p role="alert" className={cn("appear text-base text-bad", className)}>
      {error.message}
      {error.code === "unreachable" && <>{t(" On your own computer it stops after 10 idle minutes. Run", "在自己电脑上，它空闲 10 分钟会自动停止，请运行")} <Code>soseek open</Code>{t(".", "。")}</>}
      {retry && <> <TextButton onClick={retry} className="text-ink underline underline-offset-4">{t("Try again", "重试")}</TextButton></>}
    </p>
  );
}

export const Code = ({ children }: { children: ReactNode }) => <code className="rounded-[7px] whitespace-nowrap bg-panel px-1.5 py-0.5 font-mono text-[0.88em] text-ink">{children}</code>;

/** Browsers offer the clipboard only on https and localhost; elsewhere the old way still works. */
async function copy(text: string) {
  try {
    await navigator.clipboard.writeText(text);
    return true;
  } catch {
    const field = Object.assign(document.createElement("textarea"), { value: text });
    field.style.cssText = "position:fixed;opacity:0";
    const back = document.activeElement as HTMLElement | null;
    (back?.closest("[role=dialog]") ?? document.body).append(field); // a dialog keeps focus inside
    field.select();
    const done = document.execCommand("copy");
    field.remove();
    back?.focus();
    return done;
  }
}

/** An action that is only a word. The area to press is larger than the word. */
export const TextButton = ({ className, ...props }: React.ComponentProps<"button">) => (
  <button type="button" className={cn("relative rounded-sm transition-colors after:absolute after:-inset-x-2 after:-inset-y-2.5 hover:text-ink disabled:opacity-50", className)} {...props} />
);

export function CopyButton({ text, label, className }: { text: string; label?: string; className?: string }) {
  const [done, setDone] = useState(false);
  useEffect(() => {
    if (!done) return;
    const timer = setTimeout(() => setDone(false), 1600);
    return () => clearTimeout(timer);
  }, [done]);
  const name = label ?? t("Copy", "复制");
  return (
    <TextButton className={cn("inline-grid", className)} onClick={() => void copy(text).then(setDone)}>
      {/* Both words keep their place, so nothing beside them moves. */}
      <span className={cn("col-start-1 row-start-1 text-left", done && "invisible")}>{name}</span>
      <span aria-live="polite" className={cn("col-start-1 row-start-1 inline-flex items-center gap-1 text-ink", !done && "invisible")}>{done && <><Check aria-hidden className="size-4" />{t("Copied", "已复制")}</>}</span>
    </TextButton>
  );
}

/** One choice of a few. */
export function Choices<T extends string | number>({ label, value, onChange, options, className }: { label: string; value: T; onChange: (value: T) => void; options: (readonly [T, string])[]; className?: string }) {
  return (
    <div role="group" aria-label={label} className={cn("flex flex-wrap items-center gap-1", className)}>
      {options.map(([v, name]) => (
        <button key={v} type="button" aria-pressed={v === value} onClick={() => onChange(v)} className="h-10 rounded-full px-4 font-medium text-ink-2 transition-colors hover:text-ink aria-pressed:bg-panel aria-pressed:text-ink">
          {name}
        </button>
      ))}
    </div>
  );
}

/** One choice of many, as a word with a small arrow. */
export function Pick({ label, value, onChange, options, all }: { label: string; value: string; onChange: (value: string) => void; options: string[][]; all: string }) {
  return (
    <Select value={value || "all"} onValueChange={(v) => onChange(v === "all" ? "" : v)}>
      <SelectTrigger aria-label={label} className={cn("h-10 gap-1.5 rounded-full border-0 bg-transparent px-4 text-base font-medium text-ink-2 shadow-none hover:text-ink", value && "bg-panel text-ink")}>
        <SelectValue />
      </SelectTrigger>
      <SelectContent>
        <SelectItem value="all">{all}</SelectItem>
        {options.map(([v, name]) => (
          <SelectItem key={v} value={v}>{name}</SelectItem>
        ))}
      </SelectContent>
    </Select>
  );
}

/** More of something, opened in place. */
export function More({ title, children, className }: { title: ReactNode; children: ReactNode; className?: string }) {
  const [open, setOpen] = useState(false);
  return (
    <div className={className}>
      <button type="button" aria-expanded={open} onClick={() => setOpen(!open)} className="flex items-center gap-1.5 py-2 font-medium text-ink-2 transition-colors hover:text-ink">
        {title}
        <ChevronDown aria-hidden className={cn("size-4 transition-transform duration-300", open && "rotate-180")} />
      </button>
      <Fold open={open}>{children}</Fold>
    </div>
  );
}
export function Fold({ open, children }: { open: boolean; children: ReactNode }) {
  // Built when first opened, and kept, so that closing shows what was there.
  const [built, setBuilt] = useState(open);
  if (open && !built) setBuilt(true);
  return <div className="fold" data-open={open}><div>{built && children}</div></div>;
}

export const Note = ({ children, className }: { children: ReactNode; className?: string }) => <p className={cn("text-ink-2", className)}>{children}</p>;
export { Button };
