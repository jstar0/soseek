import { useState } from "react";
import { EllipsisVertical, KeyRound, Play, Power, RotateCcw } from "lucide-react";
import { Code, Empty, Loading, PageHeader, Problem } from "@/components/bits";
import { Confirm } from "@/components/confirm";
import { kindColor } from "@/components/trace";
import { Button } from "@/components/ui/button";
import { Dialog, DialogContent, DialogDescription, DialogFooter, DialogTitle } from "@/components/ui/dialog";
import { DropdownMenu, DropdownMenuContent, DropdownMenuItem, DropdownMenuSeparator, DropdownMenuTrigger } from "@/components/ui/dropdown-menu";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { api, type APIError, type Service } from "@/lib/api";
import { ago, count, duration, money } from "@/lib/format";
import { t } from "@/lib/i18n";
import { go } from "@/lib/router";
import { useLast, useResource } from "@/lib/use-resource";
import { cn } from "@/lib/utils";
import { kindName, kindOf, problemName, providerName, type Kind } from "@/lib/words";

function stateOf(s: Service): { text: string; tone: "good" | "warn" | "bad" | "off"; help?: string } {
  if (s.credential?.disabled || s.state === "disabled") return { text: t("Off", "已停用"), tone: "off" };
  switch (s.state) {
    case "no_key":
    case "referenced credential is unavailable or disabled":
      return { text: t("Needs a key", "缺少密钥"), tone: "bad" };
    case "credential_quarantined":
      return { text: t("Key rejected", "密钥被拒"), tone: "bad", help: t("Replace the key to use it again.", "更换密钥后才能继续使用。") };
    case "quota_cooling_down":
      return { text: t("Resting", "暂停中"), tone: "warn", help: t("It was rate limited and will be used again shortly.", "刚被限流，稍后会自动恢复。") };
    case "":
      return { text: t("Ready", "可用"), tone: "good" };
  }
  return { text: s.state.replaceAll("_", " "), tone: "warn" };
}

