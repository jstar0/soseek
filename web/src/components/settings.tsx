import { useEffect, useRef, useState, type ReactNode } from "react";
import { ChevronDown } from "lucide-react";
import { Button, Choices, Code, CopyButton, Fold, Note, Problem, TextButton } from "@/components/bits";
import { Confirm } from "@/components/confirm";
import { Dot } from "@/components/drops";
import { Checkbox } from "@/components/ui/checkbox";
import { Dialog, DialogContent, DialogDescription, DialogFooter, DialogTitle } from "@/components/ui/dialog";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { api, type APIError, type Audit, type Overview, type Page, type Person, type Principal, type Service } from "@/lib/api";
import { ago, clock, count, dayName, duration, money } from "@/lib/format";
import { setLanguage, t, useLanguage } from "@/lib/i18n";
import { remember } from "@/lib/opening";
import { go, link } from "@/lib/router";
import { setTheme, useTheme } from "@/lib/theme";
import { useLast, useResource } from "@/lib/use-resource";
import { cn } from "@/lib/utils";
import { kindName, kindOf, problemName, providerInk, providerName } from "@/lib/words";

type Notify = (text: string) => void;

export function SettingsPage({ me, part, notify, signOut }: { me: Principal; part?: string; notify: Notify; signOut: () => void }) {
  const overview = useResource<Overview>("/overview", 30_000);
  const services = useResource<{ items: Service[]; search_order: string[] }>("/services", 10_000);
  const people = useResource<{ items: Person[] }>("/principals", 30_000);
  const theme = useTheme();
  const language = useLanguage();
  const ready = !!services.data && !!people.data;
  useEffect(() => {
    if (part && ready) document.getElementById(part)?.scrollIntoView({ block: "start" });
  }, [part, ready]);
  const error = services.error ?? people.error;
  return (
    <div className="px-[var(--pad)] pt-32 pb-28 max-[860px]:pt-28">
      <h1 className="title">{t("Settings", "设置")}</h1>
      {error && <Problem error={error} retry={() => (void services.reload(), void people.reload())} className="mt-8" />}
      <div className="mt-14 grid gap-x-[clamp(40px,8vw,140px)] gap-y-16 min-[861px]:grid-cols-2 max-[860px]:mt-9 max-[860px]:gap-y-12">
        <Services data={services.data} setup={!!overview.data?.setup} reload={services.reload} notify={notify} />
        <People data={people.data?.items} services={services.data?.items ?? []} me={me} limit={overview.data?.limits?.daily_micros || undefined} reload={people.reload} notify={notify} />
        <Section title={t("This browser", "这个浏览器")}>
          <div className="space-y-2 pt-1">
            <Choices label={t("Appearance", "外观")} value={theme} onChange={setTheme} className="-ml-4" options={[["system", t("Like the system", "跟随系统")], ["light", t("Light", "浅色")], ["dark", t("Dark", "深色")]]} />
            <Choices label={t("Language", "语言")} value={language} onChange={setLanguage} className="-ml-4" options={[["zh", "中文"], ["en", "English"]]} />
          </div>
          <p className="mt-5 flex flex-wrap gap-x-6 gap-y-2 text-ink-2">
            <TextButton onClick={() => void api("/session", { method: "DELETE" }).then(signOut, (e: APIError) => notify(e.message))}>{t("Sign out", "退出登录")}</TextButton>
            {overview.data?.version && <span>soseek {overview.data.version}</span>}
            <a className="quiet-link" href="https://github.com/jstar0/soseek" target="_blank" rel="noreferrer noopener">{t("Source code, AGPL 3.0", "源码（AGPL 3.0）")}</a>
          </p>
        </Section>
        <Changes people={people.data?.items ?? []} services={services.data?.items ?? []} />
      </div>
    </div>
  );
}

function Section({ id, title, more, children }: { id?: string; title: string; more?: ReactNode; children: ReactNode }) {
  return (
    <section id={id} className="min-w-0 scroll-mt-28">
      <div className="mb-2 flex flex-wrap items-baseline justify-between gap-x-6 gap-y-1">
        <h2 className="font-medium text-ink-2">{title}</h2>
        {more}
      </div>
      {children}
    </section>
  );
}

