import { useMemo, useState } from "react";
import { Empty, Loading, PageHeader, Problem } from "@/components/bits";
import type { Person, Spending } from "@/lib/api";
import { count, money } from "@/lib/format";
import { locale, t } from "@/lib/i18n";
import { useResource } from "@/lib/use-resource";
import { cn } from "@/lib/utils";
import { providerName } from "@/lib/words";

export function SpendingPage() {
  const [days, setDays] = useState(30);
  const [person, setPerson] = useState("");
  const { data, error, fresh, reload } = useResource<Spending>(`/spending?days=${days}`, 30_000);
  const people = useResource<{ items: Person[] }>("/principals");
  const names = useMemo(() => new Map(people.data?.items.map((p) => [p.id, p.name])), [people.data]);
  const view = useMemo(() => {
    if (!data) return null;
    const dates: string[] = [];
    const today = new Date(data.today + "T00:00:00Z");
    for (let i = days - 1; i >= 0; i--) dates.push(new Date(today.getTime() - i * 86_400_000).toISOString().slice(0, 10));
    const byPerson = new Map<string, { micros: number; tasks: number }>();
    let reported = 0, estimated = 0, reserved = 0, tasks = 0;
    const columns = dates.map((date) => ({ date, micros: 0, tasks: 0, parts: [] as { id: string; micros: number }[] }));
    const at = new Map(columns.map((c) => [c.date, c]));
    for (const d of data.days) {
      const micros = d.reported_micros + d.estimated_micros;
      const p = byPerson.get(d.principal_id) ?? { micros: 0, tasks: 0 };
      byPerson.set(d.principal_id, { micros: p.micros + micros, tasks: p.tasks + d.tasks });
      if (person && d.principal_id !== person) continue;
      reported += d.reported_micros;
      estimated += d.estimated_micros;
      reserved += d.reserved_micros;
      tasks += d.tasks;
      const column = at.get(d.date);
      if (column) {
        column.micros += micros;
        column.tasks += d.tasks;
        column.parts.push({ id: d.principal_id, micros });
      }
    }
    return { columns, reported, estimated, reserved, tasks, byPerson: [...byPerson].sort((a, b) => b[1].micros - a[1].micros) };
  }, [data, days, person]);
  return (
    <div className="h-full overflow-y-auto">
      <PageHeader title={t("Spending", "花费")}>
        <div role="group" aria-label={t("Period", "时间范围")} className="flex h-8 rounded-md bg-panel p-0.5">
          {[7, 30, 90].map((n) => (
            <button key={n} type="button" aria-pressed={days === n} onClick={() => setDays(n)} className="rounded-[5px] px-2.5 text-sm text-ink-2 hover:text-ink aria-pressed:bg-raised aria-pressed:font-medium aria-pressed:text-ink aria-pressed:shadow-[0_1px_2px_rgb(20_23_31/0.14)]">{t(`${n} days`, `${n} 天`)}</button>
          ))}
        </div>
      </PageHeader>
      {error && <Problem error={error} retry={reload} className="mx-6" />}
      {!view ? !error && <Loading /> : !data!.days.length ? (
        <Empty title={t("Nothing spent yet", "还没有花费")}>{t("Each search, page, and model call will be counted here.", "每次搜索、阅读和模型调用都会计入这里。")}</Empty>
      ) : (
        <div className={cn("max-w-5xl space-y-10 px-4 pb-16 transition-opacity sm:px-6", !fresh && "opacity-60")}>
          <section>
            <p className="mb-6 text-lg">
              {person && <><button type="button" onClick={() => setPerson("")} className="rounded-[3px] bg-mark px-1.5 font-medium text-mark-ink" title={t("Show everyone", "显示所有人")}>{names.get(person) ?? person} ×</button> </>}
              {t("Spent", "共花费")} <strong className="font-semibold">{money(view.reported + view.estimated)}</strong>
              {t(` on ${count(view.tasks)} tasks, about ${money((view.reported + view.estimated) / days)} a day.`, `，${count(view.tasks)} 个任务，平均每天 ${money((view.reported + view.estimated) / days)}。`)}
            </p>
            <Columns columns={view.columns} names={names} />
            <p className="mt-4 text-sm text-ink-2">
              {t(`${money(view.reported)} was reported by the services and ${money(view.estimated)} is estimated.`, `其中 ${money(view.reported)} 由服务上报，${money(view.estimated)} 是估算。`)}
              {view.reserved > 0 && t(` Another ${money(view.reserved)} at most is not confirmed yet.`, `另有最多 ${money(view.reserved)} 尚未确认。`)} {t("Days are in UTC.", "按 UTC 日期统计。")}
            </p>
          </section>
          <div className="grid gap-10 md:grid-cols-2">
            <Ranking title={t("People", "成员")} rows={view.byPerson.map(([id, v]) => ({ id, name: names.get(id) ?? id, micros: v.micros, note: t(`${count(v.tasks)} tasks`, `${count(v.tasks)} 个任务`) }))} selected={person} onSelect={(id) => setPerson(person === id ? "" : id)} />
            <Ranking title={t("Services", "服务")} rows={data!.services.map((s) => ({ id: s.provider, name: providerName(s.provider), micros: s.micros, note: t(`${count(s.calls)} calls`, `${count(s.calls)} 次调用`) }))} />
          </div>
        </div>
      )}
    </div>
  );
}

