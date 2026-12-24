import { useMemo, useRef, useState } from "react";
import { Choices, Note, Problem } from "@/components/bits";
import { Dot, Spot } from "@/components/drops";
import type { Overview, Person, Spending } from "@/lib/api";
import { INKS, water, type Drop } from "@/lib/drops";
import { count, money } from "@/lib/format";
import { locale, t } from "@/lib/i18n";
import { useResource } from "@/lib/use-resource";
import { cn } from "@/lib/utils";
import { providerInk, providerName } from "@/lib/words";

type Day = { date: string; micros: number; tasks: number; parts: Map<string, number> };

export function SpendingPage() {
  const [days, setDays] = useState(30);
  const [person, setPerson] = useState("");
  const [at, setAt] = useState<number | null>(null);
  const [service, setService] = useState<string | null>(null);
  const { data, error, fresh, reload } = useResource<Spending>(`/spending?days=${days}`, 30_000);
  const people = useResource<{ items: Person[] }>("/principals");
  const overview = useResource<Overview>("/overview", 30_000);
  const names = useMemo(() => new Map(people.data?.items.map((p) => [p.id, p.name])), [people.data]);
  const view = useMemo(() => {
    if (!data) return null;
    const today = new Date(data.today + "T00:00:00Z").getTime();
    const list: Day[] = Array.from({ length: days }, (_, i) => ({ date: new Date(today - (days - 1 - i) * 86_400_000).toISOString().slice(0, 10), micros: 0, tasks: 0, parts: new Map() }));
    const on = new Map(list.map((d) => [d.date, d]));
    const byPerson = new Map<string, { micros: number; tasks: number }>();
    const byService = new Map<string, { micros: number; calls: number }>();
    let estimated = 0, reserved = 0, tasks = 0, micros = 0;
    for (const d of data.days) {
      const spent = d.reported_micros + d.estimated_micros, p = byPerson.get(d.principal_id) ?? { micros: 0, tasks: 0 };
      byPerson.set(d.principal_id, { micros: p.micros + spent, tasks: p.tasks + d.tasks });
      if (person && d.principal_id !== person) continue;
      micros += spent;
      estimated += d.estimated_micros;
      reserved += d.reserved_micros;
      tasks += d.tasks;
      const day = on.get(d.date);
      if (day) Object.assign(day, { micros: day.micros + spent, tasks: day.tasks + d.tasks });
    }
    for (const s of data.services) {
      if (person && s.principal_id !== person) continue;
      const sum = byService.get(s.provider) ?? { micros: 0, calls: 0 };
      byService.set(s.provider, { micros: sum.micros + s.micros, calls: sum.calls + s.calls });
      const day = on.get(s.date);
      day?.parts.set(s.provider, (day.parts.get(s.provider) ?? 0) + s.micros);
    }
    return { list, micros, estimated, reserved, tasks, people: [...byPerson].sort((a, b) => b[1].micros - a[1].micros), services: [...byService].sort((a, b) => b[1].micros - a[1].micros) };
  }, [data, days, person]);

  const day = at === null ? undefined : view?.list[at];
  const drops: Drop[] = (view?.services ?? [])
    .map(([id, s]) => ({ id, label: providerName(id), micros: day ? (day.parts.get(id) ?? 0) : s.micros, ink: providerInk(id) }))
    .filter((d) => d.micros > 0)
    .slice(0, 8)
    .map(({ micros, ...d }) => ({ ...d, weight: micros, note: day && money(micros) })); // the list has the sums
  const limit = overview.data?.limits?.daily_micros;
  const today = view?.list.at(-1);
  const everyone = view?.people.reduce((n, [, p]) => n + p.micros, 0);
  return (
    <div className="pair">
      <div className="words">
        <div className="lead">
          <h1 className="title tabular-nums"><span className="sr-only">{t("Spending: ", "花费：")}</span>{view ? money((day ?? view).micros) : "\u00a0"}</h1>
          <Note className="mt-4 text-lg tabular-nums">
            {!view ? "\u00a0" : day ? dateName(day.date, true) : <>{person ? `${names.get(person) ?? person} · ` : ""}{t(`${money(today!.micros)} today`, `今天 ${money(today!.micros)}`)}{!person && limit && today!.micros > limit * 0.8 ? t(`, close to the limit of ${money(limit)}`, `，快到每天上限 ${money(limit)}`) : ""}</>}
          </Note>
        </div>
        {error && <Problem error={error} retry={reload} className="rest mt-8" />}
        {view && (
          <div className={cn("rest mt-12 space-y-12 transition-opacity max-[860px]:mt-0", !fresh && "opacity-50")}>
            {view.people.length > 0 && <div>
              <Columns list={view.list} services={view.services.map(([id]) => id)} at={at} setAt={setAt} service={service} />
              <Choices label={t("Period", "时间范围")} value={days} onChange={(n) => (setAt(null), setDays(n))} className="mt-5 -ml-4" options={[7, 30, 90].map((n) => [n, t(`${n} days`, `${n} 天`)] as const)} />
            </div>}
            {!view.people.length ? (
              <Note className="text-lg">{t("Nothing spent yet. Every search, page and model call is counted here.", "还没有花费。每次搜索、阅读和模型调用都会记在这里。")}</Note>
            ) : (
              <>
                <section>
                  <h2 className="mb-2 font-medium text-ink-2">{t("By service", "花在哪家")}</h2>
                  <ul>
                    {view.services.map(([id, s]) => (
                      <li key={id} onPointerEnter={(e) => e.pointerType === "mouse" && setService(id)} onPointerLeave={() => setService(null)} className="grid grid-cols-[24px_minmax(0,1fr)_auto] items-center gap-x-4 py-2 text-lg tabular-nums">
                        <Dot ink={providerInk(id)} size={22} />
                        <span className="truncate font-medium">{providerName(id) || t("Other", "其他")}</span>
                        <span className="text-right">{money(s.micros)}</span>
                      </li>
                    ))}
                  </ul>
                </section>
                {view.people.length > 1 && (
                  <section>
                    <h2 className="mb-2 font-medium text-ink-2">{t("By person", "谁花的")}</h2>
                    <ul>
                      {[["", { micros: everyone!, tasks: 0 }] as const, ...view.people].map(([id, p]) => (
                        <li key={id}>
                          <button type="button" aria-pressed={person === id} onClick={() => setPerson(id)} className="group grid w-full grid-cols-[24px_minmax(0,1fr)_auto] items-center gap-x-4 py-2 text-left text-lg text-ink-2 tabular-nums transition-colors hover:text-ink aria-pressed:text-ink">
                            <span aria-hidden className="mx-auto size-2 rounded-full bg-ink opacity-0 transition-opacity group-aria-pressed:opacity-100" />
                            <span className="truncate font-medium">{id ? (names.get(id) ?? id) : t("Everyone", "所有人")}</span>
                            <span className="text-right">{money(p.micros)}</span>
                          </button>
                        </li>
                      ))}
                    </ul>
                  </section>
                )}
                <Note className="text-sm">
                  {[view.estimated > 0 && t(`${money(view.estimated)} estimated`, `含估算 ${money(view.estimated)}`), view.reserved > 0 && t(`up to ${money(view.reserved)} not confirmed`, `最多 ${money(view.reserved)} 未确认`), t("days in UTC", "按 UTC 计日")].filter(Boolean).join(" · ")}
                </Note>
              </>
            )}
          </div>
        )}
      </div>
      <aside className="side">
        <Spot drops={drops.length || !view ? drops : water} seed="money" pointed={service ? [service] : null} onPoint={setService} className="size-full" />
      </aside>
    </div>
  );
}

