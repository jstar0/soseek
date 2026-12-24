import { useEffect, useRef, useState } from "react";
import { ArrowLeft, Ban, ChevronRight, ExternalLink, Repeat, X } from "lucide-react";
import { Prose } from "@/components/answer";
import { Code, CopyButton, Loading, Problem, StatusMark } from "@/components/bits";
import { kindColor } from "@/components/trace";
import { Button } from "@/components/ui/button";
import { api, safeLink, type APIError, type Attempt, type Run, type Source } from "@/lib/api";
import { duration, moment, money } from "@/lib/format";
import { t } from "@/lib/i18n";
import { go, link } from "@/lib/router";
import { announceChange, useResource } from "@/lib/use-resource";
import { cn } from "@/lib/utils";
import { kindName, kindOf, operationName, problemName, providerName } from "@/lib/words";

export function TaskDetail({ id }: { id: string }) {
  const [live, setLive] = useState(true);
  const { data: run, error, reload } = useResource<Run>(`/runs/${encodeURIComponent(id)}`, live ? 1000 : undefined);
  const [problem, setProblem] = useState<APIError | null>(null);
  const top = useRef<HTMLDivElement>(null);
  const running = run ? run.status === "running" || run.status === "queued" : true;
  const was = useRef(false);
  useEffect(() => {
    setLive(running);
    if (run && was.current && !running) announceChange();
    was.current = !!run && running;
  }, [run, running]);
  useEffect(() => top.current?.focus({ preventScroll: true }), []);
  const act = async (work: () => Promise<void>) => {
    setProblem(null);
    try {
      await work();
    } catch (e) {
      setProblem(e as APIError);
    }
  };
  return (
    <aside ref={top} tabIndex={-1} aria-label={t("Task details", "任务详情")} className="flex min-w-0 flex-1 flex-col border-line bg-ground outline-none xl:max-w-[620px] xl:min-w-[480px] xl:border-l">
      <div className="flex h-14 shrink-0 items-center gap-1 border-b border-line px-3 sm:px-5">
        <Button asChild variant="ghost" size="sm" className="-ml-1 xl:hidden"><a href={link("tasks")}><ArrowLeft />{t("Tasks", "任务")}</a></Button>
        {run && <span className="max-xl:hidden"><StatusMark status={run.status} label /></span>}
        <span className="ml-auto" />
        {run && !running && (
          <Button variant="ghost" size="sm" onClick={() => act(async () => {
            const { operation, query, url, provider, providers, mode } = run.request;
            const next = await api<{ run_id: string }>("/runs", { method: "POST", key: crypto.randomUUID(), body: { operation, query, url, provider, providers, mode, fresh: true } });
            go("tasks", next.run_id);
          })}><Repeat />{t("Run again", "再查一次")}</Button>
        )}
        {run && running && <Button variant="ghost" size="sm" onClick={() => act(async () => { await api(`/runs/${encodeURIComponent(id)}/cancel`, { method: "POST", body: {} }); await reload(); announceChange(); })}><Ban />{t("Cancel", "取消")}</Button>}
        <Button asChild variant="ghost" size="icon-sm" className="max-xl:hidden" aria-label={t("Close", "关闭")}><a href={link("tasks")}><X /></a></Button>
      </div>
      <div className="min-h-0 flex-1 overflow-y-auto">
        {(error || problem) && <Problem error={(problem ?? error)!} retry={problem ? undefined : reload} className="m-5" />}
        {!run ? !error && <Loading rows={5} /> : <Body run={run} running={running} />}
      </div>
    </aside>
  );
}

