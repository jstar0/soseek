import { useDeferredValue, useEffect, useMemo, useState } from "react";
import { Plus, Search } from "lucide-react";
import { Code, Empty, Limit, Loading, Problem, StatusMark } from "@/components/bits";
import { Compose } from "@/components/compose";
import { TaskDetail } from "@/components/task-detail";
import { scaleOf, Trace } from "@/components/trace";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select";
import { api, type Overview, type Page, type Person, type Task } from "@/lib/api";
import { clock, dayName, duration, money } from "@/lib/format";
import { t } from "@/lib/i18n";
import { go, link } from "@/lib/router";
import { useResource } from "@/lib/use-resource";
import { cn } from "@/lib/utils";
import { operationName, problemName, providerName } from "@/lib/words";

const length = (task: Task) => new Date(task.status === "running" || task.status === "queued" ? Date.now() : task.updated_at).getTime() - new Date(task.created_at).getTime();

export function TasksPage({ id, overview }: { id?: string; overview: Overview | null }) {
  const [state, setState] = useState("");
  const [operation, setOperation] = useState("");
  const [person, setPerson] = useState("");
  const [text, setText] = useState("");
  const [composing, setComposing] = useState(false);
  const q = useDeferredValue(text.trim());
  const query = new URLSearchParams(Object.entries({ limit: "40", state, operation, principal: person, q }).filter(([, v]) => v)).toString();
  const active = (overview?.statistics?.active_runs ?? 0) + (overview?.statistics?.queued_runs ?? 0) > 0;
  const first = useResource<Page<Task>>(`/runs?${query}`, active ? 2000 : 10_000);
  const people = useResource<{ items: Person[] }>("/principals");
  const [older, setOlder] = useState<{ query: string; items: Task[]; cursor?: string }>({ query, items: [] });
  const [more, setMore] = useState(false);
  const earlier = older.query === query ? older : { query, items: [] as Task[], cursor: undefined };
  const items = useMemo(() => {
    const seen = new Set<string>();
    return [...(first.data?.items ?? []), ...earlier.items].filter((r) => !seen.has(r.run_id) && seen.add(r.run_id));
  }, [first.data, earlier.items]);
  const cursor = earlier.items.length ? earlier.cursor : first.data?.next_cursor;
  const scale = useMemo(() => scaleOf(items.map(length)), [items]);
  const filtered = !!(state || operation || person || q);

  useEffect(() => {
    const move = (e: KeyboardEvent) => {
      if (e.metaKey || e.ctrlKey || e.altKey || (e.target as HTMLElement).closest("input,textarea,select,[role=dialog],[role=listbox],[role=menu]")) return;
      if (e.key === "/") {
        e.preventDefault();
        document.getElementById("task-search")?.focus();
      } else if (e.key === "n") {
        e.preventDefault();
        setComposing(true);
      } else if (id && (e.key === "ArrowDown" || e.key === "ArrowUp" || e.key === "j" || e.key === "k")) {
        const at = items.findIndex((r) => r.run_id === id);
        const next = items[at + (e.key === "ArrowDown" || e.key === "j" ? 1 : -1)];
        if (at >= 0 && next) {
          e.preventDefault();
          go("tasks", next.run_id);
        }
      } else if (id && e.key === "Escape") go("tasks");
    };
    addEventListener("keydown", move);
    return () => removeEventListener("keydown", move);
  }, [id, items]);

  const spent = (overview?.usage?.reported_micros ?? 0) + (overview?.usage?.estimated_micros ?? 0);
  const limit = overview?.limits?.daily_micros;
  return (
    <div className="flex h-full min-h-0">
      <section aria-label={t("Tasks", "任务")} className={cn("@container flex min-w-0 flex-1 flex-col", id && "max-xl:hidden")}>
        <header className="flex flex-wrap items-center gap-x-5 gap-y-2 px-4 pt-5 sm:px-6">
          <h1 className="text-xl font-semibold tracking-[-0.015em]">{t("Tasks", "任务")}</h1>
          {overview && (
            <p className="text-sm text-ink-2 max-sm:order-last max-sm:w-full">
              {t(`${overview.statistics?.today_runs ?? 0} today`, `今天 ${overview.statistics?.today_runs ?? 0} 个`)}
              <span className="px-2 text-ink-3">·</span>
              {t("spent", "花费")} <span className="font-medium text-ink">{money(spent)}</span>
              {limit ? <> {t("of", "/")} {money(limit)} <Limit used={spent} limit={limit} className="ml-2" /></> : null}
            </p>
          )}
          <Button size="sm" className="ml-auto" onClick={() => setComposing(true)}>
            <Plus />
            {t("New task", "新任务")}
          </Button>
        </header>
        <div className="flex flex-wrap items-center gap-2 px-4 py-3 sm:px-6">
          <label className="relative min-w-32 flex-1 max-sm:basis-full @3xl:max-w-72">
            <span className="sr-only">{t("Find a task", "查找任务")}</span>
            <Search aria-hidden className="pointer-events-none absolute top-1/2 left-2.5 size-4 -translate-y-1/2 text-ink-3" />
            <Input id="task-search" type="search" value={text} onChange={(e) => setText(e.target.value)} placeholder={t("Find a task", "查找任务")} className="h-8 pl-8" />
          </label>
          <div role="group" aria-label={t("State", "状态")} className="flex h-8 rounded-md bg-panel p-0.5 max-sm:w-full">
            {[["", t("All", "全部")], ["active", t("Running", "进行中")], ["problem", t("Problems", "有问题")]].map(([value, name]) => (
              <button key={value} type="button" aria-pressed={state === value} onClick={() => setState(value)} className="rounded-[5px] px-2.5 text-sm text-ink-2 hover:text-ink max-sm:flex-1 aria-pressed:bg-raised aria-pressed:font-medium aria-pressed:text-ink aria-pressed:shadow-[0_1px_2px_rgb(20_23_31/0.14)]">
                {name}
              </button>
            ))}
          </div>
          <Choice label={t("Kind", "类型")} value={operation} onChange={setOperation} options={["search", "read", "answer", "research"].map((o) => [o, operationName(o)])} all={t("All kinds", "所有类型")} />
          {(people.data?.items.length ?? 0) > 1 && <Choice label={t("Person", "成员")} value={person} onChange={setPerson} options={people.data!.items.map((p) => [p.id, p.name])} all={t("Everyone", "所有人")} />}
        </div>
        {first.error && <Problem error={first.error} retry={first.reload} className="mx-4 mb-3 sm:mx-6" />}
        <div className={cn("min-h-0 flex-1 overflow-y-auto border-t border-line transition-opacity", !first.fresh && first.data && "opacity-60")}>
          {!first.data ? (
            !first.error && <Loading rows={12} />
          ) : items.length === 0 ? (
            filtered ? (
              <Empty title={t("No task matches", "没有符合条件的任务")}>
                <Button variant="outline" size="sm" className="mt-2" onClick={() => (setState(""), setOperation(""), setPerson(""), setText(""))}>{t("Clear filters", "清除筛选")}</Button>
              </Empty>
            ) : (
              <Empty title={t("No tasks yet", "还没有任务")}>
                {t("Everything your agents and people look up appears here. Try", "你的 Agent 和成员查过的内容都会出现在这里。试试")} <Code>soseek search "…"</Code>
              </Empty>
            )
          ) : (
            <ol>
              {items.map((task, i) => {
                const day = dayName(task.created_at);
                const newDay = i === 0 || dayName(items[i - 1].created_at) !== day;
                return <TaskRow key={task.run_id} task={task} day={newDay ? day : undefined} selected={task.run_id === id} scale={scale} />;
              })}
            </ol>
          )}
          {cursor && (
            <div className="px-6 py-4 text-center">
              <Button
                variant="outline"
                size="sm"
                disabled={more}
                onClick={async () => {
                  setMore(true);
                  try {
                    const page = await api<Page<Task>>(`/runs?${query}&cursor=${encodeURIComponent(cursor)}`);
                    setOlder({ query, items: [...items, ...page.items], cursor: page.next_cursor }); // all that is shown, so new tasks push nothing out
                  } catch {
                    void first.reload(); // shows the reason in place
                  } finally {
                    setMore(false);
                  }
                }}
              >
                {t("Show older tasks", "显示更早的任务")}
              </Button>
            </div>
          )}
        </div>
      </section>
      {id && <TaskDetail key={id} id={id} />}
      <Compose open={composing} onOpenChange={setComposing} onSubmitted={(run) => (void first.reload(), go("tasks", run))} />
    </div>
  );
}

