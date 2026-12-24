import { useEffect, useState } from "react";
import { Problem } from "@/components/bits";
import { Button } from "@/components/ui/button";
import { Dialog, DialogContent, DialogDescription, DialogFooter, DialogTitle } from "@/components/ui/dialog";
import { Choice } from "@/components/tasks";
import { api, type APIError, type Service } from "@/lib/api";
import { t } from "@/lib/i18n";
import { useResource } from "@/lib/use-resource";
import { providerName } from "@/lib/words";

const kinds = () => [
  ["search", t("Search", "搜索"), t("What do you want to find?", "想找什么？")],
  ["read", t("Read a page", "读网页"), "https://"],
  ["answer", t("Answer", "回答"), t("Ask a question that takes some research", "提一个需要查资料的问题")],
];

export function Compose({ open, onOpenChange, onSubmitted }: { open: boolean; onOpenChange: (open: boolean) => void; onSubmitted: (id: string) => void }) {
  const [kind, setKind] = useState("search");
  const [text, setText] = useState("");
  const [provider, setProvider] = useState("");
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<APIError | null>(null);
  const services = useResource<{ items: Service[] }>(open ? "/services" : null);
  useEffect(() => setError(null), [kind, text, provider]);
  const usable = [...new Set((services.data?.items ?? []).filter((s) => s.operations.includes(kind) && !s.state).map((s) => s.provider))];
  const placeholder = kinds().find(([k]) => k === kind)![2];
  const submit = async () => {
    if (!text.trim() || busy) return;
    setBusy(true);
    try {
      const run = await api<{ run_id: string }>("/runs", {
        method: "POST",
        key: crypto.randomUUID(),
        body: { operation: kind, ...(kind === "read" ? { url: text.trim() } : { query: text.trim() }), ...(provider && kind !== "answer" ? { provider } : {}) },
      });
      setText("");
      onOpenChange(false);
      onSubmitted(run.run_id);
    } catch (e) {
      setError(e as APIError);
    } finally {
      setBusy(false);
    }
  };
  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="sm:max-w-xl">
        <DialogTitle>{t("New task", "新任务")}</DialogTitle>
        <DialogDescription className="sr-only">{t("Runs with your own limits", "使用你自己的限额")}</DialogDescription>
        <form onSubmit={(e) => (e.preventDefault(), void submit())} className="grid gap-3">
          <div role="group" aria-label={t("Kind", "类型")} className="flex w-fit rounded-md bg-panel p-0.5">
            {kinds().map(([value, name]) => (
              <button key={value} type="button" aria-pressed={kind === value} onClick={() => (setKind(value), setProvider(""))} className="h-7 rounded-[5px] px-3 text-sm text-ink-2 hover:text-ink aria-pressed:bg-raised aria-pressed:font-medium aria-pressed:text-ink aria-pressed:shadow-[0_1px_2px_rgb(20_23_31/0.14)]">{name}</button>
            ))}
          </div>
          <textarea
            autoFocus
            aria-label={t("Task", "任务")}
            value={text}
            rows={kind === "answer" ? 4 : 2}
            maxLength={16000}
            placeholder={placeholder}
            onChange={(e) => setText(e.target.value)}
            onKeyDown={(e) => {
              if (e.key === "Enter" && !e.shiftKey && !e.nativeEvent.isComposing) {
                e.preventDefault();
                void submit();
              }
            }}
            className="w-full resize-none rounded-md border border-line-strong bg-transparent px-3 py-2 text-lg leading-6 outline-none focus-visible:border-focus focus-visible:ring-2 focus-visible:ring-focus/30"
          />
          {error && <Problem error={error} />}
          <DialogFooter className="items-center sm:justify-between">
            {kind !== "answer" && usable.length > 1 ? <Choice label={t("Service", "服务")} value={provider} onChange={setProvider} options={usable.map((p) => [p, providerName(p)])} all={t("Usual service", "默认服务")} /> : <span className="text-sm text-ink-2">{kind === "answer" ? t("Searches, reads, and writes an answer with sources.", "会搜索、阅读，并写出带来源的答案。") : ""}</span>}
            <Button type="submit" disabled={busy || !text.trim()}>{busy ? t("Starting…", "正在开始…") : t("Start", "开始")}</Button>
          </DialogFooter>
        </form>
      </DialogContent>
    </Dialog>
  );
}