export function ServicesPage({ notify }: { notify: (text: string) => void }) {
  const { data, error, reload } = useResource<{ items: Service[]; search_order: string[] }>("/services", 10_000);
  const [replacing, setReplacing] = useState<Service | null>(null);
  const [asking, setAsking] = useState<{ service: Service; what: "off" | "reset" } | null>(null);
  const asked = useLast(asking);
  const [failed, setFailed] = useState<APIError | null>(null);
  const order = (s: Service) => {
    const at = data?.search_order.indexOf(s.provider) ?? -1;
    return s.operations.includes("planner") ? 100 : at < 0 ? 50 : at;
  };
  const items = [...(data?.items ?? [])].sort((a, b) => order(a) - order(b));
  const others = (s: Service) => (s.credential?.channels ?? []).filter((c) => c !== s.id);
  const test = async (s: Service) => {
    setFailed(null);
    const model = s.operations.includes("planner") && !s.operations.includes("search");
    const reads = !model && !s.operations.includes("search");
    try {
      const run = await api<{ run_id: string }>("/runs", {
        method: "POST",
        key: crypto.randomUUID(),
        body: model ? { operation: "answer", query: "What is the current stable version of Go?", fresh: true } : reads ? { operation: "read", url: "https://example.com", provider: s.provider, channel: s.id, fresh: true } : { operation: "search", query: "current stable Go version", provider: s.provider, channel: s.id, fresh: true },
      });
      go("tasks", run.run_id);
    } catch (e) {
      setFailed(e as APIError);
    }
  };
  return (
    <div className="h-full overflow-y-auto">
      <PageHeader title={t("Services", "服务")} />
      {(error || failed) && <Problem error={(failed ?? error)!} retry={failed ? undefined : reload} className="mx-4 mb-4 sm:mx-6" />}
      {!data ? !error && <Loading rows={5} /> : !items.length ? (
        <Empty title={t("No service is set up", "还没有设置服务")}>{t("Add one in the terminal:", "在终端里添加：")} <Code>soseek local add exa</Code></Empty>
      ) : (
        <ul className="divide-y divide-line border-y border-line">
          {items.map((s) => {
            const state = stateOf(s);
            const kinds = [...new Set(s.operations.map(kindOf))] as Kind[];
            const st = s.statistics;
            return (
              <li key={s.id} className="relative flex flex-wrap items-start gap-x-6 gap-y-2 px-4 py-4 max-sm:pr-14 sm:gap-y-3 sm:px-6">
                <div className="min-w-0 basis-56 max-sm:basis-full">
                  <p className="font-semibold">
                    {providerName(s.provider)}
                    {s.id !== s.provider && <span className="ml-2 font-normal text-ink-3">{s.id}</span>}
                  </p>
                  <p className="mt-0.5 truncate text-sm text-ink-2">{s.model || s.host}</p>
                </div>
                <div className="basis-40 text-sm">
                  <p className={cn("flex items-center gap-1.5 font-medium", state.tone === "bad" && "text-bad", state.tone === "warn" && "text-warn", state.tone === "off" && "text-ink-3")}>
                    <span aria-hidden className={cn("size-2 rounded-full", { good: "bg-good", warn: "bg-warn", bad: "bg-bad", off: "border border-ink-3" }[state.tone])} />
                    {state.text}
                  </p>
                  <p className="mt-0.5 text-ink-2">
                    {state.help ?? (s.role === "leading" ? t("Leads research", "主研究模型") : s.role === "fallback" ? t("Takes over on failure", "备用研究模型") : data.search_order[0] === s.provider ? t("Searched first", "默认搜索") : "")}
                  </p>
                </div>
                <div className="flex basis-44 flex-wrap gap-x-3 gap-y-1 text-sm text-ink-2">
                  {kinds.map((k) => (
                    <span key={k} className="flex items-center gap-1.5"><span aria-hidden className={cn("size-2 rounded-[2px]", kindColor[k])} />{kindName(k)}</span>
                  ))}
                </div>
                <div className="flex-1 basis-56 text-sm">
                  {st.calls ? (
                    <>
                      <p>{t(`${count(st.calls)} calls in 24 h`, `24 小时内 ${count(st.calls)} 次调用`)}<span className="text-ink-2">{t(", usually ", "，通常 ")}{duration(st.median_ms)}{st.micros > 0 && <>{t(", ", "，")}{money(st.micros)}</>}</span></p>
                      {st.failed > 0 ? <p className="mt-0.5 text-warn">{t(`${st.failed} failed`, `${st.failed} 次失败`)}{st.last_error && `${t(", last: ", "，最近：")}${problemName(st.last_error)}`}</p> : <p className="mt-0.5 text-ink-2">{t("No failures", "没有失败")}</p>}
                    </>
                  ) : (
                    <p className="text-ink-2">{t("Not used in the last 24 h", "24 小时内没有使用")}{st.last_used_at && ` · ${ago(st.last_used_at)}`}</p>
                  )}
                </div>
                <DropdownMenu>
                  <DropdownMenuTrigger asChild><Button variant="ghost" size="icon-sm" className="max-sm:absolute max-sm:top-3 max-sm:right-2" aria-label={t(`Actions for ${s.id}`, `${s.id} 的操作`)}><EllipsisVertical /></Button></DropdownMenuTrigger>
                  <DropdownMenuContent align="end" className="min-w-52">
                    <DropdownMenuItem disabled={state.tone === "off" || s.state === "no_key"} onSelect={() => void test(s)}><Play />{t("Try it (paid call)", "试一下（会计费）")}</DropdownMenuItem>
                    {s.credential && (
                      <>
                        <DropdownMenuItem onSelect={() => setReplacing(s)}><KeyRound />{s.credential.configured ? t("Replace key…", "更换密钥…") : t("Enter key…", "填写密钥…")}</DropdownMenuItem>
                        <DropdownMenuSeparator />
                        {(s.credential.overridden || s.credential.disabled) && <DropdownMenuItem onSelect={() => setAsking({ service: s, what: "reset" })}><RotateCcw />{t("Use the original key…", "恢复原来的密钥…")}</DropdownMenuItem>}
                        {!s.credential.disabled && <DropdownMenuItem variant="destructive" onSelect={() => setAsking({ service: s, what: "off" })}><Power />{t("Turn off…", "停用…")}</DropdownMenuItem>}
                      </>
                    )}
                  </DropdownMenuContent>
                </DropdownMenu>
              </li>
            );
          })}
        </ul>
      )}
      {items.length > 0 && <p className="max-w-[68ch] px-4 py-5 text-sm text-ink-2 sm:px-6">{t("Add or remove services in the terminal with", "在终端用")} <Code>soseek local add</Code> {t("on your computer, or in the configuration of a server.", "添加或移除服务；服务器则修改配置文件。")}</p>}
      <ReplaceKey service={replacing} others={replacing ? others(replacing) : []} close={() => setReplacing(null)} done={() => (setReplacing(null), void reload(), notify(t("Key saved. The next call uses it.", "密钥已保存，下次调用即生效。")))} />
      <Confirm
        open={!!asking}
        close={() => setAsking(null)}
        title={asked?.what === "off" ? t(`Turn off ${asked.service.id}?`, `停用 ${asked.service.id}？`) : t(`Use the original key for ${asked?.service.id}?`, `${asked?.service.id} 恢复原来的密钥？`)}
        action={asked?.what === "off" ? t("Turn off", "停用") : t("Use original key", "恢复")}
        destructive={asked?.what === "off"}
        run={async () => {
          const id = encodeURIComponent(asking!.service.credential!.id);
          if (asking!.what === "off") await api(`/credentials/${id}/disable`, { method: "POST", body: {} });
          else await api(`/credentials/${id}`, { method: "DELETE" });
          await reload();
          notify(asking!.what === "off" ? t("Turned off", "已停用") : t("Original key restored", "已恢复原来的密钥"));
        }}
      >
        {asked?.what === "off" ? t("Its key will not be used until you turn it on again. The key stays valid at the service itself.", "重新启用前不再使用它的密钥。密钥在服务商那边仍然有效。") : t("The key entered here is deleted, and the one from the configuration is used again.", "会删除在这里填写的密钥，重新使用配置里的那个。")}
        {asked && others(asked.service).length > 0 && <> {t(`This also affects ${others(asked.service).join(", ")}, which share the key.`, `共用密钥的 ${others(asked.service).join("、")} 也会受影响。`)}</>}
      </Confirm>
    </div>
  );
}

