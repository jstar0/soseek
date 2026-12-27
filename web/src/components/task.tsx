import { Fragment, useEffect, useLayoutEffect, useMemo, useRef, useState } from "react";
import { Code, CopyButton, More, Note, Problem, TextButton } from "@/components/bits";
import { Dot, Spot } from "@/components/drops";
import { Prose, type Citing } from "@/components/prose";
import { api, safeLink, type APIError, type Attempt, type Run, type Source } from "@/lib/api";
import { dropsOf, fill, water } from "@/lib/drops";
import { duration, moment, money } from "@/lib/format";
import { t } from "@/lib/i18n";
import { leftTask, recall, remember, takePicture, takeWords } from "@/lib/opening";
import { go } from "@/lib/router";
import { breakable, lengthOf, plain, shown, siteOf, tidy } from "@/lib/text";
import { announceChange, useResource } from "@/lib/use-resource";
import { cn } from "@/lib/utils";
import { gapName, kindName, kindOf, operationName, problemName, providerInk, providerName } from "@/lib/words";

const ended = (status?: string) => !!status && status !== "running" && status !== "queued";
/** What is pointed at: some sources, or one website with all its pages. */
type Pointed = { sources: string[]; sites: string[] } | null;

export function TaskPage({ id }: { id: string }) {
  const [live, setLive] = useState(true);
  const { data: run, error, reload } = useResource<Run>(`/runs/${encodeURIComponent(id)}`, live ? 700 : undefined);
  const [problem, setProblem] = useState<APIError | null>(null);
  const [pointed, setPointed] = useState<Pointed>(null);
  const [pinned, setPinned] = useState<Pointed>(null);
  const [picture] = useState(() => takePicture(id));
  const said = useRef<HTMLElement>(null);
  const before = recall(id);
  const status = run?.status ?? before?.status;
  const running = !!status && !ended(status);
  const was = useRef(false);
  useEffect(() => {
    if (!run) return;
    setLive(running);
    if (was.current && !running) announceChange();
    was.current = running;
    remember(id, { subject: run.request.query || run.request.url || "", operation: run.request.operation, drops: run.drops, status: run.status });
  }, [run, running]);
  useLayoutEffect(() => () => void leftTask(id), [id]); // before the list appears, which looks for it

  const result = run?.result;
  const sources = result?.results ?? [];
  const found = run?.drops ?? before?.drops ?? [];
  const drops = useMemo(() => (found.length ? dropsOf(found) : water), [run, before]);
  const answer = result?.answer?.trim() ?? "";
  const operation = run?.request.operation ?? before?.operation ?? "";
  const gone = error?.code === "gone";
  const page = operation === "read" ? sources[0] : undefined;
  const subject = page?.title || run?.request.query || shown(run?.request.url ?? "") || shown(before?.subject ?? "") || (gone ? t("Content deleted after its retention time", "内容已过保留期并删除") : "");
  const site = (source: string) => siteOf(sources.find((s) => s.source_id === source)?.url);
  const inkOf = (name: string) => drops.find((d) => d.id === name)?.ink;
  const at = pointed ?? pinned;
  const pointSources = (list: string[] | null): Pointed => (list ? { sources: list, sites: [...new Set(list.map(site))] } : null);
  const pointSite = (name: string | null): Pointed => (name ? { sources: sources.filter((s) => siteOf(s.url) === name).map((s) => s.source_id ?? ""), sites: [name] } : null);
  const citing: Citing = {
    ink: (s) => inkOf(site(s)),
    name: site,
    pointed: at?.sources ?? null,
    point: (list) => setPointed(pointSources(list)),
    pick: (list, element) => {
      said.current = element;
      setPinned(pinned && pinned.sources.join() === list.join() ? null : pointSources(list));
    },
  };
  useLayoutEffect(() => {
    // On a phone the sources open over the text; the words they belong to stay in sight above them.
    const card = document.querySelector("[data-keep]"), words = said.current;
    said.current = null;
    if (!pinned || !card || !words || getComputedStyle(card).position !== "fixed") return;
    const hidden = words.getBoundingClientRect().bottom + 20 - card.getBoundingClientRect().top;
    if (hidden > 0) scrollBy({ top: hidden, behavior: matchMedia("(prefers-reduced-motion: reduce)").matches ? "auto" : "smooth" });
  }, [pinned]);
  useEffect(() => {
    if (!pinned) return;
    const off = (e: Event) => {
      if (e instanceof KeyboardEvent ? e.key === "Escape" : !(e.target as HTMLElement).closest(".said,[data-keep]")) {
        if (e instanceof KeyboardEvent) e.stopPropagation();
        setPinned(null);
      }
    };
    addEventListener("click", off);
    addEventListener("keydown", off, true);
    return () => (removeEventListener("click", off), removeEventListener("keydown", off, true));
  }, [pinned]);

  const act = async (work: () => Promise<void>) => {
    setProblem(null);
    try {
      await work();
    } catch (e) {
      setProblem(e as APIError);
    }
  };
  const again = () =>
    act(async () => {
      const { operation, query, url, provider, providers, mode } = run!.request;
      const next = await api<{ run_id: string }>("/runs", { method: "POST", key: crypto.randomUUID(), body: { operation, query, url, provider, providers, mode, fresh: true } });
      remember(next.run_id, { subject: query || url || "", operation, drops: [], status: "queued" });
      go("tasks", next.run_id);
    });
  const cancel = () =>
    act(async () => {
      await api(`/runs/${encodeURIComponent(id)}/cancel`, { method: "POST", body: {} });
      await reload();
      announceChange();
    });
  const attempts = useMemo(() => (result?.attempts ?? run?.attempts ?? []).filter((a) => a.started_at).sort((a, b) => a.started_at.localeCompare(b.started_at)), [run]);
  const cost = (result?.usage?.reported_micros ?? 0) + (result?.usage?.estimated_micros ?? 0);
  const text = answer || page?.content || "";
  const href = safeLink(page?.url);
  return (
    <div className="pair">
      <article className="words">
        <header className="lead">
          <Subject id={id} text={subject} />
          <p className="later mt-5 flex flex-wrap items-center gap-x-5 gap-y-2 text-ink-2">
            {run && (
              <span>
                {[moment(run.created_at), cost > 0 && `${result?.usage?.estimated_micros ? "≈" : ""}${money(cost)}`].filter(Boolean).join(" · ")}
              </span>
            )}
            {href && <a href={href} target="_blank" rel="noreferrer noopener" className="quiet-link max-w-full truncate text-ink">{siteOf(href)}</a>}
            {run && !running && text && <CopyButton text={text} />}
            {run && !running && <TextButton onClick={again}>{t("Run again", "再查一次")}</TextButton>}
            {run && running && <TextButton onClick={cancel}>{t("Cancel", "取消")}</TextButton>}
          </p>
        </header>
        <div className="rest mt-10 max-[860px]:mt-0">
          {gone ? <Note className="text-lg">{t("What was found is no longer kept. Its cost still counts.", "查到的内容已经不再保留，花费仍然计入统计。")}</Note> : (error || problem) && <Problem error={(problem ?? error)!} retry={problem ? undefined : reload} className="mb-8" />}
          {running && <Progress attempts={attempts} drops={found.length} queued={status === "queued"} since={run?.created_at} />}
          {run && !running && (
            <div className="in space-y-12">
              <Outcome run={run} attempts={attempts} />
              {answer && <Prose text={answer} citing={citing} className="text-lg leading-[1.72] sm:text-[1.3125rem]" />}
              {page?.content && <PageText content={page.content} title={page.title} />}
              {!page && <Results sources={sources} answer={answer} ink={(s) => inkOf(siteOf(s.url))} point={setPointed} pointed={at} />}
              <Details run={run} attempts={attempts} />
            </div>
          )}
        </div>
      </article>
      <aside className="side">
        <Spot drops={drops} seed={id} from={picture} arriving={running || was.current} busy={running} pointed={at?.sites} onPoint={(name) => setPointed(pointSite(name))} onPick={(name) => setPinned(pinned?.sites.join() === name ? null : pointSite(name))} className="size-full" />
        <Words sources={sources.filter((s) => at?.sources.includes(s.source_id ?? "")).slice(0, 2)} pinned={!!pinned} ink={(s) => inkOf(siteOf(s.url))} />
      </aside>
    </div>
  );
}

