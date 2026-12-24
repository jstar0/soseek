import { useEffect, useLayoutEffect, useMemo, useRef, useState } from "react";
import { Button, Choices, Note, Pick, Problem } from "@/components/bits";
import { Emblem, Spot } from "@/components/drops";
import { api, type APIError, type Page, type Service, type Task } from "@/lib/api";
import { dropsOf, water, type Drop, type Found } from "@/lib/drops";
import { t } from "@/lib/i18n";
import { askedFrom, remember, rememberTask, rise } from "@/lib/opening";
import { go, link } from "@/lib/router";
import { stage } from "@/lib/stage";
import { isAddress, lengthOf, shown } from "@/lib/text";
import { announceChange, useResource } from "@/lib/use-resource";
import { providerName } from "@/lib/words";

type Kind = "answer" | "search" | "read";
const kept = { text: "" }; // a draft survives a look at another page
export const resetAsk = () => void (kept.text = "");

/** The websites that the last day of tasks found, as one picture. */
function daily(tasks: Task[]): { drops: Drop[]; today: boolean } {
  const recent = tasks.filter((task) => Date.now() - new Date(task.created_at).getTime() < 86_400_000);
  const used = recent.some((task) => task.drops.length) ? recent : tasks.slice(0, 12);
  const sites = new Map<string, { weight: number; tasks: number; with: Map<string, number> }>();
  for (const { drops } of used) {
    const total = drops.reduce((n, d) => n + d.weight, 0) || 1;
    drops.forEach((d, i) => {
      const site = sites.get(d.site) ?? { weight: 0, tasks: 0, with: new Map<string, number>() };
      site.weight += d.weight / total;
      site.tasks++;
      for (const j of d.with ?? []) site.with.set(drops[j].site, (site.with.get(drops[j].site) ?? 0) + 1);
      drops.forEach((e, j) => e.with?.includes(i) && site.with.set(e.site, (site.with.get(e.site) ?? 0) + 1));
      sites.set(d.site, site);
    });
  }
  const top = [...sites].sort((a, b) => b[1].weight - a[1].weight).slice(0, 7);
  const found: Found[] = top.map(([site, s]) => {
    const best = [...s.with].sort((a, b) => b[1] - a[1]).map(([name]) => top.findIndex(([n]) => n === name)).find((n) => n >= 0);
    return { site, weight: s.weight, with: best === undefined ? [] : [best] };
  });
  return { drops: dropsOf(found).map((d, i) => ({ ...d, note: String(top[i][1].tasks) })), today: used === recent };
}