/** One thing that can be opened to see and change more. */
function Item({ mark, name, note, state, bad, usual, open, onOpen, children }: { mark: ReactNode; name: string; note?: string; state: string; bad?: boolean; usual?: boolean; open: boolean; onOpen: () => void; children: ReactNode }) {
  return (
    <li>
      <button type="button" aria-expanded={open} onClick={onOpen} className={"group grid w-full grid-cols-[30px_minmax(0,1fr)_auto_18px] items-center gap-x-4 py-2.5 text-left"}>
        {mark}
        <span className="truncate text-xl font-medium tracking-[-0.015em]">{name}{note && <span className="ml-2.5 text-sm font-normal tracking-normal text-ink-3">{note}</span>}</span>
        {/* What is as it should be is only said to those who cannot see that nothing is marked. */}
        <span className={cn("text-sm tabular-nums", bad ? "text-bad" : "text-ink-2", usual && "opacity-0")}>{state}</span>
        {state && <ChevronDown aria-hidden className={cn("size-[18px] text-ink-3 transition-transform duration-300 group-hover:text-ink", open && "rotate-180")} />}
      </button>
      <Fold open={open}><div className="space-y-4 pt-1 pr-1 pb-7 pl-[46px] max-[860px]:pl-0">{children}</div></Fold>
    </li>
  );
}

const Plus = () => <span aria-hidden className="text-center text-2xl leading-none font-light">+</span>;

function stateOf(s: Service): { text: string; bad?: boolean; off?: boolean; help?: string } {
  if (s.credential?.disabled || s.state === "disabled") return { text: t("Off", "已停用"), off: true };
  switch (s.state) {
    case "no_key":
    case "referenced credential is unavailable or disabled":
      return { text: t("Needs a key", "还没有密钥"), off: true };
    case "credential_quarantined":
      return { text: t("Key rejected", "密钥被拒"), bad: true, help: t("Enter another key to use it again.", "换一个密钥才能继续用。") };
    case "quota_cooling_down":
      return { text: t("Resting", "暂停中"), help: t("It asked for a pause and is used again shortly.", "对方要求暂停，稍后会自动恢复。") };
    case "":
      return neverWorked(s) ? { text: t("Recent requests failed", "近期请求均失败"), bad: true } : { text: t("Ready", "正常") };
  }
  return { text: s.state.replaceAll("_", " "), bad: true };
}

/** A service that is set up, but has not worked once in the last 24 hours. */
const neverWorked = (s: Service) => !s.state && !s.credential?.disabled && s.statistics.calls > 0 && s.statistics.failed === s.statistics.calls;

