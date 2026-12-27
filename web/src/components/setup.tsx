import { useEffect, useRef, useState } from "react";
import { ArrowUpRight, ChevronDown } from "lucide-react";
import { Button, Fold, Note, Problem, TextButton } from "@/components/bits";
import { Confirm } from "@/components/confirm";
import { Dot, Spot } from "@/components/drops";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { api, APIError, type Service, type SetupService } from "@/lib/api";
import { water, type Drop } from "@/lib/drops";
import { locale, t } from "@/lib/i18n";
import { announceChange, useLast, useResource } from "@/lib/use-resource";
import { cn } from "@/lib/utils";
import { kindName, kindOf, providerInk, providerName } from "@/lib/words";

const docs = "https://github.com/jstar0/soseek/blob/main/docs/";
const guide = () => `${docs}${t("KEYS.md", "KEYS.zh-CN.md")}`;
const searches = (s: SetupService) => s.operations.includes("search");

/** Choose the services that searches go to. Only on the user's own computer; a server is configured by its owner. */
export function SetupPage({ part, notify }: { part?: string; notify: (text: string) => void }) {
  const { data, error, reload } = useResource<{ items: SetupService[]; checked: string }>("/setup", 5_000);
  const live = useResource<{ items: Service[] }>("/services", 5_000);
  const [open, setOpen] = useState(part ?? "");
  const [pointed, setPointed] = useState<string | null>(null);
  const items = data?.items ?? [];
  const used = items.filter((s) => s.state !== "off");
  const drops: Drop[] = used.map((s, i) => ({ id: s.name, label: providerName(s.name), weight: s.state === "key" ? 1 : 0.5, ink: providerInk(s.name), with: used.slice(i + 1).map((_, n) => i + 1 + n) }));
  const refused = (s: SetupService) => s.state !== "off" && !!live.data?.items.some((l) => l.provider === s.name && l.state !== "");
  const own = used.some((s) => s.state === "key" && searches(s));
  const keyless = used.filter((s) => s.state === "keyless");
  const stuck = !own && keyless.some(searches) && keyless.filter(searches).every(refused);
  const [stop, setStop] = useState<APIError | null>(null);
  const changed = async (text: string) => {
    await reload();
    announceChange();
    setOpen("");
    notify(text);
  };
  return (
    <div className="pair">
      <div className="words">
        <div className="lead">
          <h1 className="title">{t("Search services", "搜索服务")}</h1>
          <Note className="mt-4 max-w-[30em] text-lg">
            {!data
              ? "\u00a0"
              : !used.some(searches)
                ? t("Choose a search provider. You can use Exa, Tavily, or Firecrawl without a key.", "选一家搜索服务。Exa、Tavily 和 Firecrawl 都可以免 key 使用。")
                : stuck
                  ? t("Keyless search is temporarily unavailable on this network. Try again later or get a free API key.", "当前网络暂时无法免 key 搜索。可以稍后再试，或领取一个免费的 API key。")
                  : own && keyless.length
                    ? t("soseek tries your own keys first. If a request fails, it can still try enabled keyless providers.", "优先用你自己的 key。请求失败时，仍会尝试已开启的免 key 服务。")
                    : own
                      ? t("soseek uses your own keys. You can choose one provider or search several at once.", "搜索时用你自己的 key。你可以指定一家，也可以同时搜几家。")
                      : t("You can search without an account. The free allowances below are available when you sign up with each provider.", "不用注册也能搜。下面是各家注册后提供的免费额度。")}
          </Note>
          {own && keyless.length > 0 && (
            <TextButton
              className="mt-3 font-medium"
              onClick={async () => {
                setStop(null);
                try {
                  await api("/setup/keyless", { method: "DELETE" });
                  await changed(t("Keyless access turned off.", "已关闭免 key 搜索。"));
                } catch (e) {
                  setStop(e as APIError);
                }
              }}
            >
              {t("Turn off keyless access", "关闭免 key 搜索")}
            </TextButton>
          )}
          {stop && <Problem error={stop} className="mt-3" />}
        </div>
        {error && <Problem error={error} retry={reload} className="rest mt-8" />}
        {data && (
          <div className="rest mt-10 max-[860px]:mt-2">
            {(own || stuck || !used.some(searches)) && <Note className="mb-3 text-sm">{t("Free allowances when you sign up with each provider", "各家注册后提供的免费额度")}</Note>}
            <ul>
              {items.map((s) => (
                <li key={s.name} onPointerEnter={(e) => e.pointerType === "mouse" && setPointed(s.name)} onPointerLeave={() => setPointed(null)}>
                  <button type="button" aria-expanded={open === s.name} aria-controls={`setup-${s.name}`} onClick={() => setOpen(open === s.name ? "" : s.name)} className="group grid w-full grid-cols-[30px_minmax(0,1fr)_auto] items-center gap-x-4 py-3 text-left">
                    <Dot ink={providerInk(s.name)} size={26} off={s.state === "off"} />
                    <span className="min-w-0">
                      <span className="text-xl font-medium tracking-[-0.015em]">{s.title}</span>
                      <span className="ml-3 text-sm text-ink-3 min-[521px]:whitespace-nowrap max-[520px]:ml-0 max-[520px]:block">{t(s.free_en, s.free_zh)}</span>
                    </span>
                    <span className="flex items-center gap-x-4 text-sm max-[520px]:flex-col-reverse max-[520px]:items-end max-[520px]:gap-y-1">
                      <span className={refused(s) ? "text-bad" : s.state === "off" ? "text-ink-3" : "text-ink-2"}>{refused(s) ? t("Unavailable", "暂不可用") : s.state === "key" ? t("Key added", "已添加 key") : s.state === "keyless" ? t("Keyless", "免 key") : t("Off", "未启用")}</span>
                      <span className="flex items-center gap-1 font-medium text-ink-2 transition-colors group-hover:text-ink">
                        {t("Settings", "设置")}
                        <ChevronDown aria-hidden className={cn("size-[18px] transition-transform duration-300", open === s.name && "rotate-180")} />
                      </span>
                    </span>
                  </button>
                  <div id={`setup-${s.name}`}>
                    <Fold open={open === s.name}>
                      <Entry service={s} checked={data.checked} refused={refused(s)} open={open === s.name} changed={changed} />
                    </Fold>
                  </div>
                </li>
              ))}
            </ul>
            <Note className="mt-10 text-sm">
              {t("soseek stores your API keys on this computer and sends each key only to its provider.", "API key 保存在这台电脑上，只发给对应的服务。")}{" "}
              <a className="quiet-link whitespace-nowrap" href={guide()} target="_blank" rel="noreferrer noopener">{t("How to get an API key", "怎么领取 API key")}</a>{" "}
              <a className="quiet-link ml-2 whitespace-nowrap" href={`${docs}PROVIDERS.md`} target="_blank" rel="noreferrer noopener">{t("Other providers and models", "接入其他服务和模型")}</a>
            </Note>
          </div>
        )}
      </div>
      <aside className="side">
        <Spot drops={drops.length || !data ? drops : water} seed="setup" pointed={pointed && used.some((s) => s.name === pointed) ? [pointed] : null} onPoint={setPointed} onPick={(id) => items.some((s) => s.name === id) && setOpen(id)} className="size-full" />
      </aside>
    </div>
  );
}