const dateName = (date: string, long = false) => new Date(date + "T00:00:00Z").toLocaleDateString(locale(), { month: long ? "long" : "short", day: "numeric", timeZone: "UTC", ...(long ? { weekday: "long" } : {}) });

/** One column a day, in the colors of the services. Pointing at a day shows that day everywhere on the page. */
function Columns({ list, services, at, setAt, service }: { list: Day[]; services: string[]; at: number | null; setAt: (i: number | null) => void; service: string | null }) {
  const most = Math.max(...list.map((d) => d.micros), 1);
  const marks = list.length <= 7 ? list.map((_, i) => i) : [0, Math.floor((list.length - 1) / 2), list.length - 1];
  const last = list.length - 1, day = list[at ?? last];
  const before = useRef<number | null>(null);
  const reach = (e: React.PointerEvent<HTMLElement>) => {
    const box = e.currentTarget.getBoundingClientRect();
    setAt(Math.min(last, Math.max(0, Math.floor(((e.clientX - box.left) / box.width) * list.length))));
  };
  return (
    <figure>
      <figcaption className="sr-only">{t("Spending by day", "每天的花费")}</figcaption>
      {/* One stop for the keyboard: the arrows go from day to day. */}
      <div
        role="slider"
        tabIndex={0}
        aria-label={t("Day", "日期")}
        aria-valuemin={0}
        aria-valuemax={last}
        aria-valuenow={at ?? last}
        aria-valuetext={`${dateName(day.date, true)}: ${money(day.micros)}`}
        className="flex h-40 touch-pan-y items-end"
        onPointerMove={reach}
        onPointerDown={(e) => {
          before.current = e.pointerType === "mouse" ? null : at;
          reach(e);
        }}
        onClick={() => before.current !== null && before.current === at && setAt(null)} // a second tap on a day lets go of it
        onPointerLeave={(e) => e.pointerType === "mouse" && setAt(null)}
        onBlur={() => setAt(null)}
        onKeyDown={(e) => {
          const next = { ArrowLeft: (at ?? last + 1) - 1, ArrowDown: (at ?? last + 1) - 1, ArrowRight: (at ?? last) + 1, ArrowUp: (at ?? last) + 1, Home: 0, End: last }[e.key];
          if (next === undefined && e.key !== "Escape") return;
          e.preventDefault();
          setAt(next === undefined ? null : Math.min(last, Math.max(0, next)));
        }}
      >
        {list.map((d, i) => (
          <span key={d.date} className={cn("flex h-full min-w-0 flex-1 items-end justify-center transition-opacity duration-200", at !== null && at !== i && "opacity-35")}>
            <span className="flex w-[62%] max-w-7 flex-col-reverse gap-[2px] overflow-hidden rounded-full transition-[height] duration-500 ease-[var(--ease)]" style={{ height: d.micros ? `max(5px, ${(d.micros / most) * 100}%)` : 0 }}>
              {services.filter((s) => d.parts.get(s)).map((s) => (
                <span key={s} className={cn("w-full shrink transition-opacity duration-200", service && service !== s && "opacity-20")} style={{ flexGrow: d.parts.get(s), flexBasis: 0, background: INKS[providerInk(s)][1] }} />
              ))}
            </span>
          </span>
        ))}
      </div>
      <div aria-hidden className="mt-3 flex text-sm text-ink-3">
        {list.map((d, i) => (
          <span key={d.date} className="relative h-5 min-w-0 flex-1">
            {marks.includes(i) && <span className={cn("absolute whitespace-nowrap", list.length > 7 && i === 0 ? "left-0" : list.length > 7 && i === list.length - 1 ? "right-0" : "left-1/2 -translate-x-1/2")}>{dateName(d.date)}</span>}
          </span>
        ))}
      </div>
    </figure>
  );
}