function Services({ data, setup, reload, notify }: { data: { items: Service[]; search_order: string[] } | null; setup: boolean; reload: () => Promise<void>; notify: Notify }) {
  const [open, setOpen] = useState("");
  const [asking, setAsking] = useState<{ service: Service; what: "off" | "reset" } | null>(null);
  const asked = useLast(asking);
  const order = (s: Service) => {
    const at = data?.search_order.indexOf(s.provider) ?? -1;
    return s.operations.includes("planner") ? 100 : at < 0 ? 50 : at;
  };
  const items = [...(data?.items ?? [])].sort((a, b) => order(a) - order(b));
  const roleOf = (s: Service) => (s.role === "leading" ? t("writes the answers", "写答案") : s.role === "fallback" ? t("spare", "备用") : data!.search_order[0] === s.provider && s.operations.includes("search") ? t("tried first", "优先尝试") : "");
  /** Two accounts at one service are told apart by their own names. */
  const twin = (s: Service) => items.some((o) => o.id !== s.id && o.provider === s.provider && roleOf(o) === roleOf(s));
  const others = (s: Service) => (s.credential?.channels ?? []).filter((c) => c !== s.id);
  const nameOf = (s: Service) => providerName(s.provider) + (twin(s) ? ` (${s.id})` : "");
  return (
    <Section id="services" title={t("Services", "服务")} more={setup && <a className="quiet-link font-medium" href={link("setup")}>{t("Manage providers and API keys", "管理搜索服务和 API key")}</a>}>
      {data && !items.length && (setup ? <Note className="py-2"><a className="quiet-link" href={link("setup")}>{t("Choose search services", "选择搜索服务")}</a></Note> : <Note className="py-2">{t("None yet. Add one in the terminal:", "还没有。在终端里添加：")} <Code>soseek local add exa</Code></Note>)}
      <ul>
        {items.map((s) => {
          const state = stateOf(s), st = s.statistics;
          return (
            <Item key={s.id} mark={<Dot ink={providerInk(s.provider)} size={26} off={state.off} />} name={providerName(s.provider)} note={[roleOf(s), twin(s) && s.id].filter(Boolean).join(" · ")} state={state.text} bad={state.bad} usual={!s.state && !state.off && !state.bad} open={open === s.id} onOpen={() => setOpen(open === s.id ? "" : s.id)}>
              <div className="text-ink-2">
                <p className="break-words">{[...new Set(s.operations.map((o) => kindName(kindOf(o))))].join(t(", ", "、"))} · {s.model || s.host}</p>
                <p>{st.calls ? t(`${count(st.calls)} calls in 24 hours${st.median_ms > 0 ? `, usually ${duration(st.median_ms)}` : ""}${st.micros > 0 ? `, ${money(st.micros)}` : ""}`, `24 小时内用了 ${count(st.calls)} 次${st.median_ms > 0 ? `，通常 ${duration(st.median_ms)}` : ""}${st.micros > 0 ? `，${money(st.micros)}` : ""}`) : t("Not used in the last 24 hours", "24 小时内没有用过")}{t(".", "。")}</p>
                {st.failed > 0 && <p>{t(neverWorked(s) ? "None of them worked" : `${st.failed} of them failed`, neverWorked(s) ? "都没成功" : `其中 ${st.failed} 次没成功`)}{st.last_error && t(`, last: ${problemName(st.last_error)}`, `，最近一次：${problemName(st.last_error)}`)}{t(".", "。")}</p>}
                {state.help && <p className={state.bad ? "text-bad" : ""}>{state.help}</p>}
              </div>
              <ServiceActions service={s} off={!!state.off} others={others(s)} reload={reload} notify={notify} ask={(what) => setAsking({ service: s, what })} />
            </Item>
          );
        })}
        {items.length > 0 && (
          <Item mark={<Plus />} name={t("Add a provider", "添加服务")} state="" open={open === "+"} onOpen={() => setOpen(open === "+" ? "" : "+")}>
            {setup && <Note className="mb-3"><a className="quiet-link" href={link("setup")}>{t("Choose search services", "选择搜索服务")}</a></Note>}
            <Note>{t("In the terminal, run", "在终端运行")} <Code>soseek local add</Code>{t(". On a server, change its configuration.", "。服务器上改配置文件。")}</Note>
          </Item>
        )}
      </ul>
      <Confirm
        open={!!asking}
        close={() => setAsking(null)}
        title={asked?.what === "off" ? t(`Turn off ${nameOf(asked.service)}?`, `停用 ${nameOf(asked.service)}？`) : t("Use the original key again?", "恢复原来的密钥？")}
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
        {asked?.what === "off" ? t("Its key is not used until you turn it on again. The key stays valid at the service itself.", "重新启用前不再使用它的密钥。密钥在服务商那边仍然有效。") : t("The key entered here is deleted, and the one from the configuration is used again.", "会删除在这里填写的密钥，重新使用配置里的那个。")}
        {asked && others(asked.service).length > 0 && <> {t(`This also affects ${others(asked.service).join(", ")}, which share the key.`, `共用密钥的 ${others(asked.service).join("、")} 也会受影响。`)}</>}
      </Confirm>
    </Section>
  );
}