/** The question, in the size it was typed in. After asking it moves here from the first page. */
function Subject({ id, text }: { id: string; text: string }) {
  const title = useRef<HTMLHeadingElement>(null);
  useLayoutEffect(() => {
    if (!text) return; // it is still loading
    const from = takeWords(id), to = title.current!.getBoundingClientRect();
    if (matchMedia("(prefers-reduced-motion: reduce)").matches) return;
    if (!from) return void title.current!.animate([{ opacity: 0 }, { opacity: 1 }], { duration: 280, easing: "ease-out" });
    title.current!.animate([{ transform: `translate(${from.left - to.left}px, ${from.top - to.top}px)` }, { transform: "none" }], { duration: 620, easing: "cubic-bezier(.2,.85,.2,1)" });
  }, [id, !text]);
  return <h1 ref={title} tabIndex={-1} data-length={lengthOf(text)} className="question outline-none">{!text ? "\u00a0" : /\s/.test(text) ? text : text.split(/(?<=[/?&])/).map((part, i) => <Fragment key={i}>{part}<wbr /></Fragment>)}</h1>;
}

/** One line about what is happening now. */
function Progress({ attempts, drops, queued, since }: { attempts: Attempt[]; drops: number; queued: boolean; since?: string }) {
  const [, tick] = useState(0);
  useEffect(() => {
    const timer = setInterval(() => tick((n) => n + 1), 1000);
    return () => clearInterval(timer);
  }, []);
  const now = attempts.filter((a) => a.status === "in_flight");
  const searching = [...new Set(now.filter((a) => kindOf(a.operation) === "search").map((a) => providerName(a.provider)))];
  const reading = now.filter((a) => kindOf(a.operation) === "read").length;
  const seconds = since ? Math.floor((Date.now() - new Date(since).getTime()) / 1000) : 0;
  const line = queued
    ? t("Waiting for its turn", "排队中")
    : searching.length
      ? t(`Searching ${searching.join(" and ")}`, `正在搜 ${searching.join("、")}`)
      : reading
        ? t(reading > 1 ? `Reading ${reading} pages` : "Reading the page", reading > 1 ? `正在读 ${reading} 个网页` : "正在读网页")
        : drops
          ? t("Working through what it found", "正在看查到的内容")
          : t("Working out how to find it", "正在想怎么查");
  return (
    <div role="status" className="later text-xl leading-relaxed">
      <p className="waiting">{line}</p>
      <p aria-hidden className="text-base text-ink-2 tabular-nums">
        {[drops > 0 && t(drops > 1 ? `${drops} websites so far` : "One website so far", `已找到 ${drops} 个网站`), seconds >= 3 && duration(seconds * 1000)].filter(Boolean).join(" · ") || "\u00a0"}
      </p>
    </div>
  );
}