function ReplaceKey({ service: current, others, close, done }: { service: Service | null; others: string[]; close: () => void; done: () => void }) {
  const service = useLast(current);
  const [key, setKey] = useState("");
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<APIError | null>(null);
  const leave = () => (setKey(""), setError(null), close());
  return (
    <Dialog open={!!current} onOpenChange={(open) => !open && !busy && leave()}>
      <DialogContent className="sm:max-w-md">
        <DialogTitle>{t(`Key for ${service ? providerName(service.provider) : ""}`, `${service ? providerName(service.provider) : ""} 的密钥`)}</DialogTitle>
        <DialogDescription>{t("It is stored on the server and never shown again.", "密钥保存在服务端，之后不会再显示。")}{others.length > 0 && ` ${t(`Also used by ${others.join(", ")}.`, `${others.join("、")} 也使用它。`)}`}</DialogDescription>
        <form
          className="grid gap-4"
          onSubmit={async (e) => {
            e.preventDefault();
            setBusy(true);
            setError(null);
            try {
              await api(`/credentials/${encodeURIComponent(service!.credential!.id)}`, { method: "PUT", body: { key: key.trim() } });
              setKey("");
              done();
            } catch (e) {
              setError(e as APIError);
            } finally {
              setBusy(false);
            }
          }}
        >
          <div className="grid gap-2"><Label htmlFor="new-key">{t("New key", "新密钥")}</Label>
            {/* Not a password field: password managers would offer to save it and take the Enter key. */}
            <Input id="new-key" type="text" autoFocus autoComplete="off" data-1p-ignore data-lpignore="true" data-bwignore spellCheck={false} className="[-webkit-text-security:disc]" value={key} onChange={(e) => setKey(e.target.value)} /></div>
          {error && <Problem error={error} />}
          <DialogFooter><Button type="button" variant="outline" disabled={busy} onClick={leave}>{t("Cancel", "取消")}</Button><Button type="submit" disabled={busy || !key.trim()}>{t("Save key", "保存密钥")}</Button></DialogFooter>
        </form>
      </DialogContent>
    </Dialog>
  );
}
