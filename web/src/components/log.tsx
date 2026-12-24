import { useDeferredValue, useEffect, useLayoutEffect, useMemo, useRef, useState } from "react";
import { Search } from "lucide-react";
import { Choices, Code, Note, Pick, Problem, TextButton } from "@/components/bits";
import { Emblem } from "@/components/drops";
import { api, type Page, type Person, type Task } from "@/lib/api";
import { dropsOf } from "@/lib/drops";
import { clock, dayName } from "@/lib/format";
import { t } from "@/lib/i18n";
import { rememberTask, rise, takeLeft } from "@/lib/opening";
import { link } from "@/lib/router";
import { stage } from "@/lib/stage";
import { useResource } from "@/lib/use-resource";
import { shown } from "@/lib/text";
import { cn } from "@/lib/utils";
import { operationName, problemName } from "@/lib/words";

const none: Task[] = [];
const kinds = ["", "answer", "search", "read", "problem"] as const;
type Kind = (typeof kinds)[number];
type View = { text: string; kind: Kind; person: string; older: { query: string; items: Task[]; cursor?: string }; scroll: number };
/** The list looks the same when people come back to it from a task. */
const kept: View = { text: "", kind: "", person: "", older: { query: "", items: [] }, scroll: 0 };
export const resetLog = () => Object.assign(kept, { text: "", kind: "", person: "", older: { query: "", items: [] }, scroll: 0 });

export function LogPage() {
  const [text, setText] = useState(kept.text);
  const [kind, setKind] = useState<Kind>(kept.kind);
  const [person, setPerson] = useState(kept.person);
  const [older, setOlder] = useState(kept.older);
  const [more, setMore] = useState(false);
  const q = useDeferredValue(text.trim());
  const query = new URLSearchParams(Object.entries({ limit: "40", state: kind === "problem" ? kind : "", operation: kind === "problem" ? "" : kind, principal: person, q }).filter(([, v]) => v)).toString();
  const [busy, setBusy] = useState(false);
  const first = useResource<Page<Task>>(`/runs?${query}`, busy ? 1500 : 8000);
  const people = useResource<{ items: Person[] }>("/principals");
  const names = people.data?.items ?? [];
  const earlier = older.query === query ? older : { query, items: none, cursor: undefined };
  const items = useMemo(() => {
    const seen = new Set<string>();
    return [...(first.data?.items ?? []), ...earlier.items].filter((r) => !seen.has(r.run_id) && seen.add(r.run_id));
  }, [first.data, earlier.items]);
  const cursor = earlier.items.length ? earlier.cursor : first.data?.next_cursor;
  const filtered = !!(kind || person || text);
  const nothing = !!first.data && !items.length && !filtered;
  useEffect(() => {
    items.forEach(rememberTask);
    setBusy(items.some((r) => r.status === "running" || r.status === "queued"));
  }, [items]);
  useEffect(() => void Object.assign(kept, { text, kind, person, older }), [text, kind, person, older]);

  // Coming back, the large drops shrink into the row they belong to.
  const [landing, setLanding] = useState<string>();
  const list = useRef<HTMLDivElement>(null);
  const left = useRef<string>(undefined);
  useLayoutEffect(() => {
    left.current ??= takeLeft();
    if (left.current) stage.wait(700);
  }, []);
  const ready = !!first.data;
  useLayoutEffect(() => {
    if (!ready) return;
    scrollTo(0, kept.scroll);
    const id = left.current;
    const row = id && list.current?.querySelector(`[data-emblem="${CSS.escape(id)}"]`)?.getBoundingClientRect();
    left.current = undefined;
    if (id && row && row.bottom > 0 && row.top < innerHeight) {
      setLanding(id);
      stage.land(row, () => setLanding(undefined));
    } else if (id) stage.wait(0);
    const remember = () => (kept.scroll = scrollY);
    addEventListener("scroll", remember, { passive: true });
    return () => removeEventListener("scroll", remember);
  }, [ready]);

  return (
    <div ref={list} className="px-[var(--pad)] pt-32 pb-28 max-[860px]:pt-28">
      <h1 className="title">{t("Log", "记录")}</h1>
      {!nothing && <div className="mt-9 flex flex-wrap items-center gap-x-6 gap-y-3 max-[860px]:mt-6">
        <Choices
          label={t("Show", "显示")}
          value={kind}
          onChange={setKind}
          className="-ml-4 max-[860px]:-mr-[var(--pad)] max-[860px]:max-w-[100vw] max-[860px]:flex-nowrap max-[860px]:overflow-x-auto max-[860px]:[scrollbar-width:none] [&>*]:shrink-0"
          options={[["", t("All", "全部")], ["answer", operationName("answer")], ["search", operationName("search")], ["read", operationName("read")], ["problem", t("Did not work", "没查成")]]}
        />
        {names.length > 1 && <div className="max-[860px]:-ml-4"><Pick label={t("Person", "成员")} value={person} onChange={setPerson} options={names.map((p) => [p.id, p.name])} all={t("Everyone", "所有人")} /></div>}
        <label className="relative ml-auto w-64 max-[860px]:order-first max-[860px]:ml-0 max-[860px]:w-full">
          <span className="sr-only">{t("Find a question", "查找问题")}</span>
          <Search aria-hidden className="pointer-events-none absolute top-1/2 left-4 size-[18px] -translate-y-1/2 text-ink-3" />
          <input id="find" type="search" value={text} onChange={(e) => setText(e.target.value)} placeholder={t("Find a question", "查找问题")} className="h-10 w-full rounded-full bg-panel pr-4 pl-11 outline-offset-2" />
        </label>
      </div>}
      {first.error && <Problem error={first.error} retry={first.reload} className="mt-8" />}
      <div className={cn("mt-10 transition-opacity duration-300 max-[860px]:mt-7", !first.fresh && first.data && "opacity-50")}>
        {!first.data ? null : !items.length ? (
          filtered ? (
            <Note className="appear text-xl">{t("Nothing matches.", "没有符合的记录。")} <TextButton className="text-ink underline decoration-line-strong underline-offset-4" onClick={() => (setText(""), setKind(""), setPerson(""))}>{t("Show everything", "显示全部")}</TextButton></Note>
          ) : (
            <Note className="appear max-w-[36em] text-xl">{t("Nothing yet. What you and your agents look up will be here, also from the terminal:", "还没有记录。你和 Agent 查过的都会在这里，从终端查的也算：")} <Code>soseek search "…"</Code></Note>
          )
        ) : (
          <ol className="rows">
            {items.map((task, i) => {
              const day = dayName(task.created_at);
              const start = i === 0 || dayName(items[i - 1].created_at) !== day;
              return <Row key={task.run_id} task={task} day={start ? day : undefined} first={i === 0} many={names.length > 1} hidden={landing === task.run_id} />;
            })}
          </ol>
        )}
        {cursor && (
          <TextButton
            disabled={more}
            className="mt-8 ml-[84px] font-medium text-ink-2 max-[860px]:ml-[58px]"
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
            {t("Show older ones", "更早的")}
          </TextButton>
        )}
      </div>
    </div>
  );
}