/** What went wrong or is missing, in words. */
function Outcome({ run, attempts }: { run: Run; attempts: Attempt[] }) {
  const result = run.result;
  const failure = attempts.find((a) => a.error)?.error?.code;
  const reason = problemName(result?.stop_reason === "completed" || result?.stop_reason === "goal_completed" || result?.stop_reason === "execution_failed" ? (failure ?? result?.stop_reason) : (result?.stop_reason ?? run.error?.code));
  const empty = !result?.answer && !result?.results?.length;
  if (run.status === "cancelled") return <Note className="text-xl">{t("Cancelled.", "已取消。")}</Note>;
  if (run.status === "failed")
    return (
      <div className="text-xl">
        <p>{t("This did not work", "没查成")}{reason && <span className="text-bad">{t(`: ${reason}`, `：${reason}`)}</span>}{t(".", "。")}</p>
        {!empty && <Note className="mt-1 text-base">{t("What was found until then is below.", "下面是出错之前找到的。")}</Note>}
      </div>
    );
  // Some gaps are about the content, others say why the work ended.
  const gaps = result?.gaps?.filter((gap) => !gapName(gap)) ?? [], why = [...new Set(result?.gaps?.map(gapName).filter(Boolean))].join(t(", ", "，")) || reason;
  // Without its model an answer is only a search.
  const model = !result?.answer && attempts.filter((a) => a.operation === "planner" && a.error).pop()?.error?.code;
  if (run.status === "partial" && model)
    return <Note>{t(`No answer: the model could not be used (${problemName(model)}).`, `没有答案：模型用不了（${problemName(model)}）。`)}{!empty && t(" What was found is below.", "查到的资料在下面。")}</Note>;
  if (run.status === "partial")
    return gaps.length ? (
      <div>
        <p className="mb-1.5 font-semibold">{t("Not found", "没查到的部分")}</p>
        <ul className="space-y-1 text-ink-2">{gaps.map((gap, i) => <li key={i}>{gap}</li>)}</ul>
      </div>
    ) : (
      <Note>{t("Incomplete", "没查全")}{why && t(`: ${why}`, `：${why}`)}{t(".", "。")}</Note>
    );
  if (empty && result?.forgotten?.length) {
    const who = [...new Set(attempts.filter((a) => result.forgotten?.includes(a.channel)).map((a) => providerName(a.provider)))].join(t(", ", "、"));
    return <Note className="text-xl">{t(`Results from ${who} were deleted, as set for this service. You can search again; charges may apply.`, `来自 ${who} 的搜索结果已按设置删除。可以再查一次，可能会产生费用。`)}</Note>;
  }
  if (empty) return <Note className="text-xl">{t("Nothing was found.", "什么也没查到。")}</Note>;
  return null;
}

