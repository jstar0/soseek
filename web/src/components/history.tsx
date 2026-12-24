import { useState } from "react";
import { link } from "@/lib/router";
import { Empty, Loading, PageHeader, Problem } from "@/components/bits";
import { Button } from "@/components/ui/button";
import { api, type Audit, type APIError, type Page, type Person, type Service } from "@/lib/api";
import { clock, dayName } from "@/lib/format";
import { t } from "@/lib/i18n";
import { useResource } from "@/lib/use-resource";
import { providerName } from "@/lib/words";

const actions = (): Record<string, string> => ({
  "admin.granted": t("made an administrator:", "设为管理员："),
  "session.created": t("signed in to the console", "登录了控制台"),
  "session.deleted": t("signed out of the console", "退出了控制台"),
  "principal.created": t("added", "添加了"),
  "principal.updated": t("changed", "修改了"),
  "principal.token_rotated": t("created a new token for", "更换了令牌："),
  "principal.revoked": t("removed", "移除了"),
  "credential.update": t("replaced the key for", "更换了密钥："),
  "credential.disable": t("turned off", "停用了服务："),
  "credential.reset": t("restored the original key for", "恢复了原来的密钥："),
  "run.cancel_requested": t("cancelled", "取消了"),
});

export function HistoryPage() {
  const first = useResource<Page<Audit>>("/audit?limit=50", 30_000);
  const people = useResource<{ items: Person[] }>("/principals");
  const [older, setOlder] = useState<Page<Audit> | null>(null);
  const names = new Map(people.data?.items.map((p) => [p.id, p.name]));
  const keys = useResource<{ items: Service[] }>("/services");
  const [failed, setFailed] = useState<APIError | null>(null);
  const words = actions();
  const subjectOf = (a: Audit) => {
    if (a.action.startsWith("principal.") || a.action === "admin.granted") return names.get(a.target) ?? a.target;
    if (a.action.startsWith("credential.")) return [...new Set(keys.data?.items.filter((s) => s.credential?.id === a.target).map((s) => providerName(s.provider)))].join(t(", ", "、")) || a.target;
    if (a.action.startsWith("run.")) return <a className="underline decoration-line underline-offset-4 hover:decoration-current" href={link("tasks", a.target)}>{t("a task", "一个任务")}</a>;
  };
  const seen = new Set<number>();
  const items = [...(first.data?.items ?? []), ...(older?.items ?? [])].filter((a) => words[a.action] && !seen.has(a.id) && seen.add(a.id));
  const cursor = older ? older.next_cursor : first.data?.next_cursor;
  return (
    <div className="h-full overflow-y-auto">
      <PageHeader title={t("History", "操作记录")} />
      {(first.error ?? failed) && <Problem error={(first.error ?? failed)!} retry={() => (setFailed(null), void first.reload())} className="mx-4 mb-4 sm:mx-6" />}
      {!first.data ? !first.error && <Loading /> : !items.length ? (
        <Empty title={t("Nothing yet", "还没有记录")}>{t("Changes to people, keys, and tasks are listed here.", "对成员、密钥和任务的改动会记在这里。")}</Empty>
      ) : (
        <ol className="max-w-3xl px-4 pb-10 sm:px-6">
          {items.map((a, i) => {
            const day = dayName(a.created_at);
            const subject = subjectOf(a);
            return (
              <li key={a.id}>
                {(i === 0 || dayName(items[i - 1].created_at) !== day) && <h2 className="pt-5 pb-1.5 text-xs font-semibold text-ink-2">{day}</h2>}
                <p className="flex gap-4 border-b border-line py-2.5">
                  <span className="min-w-0 flex-1"><span className="font-medium">{a.actor_name === "local-cli" ? t("Terminal", "终端") : a.actor_name}</span> {words[a.action]} {subject && <span className="font-medium">{subject}</span>}</span>
                  <span className="text-sm text-ink-2">{clock(a.created_at)}</span>
                </p>
              </li>
            );
          })}
        </ol>
      )}
      {cursor && <div className="px-6 pb-10"><Button variant="outline" size="sm" onClick={async () => {
        try {
          const next = await api<Page<Audit>>(`/audit?limit=50&cursor=${encodeURIComponent(cursor)}`);
          setOlder({ items: [...items, ...next.items], next_cursor: next.next_cursor });
        } catch (e) {
          setFailed(e as APIError);
        }
      }}>{t("Show older", "显示更早的记录")}</Button></div>}
    </div>
  );
}