function ServiceActions({ service: s, off, others, reload, notify, ask }: { service: Service; off: boolean; others: string[]; reload: () => Promise<void>; notify: Notify; ask: (what: "off" | "reset") => void }) {
  const [entering, setEntering] = useState(false);
  const [key, setKey] = useState("");
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<APIError | null>(null);
  const wants = entering || (!!s.credential && !s.credential.configured && !s.credential.disabled);
  const work = async (job: () => Promise<void>) => {
    setBusy(true);
    setError(null);
    try {
      await job();
    } catch (e) {
      setError(e as APIError);
    } finally {
      setBusy(false);
    }
  };
  const test = () =>
    work(async () => {
      const model = s.operations.includes("planner") && !s.operations.includes("search");
      const reads = !model && !s.operations.includes("search");
      const body = model ? { operation: "answer", query: "What is the current stable version of Go?" } : reads ? { operation: "read", url: "https://example.com", provider: s.provider, channel: s.id } : { operation: "search", query: "current stable Go version", provider: s.provider, channel: s.id };
      const run = await api<{ run_id: string }>("/runs", { method: "POST", key: crypto.randomUUID(), body: { ...body, fresh: true } });
      remember(run.run_id, { subject: body.query ?? body.url ?? "", operation: body.operation, drops: [], status: "queued" });
      go("tasks", run.run_id);
    });
  const save = () =>
    work(async () => {
      await api(`/credentials/${encodeURIComponent(s.credential!.id)}`, { method: "PUT", body: { key: key.trim() } });
      setKey("");
      setEntering(false);
      await reload();
      notify(t("Key saved. The next call uses it.", "密钥已保存，下次就用它。"));
    });
  return (
    <>
      {wants && (
        <form onSubmit={(e) => (e.preventDefault(), void save())} className="space-y-2">
          <Label htmlFor={`key-${s.id}`}>{t("New key", "新密钥")}</Label>
          <div className="flex max-w-md items-center gap-2">
            {/* Not a password field: password managers would offer to save it and take the Enter key. */}
            <Input id={`key-${s.id}`} type="text" autoFocus={entering} autoComplete="off" data-1p-ignore data-lpignore="true" data-bwignore spellCheck={false} className="[-webkit-text-security:disc]" value={key} onChange={(e) => setKey(e.target.value)} />
            <Button type="submit" disabled={busy || !key.trim()}>{t("Save", "保存")}</Button>
          </div>
          <Note className="text-sm">{t("Stored on the server, and never shown again.", "存在服务端，之后不会再显示。")}{others.length > 0 && ` ${t(`Also used by ${others.join(", ")}.`, `${others.join("、")} 也用它。`)}`}</Note>
        </form>
      )}
      {error && <Problem error={error} />}
      <div className="flex flex-wrap gap-x-6 gap-y-3 font-medium text-ink-2">
        {!off && <TextButton disabled={busy} onClick={() => void test()}>{t("Try it (paid)", "试一次（会计费）")}</TextButton>}
        {s.credential && !wants && <TextButton onClick={() => setEntering(true)}>{s.credential.configured ? t("Change key", "换密钥") : t("Enter key", "填密钥")}</TextButton>}
        {entering && <TextButton onClick={() => (setEntering(false), setKey(""))}>{t("Keep the present key", "不换了")}</TextButton>}
        {s.credential && (s.credential.overridden || s.credential.disabled) && <TextButton onClick={() => ask("reset")}>{t("Use the original key", "恢复原来的密钥")}</TextButton>}
        {s.credential && !s.credential.disabled && s.credential.configured && <TextButton className="hover:text-bad" onClick={() => ask("off")}>{t("Turn off", "停用")}</TextButton>}
      </div>
    </>
  );
}

/** How much of today's limit is used. */
const Used = ({ share }: { share: number }) => (
  <svg aria-hidden viewBox="0 0 30 30" className="size-[30px] -rotate-90" fill="none" strokeWidth="4" strokeLinecap="round">
    <circle cx="15" cy="15" r="10.5" stroke="var(--line)" />
    {share > 0 && <circle cx="15" cy="15" r="10.5" pathLength="100" strokeDasharray={`${Math.max(0.1, Math.min(1, share) * 100)} 200`} stroke={share >= 0.9 ? "var(--bad)" : "var(--ink)"} className="transition-[stroke-dasharray] duration-700" />}
  </svg>
);