function Results({ sources, answer, ink, point, pointed }: { sources: Source[]; answer: string; ink: (s: Source) => number | undefined; point: (p: Pointed) => void; pointed: Pointed }) {
  const cited = new Set([...answer.matchAll(/\[(S\d+)\]/g)].map((m) => m[1]));
  const main = answer && cited.size ? sources.filter((s) => cited.has(s.source_id ?? "")) : sources;
  const rest = sources.filter((s) => !main.includes(s));
  const list = (items: Source[]) => (
    <ol className={answer ? "space-y-4" : "space-y-8"}>
      {items.map((s, i) => <Result key={s.source_id ?? i} source={s} ink={ink(s)} small={!!answer} point={point} on={!!pointed?.sources.includes(s.source_id ?? "")} />)}
    </ol>
  );
  if (!sources.length) return null;
  return (
    <section aria-label={t("Sources", "来源")}>
      <h2 className={answer ? "mb-5 text-lg font-semibold" : "sr-only"}>{t("Sources", "来源")}</h2>
      {list(main)}
      {rest.length > 0 && <More className="mt-8" title={t(`${rest.length} more, not used`, `另外 ${rest.length} 个没用上`)}><div className="pt-5">{list(rest)}</div></More>}
    </section>
  );
}

function Result({ source, ink, small, point, on }: { source: Source; ink?: number; small: boolean; point: (p: Pointed) => void; on: boolean }) {
  const href = safeLink(source.url), site = siteOf(source.url);
  const text = plain((source.snippet || source.content || "").slice(0, 3000)).slice(0, 700);
  const here = { sources: [source.source_id ?? ""], sites: [site] };
  return (
    <li className="grid grid-cols-[22px_minmax(0,1fr)] gap-x-3.5" onPointerEnter={(e) => e.pointerType === "mouse" && point(here)} onPointerLeave={() => point(null)}>
      <span className={cn("mt-[0.28em] grid size-5 transition-transform duration-500", on && "scale-125")}><Dot ink={ink ?? 0} off={ink === undefined} size={20} /></span>
      <div className="min-w-0 wrap-anywhere">
        <h3 className={cn("leading-snug font-semibold tracking-[-0.012em]", small ? "text-lg" : "text-xl")}>
          <a href={href} target="_blank" rel="noreferrer noopener" onFocus={() => point(here)} onBlur={() => point(null)} className="decoration-line-strong decoration-[1.5px] underline-offset-4 hover:underline">{breakable(plain(source.title || source.url || ""))}</a>
        </h3>
        {/* Below an answer the excerpt would repeat it; pointing at a source shows it. */}
        {text && !small && <p className="mt-1.5 line-clamp-2 leading-relaxed break-words text-ink-2">{text}</p>}
        <p className="mt-1 truncate text-sm text-ink-3">{[site, !small && source.published_at?.slice(0, 10)].filter(Boolean).join(" · ")}</p>
      </div>
    </li>
  );
}