function Body({ run, running }: { run: Run; running: boolean }) {
  const result = run.result;
  const answer = result?.answer?.trim();
  const sources = result?.results ?? [];
  const cited = new Set([...(answer ?? "").matchAll(/\[(S\d+)\]/g)].map((m) => m[1]));
  const main = cited.size ? sources.filter((s) => cited.has(s.source_id ?? "")) : sources;
  const rest = cited.size ? sources.filter((s) => !cited.has(s.source_id ?? "")) : [];
  const attempts = (result?.attempts ?? run.attempts ?? []).filter((a) => a.started_at);
  const page = run.request.operation === "read" ? sources[0] : undefined;
  const [lit, setLit] = useState("");
  const show = (source: string) => {
    setLit(source);
    document.getElementById(`source-${source}`)?.scrollIntoView({ behavior: matchMedia("(prefers-reduced-motion: reduce)").matches ? "auto" : "smooth", block: "center" });
  };
  return (
    <div className="space-y-8 px-4 pt-5 pb-16 sm:px-6">
      <header>
        <h2 className="text-lg leading-6 font-semibold break-words">{run.request.query || run.request.url || operationName(run.request.operation)}</h2>
        <p className="mt-1.5 flex flex-wrap items-center gap-x-2.5 text-sm text-ink-2">
          <span className="flex xl:hidden"><StatusMark status={run.status} label /></span>
          <span>{operationName(run.request.operation)} · {run.principal_name} · {moment(run.created_at)}</span>
        </p>
      </header>

      {running && !attempts.length && <p className="text-ink-2">{run.status === "queued" ? t("Waiting for a free place.", "正在排队。") : t("Starting…", "正在开始…")}</p>}

      {answer && (
        <section aria-label={t("Answer", "答案")}>
          <Prose text={answer} cite={show} className="text-[0.9375rem] leading-6.5" />
          <CopyButton text={answer} label={t("Copy answer", "复制答案")} className="mt-3 -ml-3 text-ink-2" />
        </section>
      )}

      {run.status === "partial" && !result?.gaps?.length && (
        <section>
          <Heading>{t("Why it is incomplete", "为什么不完整")}</Heading>
          <p className="text-ink-2">{problemName(result?.stop_reason === "completed" || result?.stop_reason === "goal_completed" ? attempts.find((a) => a.error)?.error?.code : result?.stop_reason) || t("A service did not finish its part.", "有服务没有完成自己的部分。")}</p>
        </section>
      )}

      {!!result?.gaps?.length && (
        <section>
          <Heading>{t("Not covered", "没查到的部分")}</Heading>
          <ul className="list-disc space-y-1 pl-5 text-ink-2 marker:text-warn">{result.gaps.map((gap, i) => <li key={i}>{gap}</li>)}</ul>
        </section>
      )}

      {run.status === "failed" && !answer && (
        <section>
          <Heading>{t("Why it failed", "失败原因")}</Heading>
          <p className="text-ink-2">{problemName(attempts.find((a) => a.error)?.error?.code ?? result?.stop_reason) || run.error?.message || t("No reason was recorded.", "没有记录原因。")}</p>
          {result?.warnings?.map((w, i) => <p key={i} className="mt-1 font-mono text-xs break-words text-ink-3">{w}</p>)}
        </section>
      )}

      {page?.content ? (
        <PageText source={page} />
      ) : (
        main.length > 0 && (
          <section>
            <Heading note={cited.size ? t("used in the answer", "答案引用") : undefined}>{t("Sources", "来源")}</Heading>
            <ol className="space-y-4">{main.map((s, i) => <SourceItem key={s.source_id ?? i} source={s} marked={cited.has(s.source_id ?? "")} lit={lit === s.source_id} />)}</ol>
            {rest.length > 0 && (
              <details className="group mt-4">
                <summary className="flex w-fit list-none items-center gap-1 text-sm text-ink-2 hover:text-ink"><ChevronRight className="size-4 transition-transform group-open:rotate-90" />{t(`${rest.length} more found, not used`, `另有 ${rest.length} 个找到但没用上`)}</summary>
                <ol className="mt-3 space-y-4">{rest.map((s, i) => <SourceItem key={s.source_id ?? i} source={s} />)}</ol>
              </details>
            )}
          </section>
        )
      )}

      {attempts.length > 0 && <Timeline attempts={attempts} start={run.created_at} end={running ? undefined : run.updated_at} />}

      <Footer run={run} attempts={attempts} />
    </div>
  );
}

const Heading = ({ children, note }: { children: React.ReactNode; note?: string }) => (
  <h3 className="mb-3 font-semibold">
    {children}
    {note && <span className="ml-2 text-sm font-normal text-ink-3">{note}</span>}
  </h3>
);

function SourceItem({ source, marked, lit }: { source: Source; marked?: boolean; lit?: boolean }) {
  const href = safeLink(source.url);
  const text = (source.snippet || source.content || "").trim();
  return (
    <li id={`source-${source.source_id}`} className={cn("-mx-2 flex gap-3 rounded-md px-2 py-1 transition-colors duration-500", lit && "bg-mark-soft")}>
      <span className={cn("mt-0.5 h-5 min-w-7 shrink-0 rounded-[3px] px-1 text-center text-xs leading-5 font-semibold", marked ? "bg-mark text-mark-ink" : "bg-panel text-ink-2")}>{source.source_id}</span>
      <div className="min-w-0">
        <a href={href} target="_blank" rel="noreferrer noopener" className="font-medium break-words hover:underline">{source.title || source.url}</a>
        <p className="truncate text-xs text-ink-3">
          {href ? new URL(href).host.replace(/^www\./, "") : source.url}
          {source.published_at && ` · ${source.published_at.slice(0, 10)}`}
          {source.found_by?.length ? ` · ${source.found_by.map(providerName).join(" + ")}` : ""}
        </p>
        {text && <p className="mt-1 line-clamp-3 text-sm leading-5 break-words text-ink-2">{text}</p>}
      </div>
    </li>
  );
}