const cardName = (card: string) =>
  ({ no: t("No card required", "无需绑卡"), yes: t("Credit card required", "需要绑定信用卡"), maybe: t("Card verification may be required", "可能需要绑卡验证") })[card] ?? "";

const day = (date: string) => new Date(date + "T00:00:00Z").toLocaleDateString(locale(), { year: "numeric", month: "long", day: "numeric", timeZone: "UTC" });

function Entry({ service: s, checked, refused, open, changed }: { service: SetupService; checked: string; refused: boolean; open: boolean; changed: (text: string) => Promise<void> }) {
  const [key, setKey] = useState("");
  const [busy, setBusy] = useState("");
  const [error, setError] = useState<APIError | null>(null);
  const [removing, setRemoving] = useState<"keyless" | "off" | "">("");
  const last = useLast(removing || null);
  const field = useRef<HTMLInputElement>(null);
  useEffect(() => {
    if (!open) return;
    const timer = setTimeout(() => field.current?.focus({ preventScroll: true }), 60);
    return () => clearTimeout(timer);
  }, [open]);
  const work = async (what: string, job: () => Promise<string>) => {
    setBusy(what);
    setError(null);
    try {
      const said = await job();
      setKey("");
      await changed(said);
    } catch (e) {
      setError(e as APIError);
    } finally {
      setBusy("");
    }
  };
  const path = `/setup/${encodeURIComponent(s.name)}`;
  const save = () =>
    work("save", async () => {
      try {
        const { used_up } = await api<{ used_up: boolean }>(path, { method: "PUT", body: { key: key.trim() } });
        return used_up
          ? t(`${s.title} key saved. The test request failed. You may be out of credits or have reached a rate limit.`, `已保存 ${s.title} 的 key。这次检查没有通过，可能是额度不足或请求太频繁。`)
          : t(`${s.title} API key saved.`, `已保存 ${s.title} 的 API key。`);
      } catch (e) {
        const code = e instanceof APIError ? e.code : "";
        if (code === "key_refused") throw new APIError(400, t(`${s.title} rejected this key. Check that you copied the entire key, or try another one.`, `${s.title} 拒绝了这个 key。请确认复制完整，或换一个 key。`), code);
        if (code === "upstream_unavailable") throw new APIError(400, t(`Couldn't verify this key with ${s.title}. It hasn't been saved. Try again later.`, `暂时无法向 ${s.title} 验证这个 key。尚未保存，请稍后重试。`), code);
        throw e;
      }
    });
  const turn = async (to: "keyless" | "off") => {
    await (to === "off" ? api(path, { method: "DELETE" }) : api(`${path}/keyless`, { method: "POST", body: {} }));
    return to === "off" ? t(`${s.title} disabled.`, `已停用 ${s.title}。`) : t(`Keyless access enabled for ${s.title}.`, `已启用 ${s.title} 的免 key 搜索。`);
  };
  const choose = (to: "keyless" | "off") => (s.state === "key" ? setRemoving(to) : void work(to, () => turn(to)));
  const kinds = [...new Set(s.operations.filter((o) => o !== "answer").map((o) => kindName(kindOf(o))))].join(t(" and ", "、"));
  return (
    <div className="space-y-5 pt-1 pr-1 pb-9 pl-[46px] max-[860px]:pl-0">
      <p className="text-ink-2">
        {[kinds, cardName(s.card)].filter(Boolean).join(t(" · ", " · "))}
        <span className="block text-sm text-ink-3">{t(`Allowances and card requirements checked on ${day(checked)}.`, `额度和绑卡要求查自官网，${day(checked)}。`)}</span>
      </p>
      {refused && s.state === "keyless" && <p className="text-bad">{t("This provider is temporarily unavailable without a key. Try again later or add your own key.", "这家服务暂时无法免 key 使用。可以稍后再试，或添加自己的 key。")}</p>}
      <p className="flex flex-wrap gap-x-6 gap-y-3 font-medium">
        <a className="quiet-link inline-flex items-center gap-1" href={s.key_url} target="_blank" rel="noreferrer noopener">{t("Get an API key", "领取 API key")}<ArrowUpRight aria-hidden className="size-4" /></a>
        <a className="quiet-link text-ink-2" href={`${guide()}#${s.title.toLowerCase().replaceAll(" ", "-")}`} target="_blank" rel="noreferrer noopener">{t("How to get a key", "领取步骤")}</a>
        {s.buy_url && <a className="quiet-link inline-flex items-center gap-1 text-ink-2" href={s.buy_url} target="_blank" rel="noreferrer noopener">{t("Pricing", "查看价格")}<ArrowUpRight aria-hidden className="size-4" /></a>}
      </p>
      <form onSubmit={(e) => (e.preventDefault(), key.trim() && void save())} className="space-y-2">
        <Label htmlFor={`setup-key-${s.name}`}>{s.state === "key" ? t("New API key", "新的 API key") : "API key"}</Label>
        <div className="flex max-w-md items-center gap-3">
          {/* Not a password field: password managers would offer to save it and take the Enter key. */}
          <Input ref={field} id={`setup-key-${s.name}`} type="text" autoComplete="off" data-1p-ignore data-lpignore="true" data-bwignore spellCheck={false} placeholder={t("Paste it here", "粘贴到这里")} className="[-webkit-text-security:disc] placeholder:[-webkit-text-security:none]" value={key} onChange={(e) => (setKey(e.target.value), setError(null))} />
          <Button type="submit" disabled={!!busy || !key.trim()}>{busy === "save" ? t("Checking…", "检查中…") : t("Save", "保存")}</Button>
        </div>
        <Note className="text-sm">{searches(s) ? t("Saving runs one test search. It counts toward your usage.", "保存时会搜一次，计入这家服务的用量。") : t("Saving reads one page and uses a small number of tokens.", "保存时会读一次网页，消耗少量 token。")}</Note>
      </form>
      {error && <Problem error={error} />}
      {(s.state !== "off" || s.needs_no_key) && (
        <div className="flex flex-wrap gap-x-6 gap-y-3 font-medium text-ink-2">
          {s.needs_no_key && s.state !== "keyless" && <TextButton disabled={!!busy} onClick={() => choose("keyless")}>{s.state === "key" ? t("Delete saved key and use keyless access", "删除已保存的 key，改用免 key 搜索") : t("Enable without a key", "免 key 启用")}</TextButton>}
          {s.state !== "off" && <TextButton disabled={!!busy} className="hover:text-bad" onClick={() => choose("off")}>{s.state === "key" ? t("Disable and delete saved key", "停用并删除已保存的 key") : t("Disable", "停用")}</TextButton>}
        </div>
      )}
      <Confirm open={removing !== ""} close={() => setRemoving("")} destructive title={last === "off" ? t(`Disable ${s.title} and delete the saved key?`, `停用 ${s.title} 并删除已保存的 key？`) : t(`Delete the saved ${s.title} key?`, `删除已保存的 ${s.title} key？`)} action={last === "off" ? t("Disable and delete", "停用并删除") : t("Delete key and continue without it", "删除并改用免 key 搜索")} run={async () => { if (removing) await changed(await turn(removing)); }}>
        {last === "off"
          ? t(`This removes the key from this computer. It doesn't affect the key in your ${s.title} account.`, `只删除这台电脑上保存的 key，${s.title} 账户里的 key 不受影响。`)
          : t(`This removes the key from this computer. Your key remains valid in your ${s.title} account. Future searches with ${s.title} will run without a key.`, `只删除这台电脑上保存的 key，${s.title} 账户里的 key 不受影响。以后使用 ${s.title} 搜索时将不再提供 key。`)}
      </Confirm>
    </div>
  );
}