function Row({ task, day, first, many, hidden }: { task: Task; day?: string; first: boolean; many: boolean; hidden: boolean }) {
  const running = task.status === "running" || task.status === "queued";
  const phone = matchMedia("(max-width: 860px)").matches;
  const subject = task.expired ? t("Content deleted after its retention time", "内容已过保留期并删除") : task.query || shown(task.url ?? "") || operationName(task.operation);
  const problem = problemName(task.problem);
  return (
    <>
      {day && (
        <li className={cn("pb-1.5 pl-[84px] max-[860px]:pl-[58px]", first ? "" : "pt-9")}>
          <h2 className="font-medium text-ink-2">{day}</h2>
        </li>
      )}
      <li>
        <a href={link("tasks", task.run_id)} onClick={(e) => rise(e, task.run_id)} className="grid grid-cols-[56px_minmax(0,1fr)_auto] items-center gap-x-7 py-2.5 max-[860px]:grid-cols-[42px_minmax(0,1fr)] max-[860px]:gap-x-4">
          <Emblem id={task.run_id} drops={dropsOf(task.drops)} seed={task.run_id} size={phone ? 42 : 56} waiting={running} className={hidden ? "opacity-0" : undefined} />
          <span className="min-w-0">
            <span className={cn("line-clamp-2 text-xl leading-snug font-medium tracking-[-0.015em] max-[860px]:text-lg", task.expired && "font-normal text-ink-3")}>{subject}</span>
            {(task.status === "failed" || task.status === "partial") && (
              <span className={cn("text-sm", task.status === "failed" ? "text-bad" : "text-ink-2")}>{task.status === "failed" ? t("Did not work", "没查成") : t("Incomplete", "没查全")}{task.status === "failed" && problem && t(`: ${problem}`, `：${problem}`)}</span>
            )}
          </span>
          <span className="flex gap-5 text-sm text-ink-2 tabular-nums max-[860px]:col-start-2 max-[860px]:gap-3">
            {running ? <span className="waiting">{t("Looking", "正在查")}</span> : many && <span className="max-w-40 truncate">{task.principal_name}</span>}
            <time dateTime={task.created_at}>{clock(task.created_at)}</time>
          </span>
        </a>
      </li>
    </>
  );
}