/** The words of the sources that are pointed at, beside the drops; on a phone, at the bottom. */
function Words({ sources, pinned, ink }: { sources: Source[]; pinned: boolean; ink: (s: Source) => number | undefined }) {
  const items = sources.filter((s) => s.snippet || s.content || s.title);
  return (
    <div data-keep className={cn("pointer-events-none max-[860px]:fixed max-[860px]:inset-x-3 max-[860px]:bottom-3 max-[860px]:z-20 max-[860px]:rounded-lg max-[860px]:bg-raised max-[860px]:p-5 max-[860px]:shadow-float", pinned ? "pointer-events-auto" : "max-[860px]:hidden", !items.length && "invisible")}>
      <div className={cn("grid gap-x-8 gap-y-4", items.length > 1 && "sm:grid-cols-2")}>
        {items.map((s) => {
          const href = safeLink(s.url);
          return (
            <div key={s.source_id} className="appear grid min-w-0 grid-cols-[18px_minmax(0,1fr)] gap-x-2.5">
              <span className="mt-1"><Dot ink={ink(s) ?? 0} off={ink(s) === undefined} size={16} /></span>
              <div className="min-w-0">
                <p className="truncate font-semibold">{pinned && href ? <a href={href} target="_blank" rel="noreferrer noopener" className="quiet-link">{plain(s.title || siteOf(s.url))}</a> : plain(s.title || siteOf(s.url))}</p>
                <p className="line-clamp-4 text-sm leading-relaxed break-words text-ink-2">{plain((s.snippet || s.content || "").slice(0, 3000)).slice(0, 420)}</p>
              </div>
            </div>
          );
        })}
      </div>
    </div>
  );
}

function PageText({ content: full, title }: { content: string; title?: string }) {
  // Most pages repeat their title as the first heading.
  const text = useMemo(() => tidy(full), [full]);
  const [first, ...others] = text.split("\n");
  const content = title && plain(first) === plain(title) ? others.join("\n").trimStart() : text;
  const [all, setAll] = useState(false);
  const long = content.length > 4000;
  return (
    <section aria-label={t("Page", "网页")}>
      <Prose text={all || !long ? content : content.slice(0, 4000)} className="text-lg leading-[1.72]" />
      {long && !all && <TextButton className="mt-6 font-medium text-ink underline decoration-line-strong decoration-[1.5px] underline-offset-4" onClick={() => setAll(true)}>{t("Show the whole page", "显示全文")}</TextButton>}
    </section>
  );
}