function People({ data, services, me, limit, reload, notify }: { data?: Person[]; services: Service[]; me: Principal; limit?: number; reload: () => Promise<void>; notify: Notify }) {
  const [open, setOpen] = useState("");
  const [asking, setAsking] = useState<{ person: Person; what: "token" | "remove" } | null>(null);
  const [issued, setIssued] = useState<{ name: string; token: string } | null>(null);
  const asked = useLast(asking);
  const providers = [...new Set(services.map((s) => s.provider))];
  const current = data?.filter((p) => !p.revoked) ?? [], former = data?.filter((p) => p.revoked) ?? [];
  const saved = (token: string | undefined, name: string) => {
    setOpen("");
    void reload();
    if (token) setIssued({ name, token });
    else notify(t("Saved", "已保存"));
  };
  return (
    <Section id="people" title={t("People", "成员")}>
      <ul>
        {current.map((p) => {
          const own = Math.min(p.daily_micros || Infinity, limit || Infinity), cap = own === Infinity || own >= 1e11 ? undefined : own;
          return (
            <Item key={p.id} mark={<Used share={cap ? p.activity.today_micros / cap : 0} />} name={p.name} note={p.id === me.id ? t("you", "你") : p.admin ? t("administrator", "管理员") : ""} state={t(`${money(p.activity.today_micros)} today`, `今天 ${money(p.activity.today_micros)}`)} open={open === p.id} onOpen={() => setOpen(open === p.id ? "" : p.id)}>
              <Note>{t(`Last used ${ago(p.activity.last_active_at)}.`, p.activity.last_active_at ? `${ago(p.activity.last_active_at)}用过。` : "还没有用过。")}</Note>
              <Edit person={p} providers={providers} limit={limit} saved={saved}>
                {p.id !== me.id && (
                  <>
                    <TextButton onClick={() => setAsking({ person: p, what: "token" })}>{t("New token", "换令牌")}</TextButton>
                    <TextButton className="hover:text-bad" onClick={() => setAsking({ person: p, what: "remove" })}>{t("Remove", "移除")}</TextButton>
                  </>
                )}
              </Edit>
            </Item>
          );
        })}
        {data && (
          <Item mark={<Plus />} name={t("Add a member", "添加成员")} state="" open={open === "new"} onOpen={() => setOpen(open === "new" ? "" : "new")}>
            <Note>{t("Each person or agent gets a token and a daily limit of their own.", "每个人或 Agent 都有自己的令牌和每日上限。")}</Note>
            <Edit key={current.length} person={null} providers={providers} limit={limit} saved={saved} />
          </Item>
        )}
      </ul>
      {former.length > 0 && <Note className="mt-3 text-sm">{t("Removed: ", "已移除：")}{former.map((p) => p.name).join(t(", ", "、"))}</Note>}
      <Confirm
        open={!!asking}
        close={() => setAsking(null)}
        title={asked?.what === "remove" ? t(`Remove ${asked.person.name}?`, `移除 ${asked.person.name}？`) : t(`New token for ${asked?.person.name}?`, `给 ${asked?.person.name} 换令牌？`)}
        action={asked?.what === "remove" ? t("Remove", "移除") : t("Create new token", "生成新令牌")}
        destructive={asked?.what === "remove"}
        run={async () => {
          const { person, what } = asking!;
          const path = `/principals/${encodeURIComponent(person.id)}`;
          if (what === "remove") {
            await api(path, { method: "DELETE" });
            notify(t(`${person.name} was removed`, `已移除 ${person.name}`));
          } else {
            const r = await api<{ token: string }>(`${path}/rotate`, { method: "POST", body: {} });
            setIssued({ name: person.name, token: r.token });
          }
          await reload();
        }}
      >
        {asked?.what === "remove" ? t("Their token stops working at once and running tasks are cancelled. Their log stays.", "对方的令牌立即失效，正在查的会取消。以前的记录会保留。") : t("The present token stops working at once.", "现在的令牌会立即失效。")}
      </Confirm>
      <TokenDialog issued={issued} close={() => setIssued(null)} />
    </Section>
  );
}