type Column = { date: string; micros: number; tasks: number; parts: { id: string; micros: number }[] };

function Columns({ columns, names }: { columns: Column[]; names: Map<string, string> }) {
  const [at, setAt] = useState<number | null>(null);
  const most = Math.max(...columns.map((c) => c.micros), 1);
  const step = [1, 2, 5].flatMap((n) => [0.01, 0.1, 1, 10, 100, 1000].map((m) => n * m * 1e6)).sort((a, b) => a - b).find((s) => most / s <= 3) ?? most;
  const top = Math.ceil(most / step) * step;
  const label = (date: string, long = false) => new Date(date + "T00:00:00Z").toLocaleDateString(locale(), { month: "short", day: "numeric", timeZone: "UTC", ...(long ? { weekday: "short" } : {}) });
  const ticks = columns.length <= 7 ? 1 : columns.length <= 30 ? 7 : 21;
  const shown = at === null ? null : columns[at];
  return (
    <figure>
      <figcaption className="sr-only">{t("Spending per day", "每日花费")}</figcaption>
      <div className="relative ml-12 h-48">
        {Array.from({ length: Math.round(top / step) + 1 }, (_, i) => (
          <div key={i} className="absolute inset-x-0 border-t border-line" style={{ bottom: `${((i * step) / top) * 100}%` }}>
            <span className="absolute -top-2 right-full mr-3 text-xs text-ink-3">{i === 0 ? "0" : money(i * step)}</span>
          </div>
        ))}
        <div className="absolute inset-0 flex" onPointerLeave={() => setAt(null)}>
          {columns.map((c, i) => (
            <button key={c.date} type="button" tabIndex={c.micros ? 0 : -1} aria-label={`${label(c.date, true)}: ${money(c.micros)}`} onPointerEnter={() => setAt(i)} onFocus={() => setAt(i)} onBlur={() => setAt(null)} className="group flex h-full min-w-0 flex-1 cursor-default items-end px-px outline-none">
              <span className={cn("block w-full rounded-t-[3px] bg-ink-2 transition-colors group-focus-visible:bg-search", columns.length <= 7 && "mx-auto max-w-10", at === i && "bg-search")} style={{ height: c.micros ? `max(2px, ${(c.micros / top) * 100}%)` : 0 }} />
            </button>
          ))}
        </div>
        {shown && at !== null && (
          <div role="status" className="pointer-events-none absolute z-10 w-48 rounded-md bg-rail px-3 py-2 text-xs text-rail-ink shadow-float" style={{ top: 0, ...(at < columns.length / 2 ? { left: `calc(${((at + 1) / columns.length) * 100}% + 6px)` } : { right: `calc(${(1 - at / columns.length) * 100}% + 6px)` }) }}>
            <p className="flex justify-between"><span>{label(shown.date, true)}</span><strong className="font-semibold text-white">{money(shown.micros)}</strong></p>
            {shown.parts.length > 1 && [...shown.parts].sort((a, b) => b.micros - a.micros).slice(0, 5).map((p) => <p key={p.id} className="mt-1 flex justify-between gap-3"><span className="truncate">{names.get(p.id) ?? p.id}</span><span>{money(p.micros)}</span></p>)}
            <p className="mt-1">{t(`${shown.tasks} tasks`, `${shown.tasks} 个任务`)}</p>
          </div>
        )}
      </div>
      <div className="mt-2 ml-12 flex text-xs text-ink-3" aria-hidden>
        {columns.map((c, i) => <span key={c.date} className="relative h-4 min-w-0 flex-1">{(columns.length - 1 - i) % ticks === 0 && <span className={cn("absolute whitespace-nowrap", i === columns.length - 1 ? "right-0" : "left-1/2 -translate-x-1/2")}>{label(c.date)}</span>}</span>)}
      </div>
    </figure>
  );
}

function Ranking({ title, rows, selected, onSelect }: { title: string; rows: { id: string; name: string; micros: number; note: string }[]; selected?: string; onSelect?: (id: string) => void }) {
  const most = Math.max(...rows.map((r) => r.micros), 1);
  return (
    <section>
      <h2 className="mb-2 font-semibold">{title}</h2>
      <ul>
        {rows.map((r) => {
          const inner = (
            <>
              <span className="flex items-baseline gap-3">
                <span className="truncate font-medium">{r.name}</span>
                <span className="text-xs text-ink-3">{r.note}</span>
                <span className="ml-auto">{money(r.micros)}</span>
              </span>
              <span className="mt-1.5 block h-1 rounded-full bg-panel"><span className="block h-full rounded-full bg-ink-2" style={{ width: `${(r.micros / most) * 100}%` }} /></span>
            </>
          );
          const shape = "-mx-2 block w-[calc(100%+1rem)] rounded-md px-2 py-2 text-left";
          return <li key={r.id}>{onSelect ? <button type="button" aria-pressed={selected === r.id} onClick={() => onSelect(r.id)} className={cn(shape, "hover:bg-panel aria-pressed:bg-mark-soft")}>{inner}</button> : <div className={shape}>{inner}</div>}</li>;
        })}
      </ul>
    </section>
  );
}