export function AskPage() {
  const [text, setText] = useState(kept.text);
  const [chosen, setChosen] = useState<Kind | undefined>(() => {
    try {
      return (localStorage.getItem("soseek.kind") as Kind | null) ?? undefined;
    } catch {
      return undefined;
    }
  });
  const [provider, setProvider] = useState("");
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<APIError | null>(null);
  const [pointed, setPointed] = useState<string | null>(null);
  const field = useRef<HTMLTextAreaElement>(null);
  const recent = useResource<Page<Task>>("/runs?limit=40", 10_000);
  const services = useResource<{ items: Service[] }>("/services");
  const tasks = recent.data?.items ?? [];
  const { drops, today } = useMemo(() => daily(tasks), [recent.data]);
  useEffect(() => tasks.forEach(rememberTask), [recent.data]);

  const ready = (kind: string) => [...new Set((services.data?.items ?? []).filter((s) => !s.state && s.operations.includes(kind === "answer" ? "planner" : kind)).map((s) => s.provider))];
  const canAnswer = !services.data || ready("answer").length > 0;
  const address = isAddress(text);
  const kind: Kind = address ? "read" : (chosen ?? "answer") === "answer" && !canAnswer ? "search" : (chosen ?? "answer");
  const usable = kind === "answer" ? [] : ready(kind);
  const nothing = !!services.data && !ready("search").length && !ready("read").length;

  useLayoutEffect(() => {
    // Browsers without field-sizing need the height as a number.
    const f = field.current!;
    if (CSS.supports("field-sizing", "content")) return;
    f.style.height = "0";
    f.style.height = f.scrollHeight + "px";
  }, [text]);
  useEffect(() => {
    if (matchMedia("(pointer: fine)").matches) field.current?.focus({ preventScroll: true });
  }, []);

  const submit = async () => {
    const asked = text.trim();
    if (!asked || busy) return;
    setBusy(true);
    try {
      const body = { operation: kind, ...(kind === "read" ? { url: asked } : { query: asked }), ...(provider && usable.includes(provider) ? { provider } : {}) };
      const run = await api<{ run_id: string }>("/runs", { method: "POST", key: crypto.randomUUID(), body });
      remember(run.run_id, { subject: asked, operation: kind, drops: [], status: "queued" });
      kept.text = "";
      if (!field.current) return announceChange(); // people went to another page meanwhile; the task is in the log
      askedFrom(run.run_id, field.current.getBoundingClientRect());
      go("tasks", run.run_id);
    } catch (e) {
      setError(e as APIError);
      setBusy(false);
    }
  };
  const note = drops.find((d) => d.id === pointed);
  return (
    <div className="pair min-h-svh max-[860px]:min-h-0">
      <div className="flex min-w-0 flex-col justify-between pt-32 pb-9 max-[860px]:contents">
        <form onSubmit={(e) => (e.preventDefault(), void submit())} className="lead my-auto max-[860px]:my-0">
          <h1>
            <label className="sr-only" htmlFor="question">{t("Question", "问题")}</label>
            <textarea
              id="question"
              ref={field}
              rows={1}
              value={text}
              maxLength={16000}
              spellCheck={false}
              enterKeyHint="go"
              placeholder={t("What do you want to know?", "想查什么？")}
              data-length={lengthOf(text)}
              onChange={(e) => {
                setText((kept.text = e.target.value));
                setError(null);
                stage.nudge();
              }}
              onKeyDown={(e) => {
                if (e.key === "Enter" && !e.shiftKey && !e.nativeEvent.isComposing) {
                  e.preventDefault();
                  void submit();
                }
              }}
              className="question [field-sizing:content] max-h-[56svh] resize-none overflow-auto bg-transparent pb-[0.14em] outline-none [scrollbar-width:none] placeholder:text-ink placeholder:opacity-25"
            />
          </h1>
          <div className="mt-9 flex flex-wrap items-center gap-x-1 gap-y-3 max-[860px]:mt-6">
            <Choices
              label={t("Kind", "类型")}
              value={kind}
              className="-ml-4"
              options={([["answer", t("Answer", "回答")], ["search", t("Search", "搜索")], ["read", t("Read a page", "读网页")]] as const).filter(([k]) => k !== "answer" || canAnswer)}
              onChange={(k) => {
                setChosen(k);
                setError(null);
                try {
                  localStorage.setItem("soseek.kind", k);
                } catch {}
                field.current?.focus();
              }}
            />
            {usable.length > 1 && <Pick label={t("Service", "服务")} value={usable.includes(provider) ? provider : ""} onChange={(p) => (setProvider(p), setError(null))} options={usable.map((p) => [p, providerName(p)])} all={t("Any service", "自动选服务")} />}
            <Button type="submit" disabled={busy || !text.trim()} className="ml-1 h-10 px-6 text-base transition-opacity disabled:opacity-0">{busy ? t("Starting", "正在开始") : t("Go", "开始")}</Button>
          </div>
          <div className="mt-4 min-h-7">
            {error ? <Problem error={error} /> : nothing ? <Note>{t("No search service is ready yet.", "还没有能用的搜索服务。")} <a className="quiet-link text-ink" href={link("settings", "services")}>{t("Set one up", "去设置")}</a></Note> : null}
          </div>
        </form>
        {tasks.length > 0 && (
          <ul aria-label={t("Recent", "最近")} className="rest appear grid max-w-xl grid-cols-[minmax(0,1fr)] gap-1">
            {tasks.slice(0, 3).map((task) => (
              <li key={task.run_id}>
                <a href={link("tasks", task.run_id)} onClick={(e) => rise(e, task.run_id)} className="group flex items-center gap-3.5 py-1.5 text-ink-2 transition-colors hover:text-ink">
                  <Emblem drops={dropsOf(task.drops)} seed={task.run_id} size={34} waiting={task.status === "running" || task.status === "queued"} />
                  <span className="truncate">{task.query || shown(task.url ?? "") || t("Content deleted after its retention time", "内容已过保留期并删除")}</span>
                </a>
              </li>
            ))}
          </ul>
        )}
      </div>
      <div className="side">
        <Spot drops={drops.length ? drops : water} seed="day" names="pointed" pointed={pointed ? [pointed] : null} onPoint={setPointed} onPick={setPointed} className="size-full" />
        <p aria-hidden className="grid content-end justify-items-end text-ink-2 max-[860px]:hidden">
          {!note && drops.length > 0 && <span className="appear">{today ? t("Websites found today", "今天查到的网站") : t("Websites found lately", "最近查到的网站")}</span>}
          {note && <span key={note.id} className="appear">{note.label}{t(today ? `, in ${note.note} of today's tasks` : `, in ${note.note} recent tasks`, today ? `，今天查到过 ${note.note} 次` : `，最近查到过 ${note.note} 次`)}</span>}
        </p>
      </div>
    </div>
  );
}