function Edit({ person, providers, limit, saved, children }: { person: Person | null; providers: string[]; limit?: number; saved: (token: string | undefined, name: string) => void; children?: ReactNode }) {
  const [name, setName] = useState(person?.name ?? "");
  const [daily, setDaily] = useState(((person?.daily_micros ?? Math.min(5e6, limit || 5e6)) / 1e6).toString());
  const [only, setOnly] = useState<string[]>(person?.allowed_providers ?? []);
  const [some, setSome] = useState(!!person?.allowed_providers?.length);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<APIError | null>(null);
  const id = person?.id ?? "new";
  const over = !!limit && Number(daily) * 1e6 > limit;
  const valid = !!name.trim() && /^\d+(\.\d{1,6})?$/.test(daily) && Number(daily) > 0 && !over && (!some || only.length > 0);
  return (
    <form
      className="space-y-5"
      onSubmit={async (e) => {
        e.preventDefault();
        if (!valid) return;
        setBusy(true);
        setError(null);
        try {
          const body = { name: name.trim(), daily_usd: daily, providers: some ? only : [] };
          const r = person ? await api<{ token?: string }>(`/principals/${encodeURIComponent(person.id)}`, { method: "PATCH", body }) : await api<{ token?: string }>("/principals", { method: "POST", body });
          saved(r.token, body.name);
        } catch (e) {
          setError(e as APIError);
        } finally {
          setBusy(false);
        }
      }}
    >
      <div className="grid max-w-md grid-cols-[minmax(0,1fr)_9.5rem] gap-4">
        <div className="space-y-2"><Label htmlFor={`name-${id}`}>{t("Name", "名称")}</Label><Input id={`name-${id}`} maxLength={60} value={name} onChange={(e) => setName(e.target.value)} /></div>
        <div className="space-y-2"><Label htmlFor={`daily-${id}`}>{t("Daily limit in USD", "每天上限（美元）")}</Label><Input id={`daily-${id}`} inputMode="decimal" value={daily} aria-invalid={over} aria-describedby={over ? `over-${id}` : undefined} onChange={(e) => setDaily(e.target.value)} /></div>
        {over && <p id={`over-${id}`} className="col-span-2 text-sm text-bad">{t(`The whole service is limited to ${money(limit)} a day.`, `整个服务每天的上限是 ${money(limit)}。`)}</p>}
      </div>
      <fieldset>
        <legend className="mb-2.5 text-sm font-medium">{t("May use", "可以用")}</legend>
        <div className="flex flex-wrap gap-x-5 gap-y-2.5">
          <label className="flex items-center gap-2"><Checkbox checked={!some} onCheckedChange={(v) => setSome(v !== true)} />{t("Every service", "所有服务")}</label>
          {some && providers.map((p) => <label key={p} className="appear flex items-center gap-2"><Checkbox checked={only.includes(p)} onCheckedChange={(v) => setOnly(v ? [...only, p] : only.filter((x) => x !== p))} />{providerName(p)}</label>)}
        </div>
      </fieldset>
      {error && <Problem error={error} />}
      <div className="flex flex-wrap items-center gap-x-6 gap-y-3 font-medium text-ink-2"><Button type="submit" disabled={busy || !valid}>{person ? t("Save", "保存") : t("Add", "添加")}</Button>{children}</div>
    </form>
  );
}

function TokenDialog({ issued: current, close }: { issued: { name: string; token: string } | null; close: () => void }) {
  const issued = useLast(current);
  const login = `soseek auth login --server ${location.origin}`;
  const local = /^(localhost|127\.|\[::1\])/.test(location.hostname);
  return (
    <Dialog open={!!current} onOpenChange={() => {}}>
      <DialogContent showCloseButton={false} className="sm:max-w-lg">
        <DialogTitle>{t(`Token for ${issued?.name}`, `${issued?.name} 的令牌`)}</DialogTitle>
        <DialogDescription>{t("Copy it now. It is not shown again.", "现在就复制，之后不会再显示。")}</DialogDescription>
        <div className="flex items-center gap-4 rounded-md bg-panel px-4 py-3.5"><code className="min-w-0 flex-1 font-mono text-sm break-all">{issued?.token}</code><CopyButton text={issued?.token ?? ""} className="font-medium" /></div>
        {!local && (
          <div className="text-ink-2">
            <p className="mb-2">{t("They run this and paste the token when asked:", "对方运行这条命令，按提示粘贴令牌：")}</p>
            <div className="flex items-center gap-4 rounded-md bg-panel px-4 py-3.5"><code className="min-w-0 flex-1 font-mono text-sm break-all text-ink">{login}</code><CopyButton text={login} className="font-medium" /></div>
          </div>
        )}
        <DialogFooter><Button onClick={close}>{t("I have copied it", "复制好了")}</Button></DialogFooter>
      </DialogContent>
    </Dialog>
  );
}