/** Each upstream call on one shared time axis, what it cost, and the record itself. */
function Details({ run, attempts }: { run: Run; attempts: Attempt[] }) {
  const zero = new Date(run.created_at).getTime();
  const finish = (a: Attempt) => (a.finished_at ? new Date(a.finished_at).getTime() : zero);
  const span = Math.max(1, ...attempts.map((a) => finish(a) - zero));
  const usage = run.result?.usage;
  const tokens = attempts.reduce((n, a) => n + (a.usage?.input_tokens ?? 0) + (a.usage?.output_tokens ?? 0), 0);
  const costs = [
    usage?.reported_micros ? t(`${money(usage.reported_micros)} reported by the services`, `服务上报 ${money(usage.reported_micros)}`) : "",
    usage?.estimated_micros ? t(`${money(usage.estimated_micros)} estimated`, `估算 ${money(usage.estimated_micros)}`) : "",
    usage?.reserved_micros ? t(`up to ${money(usage.reserved_micros)} not confirmed`, `最多 ${money(usage.reserved_micros)} 未确认`) : "",
    tokens ? t(`${tokens.toLocaleString()} tokens`, `${tokens.toLocaleString()} token`) : "",
  ].filter(Boolean);
  const command = `soseek runs get ${run.run_id}`;
  return (
    <More title={t("How it was done", "查询过程")}>
      <div className="space-y-7 pt-4 text-sm">
        <Note>{[operationName(run.request.operation), run.principal_name, duration(new Date(run.updated_at).getTime() - zero)].filter(Boolean).join(" · ")}</Note>
        {attempts.length > 0 && (
          <ol className="space-y-3">
            {attempts.map((a) => {
              const from = Math.max(0, new Date(a.started_at).getTime() - zero), took = Math.max(0, finish(a) - zero - from);
              const bad = a.status !== "succeeded" && a.status !== "in_flight";
              const paid = (a.usage?.reported_micros ?? 0) + (a.usage?.estimated_micros ?? 0);
              return (
                <li key={a.id} className="grid grid-cols-[minmax(0,11rem)_minmax(0,1fr)_auto] items-center gap-x-4">
                  <span className="truncate">{kindName(kindOf(a.operation))} <span className="text-ink-2">{providerName(a.provider)}{a.cached ? t(", saved", "，用了缓存") : ""}</span>{bad && <span className="text-bad"> {problemName(a.error?.code) || t("failed", "失败")}</span>}</span>
                  <span aria-hidden className="relative h-2.5"><DotBar ink={providerInk(a.provider)} hollow={bad} left={from / span} width={took / span} /></span>
                  <span className="text-right text-ink-2 tabular-nums">{paid > 0 && `${(a.usage?.estimated_micros ?? 0) > 0 ? "≈" : ""}${money(paid)} · `}{duration(took)}</span>
                </li>
              );
            })}
          </ol>
        )}
        {costs.length > 0 && <Note>{costs.join(t(", ", "，"))}{t(".", "。")}</Note>}
        {run.result?.warnings?.map((w, i) => <Note key={i}>{w}</Note>)}
        <p className="flex flex-wrap items-center gap-x-4 gap-y-2 text-ink-2">{t("In the terminal:", "在终端查看：")} <span className="min-w-0 max-w-full overflow-x-auto whitespace-nowrap"><Code>{command}</Code></span> <CopyButton text={command} /></p>
        <More title={t("Full data", "完整数据")}><pre tabIndex={0} className="mt-2 max-h-96 overflow-auto rounded-md bg-panel p-4 font-mono text-xs leading-relaxed break-words whitespace-pre-wrap">{JSON.stringify(run, null, 2)}</pre></More>
      </div>
    </More>
  );
}
const DotBar = ({ ink, hollow, left, width }: { ink: number; hollow: boolean; left: number; width: number }) => (
  <span className={cn("absolute inset-y-0 rounded-full", hollow && "border-[1.5px] border-bad")} style={{ left: `${left * 100}%`, width: `max(10px, ${width * 100}%)`, maxWidth: `calc(100% - ${left * 100}%)`, background: hollow ? undefined : fill(ink) }} />
);
