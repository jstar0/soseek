import { useState } from "react";
import { EllipsisVertical, KeyRound, Pencil, UserPlus, UserX } from "lucide-react";
import { Code, CopyButton, Limit, Loading, PageHeader, Problem } from "@/components/bits";
import { Confirm } from "@/components/confirm";
import { Button } from "@/components/ui/button";
import { Checkbox } from "@/components/ui/checkbox";
import { Dialog, DialogContent, DialogDescription, DialogFooter, DialogTitle } from "@/components/ui/dialog";
import { DropdownMenu, DropdownMenuContent, DropdownMenuItem, DropdownMenuSeparator, DropdownMenuTrigger } from "@/components/ui/dropdown-menu";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { api, type APIError, type Person, type Principal, type Service } from "@/lib/api";
import { ago, money } from "@/lib/format";
import { t } from "@/lib/i18n";
import { useLast, useResource } from "@/lib/use-resource";
import { cn } from "@/lib/utils";
import { providerName } from "@/lib/words";

export function PeoplePage({ me, limit, notify }: { me: Principal; limit?: number; notify: (text: string) => void }) {
  const { data, error, reload } = useResource<{ items: Person[] }>("/principals", 30_000);
  const services = useResource<{ items: Service[] }>("/services");
  const [editing, setEditing] = useState<Person | "new" | null>(null);
  const [asking, setAsking] = useState<{ person: Person; what: "token" | "remove" } | null>(null);
  const [issued, setIssued] = useState<{ name: string; token: string } | null>(null);
  const asked = useLast(asking);
  const providers = [...new Set((services.data?.items ?? []).map((s) => s.provider))];
  const current = data?.items.filter((p) => !p.revoked) ?? [];
  const former = data?.items.filter((p) => p.revoked) ?? [];
  return (
    <div className="h-full overflow-y-auto">
      <PageHeader title={t("People", "成员")}>
        <Button size="sm" className="ml-auto" onClick={() => setEditing("new")}><UserPlus />{t("Add", "添加")}</Button>
      </PageHeader>
      {error && <Problem error={error} retry={reload} className="mx-4 mb-4 sm:mx-6" />}
      {!data ? !error && <Loading rows={3} /> : (
        <ul className="divide-y divide-line border-y border-line">
          {current.map((p) => {
            const used = p.activity.today_micros;
            const own = Math.min(p.daily_micros || Infinity, limit || Infinity);
            const cap = own === Infinity || own >= 1e11 ? undefined : own;
            return (
              <li key={p.id} className="relative flex flex-wrap items-start gap-x-6 gap-y-2 px-4 py-4 max-sm:pr-14 sm:gap-y-3 sm:px-6">
                <div className="min-w-0 basis-56 max-sm:basis-full">
                  <p className="truncate font-semibold">{p.name}{p.id === me.id && <span className="ml-2 font-normal text-ink-3">{t("you", "你")}</span>}</p>
                  <p className="mt-0.5 text-sm text-ink-2">{p.admin ? t("Administrator", "管理员") : t("Can run tasks", "可以执行任务")}</p>
                </div>
                <div className="basis-56 text-sm">
                  <p>{t("Today", "今天")} {money(used)}{cap && <span className="text-ink-2"> / {money(cap)}</span>}</p>
                  <Limit used={used} limit={cap} className="mt-2 w-36" />
                </div>
                <p className="flex-1 basis-44 text-sm text-ink-2 max-sm:basis-full">{p.allowed_providers?.length ? p.allowed_providers.map(providerName).join(t(", ", "、")) : t("All services", "所有服务")}</p>
                <p className="basis-28 text-sm text-ink-2 max-sm:order-last">{ago(p.activity.last_active_at)}</p>
                <DropdownMenu>
                  <DropdownMenuTrigger asChild><Button variant="ghost" size="icon-sm" className="max-sm:absolute max-sm:top-3 max-sm:right-2" aria-label={t(`Actions for ${p.name}`, `${p.name} 的操作`)}><EllipsisVertical /></Button></DropdownMenuTrigger>
                  <DropdownMenuContent align="end" className="min-w-48">
                    <DropdownMenuItem onSelect={() => setEditing(p)}><Pencil />{t("Edit…", "修改…")}</DropdownMenuItem>
                    <DropdownMenuItem disabled={p.id === me.id} onSelect={() => setAsking({ person: p, what: "token" })}><KeyRound />{t("New token…", "更换令牌…")}</DropdownMenuItem>
                    <DropdownMenuSeparator />
                    <DropdownMenuItem variant="destructive" disabled={p.id === me.id} onSelect={() => setAsking({ person: p, what: "remove" })}><UserX />{t("Remove…", "移除…")}</DropdownMenuItem>
                  </DropdownMenuContent>
                </DropdownMenu>
              </li>
            );
          })}
        </ul>
      )}
      {former.length > 0 && <p className="px-4 py-5 text-sm text-ink-3 sm:px-6">{t("Removed: ", "已移除：")}{former.map((p) => p.name).join(t(", ", "、"))}</p>}
      {editing && <Edit key={editing === "new" ? "new" : editing.id} person={editing === "new" ? null : editing} providers={providers} limit={limit} close={() => setEditing(null)} saved={(token, name) => (setEditing(null), void reload(), token ? setIssued({ name, token }) : notify(t("Saved", "已保存")))} />}
      <Confirm
        open={!!asking}
        close={() => setAsking(null)}
        title={asked?.what === "remove" ? t(`Remove ${asked.person.name}?`, `移除 ${asked.person.name}？`) : t(`New token for ${asked?.person.name}?`, `给 ${asked?.person.name} 更换令牌？`)}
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
        {asked?.what === "remove" ? t("Their token stops working at once and running tasks are cancelled. Their history stays.", "对方的令牌立即失效，正在执行的任务会取消。历史记录会保留。") : t("The present token stops working at once.", "现在的令牌会立即失效。")}
      </Confirm>
      <TokenDialog issued={issued} close={() => setIssued(null)} />
    </div>
  );
}