const actions = (): Record<string, string> => ({
  "admin.granted": t("made an administrator:", "设为管理员："),
  "session.created": t("signed in here", "登录了这里"),
  "session.deleted": t("signed out", "退出了登录"),
  "principal.created": t("added", "添加了"),
  "principal.updated": t("changed", "修改了"),
  "principal.token_rotated": t("made a new token for", "更换了令牌："),
  "principal.revoked": t("removed", "移除了"),
  "credential.update": t("changed the key of", "更换了密钥："),
  "credential.disable": t("turned off", "停用了"),
  "credential.reset": t("restored the original key of", "恢复了原来的密钥："),
  "run.cancel_requested": t("cancelled", "取消了"),
});

/** Who changed what. */
function Changes({ people, services }: { people: Person[]; services: Service[] }) {
  const first = useResource<Page<Audit>>("/audit?limit=8", 30_000);
  const [older, setOlder] = useState<Page<Audit> | null>(null);
  const [failed, setFailed] = useState<APIError | null>(null);
  const busy = useRef(false);
  const names = new Map(people.map((p) => [p.id, p.name]));
  const words = actions();
  const subjectOf = (a: Audit) => {
    if (a.action.startsWith("principal.") || a.action === "admin.granted") return names.get(a.target) ?? a.target;
    if (a.action.startsWith("credential.")) return [...new Set(services.filter((s) => s.credential?.id === a.target).map((s) => providerName(s.provider)))].join(t(", ", "、")) || a.target;
    if (a.action.startsWith("run.")) return <a className="quiet-link" href={link("tasks", a.target)}>{t("a task", "一次查询")}</a>;
  };
  const seen = new Set<number>();
  const items = [...(first.data?.items ?? []), ...(older?.items ?? [])].filter((a) => words[a.action] && !seen.has(a.id) && seen.add(a.id));
  // Signing in again and again is one line, with the last time.
  const lines = items.filter((a, i) => !(a.action.startsWith("session.") && items[i - 1]?.action === a.action && items[i - 1].actor_id === a.actor_id));
  const cursor = older ? older.next_cursor : first.data?.next_cursor;
  const more = async () => {
    if (busy.current) return;
    busy.current = true;
    setFailed(null);
    try {
      const next = await api<Page<Audit>>(`/audit?limit=50&cursor=${encodeURIComponent(cursor!)}`);
      setOlder({ items: [...items, ...next.items], next_cursor: next.next_cursor });
    } catch (e) {
      setFailed(e as APIError);
    } finally {
      busy.current = false;
    }
  };
  return (
    <Section id="history" title={t("Changes", "改动记录")}>
      {(first.error ?? failed) && <Problem error={(first.error ?? failed)!} retry={() => (setFailed(null), void first.reload())} />}
      <ol className="space-y-2.5 pt-1">
        {lines.map((a) => (
          <li key={a.id} className="grid grid-cols-[minmax(0,1fr)_auto] gap-x-6">
            <span>{a.actor_name === "local-cli" ? t("Terminal", "终端") : a.actor_name} <span className="text-ink-2">{words[a.action]}</span> {subjectOf(a)}</span>
            <time dateTime={a.created_at} className="text-sm leading-6 text-ink-2 tabular-nums">{dayName(a.created_at)} {clock(a.created_at)}</time>
          </li>
        ))}
      </ol>
      {cursor && <TextButton className="mt-4 font-medium text-ink-2" onClick={() => void more()}>{t("Earlier", "更早的")}</TextButton>}
    </Section>
  );
}