function PageText({ source }: { source: Source }) {
  const [all, setAll] = useState(false);
  const content = source.content ?? "";
  const long = content.length > 3000;
  const href = safeLink(source.url);
  return (
    <section>
      <Heading note={t(`${content.length.toLocaleString()} characters`, `${content.length.toLocaleString()} 字符`)}>{source.title || t("Page", "网页")}</Heading>
      <div className="mb-3 flex items-center gap-1">
        {href && <Button asChild variant="outline" size="sm"><a href={href} target="_blank" rel="noreferrer noopener"><ExternalLink />{t("Open page", "打开网页")}</a></Button>}
        <CopyButton text={content} label={t("Copy text", "复制正文")} />
      </div>
      <Prose text={all ? content : content.slice(0, 3000)} className="text-ink-2" />
      {long && !all && <Button variant="outline" size="sm" className="mt-4" onClick={() => setAll(true)}>{t("Show all", "显示全部")}</Button>}
    </section>
  );
}

/** Each upstream call on one shared time axis, with what it cost. */
function Timeline({ attempts, start, end }: { attempts: Attempt[]; start: string; end?: string }) {
  const zero = new Date(start).getTime();
  const finish = (a: Attempt) => (a.finished_at ? new Date(a.finished_at).getTime() : Date.now());
  const span = Math.max(1, (end ? new Date(end).getTime() : 0) - zero, ...attempts.map((a) => finish(a) - zero));
  return (
    <section>
      <Heading note={duration(span)}>{end ? t("What it did", "过程") : t("What it is doing", "正在做什么")}</Heading>
      <ol className="space-y-2.5">
        {[...attempts].sort((a, b) => a.started_at.localeCompare(b.started_at)).map((a) => {
          const from = Math.max(0, new Date(a.started_at).getTime() - zero);
          const took = Math.max(0, finish(a) - zero - from);
          const kind = kindOf(a.operation);
          const bad = a.status !== "succeeded" && a.status !== "in_flight";
          const cost = (a.usage?.reported_micros ?? 0) + (a.usage?.estimated_micros ?? 0);
          return (
            <li key={a.id} className="grid grid-cols-[1fr_auto] gap-x-4 gap-y-1 text-sm">
              <span className="truncate">
                {kindName(kind)} <span className="text-ink-3">{providerName(a.provider)}{a.cached ? t(", from cache", "，来自缓存") : ""}</span>
                {bad && <span className="text-bad"> · {problemName(a.error?.code) || t("failed", "失败")}</span>}
              </span>
              <span className="text-right text-ink-2">
                {cost > 0 && <span className="mr-3 text-ink-3">{(a.usage?.estimated_micros ?? 0) > 0 && "≈"}{money(cost)}</span>}
                {a.status === "in_flight" ? t("running", "进行中") : duration(took)}
              </span>
              <span className="relative col-span-2 h-1.5 rounded-full bg-panel">
                <span className={cn("absolute inset-y-0 rounded-full", bad ? "bg-bad" : kindColor[kind], a.status === "in_flight" && "animate-pulse")} style={{ left: `${(from / span) * 100}%`, width: `max(4px, ${(took / span) * 100}%)` }} />
              </span>
            </li>
          );
        })}
      </ol>
    </section>
  );
}

function Footer({ run, attempts }: { run: Run; attempts: Attempt[] }) {
  const usage = run.result?.usage;
  const tokens = attempts.reduce((n, a) => n + (a.usage?.input_tokens ?? 0) + (a.usage?.output_tokens ?? 0), 0);
  const facts: [string, React.ReactNode][] = [];
  if (usage) {
    if (usage.reported_micros) facts.push([t("Reported cost", "服务上报费用"), money(usage.reported_micros)]);
    if (usage.estimated_micros) facts.push([t("Estimated cost", "估算费用"), `≈${money(usage.estimated_micros)}`]);
    if (usage.reserved_micros) facts.push([t("Not confirmed", "未确认"), t(`up to ${money(usage.reserved_micros)}`, `最多 ${money(usage.reserved_micros)}`)]);
  }
  if (tokens) facts.push([t("Model tokens", "模型用量"), t(`${tokens.toLocaleString()} tokens`, `${tokens.toLocaleString()} token`)]);
  return (
    <section>
      <Heading>{t("Record", "记录")}</Heading>
      <dl className="grid grid-cols-[auto_1fr] gap-x-6 gap-y-1.5 text-sm">
        {facts.map(([name, value]) => <div key={name} className="contents"><dt className="text-ink-2">{name}</dt><dd>{value}</dd></div>)}
        <dt className="text-ink-2">{t("In the terminal", "在终端查看")}</dt>
        <dd className="flex min-w-0 items-center gap-1"><span className="min-w-0 truncate"><Code>soseek runs get {run.run_id}</Code></span><CopyButton size="icon-xs" label="" text={`soseek runs get ${run.run_id}`} /></dd>
      </dl>
      <details className="group mt-4">
        <summary className="flex w-fit list-none items-center gap-1 text-sm text-ink-2 hover:text-ink"><ChevronRight className="size-4 transition-transform group-open:rotate-90" />{t("Full data", "完整数据")}</summary>
        <pre className="mt-2 max-h-96 overflow-auto rounded-md bg-panel p-3 font-mono text-xs leading-5 break-words whitespace-pre-wrap">{JSON.stringify(run, null, 2)}</pre>
      </details>
    </section>
  );
}