function Edit({ person, providers, limit, close, saved }: { person: Person | null; providers: string[]; limit?: number; close: () => void; saved: (token: string | undefined, name: string) => void }) {
  const [name, setName] = useState(person?.name ?? "");
  const [daily, setDaily] = useState(((person?.daily_micros ?? Math.min(5e6, limit || 5e6)) / 1e6).toString());
  const [only, setOnly] = useState<string[]>(person?.allowed_providers ?? []);
  const [some, setSome] = useState(!!person?.allowed_providers?.length);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<APIError | null>(null);
  const over = !!limit && Number(daily) * 1e6 > limit;
  const valid = !!name.trim() && /^\d+(\.\d{1,6})?$/.test(daily) && Number(daily) > 0 && !over && (!some || only.length > 0);
  return (
    <Dialog open onOpenChange={(open) => !open && !busy && close()}>
      <DialogContent className="sm:max-w-md">
        <DialogTitle>{person ? t(`Edit ${person.name}`, `修改 ${person.name}`) : t("Add a person or agent", "添加成员或 Agent")}</DialogTitle>
        <DialogDescription className={person ? "sr-only" : ""}>{t("Each one gets its own token and daily limit.", "每个成员都有自己的令牌和每日限额。")}</DialogDescription>
        <form
          className="grid gap-4"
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
              setBusy(false);
            }
          }}
        >
          <div className="grid gap-2"><Label htmlFor="person-name">{t("Name", "名称")}</Label><Input id="person-name" autoFocus maxLength={60} value={name} onChange={(e) => setName(e.target.value)} /></div>
          <div className="grid gap-2">
            <Label htmlFor="person-daily">{t("Daily limit in USD", "每日限额（美元）")}</Label>
            <Input id="person-daily" inputMode="decimal" className="w-32" value={daily} aria-invalid={over} aria-describedby={over ? "person-over" : undefined} onChange={(e) => setDaily(e.target.value)} />
            {over && <p id="person-over" className="text-sm text-bad">{t(`The whole service is limited to ${money(limit)} a day.`, `整个服务每天的上限是 ${money(limit)}。`)}</p>}
          </div>
          <fieldset className="grid gap-2">
            <legend className="mb-2 text-sm font-medium">{t("Services", "可用服务")}</legend>
            <label className="flex items-center gap-2"><Checkbox checked={!some} onCheckedChange={(v) => setSome(v !== true)} />{t("All services", "所有服务")}</label>
            {some && <div className="grid grid-cols-2 gap-2 pl-6">{providers.map((p) => <label key={p} className="flex items-center gap-2"><Checkbox checked={only.includes(p)} onCheckedChange={(v) => setOnly(v ? [...only, p] : only.filter((x) => x !== p))} />{providerName(p)}</label>)}</div>}
          </fieldset>
          {error && <Problem error={error} />}
          <DialogFooter><Button type="button" variant="outline" disabled={busy} onClick={close}>{t("Cancel", "取消")}</Button><Button type="submit" disabled={busy || !valid}>{person ? t("Save", "保存") : t("Add", "添加")}</Button></DialogFooter>
        </form>
      </DialogContent>
    </Dialog>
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
        <DialogDescription>{t("Copy it now. It is not shown again.", "请现在复制，之后不会再显示。")}</DialogDescription>
        <div className="flex items-center gap-2 rounded-md bg-mark p-1 pl-3 text-mark-ink"><code className="min-w-0 flex-1 font-mono text-sm break-all">{issued?.token}</code><CopyButton text={issued?.token ?? ""} className="hover:bg-black/10 hover:text-mark-ink" /></div>
        {!local && <div className="text-sm text-ink-2"><p className="mb-1.5">{t("They sign in with this command and paste the token when asked:", "对方运行这条命令，并在提示时粘贴令牌：")}</p><div className="flex items-center gap-1"><span className={cn("min-w-0 truncate")}><Code>{login}</Code></span><CopyButton size="icon-xs" label="" text={login} /></div></div>}
        <DialogFooter><Button onClick={close}>{t("I have copied it", "我已复制")}</Button></DialogFooter>
      </DialogContent>
    </Dialog>
  );
}