function TaskRow({ task, day, selected, scale }: { task: Task; day?: string; selected: boolean; scale: number }) {
  const subject = task.expired ? t("Content deleted after its retention time", "内容已过保留期并删除") : task.query || task.url || operationName(task.operation);
  const bad = task.status === "partial" || task.status === "failed";
  const cost = (task.usage.reported_micros ?? 0) + (task.usage.estimated_micros ?? 0);
  return (
    <>
      {day && (
        <li className="sticky top-0 z-10 bg-ground px-4 pt-5 pb-1.5 text-xs font-semibold text-ink-2 sm:px-6">
          <h2>{day}</h2>
        </li>
      )}
      <li className={cn("relative grid min-h-14 grid-cols-[minmax(0,1fr)_4.5rem] items-center gap-x-4 border-b border-line px-4 py-2 hover:bg-panel sm:px-6 @2xl:grid-cols-[minmax(0,1fr)_4.5rem_4.5rem_4.5rem] @4xl:grid-cols-[minmax(0,1fr)_12rem_4.5rem_4.5rem_4.5rem_4.5rem] @6xl:grid-cols-[minmax(0,1fr)_16rem_5rem_5rem_5rem_5rem]", selected && "bg-panel")}>
        <div className="flex min-w-0 items-start gap-3">
          <span className="mt-0.5"><StatusMark status={task.status} /></span>
          <div className="min-w-0 flex-1">
            <a
              href={link("tasks", task.run_id)}
              aria-current={selected || undefined}
              className={cn("block truncate font-medium outline-none after:absolute after:inset-0 focus-visible:after:outline-2 focus-visible:after:-outline-offset-2 focus-visible:after:outline-focus", task.expired && "font-normal text-ink-3")}
            >
              <span className={cn(selected && "-mx-1 rounded-[3px] bg-mark box-decoration-clone px-1 py-0.5 text-mark-ink")}>{subject}</span>
            </a>
            <p className="mt-0.5 truncate text-xs text-ink-2">
              {task.operation && `${operationName(task.operation)} · `}
              {task.providers?.length ? `${task.providers.map(providerName).join(" + ")} · ` : ""}{task.principal_name}
              {bad && problemName(task.problem) && <span className={task.status === "failed" ? "text-bad" : "text-warn"}> · {problemName(task.problem)}</span>}
            </p>
          </div>
        </div>
        <span className="relative z-1 hidden @4xl:block">{!task.trace.length && task.status === "succeeded" && !task.expired && <span className="text-xs text-ink-3">{t("from cache", "来自缓存")}</span>}{!task.expired && <Trace steps={task.trace} total={length(task)} scale={scale} />}</span>
        <span className="hidden text-right text-sm text-ink-2 @4xl:block">{task.sources ? t(task.sources === 1 ? "1 source" : `${task.sources} sources`, `${task.sources} 个来源`) : ""}</span>
        <span className="hidden text-right text-sm text-ink-2 @2xl:block">{cost ? money(cost) : ""}</span>
        <span className="hidden text-right text-sm text-ink-2 @2xl:block">{task.status === "queued" ? "" : duration(length(task))}</span>
        <time dateTime={task.created_at} className="text-right text-sm text-ink-2">{clock(task.created_at)}</time>
      </li>
    </>
  );
}

export function Choice({ label, value, onChange, options, all }: { label: string; value: string; onChange: (v: string) => void; options: string[][]; all: string }) {
  return (
    <Select value={value || "all"} onValueChange={(v) => onChange(v === "all" ? "" : v)}>
      <SelectTrigger size="sm" aria-label={label} className={cn("min-w-28 max-sm:flex-1", value && "font-medium")}>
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
